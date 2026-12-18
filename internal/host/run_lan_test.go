package host

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/pion/webrtc/v4"
)

func twoAdapters() IfaceSource {
	return fakeIfaces(
		Iface{"lo", ip("127.0.0.1"), true},
		Iface{"Wi-Fi", ip("192.168.1.10"), true},
		Iface{"Ethernet", ip("10.0.0.5"), true},
	)
}

func TestPlanRunFlagOffIsLoopbackOnly(t *testing.T) {
	p, err := planRun(Config{}, twoAdapters())
	if err != nil {
		t.Fatal(err)
	}
	if p.speaker != "127.0.0.1:8443" || p.scene != "127.0.0.1:8090" || p.lan != nil || p.media != nil || len(p.certIPs) != 0 {
		t.Errorf("plan with the flag off: %+v", p)
	}
	for _, a := range []string{p.speaker, p.scene} {
		if err := checkLoopback(a); err != nil {
			t.Errorf("%s: %v", a, err)
		}
	}
}

func TestPlanRunFlagOnPicksTheActiveAddressAndTheRange(t *testing.T) {
	p, err := planRun(Config{LAN: true}, twoAdapters())
	if err != nil {
		t.Fatal(err)
	}
	if p.speaker != "192.168.1.10:8443" {
		t.Errorf("speaker listens on %q, want the active address with port 8443", p.speaker)
	}
	if !p.lan.Equal(ip("192.168.1.10")) || !p.media.Equal(ip("192.168.1.10")) {
		t.Errorf("lan %v media %v", p.lan, p.media)
	}
	if p.scene != "127.0.0.1:8090" {
		t.Errorf("the OBS page listens on %q, want loopback 8090", p.scene)
	}
	if p.mediaPortMin != 50000 || p.mediaPortMax != 50100 {
		t.Errorf("media range %d-%d", p.mediaPortMin, p.mediaPortMax)
	}
	if len(p.certIPs) != 1 || !p.certIPs[0].Equal(ip("192.168.1.10")) {
		t.Errorf("certificate addresses %v", p.certIPs)
	}
	// the hub settings that follow: only the media address, in the fixed range
	cfg := iceSettings(hubOptions{mediaIP: p.media, mediaOnly: true, loopbackOnly: true})
	if cfg.portMin != 50000 || cfg.portMax != 50100 || cfg.includeLoopback || !cfg.ipFilter(ip("192.168.1.10")) || cfg.ipFilter(ip("10.0.0.5")) || cfg.ipFilter(ip("127.0.0.1")) {
		t.Errorf("ICE settings: %+v", cfg)
	}
}

func TestPlanRunFlagOnFailsWithoutAddressOrWithOtherOptions(t *testing.T) {
	if _, err := planRun(Config{LAN: true}, fakeIfaces(Iface{"lo", ip("127.0.0.1"), true}, Iface{"Wi-Fi", ip("8.8.8.8"), true})); err == nil {
		t.Error("no private address: want an error")
	}
	if _, err := planRun(Config{LAN: true}, fakeIfaces(Iface{"Wi-Fi", ip("192.168.1.10"), false})); err == nil {
		t.Error("only a down interface: want an error")
	}
	if _, err := planRun(Config{LAN: true, LANIP: "192.168.1.10"}, twoAdapters()); err == nil {
		t.Error("LAN with LANIP: want an error")
	}
	if _, err := planRun(Config{Addr: "0.0.0.0:8443"}, twoAdapters()); err == nil {
		t.Error("a non-loopback Addr: want an error")
	}
}

func TestStartFlagOffOpensOnlyLoopbackSockets(t *testing.T) {
	s, err := Start(Config{Addr: "127.0.0.1:0", OBSAddr: "127.0.0.1:0", Ifaces: twoAdapters()})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close(context.Background())
	for _, a := range []net.Addr{s.SpeakerAddr, s.OBSAddr} {
		host, _, _ := net.SplitHostPort(a.String())
		if !net.ParseIP(host).IsLoopback() {
			t.Errorf("listener on %s", a)
		}
	}
	if !strings.Contains(s.Describe(), "UDP 127.0.0.1 ports 50000-50100") || strings.Contains(s.Describe(), "192.168.1.10") {
		t.Errorf("startup line: %s", s.Describe())
	}
	// A speaker and an OBS page connect: every candidate of both answers is loopback, in the range.
	sp, v := newTestSpeaker(t), newTestViewer(t)
	sa, err := s.hub.AcceptSpeaker(sp.offer, nil)
	if err != nil {
		t.Fatal(err)
	}
	va, err := s.hub.AcceptViewer(v.offer)
	if err != nil {
		t.Fatal(err)
	}
	assertLoopbackCandidates(t, "speaker answer", sa.SDP)
	assertLoopbackCandidates(t, "viewer answer", va.SDP)
}

