package host

import (
	"errors"
	"fmt"
	"net"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/pion/ice/v4"
	"github.com/pion/interceptor"
	"github.com/pion/rtcp"
	"github.com/pion/rtp/codecs"
	"github.com/pion/webrtc/v4"
)

// The four forwarded tracks of one speaker (LCS-D10). The OBS page is told which one is which by
// the stream id of each track it receives.
const (
	labelScreen      = "screen"
	labelScreenAudio = "screen-audio"
	labelMic         = "mic"
	labelCamera      = "camera"
)

var slotLabels = []string{labelScreen, labelScreenAudio, labelMic, labelCamera}

const defaultPLIInterval = 3 * time.Second

func isVideoLabel(l string) bool { return l == labelScreen || l == labelCamera }

// hubOptions are the settings of the forwarding code.
type hubOptions struct {
	// mdns turns on multicast DNS in query-only mode, so that .local names in a speaker's candidates
	// can be resolved (LCS-Q3). It opens a UDP socket on the multicast address, which a firewall may
	// ask about, so it is off unless asked for.
	mdns bool
	// loopbackOnly restricts ICE to the loopback interface (the default of run B1).
	loopbackOnly bool
	// mediaIP, when set, is the one non-loopback address the ICE UDP sockets may use besides
	// loopback (run B1 with a browser on the same PC, whose candidates are never on loopback).
	mediaIP net.IP
	// mediaOnly drops loopback from the media, so the ICE UDP sockets use only mediaIP (the speaker
	// page is on the LAN address, -lan-ip; the OBS page on the same host reaches mediaIP too).
	mediaOnly bool
	// pliInterval is the time between keyframe requests while no keyframe has arrived.
	pliInterval time.Duration
	logf        func(format string, args ...any)
	// onStream is called with true when the connected speaker's first packet has been forwarded and
	// with false when no speaker is streaming any more. It runs on its own goroutine.
	onStream func(active bool)
	// timing, when set, gets the timing lines of a speaker's arrival.
	timing *timingLog
}

// speaker is the one connected speaker.
type speaker struct {
	pc *webrtc.PeerConnection

	mu              sync.Mutex
	remotes         map[string]*webrtc.TrackRemote // label -> remote track
	awaiting        map[string]bool                // video label -> a keyframe is still awaited
	streaming       bool                           // a packet has been forwarded (guarded by hub.mu)
	receivedLogged  map[string]bool                // labels whose first received packet is in the timing log (guarded by hub.mu)
	forwardedLogged map[string]bool                // labels whose first packet written while an OBS page was bound is in the timing log (guarded by hub.mu)
	bytes           map[string]uint64
	packets         map[string]uint64
}

// hub holds the local tracks that every viewer receives and the current speaker.
type hub struct {
	opts  hubOptions
	slots map[string]*webrtc.TrackLocalStaticRTP

	mu         sync.Mutex
	spk        *speaker
	viewers    map[*webrtc.PeerConnection]struct{}
	pliBusy    bool
	pliSent    int
	viewerSeq  int
	lastActive bool
	epoch      int // counts the speakers that started streaming; the OBS page reconnects when it changes
}

// Presence reports whether a speaker is streaming and which speaker session it is. The epoch grows
// each time a speaker starts streaming, so the OBS page can tell a new speaker from the old one even
// when the leave and the join fall between two of its polls.
func (h *hub) Presence() (bool, int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.spk != nil && h.spk.streaming, h.epoch
}

// Streaming reports whether the connected speaker has sent a packet.
func (h *hub) Streaming() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.spk != nil && h.spk.streaming
}

// notifyStream reports a change of "a speaker is streaming" to opts.onStream. Call it without h.mu.
func (h *hub) notifyStream() {
	h.mu.Lock()
	active := h.spk != nil && h.spk.streaming
	changed := active != h.lastActive
	h.lastActive = active
	h.mu.Unlock()
	if changed && h.opts.onStream != nil {
		go h.opts.onStream(active)
	}
}

