package host

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"
)

func TestLinkStore(t *testing.T) {
	l, err := newLinkStore()
	if err != nil {
		t.Fatal(err)
	}
	old := l.Current()
	if len(old) != linkLength || !speakerIDPattern.MatchString(old) {
		t.Fatalf("id %q", old)
	}
	if !l.Valid(old) || l.Valid("") || l.Valid("other") {
		t.Fatal("Valid is wrong before Rotate")
	}
	id, err := l.Rotate()
	if err != nil || id == old || l.Current() != id {
		t.Fatalf("Rotate: %q %q %v", id, old, err)
	}
	if l.Valid(old) || !l.Valid(id) {
		t.Fatal("the old id still works after Rotate")
	}
	var nilStore *linkStore
	if !nilStore.Valid("abc") || nilStore.Valid("a.b") {
		t.Fatal("a nil store accepts valid-looking ids only")
	}
}

func startWindowServer(t *testing.T, ifaces IfaceSource) (*Server, *httptest.Server) {
	t.Helper()
	s, err := Start(Config{Addr: "127.0.0.1:0", OBSAddr: "127.0.0.1:0", Ifaces: ifaces, PollInterval: 20 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close(context.Background()) })
	static := fstest.MapFS{"index.html": {Data: []byte("<html>window</html>")}}
	ws := httptest.NewServer(WindowHandler(s, static))
	t.Cleanup(ws.Close)
	return s, ws
}

func getState(t *testing.T, base string) State {
	t.Helper()
	resp, err := http.Get(base + "/api/state")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var st State
	if err := json.NewDecoder(resp.Body).Decode(&st); err != nil {
		t.Fatal(err)
	}
	return st
}