func TestStartFlagOnWithoutAddressOpensNothing(t *testing.T) {
	if s, err := Start(Config{LAN: true, Addr: "127.0.0.1:0", OBSAddr: "127.0.0.1:0", Ifaces: fakeIfaces(Iface{"lo", ip("127.0.0.1"), true})}); err == nil {
		s.Close(context.Background())
		t.Fatal("want an error")
	}
}

func TestLANRunLinkUsesTheBoundAddress(t *testing.T) {
	s := &Server{SpeakerAddr: fakeAddr("192.168.1.10:8443"), OBSAddr: fakeAddr("127.0.0.1:8090"), links: &linkStore{id: "abc23456"}, lanIP: ip("192.168.1.10"),
		netNow: NetworkInfo{Active: ip("172.20.10.2"), Name: "hotspot", Addrs: []net.IP{ip("172.20.10.2")}}}
	st := s.State()
	if st.Link != "https://192.168.1.10:8443/s/abc23456" {
		t.Errorf("link %q: a LAN run listens on the address it started with", st.Link)
	}
	if !strings.HasPrefix(st.NetworkLine, "hotspot 172.20.10.2") {
		t.Errorf("network line %q still follows the network", st.NetworkLine)
	}
}

type syncBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuf) Write(p []byte) (int, error) { s.mu.Lock(); defer s.mu.Unlock(); return s.b.Write(p) }
func (s *syncBuf) String() string              { s.mu.Lock(); defer s.mu.Unlock(); return s.b.String() }

func TestTimingLogLinesInOrder(t *testing.T) {
	var buf syncBuf
	s, err := Start(Config{Addr: "127.0.0.1:0", OBSAddr: "127.0.0.1:0", Ifaces: twoAdapters(), TimingLog: &buf})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close(context.Background())
	client := insecureClient()
	link := s.State().Link
	id := link[strings.LastIndex(link, "/")+1:]
	base := "https://" + s.SpeakerAddr.String()
	if code := statusOf(t, client, base+"/s/"+id); code != 200 {
		t.Fatalf("speaker page %d", code)
	}
	v := newTestViewer(t)
	connectViewer(t, s.hub, v) // the OBS page is there
	sp := newTestSpeaker(t)
	body, _ := json.Marshal(map[string]any{"type": "offer", "sdp": sp.offer.SDP, "labels": map[string]string{"0": "screen", "1": "screen-audio"}, "link": id})
	resp, err := client.Post(base+"/signal", "application/json", bytes.NewReader(body))
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("signal: %v %v", err, resp)
	}
	var ans webrtc.SessionDescription
	json.NewDecoder(resp.Body).Decode(&ans)
	resp.Body.Close()
	if err := sp.pc.SetRemoteDescription(ans); err != nil {
		t.Fatal(err)
	}
	stop := make(chan struct{})
	defer close(stop)
	go sp.send(stop, func() bool { return true })
	waitFor(t, "every timing line", 5*time.Second, func() bool { return strings.Count(buf.String(), evFirstRTPForwarded) >= 2 })

	var names []string
	var prev time.Time
	for _, l := range strings.Split(strings.TrimSpace(buf.String()), "\n") {
		f := strings.Fields(l)
		if len(f) < 2 {
			t.Fatalf("bad line %q", l)
		}
		at, err := time.Parse("2006-01-02T15:04:05.000Z07:00", f[0])
		if err != nil {
			t.Errorf("time of %q: %v", l, err)
		}
		if at.Before(prev) {
			t.Errorf("time goes back at %q", l)
		}
		prev = at
		names = append(names, f[1])
		if f[1] != evStart && (strings.Contains(l, id) || strings.Contains(l, "127.0.0.1") || strings.Contains(l, "192.168")) {
			t.Errorf("a link or an address is in %q", l)
		}
	}
	// The arrival steps come first and in order; then one received and one forwarded line per track
	// (the test speaker sends the screen and the screen sound), each naming its track.
	if len(names) < 3 || strings.Join(names[:3], ",") != strings.Join([]string{evStart, evSpeakerPage, evSignalling}, ",") {
		t.Errorf("events %v do not start with app-start, speaker-page-request, signalling-start", names)
	}
	out := buf.String()
	for _, want := range []string{evFirstRTPReceived + " screen\n", evFirstRTPForwarded + " screen\n", evFirstRTPReceived + " screen-audio\n", evFirstRTPForwarded + " screen-audio\n"} {
		if strings.Count(out, want) != 1 {
			t.Errorf("want exactly one %q in the timing log:\n%s", strings.TrimSpace(want), out)
		}
	}
}
