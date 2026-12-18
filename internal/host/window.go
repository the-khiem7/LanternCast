package host

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"strconv"
)

// State is what the host window shows. The window polls it, so every field is plain data.
type State struct {
	// Version grows with every change, so the window can skip a redraw.
	Version uint64 `json:"version"`
	// Link is the speaker link the host sends: https://<active address>:<port>/s/<id>.
	Link string `json:"link"`
	// OBSAddress is the address for the OBS Browser Source.
	OBSAddress string `json:"obsAddress"`
	// OBSPreview is the address the window loads in a muted frame as its stage.
	OBSPreview string `json:"obsPreview"`
	// NetworkLine is the line at the top right, for example "Wi-Fi 192.168.1.10, works without internet".
	NetworkLine string `json:"networkLine"`
	// HasNetwork is false when no private IPv4 address was found.
	HasNetwork bool `json:"hasNetwork"`
	// Live is true while a speaker's stream is being forwarded.
	Live bool `json:"live"`
}

// bump marks a change of anything State shows.
func (s *Server) bump() {
	s.stMu.Lock()
	s.ver++
	s.stMu.Unlock()
}

// setLive is the hub's stream callback.
func (s *Server) setLive(active bool) {
	s.stMu.Lock()
	s.live = active
	s.ver++
	s.stMu.Unlock()
}

// NewLink replaces the speaker link; the old one stops working at once.
func (s *Server) NewLink() (State, error) {
	if _, err := s.links.Rotate(); err != nil {
		return State{}, err
	}
	s.bump()
	return s.State(), nil
}

// networkLine builds the line of the sketch: interface name, address, and the fixed claim.
func networkLine(n NetworkInfo) string {
	if n.Active == nil {
		return "No network address found, the link works on this PC only"
	}
	return fmt.Sprintf("%s %s, works without internet", n.Name, n.Active)
}

// State returns the current state of the host window.
func (s *Server) State() State {
	n := s.Network()
	_, port, _ := net.SplitHostPort(s.SpeakerAddr.String())
	_, obsPort, _ := net.SplitHostPort(s.OBSAddr.String())
	host := "127.0.0.1"
	if s.lanIP != nil {
		host = s.lanIP.String() // a LAN run listens on this address only, whatever the network does later
	} else if n.Active != nil {
		host = n.Active.String()
	}
	s.stMu.Lock()
	live, ver := s.live, s.ver
	s.stMu.Unlock()
	return State{
		Version:     ver,
		Link:        "https://" + net.JoinHostPort(host, port) + "/s/" + s.links.Current(),
		OBSAddress:  "http://localhost:" + obsPort + "/scene",
		OBSPreview:  "http://127.0.0.1:" + obsPort + "/scene?preview=1",
		NetworkLine: networkLine(n),
		HasNetwork:  n.Active != nil,
		Live:        live,
	}
}

// WindowHandler serves the host window: the files of static (the frontend) and a small JSON API
// for the window only. Wails uses it as the asset handler, so it is not a network listener; the
// tests and the screenshot harness serve it on a loopback address.
func WindowHandler(s *Server, static fs.FS) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/state", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, s.State())
	})
	mux.HandleFunc("POST /api/new-link", func(w http.ResponseWriter, r *http.Request) {
		st, err := s.NewLink()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, st)
	})
	mux.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })
	files := http.FileServerFS(static)
	mux.Handle("/", noStore(files))
	return mux
}

func noStore(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	b, _ := json.Marshal(v)
	w.Header().Set("Content-Length", strconv.Itoa(len(b)))
	w.Write(b)
}