func newHub(opts hubOptions) (*hub, error) {
	if opts.pliInterval <= 0 {
		opts.pliInterval = defaultPLIInterval
	}
	if opts.logf == nil {
		opts.logf = func(string, ...any) {}
	}
	h := &hub{opts: opts, slots: map[string]*webrtc.TrackLocalStaticRTP{}, viewers: map[*webrtc.PeerConnection]struct{}{}}
	for _, l := range slotLabels {
		var cap webrtc.RTPCodecCapability
		if isVideoLabel(l) {
			cap = vp8Capability()
		} else {
			cap = opusCapability()
		}
		t, err := webrtc.NewTrackLocalStaticRTP(cap, l, l)
		if err != nil {
			return nil, err
		}
		h.slots[l] = t
	}
	return h, nil
}

func vp8Capability() webrtc.RTPCodecCapability {
	return webrtc.RTPCodecCapability{
		MimeType:  webrtc.MimeTypeVP8,
		ClockRate: 90000,
		RTCPFeedback: []webrtc.RTCPFeedback{
			{Type: "goog-remb"}, {Type: "ccm", Parameter: "fir"}, {Type: "nack"}, {Type: "nack", Parameter: "pli"},
		},
	}
}

func opusCapability() webrtc.RTPCodecCapability {
	return webrtc.RTPCodecCapability{
		MimeType: webrtc.MimeTypeOpus, ClockRate: 48000, Channels: 2,
		SDPFmtpLine: "minptime=10;useinbandfec=1",
	}
}

// newAPI builds a pion API with VP8 and Opus only, the default interceptors (NACK, RTCP reports,
// TWCC feedback) and ICE limited as the run requires: no STUN or TURN, UDP over IPv4, the loopback
// interface, the UDP port range 50000-50100.
func newAPI(opts hubOptions) (*webrtc.API, error) {
	m := &webrtc.MediaEngine{}
	vp8 := vp8Capability()
	if err := m.RegisterCodec(webrtc.RTPCodecParameters{RTPCodecCapability: vp8, PayloadType: 96}, webrtc.RTPCodecTypeVideo); err != nil {
		return nil, err
	}
	if err := m.RegisterCodec(webrtc.RTPCodecParameters{RTPCodecCapability: opusCapability(), PayloadType: 111}, webrtc.RTPCodecTypeAudio); err != nil {
		return nil, err
	}
	ir := &interceptor.Registry{}
	if err := webrtc.RegisterDefaultInterceptors(m, ir); err != nil {
		return nil, err
	}
	cfg := iceSettings(opts)
	se := webrtc.SettingEngine{}
	if err := se.SetEphemeralUDPPortRange(cfg.portMin, cfg.portMax); err != nil {
		return nil, err
	}
	se.SetNetworkTypes([]webrtc.NetworkType{webrtc.NetworkTypeUDP4})
	se.SetIncludeLoopbackCandidate(cfg.includeLoopback)
	if cfg.interfaceFilter != nil {
		se.SetInterfaceFilter(cfg.interfaceFilter)
	}
	if cfg.ipFilter != nil {
		se.SetIPFilter(cfg.ipFilter)
	}
	se.SetICEMulticastDNSMode(cfg.mdnsMode)
	return webrtc.NewAPI(webrtc.WithMediaEngine(m), webrtc.WithInterceptorRegistry(ir), webrtc.WithSettingEngine(se)), nil
}

// iceConfig is what newAPI puts into pion's SettingEngine, as plain values that a test can check.
type iceConfig struct {
	portMin, portMax uint16
	includeLoopback  bool
	interfaceFilter  func(string) bool
	ipFilter         func(net.IP) bool
	mdnsMode         ice.MulticastDNSMode
}

const (
	mediaPortMin = 50000
	mediaPortMax = 50100
)

func iceSettings(opts hubOptions) iceConfig {
	cfg := iceConfig{portMin: mediaPortMin, portMax: mediaPortMax, includeLoopback: true, mdnsMode: ice.MulticastDNSModeDisabled}
	switch {
	case opts.mediaIP != nil && opts.mediaOnly:
		media := opts.mediaIP
		cfg.includeLoopback = false
		cfg.ipFilter = func(ip net.IP) bool { return ip.Equal(media) }
	case opts.mediaIP != nil:
		cfg.ipFilter = mediaIPFilter(opts.mediaIP)
	case opts.loopbackOnly:
		loop := loopbackInterfaceNames()
		cfg.interfaceFilter = func(name string) bool { return loop[name] }
		cfg.ipFilter = func(ip net.IP) bool { return ip.IsLoopback() }
	}
	if opts.mdns {
		cfg.mdnsMode = ice.MulticastDNSModeQueryOnly
	}
	return cfg
}

