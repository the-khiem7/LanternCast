package host

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/pion/ice/v4"
	"github.com/pion/rtcp"
	"github.com/pion/rtp"
	"github.com/pion/webrtc/v4"
)

// vp8Payload builds the payload of packet i: a VP8 payload descriptor (start of partition, partition
// 0), the VP8 header byte (bit 0 is 0 for a key frame, 1 for a delta frame), the counter and filler
// that depends on the counter.
func vp8Payload(i uint32, key bool) []byte {
	b := []byte{0x10, 0x01}
	if key {
		b[1] = 0x00
	}
	b = binary.BigEndian.AppendUint32(b, i)
	for n := 0; n < 200; n++ {
		b = append(b, byte(i)*7+byte(n)*13)
	}
	return b
}

func opusPayload(i uint32) []byte {
	b := binary.BigEndian.AppendUint32(nil, i)
	for n := 0; n < 60; n++ {
		b = append(b, byte(i)*3+byte(n)*5+1)
	}
	return b
}

func counterOf(payload []byte, off int) uint32 { return binary.BigEndian.Uint32(payload[off:]) }

type testSpeaker struct {
	pc     *webrtc.PeerConnection
	video  *webrtc.TrackLocalStaticRTP
	audio  *webrtc.TrackLocalStaticRTP
	plis   chan uint32
	offer  webrtc.SessionDescription
	closed chan struct{}
}

func gather(t *testing.T, pc *webrtc.PeerConnection, desc webrtc.SessionDescription) webrtc.SessionDescription {
	t.Helper()
	done := webrtc.GatheringCompletePromise(pc)
	if err := pc.SetLocalDescription(desc); err != nil {
		t.Fatal(err)
	}
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("gathering timed out")
	}
	return *pc.LocalDescription()
}

// newTestSpeaker makes an in-process pion peer with a VP8 track (mid 0, screen) and an Opus track
// (mid 1, screen audio) and returns its complete offer.
func newTestSpeaker(t *testing.T) *testSpeaker {
	t.Helper()
	api, err := newAPI(hubOptions{loopbackOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	pc, err := api.NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pc.Close() })
	s := &testSpeaker{pc: pc, plis: make(chan uint32, 1000)}
	s.video, _ = webrtc.NewTrackLocalStaticRTP(vp8Capability(), "v", "s")
	s.audio, _ = webrtc.NewTrackLocalStaticRTP(opusCapability(), "a", "s")
	for _, tr := range []webrtc.TrackLocal{s.video, s.audio} {
		tc, err := pc.AddTransceiverFromTrack(tr, webrtc.RTPTransceiverInit{Direction: webrtc.RTPTransceiverDirectionSendonly})
		if err != nil {
			t.Fatal(err)
		}
		go func() {
			for {
				pkts, _, err := tc.Sender().ReadRTCP()
				if err != nil {
					return
				}
				for _, p := range pkts {
					if pli, ok := p.(*rtcp.PictureLossIndication); ok {
						s.plis <- pli.MediaSSRC
					}
				}
			}
		}()
	}
	offer, err := pc.CreateOffer(nil)
	if err != nil {
		t.Fatal(err)
	}
	s.offer = gather(t, pc, offer)
	return s
}

// send writes packets to the speaker's tracks every ms until stop is closed. keyAt is the packet
// counter from which video packets carry key frame headers (never when it is negative).
func (s *testSpeaker) send(stop <-chan struct{}, keyAt func() bool) {
	var seq uint16
	var i uint32
	tick := time.NewTicker(2 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-stop:
			return
		case <-tick.C:
		}
		seq++
		i++
		vp := &rtp.Packet{Header: rtp.Header{Version: 2, PayloadType: 96, SequenceNumber: seq, Timestamp: i * 3000, Marker: true}, Payload: vp8Payload(i, keyAt())}
		s.video.WriteRTP(vp)
		ap := &rtp.Packet{Header: rtp.Header{Version: 2, PayloadType: 111, SequenceNumber: seq, Timestamp: i * 960}, Payload: opusPayload(i)}
		s.audio.WriteRTP(ap)
	}
}

type testViewer struct {
	pc     *webrtc.PeerConnection
	mu     sync.Mutex
	got    map[string][]rtp.Packet // by stream id
	offer  webrtc.SessionDescription
	tracks chan string
}

