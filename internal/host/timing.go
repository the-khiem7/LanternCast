package host

import (
	"fmt"
	"io"
	"sync"
	"time"
)

// timingLog writes one line per event of a speaker's arrival, to measure the acceptance line "a
// speaker who opens the link reaches OBS within 30 seconds". A line holds a time and an event name,
// at most one label of a track (screen, mic, camera). No media, no addresses, no link id. A nil
// timingLog does nothing.
type timingLog struct {
	mu sync.Mutex
	w  io.Writer
}

func newTimingLog(w io.Writer) *timingLog {
	if w == nil {
		return nil
	}
	return &timingLog{w: w}
}

// Event names, in the order of one arrival.
const (
	evStart             = "app-start"
	evSpeakerPage       = "speaker-page-request"
	evSignalling        = "signalling-start"
	evFirstRTPReceived  = "first-rtp-received"
	evFirstRTPForwarded = "first-rtp-forwarded-to-obs-page"
)

func (t *timingLog) event(name string, detail ...string) {
	if t == nil {
		return
	}
	line := time.Now().Format("2006-01-02T15:04:05.000Z07:00") + " " + name
	for _, d := range detail {
		line += " " + d
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	fmt.Fprintln(t.w, line)
}

// event is the hub's way to write a timing line.
func (h *hub) event(name string, detail ...string) { h.opts.timing.event(name, detail...) }