// describeOpen is the startup line that says which addresses and ports the program opens.
func describeOpen(speaker, scene net.Addr, opts hubOptions) string {
	media := "127.0.0.1"
	switch {
	case opts.mediaIP != nil && opts.mediaOnly:
		media = opts.mediaIP.String()
	case opts.mediaIP != nil:
		media = opts.mediaIP.String() + " and 127.0.0.1"
	}
	line := fmt.Sprintf("open: TCP %s (speaker page, HTTPS), TCP %s (OBS page, HTTP); UDP %s ports %d-%d (media, one socket per address and connection)",
		speaker, scene, media, mediaPortMin, mediaPortMax)
	if opts.mdns {
		line += "; UDP 224.0.0.251:5353 (multicast DNS, query only)"
	} else {
		line += "; multicast DNS off"
	}
	return line
}

// mediaIPFilter keeps loopback addresses and the one media address.
func mediaIPFilter(media net.IP) func(net.IP) bool {
	return func(ip net.IP) bool { return ip.IsLoopback() || ip.Equal(media) }
}

func loopbackInterfaceNames() map[string]bool {
	out := map[string]bool{}
	ifs, _ := net.Interfaces()
	for _, i := range ifs {
		if i.Flags&net.FlagLoopback != 0 {
			out[i.Name] = true
		}
	}
	return out
}

// labelFor returns the label of the transceiver that carries recv. labels maps a mid to a label;
// without an entry the mid is read as the index into slotLabels.
func labelFor(pc *webrtc.PeerConnection, recv *webrtc.RTPReceiver, labels map[string]string) (string, bool) {
	for _, t := range pc.GetTransceivers() {
		if t.Receiver() != recv {
			continue
		}
		mid := t.Mid()
		l, ok := labels[mid]
		if !ok {
			if i, err := strconv.Atoi(mid); err == nil && i >= 0 && i < len(slotLabels) {
				l, ok = slotLabels[i], true
			}
		}
		if !ok {
			return "", false
		}
		for _, s := range slotLabels {
			if s == l {
				return l, true
			}
		}
	}
	return "", false
}

// AcceptSpeaker answers a speaker's offer. A new speaker replaces the one that is connected. The
// answer is returned with all ICE candidates gathered, so no trickle signaling is needed.
func (h *hub) AcceptSpeaker(offer webrtc.SessionDescription, labels map[string]string) (*webrtc.SessionDescription, error) {
	api, err := newAPI(h.opts)
	if err != nil {
		return nil, err
	}
	pc, err := api.NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		return nil, err
	}
	sp := &speaker{pc: pc, receivedLogged: map[string]bool{}, forwardedLogged: map[string]bool{}, remotes: map[string]*webrtc.TrackRemote{}, awaiting: map[string]bool{}, bytes: map[string]uint64{}, packets: map[string]uint64{}}
	pc.OnTrack(func(remote *webrtc.TrackRemote, recv *webrtc.RTPReceiver) {
		label, ok := labelFor(pc, recv, labels)
		if !ok {
			h.opts.logf("speaker track ignored: no label for kind %s ssrc %d", remote.Kind(), remote.SSRC())
			return
		}
		go func() {
			for {
				if _, _, err := recv.ReadRTCP(); err != nil {
					return
				}
			}
		}()
		h.opts.logf("speaker track %s: codec %s ssrc %d", label, remote.Codec().MimeType, remote.SSRC())
		sp.mu.Lock()
		sp.remotes[label] = remote
		sp.mu.Unlock()
		if isVideoLabel(label) {
			h.mu.Lock()
			hasViewer := len(h.viewers) > 0
			h.mu.Unlock()
			if hasViewer {
				h.armKeyframes(sp, label)
			}
		}
		h.forward(sp, label, remote)
	})
	pc.OnConnectionStateChange(func(s webrtc.PeerConnectionState) {
		h.opts.logf("speaker connection state: %s", s)
		switch s {
		case webrtc.PeerConnectionStateConnected:
			h.opts.logf("speaker %s", selectedPair(pc))
		case webrtc.PeerConnectionStateFailed, webrtc.PeerConnectionStateClosed:
			h.dropSpeaker(sp)
		}
	})
	h.opts.logf("speaker offer candidates: %s", summarizeCandidates(offer.SDP))
	if err := pc.SetRemoteDescription(offer); err != nil {
		pc.Close()
		return nil, err
	}
	answer, err := pc.CreateAnswer(nil)
	if err != nil {
		pc.Close()
		return nil, err
	}
	gathered := webrtc.GatheringCompletePromise(pc)
	if err := pc.SetLocalDescription(answer); err != nil {
		pc.Close()
		return nil, err
	}
	select {
	case <-gathered:
	case <-time.After(5 * time.Second):
		pc.Close()
		return nil, errors.New("ICE gathering timed out")
	}
	h.opts.logf("speaker answer, own candidates: %s", ownCandidates(pc.LocalDescription().SDP))
	h.mu.Lock()
	old := h.spk
	h.spk = sp
	h.mu.Unlock()
	h.notifyStream()
	if old != nil {
		old.pc.Close()
	}
	return pc.LocalDescription(), nil
}