func newTestViewer(t *testing.T) *testViewer {
	t.Helper()
	api, err := newAPI(hubOptions{loopbackOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	pc, err := api.NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pc.Close() })
	v := &testViewer{pc: pc, got: map[string][]rtp.Packet{}, tracks: make(chan string, 8)}
	for _, k := range []webrtc.RTPCodecType{webrtc.RTPCodecTypeVideo, webrtc.RTPCodecTypeAudio, webrtc.RTPCodecTypeAudio, webrtc.RTPCodecTypeVideo} {
		if _, err := pc.AddTransceiverFromKind(k, webrtc.RTPTransceiverInit{Direction: webrtc.RTPTransceiverDirectionRecvonly}); err != nil {
			t.Fatal(err)
		}
	}
	pc.OnTrack(func(tr *webrtc.TrackRemote, _ *webrtc.RTPReceiver) {
		v.tracks <- tr.StreamID()
		for {
			p, _, err := tr.ReadRTP()
			if err != nil {
				return
			}
			v.mu.Lock()
			v.got[tr.StreamID()] = append(v.got[tr.StreamID()], *p.Clone())
			v.mu.Unlock()
		}
	})
	offer, err := pc.CreateOffer(nil)
	if err != nil {
		t.Fatal(err)
	}
	v.offer = gather(t, pc, offer)
	return v
}

func (v *testViewer) count(label string) int {
	v.mu.Lock()
	defer v.mu.Unlock()
	return len(v.got[label])
}

