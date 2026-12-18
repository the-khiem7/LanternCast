package host

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestSceneLogicInNode(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	if out, err := exec.Command(node, "--test", "scene_logic.test.js", "scene_page.test.js").CombinedOutput(); err != nil {
		t.Fatalf("node tests failed:\n%s", out)
	}
}

func TestScenePageRules(t *testing.T) {
	h, _ := newHub(hubOptions{loopbackOnly: true})
	defer h.Close()
	srv := httptest.NewServer(newSceneMux(h, io.Discard))
	defer srv.Close()
	get := func(p string) (int, string, string) {
		resp, err := http.Get(srv.URL + p)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(b), resp.Header.Get("Content-Type")
	}
	code, page, _ := get("/scene")
	if code != 200 {
		t.Fatalf("/scene = %d", code)
	}
	page = strings.ReplaceAll(page, "\r\n", "\n")
	for _, want := range []string{
		"width: 1920px; height: 1080px; background: transparent",                      // one 1920 x 1080 page, transparent
		"/assets/scene-logic.js", "LanternScene", "setCameraVisible", "cameraVisible", // hidden camera by call
		"a.volume = LCScene.AUDIO_LEVEL", "a.autoplay = true", // sound through the page, fixed level
		`fetch("/presence"`, `fetch("/view"`,
		"bottom: 24px", "right: 24px", "width: 20%", // camera small, bottom right
	} {
		if !strings.Contains(page, want) {
			t.Errorf("scene page lacks %q", want)
		}
	}
	// the screen is the full frame
	if !strings.Contains(page, "#screen { position: absolute; left: 0; top: 0; width: 1920px; height: 1080px;") {
		t.Error("the screen box is not the full frame")
	}
	if strings.Contains(page, "mid ===") || strings.Contains(page, "String(s.mid)") {
		t.Error("the page decides something from the mid of the stats")
	}
	if strings.Contains(page, "<audio") || strings.Contains(page, "controls") {
		t.Error("an audio element or controls are written into the page")
	}
	code, js, ct := get("/assets/scene-logic.js")
	if code != 200 || !strings.Contains(ct, "javascript") || !strings.Contains(js, "LCScene") {
		t.Errorf("scene-logic.js = %d %s", code, ct)
	}
	// an empty scene: the page can connect and the host says nobody is live
	code, body, _ := get("/presence")
	if code != 200 || strings.ReplaceAll(body, " ", "") != `{"epoch":0,"live":false}` {
		t.Errorf("/presence with nobody = %d %q", code, body)
	}
}

func TestPresenceFollowsTheSpeaker(t *testing.T) {
	h, _ := newHub(hubOptions{loopbackOnly: true})
	defer h.Close()
	srv := httptest.NewServer(newSceneMux(h, io.Discard))
	defer srv.Close()
	live := func() bool {
		resp, err := http.Get(srv.URL + "/presence")
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return strings.Contains(string(b), "true")
	}
	if live() {
		t.Fatal("live with no speaker")
	}
	sp := newTestSpeaker(t)
	connectSpeaker(t, h, sp)
	stop := make(chan struct{})
	go sp.send(stop, func() bool { return true })
	waitFor(t, "presence", 3*time.Second, live)
	close(stop)
	sp.pc.Close()
	waitFor(t, "presence to end", 40*time.Second, func() bool { return !live() })
}

// The host window's stage and the OBS source are the same page.
func TestStageAndOBSSourceAreTheSamePage(t *testing.T) {
	s := &Server{SpeakerAddr: fakeAddr("127.0.0.1:8443"), OBSAddr: fakeAddr("127.0.0.1:8090"), links: &linkStore{id: "abc23456"}}
	st := s.State()
	obsPath := strings.TrimPrefix(st.OBSAddress, "http://localhost:8090")
	if !strings.HasPrefix(st.OBSPreview, "http://127.0.0.1:8090"+obsPath) || obsPath != "/scene" {
		t.Errorf("stage %q and OBS address %q are not the same page", st.OBSPreview, st.OBSAddress)
	}
	page := readFrontend(t, "index.html")
	if strings.Count(page, "<iframe") != 1 || !strings.Contains(page, `$("scene").src = state.obsPreview`) {
		t.Error("the stage is not one frame loading the OBS preview address")
	}
}

// The epoch of /presence grows with every speaker that starts streaming, so the OBS page can tell a
// new speaker from the old one even when it missed the gap between them.
func TestPresenceEpochGrowsWithEachSpeaker(t *testing.T) {
	h, _ := newHub(hubOptions{loopbackOnly: true})
	defer h.Close()
	if live, epoch := h.Presence(); live || epoch != 0 {
		t.Fatalf("empty hub: live %v epoch %d", live, epoch)
	}
	for round := 1; round <= 3; round++ {
		sp := newTestSpeaker(t)
		connectSpeaker(t, h, sp)
		stop := make(chan struct{})
		go sp.send(stop, func() bool { return true })
		waitFor(t, "live", 3*time.Second, func() bool { live, _ := h.Presence(); return live })
		if _, epoch := h.Presence(); epoch != round {
			t.Errorf("round %d: epoch %d", round, epoch)
		}
		close(stop)
		sp.pc.Close()
		waitFor(t, "gone", 40*time.Second, func() bool { live, _ := h.Presence(); return !live })
	}
}