func (h *hub) dropSpeaker(sp *speaker) {
	h.mu.Lock()
	if h.spk == sp {
		h.spk = nil
	}
	h.mu.Unlock()
	h.notifyStream()
	sp.pc.Close()
}

// forward copies the RTP packets of one remote track to the local track of the same label. The
// payload is not touched. Header extensions are removed because their ids were negotiated with the
// speaker, not with the viewer; pion sets SSRC and payload type per viewer.
func (h *hub) forward(sp *speaker, label string, remote *webrtc.TrackRemote) {
	slot := h.slots[label]
	video := isVideoLabel(label)
	for {
		pkt, _, err := remote.ReadRTP()
		if err != nil {
			return
		}
		first, firstOfLabel := false, false
		h.mu.Lock()
		if !sp.streaming {
			sp.streaming, first = true, true
			h.epoch++
		}
		if !sp.receivedLogged[label] {
			sp.receivedLogged[label], firstOfLabel = true, true
		}
		h.mu.Unlock()
		if firstOfLabel {
			h.event(evFirstRTPReceived, label)
		}
		if first {
			h.notifyStream()
		}
		sp.mu.Lock()
		sp.bytes[label] += uint64(len(pkt.Payload))
		sp.packets[label]++
		if video && sp.awaiting[label] && isVP8Keyframe(pkt.Payload) {
			delete(sp.awaiting, label)
			h.opts.logf("keyframe arrived on %s", label)
		}
		sp.mu.Unlock()
		pkt.Header.Extension = false
		pkt.Header.Extensions = nil
		// A write error means a viewer connection is closing; the other viewers still get the packet.
		_ = slot.WriteRTP(pkt)
		h.markForwarded(sp, label)
	}
}

// markForwarded writes the timing line for the first packet written while an OBS page (a viewer)
// is bound. It costs one lock per packet until that line is written.
func (h *hub) markForwarded(sp *speaker, label string) {
	if h.opts.timing == nil {
		return
	}
	h.mu.Lock()
	log := !sp.forwardedLogged[label] && len(h.viewers) > 0
	if log {
		sp.forwardedLogged[label] = true
	}
	h.mu.Unlock()
	if log {
		h.event(evFirstRTPForwarded, label)
	}
}

// isVP8Keyframe reports whether payload is the first packet of a VP8 key frame.
func isVP8Keyframe(payload []byte) bool {
	var p codecs.VP8Packet
	body, err := p.Unmarshal(payload)
	if err != nil || len(body) == 0 {
		return false
	}
	return p.S == 1 && p.PID == 0 && body[0]&0x01 == 0
}

