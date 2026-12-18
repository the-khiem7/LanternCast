package host

import (
	"bytes"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// The pure logic of the speaker page runs under node when node is installed (it is not a build
// dependency of the app).
func TestSpeakerLogicInNode(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	out, err := exec.Command(node, "--test", "speaker_logic.test.js").CombinedOutput()
	if err != nil {
		t.Fatalf("node tests failed:\n%s", out)
	}
}

func TestSpeakerRoutes(t *testing.T) {
	var out bytes.Buffer
	client, base, _ := startTestServer(t, &out)

	code, page := get(t, client, base+"/s/abc123")
	if code != 200 {
		t.Fatalf("/s/abc123 = %d", code)
	}
	for _, want := range []string{
		`<b>Lan</b>ternCast`, "Connected to the host", "Ready when you are", "Share screen", "Stop sharing",
		"This page only sends. It never plays sound.",
		"Screen audio is only available when your browser allows it. This page only sends.",
		`/assets/speaker-logic.js`, `/signal`, `getDisplayMedia`, `getUserMedia`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("speaker page lacks %q", want)
		}
	}
	// the three switches start off, and every one is a real button with a switch role
	if n := strings.Count(page, `role="switch" aria-checked="false"`); n != 3 {
		t.Errorf("%d switches start off, want 3", n)
	}
	// the page never plays sound: no audio element, no Audio object, no unmuted video
	for _, bad := range []string{"<audio", "new Audio", "AudioContext", "autoplay"} {
		if strings.Contains(page, bad) {
			t.Errorf("speaker page contains %q", bad)
		}
	}
	for _, v := range regexp.MustCompile(`<video[^>]*>`).FindAllString(page, -1) {
		if !strings.Contains(v, "muted") {
			t.Errorf("video element is not muted: %s", v)
		}
	}
	// text sizes are 13 px or more (sketch README, Look)
	for _, m := range regexp.MustCompile(`font-size:(\d+)px`).FindAllStringSubmatch(page, -1) {
		if n, _ := strconv.Atoi(m[1]); n < 13 {
			t.Errorf("font size %s px is below 13 px", m[1])
		}
	}
	// a visible focus mark
	if !strings.Contains(page, ":focus-visible{outline:3px") {
		t.Error("no focus-visible rule")
	}

	if code, _ := get(t, client, base+"/s/bad.id"); code != 404 {
		t.Errorf("/s/bad.id = %d, want 404", code)
	}
	if code, body := get(t, client, base+"/s/send"); code != 200 || !strings.Contains(body, "send test") {
		t.Errorf("/s/send is no longer the spike page: %d", code)
	}
	code, js := get(t, client, base+"/assets/speaker-logic.js")
	if code != 200 || !strings.Contains(js, "LCSpeaker") {
		t.Errorf("speaker-logic.js = %d", code)
	}
}

func TestSpeakerIDPattern(t *testing.T) {
	for id, want := range map[string]bool{"abc": true, "A_b-9": true, "": false, "a.b": false, "a b": false, strings.Repeat("x", 64): true, strings.Repeat("x", 65): false} {
		if speakerIDPattern.MatchString(id) != want {
			t.Errorf("%q: want %v", id, want)
		}
	}
}