func connectSpeaker(t *testing.T, h *hub, s *testSpeaker) {
	t.Helper()
	ans, err := h.AcceptSpeaker(s.offer, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.pc.SetRemoteDescription(*ans); err != nil {
		t.Fatal(err)
	}
}

func connectViewer(t *testing.T, h *hub, v *testViewer) {
	t.Helper()
	ans, err := h.AcceptViewer(v.offer)
	if err != nil {
		t.Fatal(err)
	}
	if err := v.pc.SetRemoteDescription(*ans); err != nil {
		t.Fatal(err)
	}
}

func waitFor(t *testing.T, what string, d time.Duration, cond func() bool) {
	t.Helper()
	end := time.Now().Add(d)
	for time.Now().Before(end) {
		if cond() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

func TestForwardingKeepsPayloadAndOrder(t *testing.T) {
	h, err := newHub(hubOptions{loopbackOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	s := newTestSpeaker(t)
	v := newTestViewer(t)
	connectSpeaker(t, h, s)
	connectViewer(t, h, v)
	stop := make(chan struct{})
	defer close(stop)
	go s.send(stop, func() bool { return false })
	waitFor(t, "200 video and 200 audio packets at the viewer", 15*time.Second, func() bool {
		return v.count(labelScreen) >= 200 && v.count(labelScreenAudio) >= 200
	})

	check := func(label string, counterOffset int, want func(uint32) []byte) {
		v.mu.Lock()
		defer v.mu.Unlock()
		pkts := v.got[label]
		var prev uint32
		var prevSeq uint16
		gaps := 0
		for n, p := range pkts {
			c := counterOf(p.Payload, counterOffset)
			if !bytes.Equal(p.Payload, want(c)) {
				t.Fatalf("%s packet %d: payload differs from what the speaker sent", label, n)
			}
			if n > 0 {
				if c <= prev {
					t.Fatalf("%s packet %d: counter %d after %d, order changed", label, n, c, prev)
				}
				if c != prev+1 {
					gaps++
				}
				if p.SequenceNumber != prevSeq+uint16(c-prev) {
					t.Fatalf("%s packet %d: sequence number step %d does not follow the counter step %d", label, n, p.SequenceNumber-prevSeq, c-prev)
				}
			}
			prev, prevSeq = c, p.SequenceNumber
		}
		t.Logf("%s: %d packets compared, payload identical, %d gaps", label, len(pkts), gaps)
		if gaps > len(pkts)/20 {
			t.Fatalf("%s: %d gaps in %d packets", label, gaps, len(pkts))
		}
	}
	check(labelScreen, 2, func(c uint32) []byte { return vp8Payload(c, false) })
	check(labelScreenAudio, 0, opusPayload)

	// Pion rewrites SSRC and payload type for the viewer; the speaker's values do not reach it.
	v.mu.Lock()
	defer v.mu.Unlock()
	if p := v.got[labelScreen][0]; p.PayloadType == 0 || p.SSRC == 0 {
		t.Errorf("viewer packet has payload type %d, ssrc %d", p.PayloadType, p.SSRC)
	}
}

func TestLateViewerGetsPLI(t *testing.T) {
	h, err := newHub(hubOptions{loopbackOnly: true, pliInterval: 200 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	s := newTestSpeaker(t)
	connectSpeaker(t, h, s)
	var mu sync.Mutex
	key := false
	stop := make(chan struct{})
	defer close(stop)
	go s.send(stop, func() bool { mu.Lock(); defer mu.Unlock(); return key })
	waitFor(t, "the speaker's first packets at the hub", 10*time.Second, func() bool { return h.forwardStats()[labelScreen][1] > 20 })

	// No viewer yet: nothing asks for a keyframe.
	time.Sleep(600 * time.Millisecond)
	if n := len(s.plis); n != 0 {
		t.Fatalf("%d PLI before any viewer joined", n)
	}

	v := newTestViewer(t)
	connectViewer(t, h, v)
	waitFor(t, "a PLI at the speaker after the viewer joined", 3*time.Second, func() bool { return len(s.plis) >= 1 })
	// Without a keyframe the request repeats every interval.
	waitFor(t, "a repeated PLI", 2*time.Second, func() bool { return len(s.plis) >= 3 })

	// A keyframe ends the requests.
	mu.Lock()
	key = true
	mu.Unlock()
	time.Sleep(300 * time.Millisecond)
	mu.Lock()
	key = false
	mu.Unlock()
	time.Sleep(300 * time.Millisecond)
	n := len(s.plis)
	time.Sleep(800 * time.Millisecond)
	if after := len(s.plis); after != n {
		t.Fatalf("PLI kept coming after the keyframe: %d then %d", n, after)
	}
	t.Logf("PLI count at the speaker: %d (hub sent %d)", n, h.PLISent())
}

func TestOnlyLoopbackIsUsed(t *testing.T) {
	h, err := newHub(hubOptions{loopbackOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	s := newTestSpeaker(t)
	v := newTestViewer(t)
	for name, sdp := range map[string]string{"speaker offer": s.offer.SDP, "viewer offer": v.offer.SDP} {
		assertLoopbackCandidates(t, name, sdp)
	}
	sa, err := h.AcceptSpeaker(s.offer, nil)
	if err != nil {
		t.Fatal(err)
	}
	va, err := h.AcceptViewer(v.offer)
	if err != nil {
		t.Fatal(err)
	}
	assertLoopbackCandidates(t, "speaker answer", sa.SDP)
	assertLoopbackCandidates(t, "viewer answer", va.SDP)
	for _, a := range []string{"0.0.0.0:8090", "192.168.1.10:8090", "[::]:8090", ":8090"} {
		if checkLoopback(a) == nil {
			t.Errorf("-obs-addr style address %s accepted", a)
		}
	}
	for _, a := range []string{"127.0.0.1:8090", "localhost:8090"} {
		if err := checkLoopback(a); err != nil {
			t.Errorf("%s refused: %v", a, err)
		}
	}
}

func assertLoopbackCandidates(t *testing.T, name, sdp string) {
	t.Helper()
	ms := candRE.FindAllStringSubmatch(sdp, -1)
	if len(ms) == 0 {
		t.Errorf("%s: no candidates", name)
	}
	for _, m := range ms {
		ip := net.ParseIP(m[2])
		if ip == nil || !ip.IsLoopback() {
			t.Errorf("%s: candidate address %q is not loopback", name, m[2])
		}
		port := m[3]
		if port < "50000" || port > "50100" || len(port) != 5 {
			t.Errorf("%s: candidate port %s outside 50000-50100", name, port)
		}
	}
}

func TestIsVP8Keyframe(t *testing.T) {
	if !isVP8Keyframe(vp8Payload(1, true)) {
		t.Error("key frame not recognised")
	}
	if isVP8Keyframe(vp8Payload(1, false)) {
		t.Error("delta frame taken for a key frame")
	}
	if isVP8Keyframe(nil) || isVP8Keyframe([]byte{0x10}) {
		t.Error("short payload taken for a key frame")
	}
}

func TestSummarizeCandidates(t *testing.T) {
	sdp := "a=candidate:1 1 udp 2130706431 abcd-1234.local 50001 typ host\r\na=candidate:2 1 udp 2130706431 127.0.0.1 50002 typ host\r\na=candidate:3 1 udp 1 192.0.2.1 50003 typ host\r\n"
	got := summarizeCandidates(sdp)
	want := "udp/mdns/host udp/ip-loopback/host udp/ip/host"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if strings.Contains(got, "192.0.2.1") || strings.Contains(got, "abcd") {
		t.Error("summary prints an address")
	}
}

func TestSignalAndViewHandlers(t *testing.T) {
	var out bytes.Buffer
	client, base, _ := startTestServer(t, &out)
	_ = client

	h, err := newHub(hubOptions{loopbackOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	sceneSrv := httptest.NewServer(newSceneMux(h, io.Discard))
	defer sceneSrv.Close()
	if !strings.HasPrefix(sceneSrv.Listener.Addr().String(), "127.0.0.1:") {
		t.Fatalf("test scene server not on loopback: %s", sceneSrv.Listener.Addr())
	}
	speakerSrv := httptest.NewTLSServer(newMux(newReportStore(&out), h))
	defer speakerSrv.Close()
	_ = base

	post := func(c *http.Client, url, ctype, body string) (int, string) {
		resp, err := c.Post(url, ctype, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var b bytes.Buffer
		b.ReadFrom(resp.Body)
		return resp.StatusCode, b.String()
	}
	tls := speakerSrv.Client()
	// Bad requests.
	for _, tc := range []struct {
		name, url string
		c         *http.Client
	}{{"signal", speakerSrv.URL + "/signal", tls}, {"view", sceneSrv.URL + "/view", http.DefaultClient}} {
		if code, _ := post(tc.c, tc.url, "text/plain", `{"type":"offer","sdp":"x"}`); code != http.StatusUnsupportedMediaType {
			t.Errorf("%s: wrong content type gave %d", tc.name, code)
		}
		if code, _ := post(tc.c, tc.url, "application/json", `not json`); code != http.StatusBadRequest {
			t.Errorf("%s: bad JSON gave %d", tc.name, code)
		}
		if code, _ := post(tc.c, tc.url, "application/json", `{"type":"answer","sdp":"x"}`); code != http.StatusBadRequest {
			t.Errorf("%s: answer instead of offer gave %d", tc.name, code)
		}
		if code, _ := post(tc.c, tc.url, "application/json", `{"type":"offer","sdp":"garbage"}`); code != http.StatusBadRequest {
			t.Errorf("%s: garbage SDP gave %d", tc.name, code)
		}
		resp, err := tc.c.Get(tc.url)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusMethodNotAllowed {
			t.Errorf("%s: GET gave %d", tc.name, resp.StatusCode)
		}
	}

	// Good offers.
	s := newTestSpeaker(t)
	body, _ := json.Marshal(signalRequest{Type: "offer", SDP: s.offer.SDP, Labels: map[string]string{"0": labelScreen, "1": labelScreenAudio}})
	code, resp := post(tls, speakerSrv.URL+"/signal", "application/json", string(body))
	if code != 200 {
		t.Fatalf("/signal gave %d %s", code, resp)
	}
	var ans struct{ Type, SDP string }
	json.Unmarshal([]byte(resp), &ans)
	if ans.Type != "answer" || !strings.HasPrefix(ans.SDP, "v=0") {
		t.Errorf("/signal answer = %q", resp)
	}
	assertLoopbackCandidates(t, "/signal answer", ans.SDP)

	v := newTestViewer(t)
	body, _ = json.Marshal(signalRequest{Type: "offer", SDP: v.offer.SDP})
	code, resp = post(http.DefaultClient, sceneSrv.URL+"/view", "application/json", string(body))
	if code != 200 {
		t.Fatalf("/view gave %d %s", code, resp)
	}
	json.Unmarshal([]byte(resp), &ans)
	if ans.Type != "answer" || !strings.HasPrefix(ans.SDP, "v=0") {
		t.Errorf("/view answer = %q", resp)
	}
	for _, l := range slotLabels {
		if !strings.Contains(ans.SDP, "a=msid:"+l+" "+l) {
			t.Errorf("/view answer lacks the track %s", l)
		}
	}
	assertLoopbackCandidates(t, "/view answer", ans.SDP)
}

func TestPages(t *testing.T) {
	var out bytes.Buffer
	client, base, _ := startTestServer(t, &out)
	h, _ := newHub(hubOptions{loopbackOnly: true})
	defer h.Close()
	sceneSrv := httptest.NewServer(newSceneMux(h, io.Discard))
	defer sceneSrv.Close()

	code, send := get(t, client, base+"/s/send")
	if code != 200 {
		t.Fatalf("/s/send = %d", code)
	}
	for _, s := range []string{"Share screen", "Include screen audio", "Microphone", "Camera", "getDisplayMedia", "getUserMedia", "enumerateDevices",
		"maxBitrate = maxBitrate", "10000000", "1500000", "maxFramerate = maxBitrate >= 10000000 ? 60 : 30", `contentHint = "detail"`, "getStats", "/signal", "setInterval"} {
		if !strings.Contains(send, s) {
			t.Errorf("send page lacks %q", s)
		}
	}
	if n := strings.Count(send, "fetch("); n != strings.Count(send, `fetch("/signal"`)+strings.Count(send, `fetch("/report"`) || n == 0 {
		t.Error("send page posts somewhere other than /signal and /report")
	}
	if strings.Contains(send, "new Audio") || strings.Contains(send, "<audio") || strings.Contains(send, "<video") {
		t.Error("send page plays media")
	}

	resp, err := http.Get(sceneSrv.URL + "/scene")
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	b.ReadFrom(resp.Body)
	resp.Body.Close()
	scene := b.String()
	if resp.StatusCode != 200 || !strings.Contains(resp.Header.Get("Content-Type"), "text/html") {
		t.Fatalf("/scene = %d %s", resp.StatusCode, resp.Header.Get("Content-Type"))
	}
	for _, s := range []string{"1920px", "1080px", "background: transparent", "stats", "/view", "autoplay", "20%", "bottom: 24px", "right: 24px"} {
		if !strings.Contains(scene, s) {
			t.Errorf("scene page lacks %q", s)
		}
	}
	if strings.Contains(scene, "controls") || strings.Contains(scene, "<audio controls") {
		t.Error("scene page has controls")
	}
	// No external resource and no STUN or TURN in any page.
	for name, page := range map[string]string{"send": send, "scene": scene} {
		for _, bad := range []string{"http://", "https://", "stun:", "turn:", "//cdn"} {
			if strings.Contains(page, bad) {
				t.Errorf("%s page contains %q", name, bad)
			}
		}
	}
	// The OBS side serves nothing else.
	for _, p := range []string{"/s/send", "/signal", "/report", "/healthz"} {
		r, err := http.Get(sceneSrv.URL + p)
		if err != nil {
			t.Fatal(err)
		}
		r.Body.Close()
		if r.StatusCode != http.StatusNotFound && r.StatusCode != http.StatusMethodNotAllowed {
			t.Errorf("scene server answers %s with %d", p, r.StatusCode)
		}
	}
}

func TestParseMediaIP(t *testing.T) {
	assigned := []net.IP{net.ParseIP("192.168.1.10"), net.ParseIP("127.0.0.1"), net.ParseIP("8.8.8.8"), net.ParseIP("169.254.1.1")}
	if ip, err := parseMediaIP("192.168.1.10", assigned); err != nil || ip.String() != "192.168.1.10" {
		t.Errorf("valid address: ip=%v err=%v", ip, err)
	}
	for _, bad := range []string{"0.0.0.0", "127.0.0.1", "8.8.8.8", "169.254.1.1", "192.168.1.11", "::1", "fe80::1", "example.com"} {
		if ip, err := parseMediaIP(bad, assigned); err == nil || ip != nil {
			t.Errorf("%q accepted (ip=%v)", bad, ip)
		}
	}
}

func TestMediaIPFilter(t *testing.T) {
	keep := mediaIPFilter(net.ParseIP("192.168.1.10"))
	for _, ip := range []string{"192.168.1.10", "127.0.0.1"} {
		if !keep(net.ParseIP(ip)) {
			t.Errorf("%s dropped", ip)
		}
	}
	for _, ip := range []string{"192.168.1.11", "10.0.0.1", "169.254.1.1", "0.0.0.0", "fe80::1"} {
		if keep(net.ParseIP(ip)) {
			t.Errorf("%s kept", ip)
		}
	}
}

func TestSceneStatsEndpoint(t *testing.T) {
	h, err := newHub(hubOptions{loopbackOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	var out bytes.Buffer
	var mu sync.Mutex
	srv := httptest.NewServer(newSceneMux(h, writerFunc(func(p []byte) (int, error) { mu.Lock(); defer mu.Unlock(); return out.Write(p) })))
	defer srv.Close()
	if !strings.HasPrefix(srv.Listener.Addr().String(), "127.0.0.1:") {
		t.Fatalf("not on loopback: %s", srv.Listener.Addr())
	}
	resp, err := http.Post(srv.URL+"/stats", "application/json", strings.NewReader(`{"latencyMs":{"min":20,"median":35,"p95":60,"max":80},"cameraBrightness":97}`))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Errorf("status %d", resp.StatusCode)
	}
	mu.Lock()
	got := out.String()
	mu.Unlock()
	if !strings.Contains(got, "scene-stats ") || !strings.Contains(got, `"median":35`) || !strings.Contains(got, `"cameraBrightness":97`) || strings.Count(got, "\n") != 1 {
		t.Errorf("printed %q", got)
	}
	for _, bad := range []string{"not json", strings.Repeat("x", 20<<10)} {
		r, err := http.Post(srv.URL+"/stats", "application/json", strings.NewReader(bad))
		if err != nil {
			t.Fatal(err)
		}
		r.Body.Close()
		if r.StatusCode != http.StatusBadRequest {
			t.Errorf("bad body gave %d", r.StatusCode)
		}
	}
	r, err := http.Get(srv.URL + "/stats")
	if err != nil {
		t.Fatal(err)
	}
	r.Body.Close()
	if r.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("GET /stats gave %d", r.StatusCode)
	}
}

type writerFunc func([]byte) (int, error)

func (f writerFunc) Write(p []byte) (int, error) { return f(p) }

func TestMotionAndMeasurementPages(t *testing.T) {
	var out bytes.Buffer
	client, base, _ := startTestServer(t, &out)
	code, motion := get(t, client, base+"/s/motion")
	if code != 200 {
		t.Fatalf("/s/motion = %d", code)
	}
	for _, s := range []string{"requestAnimationFrame", "Date.now()", "STRIP_SQUARES = 50", "BITS = 48", "var bits = [1, 0]", "requestFullscreen", "Full screen"} {
		if !strings.Contains(motion, s) {
			t.Errorf("motion page lacks %q", s)
		}
	}
	for _, bad := range []string{"fetch(", "XMLHttpRequest", "WebSocket", "http://", "https://", "Math.random"} {
		if strings.Contains(motion, bad) {
			t.Errorf("motion page contains %q", bad)
		}
	}
	_, send := get(t, client, base+"/s/send")
	for _, s := range []string{"NOT_COLOUR", "virtual", `"sel-cam").addEventListener("change"`, "camBrightness", "cameras listed", "camera in use", "targetBitrate"} {
		if !strings.Contains(send, s) {
			t.Errorf("send page lacks %q", s)
		}
	}
	h, _ := newHub(hubOptions{loopbackOnly: true})
	defer h.Close()
	srv := httptest.NewServer(newSceneMux(h, io.Discard))
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/scene")
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	b.ReadFrom(resp.Body)
	resp.Body.Close()
	scene := b.String()
	for _, s := range []string{`params.get("latency") === "1"`, "requestVideoFrameCallback", "decodeStrip", "latencySummary", "p95", `fetch("/stats"`, "cameraBrightness", "video.videoWidth > 0"} {
		if !strings.Contains(scene, s) {
			t.Errorf("scene page lacks %q", s)
		}
	}
}

func TestAutoModePage(t *testing.T) {
	var out bytes.Buffer
	client, base, store := startTestServer(t, &out)
	code, send := get(t, client, base+"/s/send?auto=1&screen=1")
	if code != 200 {
		t.Fatalf("/s/send?auto=1 = %d", code)
	}
	for _, s := range []string{`params.get("auto") === "1"`, `params.get("screen") === "1"`, "autoRun(", "setInterval(postSummary, 5000)",
		`fetch("/report"`, "frameRate: { ideal: 30 }", "width: { ideal: 1280 }", "1500000", "10000000", `displaySurface: "monitor"`,
		`autoScreen = "error " + e.name`, "availableOutKbps", "rttMs", "localMdns", "bytesSent", "connection:"} {
		if !strings.Contains(send, s) {
			t.Errorf("auto mode lacks %q", s)
		}
	}
	send = strings.ReplaceAll(send, "\r\n", "\n") // a checkout with autocrlf has CRLF in the embedded page
	// The screen attempt is inside its own try block after the camera and microphone are connected.
	i, j, k := strings.Index(send, "await negotiate();\n  if (statsTimer)"), strings.Index(send, "if (!withScreen) { return; }"), strings.Index(send, "getDisplayMedia({\n      video: { displaySurface")
	if i < 0 || j < i || k < j {
		t.Errorf("screen attempt not after the camera connection (%d %d %d)", i, j, k)
	}
	for _, bad := range []string{"http://", "https://", "stun:", "turn:", "<audio", "new Audio"} {
		if strings.Contains(send, bad) {
			t.Errorf("send page contains %q", bad)
		}
	}

	// A summary like the page sends is accepted and printed on one line.
	body := `{"mode":"auto","time":"2026-12-18T10:00:00Z","connection":"connected","screen":"error NotAllowedError","tracks":[{"track":"camera","bytesSent":12345,"kbps":1450,"width":1280,"height":720,"fps":30}],"pair":{"local":"host","remote":"prflx","localMdns":false,"remoteMdns":false,"protocol":"udp"},"rttMs":2,"availableOutKbps":5000}`
	resp, err := client.Post(base+"/report", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("/report = %d", resp.StatusCode)
	}
	if n := len(store.all()); n != 1 {
		t.Fatalf("stored %d", n)
	}
	got := out.String()
	for _, s := range []string{`"mode":"auto"`, `"screen":"error NotAllowedError"`, `"kbps":1450`, `"remote":"prflx"`, `"rttMs":2`} {
		if !strings.Contains(got, s) {
			t.Errorf("printed summary lacks %s: %q", s, got)
		}
	}
}

func TestPlanAddrs(t *testing.T) {
	assigned := []net.IP{net.ParseIP("192.168.1.10"), net.ParseIP("10.0.0.5"), net.ParseIP("127.0.0.1")}
	p, err := planAddrs("127.0.0.1:8443", "127.0.0.1:8090", "192.168.1.10", "192.168.1.10", assigned)
	if err != nil {
		t.Fatal(err)
	}
	if p.speaker != "192.168.1.10:8443" || p.scene != "127.0.0.1:8090" || !p.lan.Equal(net.ParseIP("192.168.1.10")) || !p.media.Equal(net.ParseIP("192.168.1.10")) {
		t.Errorf("plan = %+v", p)
	}
	if len(p.certIPs) != 1 || !p.certIPs[0].Equal(net.ParseIP("192.168.1.10")) {
		t.Errorf("cert IPs = %v", p.certIPs)
	}
	p, err = planAddrs("127.0.0.1:8443", "127.0.0.1:8090", "", "", nil)
	if err != nil || p.speaker != "127.0.0.1:8443" || p.lan != nil || p.media != nil {
		t.Errorf("default plan = %+v, %v", p, err)
	}
	for _, c := range [][4]string{
		{"0.0.0.0:8443", "127.0.0.1:8090", "", ""},
		{"127.0.0.1:8443", "0.0.0.0:8090", "", ""},
		{"127.0.0.1:8443", "192.168.1.10:8090", "", ""},
		{"127.0.0.1:8443", "127.0.0.1:8090", "0.0.0.0", ""},
		{"127.0.0.1:8443", "127.0.0.1:8090", "192.168.1.10", "0.0.0.0"},
		{"127.0.0.1:8443", "127.0.0.1:8090", "192.168.1.11", "192.168.1.10"},
		{"127.0.0.1:8443", "127.0.0.1:8090", "192.168.1.10", "127.0.0.1"},
		{"127.0.0.1:8443", "127.0.0.1:8090", "8.8.8.8", ""},
	} {
		if _, err := planAddrs(c[0], c[1], c[2], c[3], assigned); err == nil {
			t.Errorf("%v accepted", c)
		}
	}
}

func TestICESettingsCombinations(t *testing.T) {
	media := net.ParseIP("192.168.1.10")
	other := net.ParseIP("192.168.1.20")
	loop := net.ParseIP("127.0.0.1")
	for _, mdns := range []bool{false, true} {
		wantMode := ice.MulticastDNSModeDisabled
		if mdns {
			wantMode = ice.MulticastDNSModeQueryOnly
		}
		// -lan-ip with -media-ip: the media address only, no loopback.
		c := iceSettings(hubOptions{loopbackOnly: true, mediaIP: media, mediaOnly: true, mdns: mdns})
		if c.includeLoopback || c.ipFilter == nil || !c.ipFilter(media) || c.ipFilter(loop) || c.ipFilter(other) || c.interfaceFilter != nil {
			t.Errorf("lan+media (mdns %v): %+v", mdns, c)
		}
		// -media-ip alone: the media address and loopback.
		c = iceSettings(hubOptions{loopbackOnly: true, mediaIP: media, mdns: mdns})
		if !c.includeLoopback || !c.ipFilter(media) || !c.ipFilter(loop) || c.ipFilter(other) {
			t.Errorf("media (mdns %v): %+v", mdns, c)
		}
		// Default: loopback only.
		c = iceSettings(hubOptions{loopbackOnly: true, mdns: mdns})
		if !c.includeLoopback || !c.ipFilter(loop) || c.ipFilter(media) || c.interfaceFilter == nil {
			t.Errorf("default (mdns %v): %+v", mdns, c)
		}
		for _, o := range []hubOptions{{loopbackOnly: true, mediaIP: media, mediaOnly: true, mdns: mdns}, {loopbackOnly: true, mediaIP: media, mdns: mdns}, {loopbackOnly: true, mdns: mdns}} {
			c := iceSettings(o)
			if c.mdnsMode != wantMode || c.portMin != 50000 || c.portMax != 50100 {
				t.Errorf("%+v: mode %v ports %d-%d", o, c.mdnsMode, c.portMin, c.portMax)
			}
		}
	}
}

func TestDescribeOpen(t *testing.T) {
	sp := &net.TCPAddr{IP: net.ParseIP("192.168.1.10"), Port: 8443}
	sc := &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 8090}
	got := describeOpen(sp, sc, hubOptions{mediaIP: net.ParseIP("192.168.1.10"), mediaOnly: true, mdns: true})
	for _, s := range []string{"TCP 192.168.1.10:8443 (speaker page, HTTPS)", "TCP 127.0.0.1:8090 (OBS page, HTTP)", "UDP 192.168.1.10 ports 50000-50100", "UDP 224.0.0.251:5353"} {
		if !strings.Contains(got, s) {
			t.Errorf("%q lacks %q", got, s)
		}
	}
	if strings.Contains(got, "0.0.0.0") || strings.Contains(got, "and 127.0.0.1") {
		t.Errorf("%q", got)
	}
	got = describeOpen(sc, sc, hubOptions{loopbackOnly: true})
	if !strings.Contains(got, "UDP 127.0.0.1 ports 50000-50100") || !strings.Contains(got, "multicast DNS off") {
		t.Errorf("%q", got)
	}
	got = describeOpen(sc, sc, hubOptions{mediaIP: net.ParseIP("192.168.1.10")})
	if !strings.Contains(got, "UDP 192.168.1.10 and 127.0.0.1 ports") {
		t.Errorf("%q", got)
	}
}

func TestOwnCandidates(t *testing.T) {
	sdp := "a=candidate:1 1 udp 2130706431 192.168.1.10 50001 typ host\r\na=candidate:2 1 udp 2130706431 127.0.0.1 50002 typ host\r\n"
	if got := ownCandidates(sdp); got != "udp 192.168.1.10:50001 host, udp 127.0.0.1:50002 host" {
		t.Errorf("got %q", got)
	}
	if ownCandidates("") != "none" {
		t.Error("empty")
	}
}