// AcceptViewer answers the OBS page's offer with the four forwarded tracks. The viewer's offer must
// carry recvonly transceivers in the order video, audio, audio, video.
func (h *hub) AcceptViewer(offer webrtc.SessionDescription) (*webrtc.SessionDescription, error) {
	api, err := newAPI(h.opts)
	if err != nil {
		return nil, err
	}
	pc, err := api.NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		return nil, err
	}
	for _, l := range slotLabels {
		sender, err := pc.AddTrack(h.slots[l])
		if err != nil {
			pc.Close()
			return nil, err
		}
		go h.readViewerRTCP(sender)
	}
	pc.OnConnectionStateChange(func(s webrtc.PeerConnectionState) {
		h.opts.logf("viewer connection state: %s", s)
		switch s {
		case webrtc.PeerConnectionStateConnected:
			h.opts.logf("viewer %s", selectedPair(pc))
		case webrtc.PeerConnectionStateFailed, webrtc.PeerConnectionStateClosed:
			h.mu.Lock()
			delete(h.viewers, pc)
			h.mu.Unlock()
			pc.Close()
		}
	})
	h.opts.logf("viewer offer candidates: %s", summarizeCandidates(offer.SDP))
	if err := pc.SetRemoteDescription(offer); err != nil {
		pc.Close()
		return nil, err
	}
	answer, err := pc.CreateAnswer(nil)
	if err != nil {
		pc.Close()
		return nil, err
	}
	gathered := webrtc.GatheringCompletePromise(pc)
	if err := pc.SetLocalDescription(answer); err != nil {
		pc.Close()
		return nil, err
	}
	select {
	case <-gathered:
	case <-time.After(5 * time.Second):
		pc.Close()
		return nil, errors.New("ICE gathering timed out")
	}
	h.opts.logf("viewer answer, own candidates: %s", ownCandidates(pc.LocalDescription().SDP))
	h.mu.Lock()
	h.viewers[pc] = struct{}{}
	sp := h.spk
	h.mu.Unlock()
	if sp != nil {
		h.armKeyframes(sp)
	}
	return pc.LocalDescription(), nil
}

// readViewerRTCP reads RTCP from the viewer. A picture loss or full intra request from the viewer
// is passed on to the speaker as a keyframe request.
func (h *hub) readViewerRTCP(sender *webrtc.RTPSender) {
	for {
		pkts, _, err := sender.ReadRTCP()
		if err != nil {
			return
		}
		for _, p := range pkts {
			switch p.(type) {
			case *rtcp.PictureLossIndication, *rtcp.FullIntraRequest:
				h.mu.Lock()
				sp := h.spk
				h.mu.Unlock()
				if sp != nil {
					h.sendPLI(sp, labelScreen, labelCamera)
				}
			}
		}
	}
}

// armKeyframes requests a keyframe on the given video labels (all video labels when none are
// given) now and again every pliInterval until each has produced a keyframe.
func (h *hub) armKeyframes(sp *speaker, labels ...string) {
	if len(labels) == 0 {
		labels = []string{labelScreen, labelCamera}
	}
	sp.mu.Lock()
	for _, l := range labels {
		sp.awaiting[l] = true
	}
	sp.mu.Unlock()
	h.sendPLI(sp, labels...)
	h.mu.Lock()
	if h.pliBusy {
		h.mu.Unlock()
		return
	}
	h.pliBusy = true
	h.mu.Unlock()
	go func() {
		defer func() { h.mu.Lock(); h.pliBusy = false; h.mu.Unlock() }()
		t := time.NewTicker(h.opts.pliInterval)
		defer t.Stop()
		for range t.C {
			h.mu.Lock()
			cur := h.spk
			h.mu.Unlock()
			if cur != sp {
				return
			}
			sp.mu.Lock()
			var left []string
			for l := range sp.awaiting {
				left = append(left, l)
			}
			sp.mu.Unlock()
			if len(left) == 0 {
				return
			}
			h.sendPLI(sp, left...)
		}
	}()
}