func TestWindowStateShowsLinkAndOBSAddressWithoutAnyClick(t *testing.T) {
	_, ws := startWindowServer(t, fakeIfaces(Iface{"Wi-Fi", ip("192.168.1.10"), true}))
	st := getState(t, ws.URL)
	if !strings.HasPrefix(st.Link, "https://192.168.1.10:") || !strings.Contains(st.Link, "/s/") {
		t.Errorf("link %q", st.Link)
	}
	if !strings.HasPrefix(st.OBSAddress, "http://localhost:") || !strings.HasSuffix(st.OBSAddress, "/scene") {
		t.Errorf("OBS address %q", st.OBSAddress)
	}
	if st.NetworkLine != "Wi-Fi 192.168.1.10, works without internet" || !st.HasNetwork || st.Live {
		t.Errorf("state %+v", st)
	}
	resp, err := http.Get(ws.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if !strings.Contains(string(body), "window") {
		t.Errorf("static file not served: %q", body)
	}
}

func TestDefaultPortsInLinkAndAddress(t *testing.T) {
	// 8443 and 8090 are the ports of the roadmap; the formatting is checked with them.
	s := &Server{SpeakerAddr: fakeAddr("127.0.0.1:8443"), OBSAddr: fakeAddr("127.0.0.1:8090"), links: &linkStore{id: "abc23456"}, netNow: NetworkInfo{Active: ip("192.168.1.10"), Name: "Wi-Fi", Addrs: []net.IP{ip("192.168.1.10")}}}
	st := s.State()
	if st.Link != "https://192.168.1.10:8443/s/abc23456" || st.OBSAddress != "http://localhost:8090/scene" || st.OBSPreview != "http://127.0.0.1:8090/scene?preview=1" {
		t.Errorf("%+v", st)
	}
	s.netNow = NetworkInfo{}
	st = s.State()
	if st.HasNetwork || !strings.HasPrefix(st.Link, "https://127.0.0.1:8443/") || !strings.Contains(st.NetworkLine, "No network address found") {
		t.Errorf("no network: %+v", st)
	}
}

func TestNewLinkInvalidatesTheOldOne(t *testing.T) {
	s, ws := startWindowServer(t, fakeIfaces(Iface{"Wi-Fi", ip("192.168.1.10"), true}))
	speaker := "https://" + s.SpeakerAddr.String()
	client := insecureClient()
	old := getState(t, ws.URL).Link
	oldPath := old[strings.Index(old, "/s/"):]
	if code := statusOf(t, client, speaker+oldPath); code != 200 {
		t.Fatalf("the current link gives %d", code)
	}
	resp, err := http.Post(ws.URL+"/api/new-link", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	var st State
	json.NewDecoder(resp.Body).Decode(&st)
	resp.Body.Close()
	if st.Link == old {
		t.Fatal("New link returned the same link")
	}
	if code := statusOf(t, client, speaker+oldPath); code != 404 {
		t.Errorf("the old link gives %d, want 404", code)
	}
	newPath := st.Link[strings.Index(st.Link, "/s/"):]
	if code := statusOf(t, client, speaker+newPath); code != 200 {
		t.Errorf("the new link gives %d", code)
	}
	if getState(t, ws.URL).Link != st.Link {
		t.Error("state does not show the new link")
	}
	// the old link cannot start a stream either
	body := `{"type":"offer","sdp":"v=0","labels":{},"link":"` + strings.TrimPrefix(oldPath, "/s/") + `"}`
	r, err := client.Post(speaker+"/signal", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	r.Body.Close()
	if r.StatusCode != http.StatusForbidden {
		t.Errorf("/signal with the old link gives %d, want 403", r.StatusCode)
	}
}

func TestNetworkChangeChangesTheLinkWithinFiveSeconds(t *testing.T) {
	var mu sync.Mutex
	list := []Iface{{"Wi-Fi", ip("192.168.1.10"), true}}
	src := func() ([]Iface, error) { mu.Lock(); defer mu.Unlock(); return append([]Iface(nil), list...), nil }
	_, ws := startWindowServer(t, src)
	before := getState(t, ws.URL)
	mu.Lock()
	list = []Iface{{"Local Area Connection* 3", ip("172.20.10.2"), true}}
	mu.Unlock()
	start := time.Now()
	waitFor(t, "the network line to change", 5*time.Second, func() bool { return getState(t, ws.URL).NetworkLine != before.NetworkLine })
	after := getState(t, ws.URL)
	if after.NetworkLine != "Local Area Connection* 3 172.20.10.2, works without internet" || !strings.HasPrefix(after.Link, "https://172.20.10.2:") {
		t.Errorf("after: %+v", after)
	}
	if after.Version <= before.Version {
		t.Error("version did not grow")
	}
	t.Logf("changed after %v", time.Since(start))
}

func TestLiveWithinTwoSecondsOfTheFirstStream(t *testing.T) {
	s, ws := startWindowServer(t, fakeIfaces(Iface{"Wi-Fi", ip("192.168.1.10"), true}))
	if getState(t, ws.URL).Live {
		t.Fatal("live before any stream")
	}
	sp := newTestSpeaker(t)
	connectSpeaker(t, s.hub, sp)
	stop := make(chan struct{})
	defer close(stop)
	start := time.Now()
	go sp.send(stop, func() bool { return true })
	waitFor(t, "live state", 2*time.Second, func() bool { return getState(t, ws.URL).Live })
	t.Logf("live after %v", time.Since(start))
	// the speaker leaves: the state goes back to not live (the window keeps its live view)
	sp.pc.Close()
	waitFor(t, "not live after the speaker left", 40*time.Second, func() bool { return !getState(t, ws.URL).Live })
}

func TestFrontendLogicInNode(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	out, err := exec.Command(node, "--test", "../../frontend/test/host-logic.test.js", "../../frontend/test/qr.test.js").CombinedOutput()
	if err != nil {
		t.Fatalf("node tests failed:\n%s", out)
	}
}

func TestWindowPageRules(t *testing.T) {
	page := readFrontend(t, "index.html")
	for _, want := range []string{
		`<b>Lan</b>ternCast`, "Send this link to your speaker", "Copy link", "New link", "Link is ready",
		"Tell the speaker to choose Advanced, then Proceed, on the browser warning.",
		"Add the OBS source once", "Copy address", "Browser Source, 1920 x 1080.", "Control audio via OBS",
		"Waiting for a speaker", "Link and OBS address", "The scene is what OBS shows.",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("window page lacks %q", want)
		}
	}
	// Phase 3 parts are not built, and nothing from outside is loaded
	for _, bad := range []string{"Camera in scene", ">Remove<", "Sound</", "http://", "https://"} {
		if strings.Contains(page, bad) {
			t.Errorf("window page contains %q", bad)
		}
	}
}