// sendPLI sends a picture loss indication to the speaker for each video label that has a track.
func (h *hub) sendPLI(sp *speaker, labels ...string) {
	var pkts []rtcp.Packet
	sp.mu.Lock()
	for _, l := range labels {
		if r := sp.remotes[l]; r != nil {
			pkts = append(pkts, &rtcp.PictureLossIndication{MediaSSRC: uint32(r.SSRC())})
		}
	}
	sp.mu.Unlock()
	if len(pkts) == 0 {
		return
	}
	if err := sp.pc.WriteRTCP(pkts); err == nil {
		h.mu.Lock()
		h.pliSent += len(pkts)
		h.mu.Unlock()
		h.opts.logf("PLI sent to speaker for %d track(s)", len(pkts))
	}
}

// PLISent returns how many PLI packets the hub has sent to speakers.
func (h *hub) PLISent() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.pliSent
}

// forwardStats returns the payload bytes and packet counts forwarded per label so far.
func (h *hub) forwardStats() map[string][2]uint64 {
	h.mu.Lock()
	sp := h.spk
	h.mu.Unlock()
	out := map[string][2]uint64{}
	if sp == nil {
		return out
	}
	sp.mu.Lock()
	defer sp.mu.Unlock()
	for l, b := range sp.bytes {
		out[l] = [2]uint64{b, sp.packets[l]}
	}
	return out
}

// Close closes the speaker and every viewer.
func (h *hub) Close() {
	h.mu.Lock()
	sp := h.spk
	h.spk = nil
	var vs []*webrtc.PeerConnection
	for v := range h.viewers {
		vs = append(vs, v)
	}
	h.viewers = map[*webrtc.PeerConnection]struct{}{}
	h.mu.Unlock()
	if sp != nil {
		sp.pc.Close()
	}
	for _, v := range vs {
		v.Close()
	}
}

var candRE = regexp.MustCompile(`(?m)^a=candidate:\S+ \d+ (\S+) \d+ (\S+) (\d+) typ (\S+)`)

// summarizeCandidates lists the candidates of an SDP as protocol, address kind and type, without
// printing the addresses themselves: "ip" for an address, "mdns" for a name ending in .local.
func summarizeCandidates(sdp string) string {
	ms := candRE.FindAllStringSubmatch(sdp, -1)
	if len(ms) == 0 {
		return "none"
	}
	var parts []string
	for _, m := range ms {
		kind := "ip"
		switch {
		case strings.HasSuffix(strings.ToLower(m[2]), ".local"):
			kind = "mdns"
		case net.ParseIP(m[2]) != nil && net.ParseIP(m[2]).IsLoopback():
			kind = "ip-loopback"
		}
		parts = append(parts, fmt.Sprintf("%s/%s/%s", m[1], kind, m[4]))
	}
	return strings.Join(parts, " ")
}

// ownCandidates lists this program's own candidates in an answer it made, with addresses, so a
// run can check which UDP addresses and ports were opened.
func ownCandidates(sdp string) string {
	ms := candRE.FindAllStringSubmatch(sdp, -1)
	if len(ms) == 0 {
		return "none"
	}
	var parts []string
	for _, m := range ms {
		parts = append(parts, fmt.Sprintf("%s %s %s", m[1], net.JoinHostPort(m[2], m[3]), m[4]))
	}
	return strings.Join(parts, ", ")
}

// selectedPair describes the succeeded candidate pair of pc from its stats.
func selectedPair(pc *webrtc.PeerConnection) string {
	stats := pc.GetStats()
	for _, s := range stats {
		pair, ok := s.(webrtc.ICECandidatePairStats)
		if !ok || !pair.Nominated || pair.State != webrtc.StatsICECandidatePairStateSucceeded {
			continue
		}
		local, _ := stats[pair.LocalCandidateID].(webrtc.ICECandidateStats)
		remote, _ := stats[pair.RemoteCandidateID].(webrtc.ICECandidateStats)
		return fmt.Sprintf("selected pair: local %s, remote %s", candDesc(local), candDesc(remote))
	}
	return "selected pair: none"
}

func candDesc(c webrtc.ICECandidateStats) string {
	kind := "ip"
	if ip := net.ParseIP(c.IP); ip != nil && ip.IsLoopback() {
		kind = "ip-loopback"
	} else if strings.HasSuffix(strings.ToLower(c.IP), ".local") {
		kind = "mdns"
	}
	return fmt.Sprintf("%s/%s", c.CandidateType, kind)
}
