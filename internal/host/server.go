package host

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/pion/webrtc/v4"
)

//go:embed web/test.html web/send.html web/scene.html web/motion.html web/speaker.html web/speaker-logic.js web/scene-logic.js
var webFS embed.FS

const maxReports = 50

// checkLoopback returns an error unless the host part of addr is a loopback address.
// This is a safety rule of Phase 1 run A, local part (LCS-D13).
func checkLoopback(addr string) error {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("invalid -addr %q: %w", addr, err)
	}
	if strings.EqualFold(host, "localhost") {
		return nil
	}
	if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
		return nil
	}
	return fmt.Errorf("refusing to start: -addr %q is not a loopback address (allowed hosts: 127.0.0.1, ::1, localhost)", addr)
}

// parseLANIP validates the -lan-ip value: a private IPv4 address that appears in assigned.
// An empty value means the default (loopback only) and returns nil with no error.
func parseLANIP(value string, assigned []net.IP) (net.IP, error) {
	if value == "" {
		return nil, nil
	}
	ip := net.ParseIP(value)
	if ip == nil || ip.To4() == nil || strings.Contains(value, ":") {
		return nil, fmt.Errorf("invalid -lan-ip %q: must be an IPv4 address", value)
	}
	ip = ip.To4()
	if !isPrivateIPv4(ip) {
		return nil, fmt.Errorf("invalid -lan-ip %q: must be private (10.0.0.0/8, 172.16.0.0/12 or 192.168.0.0/16)", value)
	}
	for _, a := range assigned {
		if a.Equal(ip) {
			return ip, nil
		}
	}
	return nil, fmt.Errorf("invalid -lan-ip %q: not assigned to a network interface of this machine", value)
}

// addrPlan is the checked result of the address flags.
type addrPlan struct {
	speaker string   // listen address of the speaker page
	scene   string   // listen address of the OBS page, always loopback
	lan     net.IP   // -lan-ip, or nil
	media   net.IP   // -media-ip, or nil
	certIPs []net.IP // addresses added to the certificate besides loopback
}

// planAddrs checks the address flags together. -addr and -obs-addr must be loopback; -lan-ip and
// -media-ip must be private IPv4 addresses of this machine. With -lan-ip the speaker page listens
// only on that address (port from -addr), never on loopback or 0.0.0.0.
func planAddrs(addr, obsAddr, lanIP, mediaIP string, assigned []net.IP) (addrPlan, error) {
	var p addrPlan
	if err := checkLoopback(addr); err != nil {
		return p, err
	}
	if err := checkLoopback(obsAddr); err != nil {
		return p, fmt.Errorf("-obs-addr: %w", err)
	}
	p.speaker, p.scene = addr, obsAddr
	if lanIP != "" {
		lan, err := parseLANIP(lanIP, assigned)
		if err != nil {
			return p, err
		}
		if p.speaker, err = listenAddr(lan, addr); err != nil {
			return p, err
		}
		p.lan, p.certIPs = lan, []net.IP{lan}
	}
	if mediaIP != "" {
		media, err := parseMediaIP(mediaIP, assigned)
		if err != nil {
			return p, err
		}
		p.media = media
	}
	return p, nil
}

// parseMediaIP validates the -media-ip value with the same rules as -lan-ip.
func parseMediaIP(value string, assigned []net.IP) (net.IP, error) {
	ip, err := parseLANIP(value, assigned)
	if err != nil {
		return nil, fmt.Errorf("-media-ip: %w", err)
	}
	return ip, nil
}

func isPrivateIPv4(ip net.IP) bool {
	for _, cidr := range []string{"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16"} {
		_, n, _ := net.ParseCIDR(cidr)
		if n.Contains(ip) {
			return true
		}
	}
	return false
}

// interfaceIPs lists the addresses assigned to this machine's interfaces (read-only).
func interfaceIPs() ([]net.IP, error) {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return nil, err
	}
	var out []net.IP
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok {
			out = append(out, n.IP)
		}
	}
	return out, nil
}

// listenAddr returns the single address to listen on: lanIP with the port of addr.
func listenAddr(lanIP net.IP, addr string) (string, error) {
	_, port, err := net.SplitHostPort(addr)
	if err != nil {
		return "", fmt.Errorf("invalid -addr %q: %w", addr, err)
	}
	return net.JoinHostPort(lanIP.String(), port), nil
}

// generateCert makes a self-signed ECDSA P-256 certificate in memory, valid for 24 hours.
// The names are localhost, 127.0.0.1 and ::1, plus extraIPs. Nothing is written to disk.
func generateCert(extraIPs []net.IP) (tls.Certificate, *x509.Certificate, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, nil, err
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 120))
	if err != nil {
		return tls.Certificate{}, nil, err
	}
	now := time.Now()
	ips := append([]net.IP{net.IPv4(127, 0, 0, 1), net.IPv6loopback}, extraIPs...)
	tmpl := &x509.Certificate{
		SerialNumber:          serial,
		Subject:               pkix.Name{CommonName: "LanternCast"},
		NotBefore:             now.Add(-5 * time.Minute),
		NotAfter:              now.Add(24 * time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		DNSNames:              []string{"localhost"},
		IPAddresses:           ips,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return tls.Certificate{}, nil, err
	}
	parsed, err := x509.ParseCertificate(der)
	if err != nil {
		return tls.Certificate{}, nil, err
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key, Leaf: parsed}, parsed, nil
}

// reportStore keeps the last maxReports reports in memory and prints one line per report.
type reportStore struct {
	mu      sync.Mutex
	out     io.Writer
	reports []json.RawMessage
}

func newReportStore(out io.Writer) *reportStore { return &reportStore{out: out} }

func (s *reportStore) add(raw json.RawMessage) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reports = append(s.reports, raw)
	if len(s.reports) > maxReports {
		s.reports = s.reports[len(s.reports)-maxReports:]
	}
	fmt.Fprintf(s.out, "report %s\n", raw)
}

func (s *reportStore) all() []json.RawMessage {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]json.RawMessage(nil), s.reports...)
}

func servePage(name string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page, err := webFS.ReadFile("web/" + name)
		if err != nil {
			http.Error(w, "page missing", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; media-src 'self' blob:; connect-src 'self'")
		w.Write(page)
	}
}

// speakerIDPattern is the rule for the id in /s/<id>; web/speaker-logic.js has the same rule.
var speakerIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// serveSpeaker serves the real speaker page at /s/<id>.
func serveSpeaker(w http.ResponseWriter, r *http.Request) {
	if !speakerIDPattern.MatchString(r.PathValue("id")) {
		http.NotFound(w, r)
		return
	}
	servePage("speaker.html")(w, r)
}

// serveScript serves one embedded script of web/.
func serveScript(name string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		js, err := webFS.ReadFile("web/" + name)
		if err != nil {
			http.Error(w, "script missing", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(js)
	}
}

// signalRequest is the JSON body of POST /signal and POST /view. Labels maps the mid of each
// transceiver of the speaker's offer to one of screen, screen-audio, mic, camera.
type signalRequest struct {
	Type   string            `json:"type"`
	SDP    string            `json:"sdp"`
	Labels map[string]string `json:"labels"`
	// Link is the id of the speaker link the page was opened with; /signal checks it when the
	// app runs with a link store.
	Link string `json:"link,omitempty"`
}

const maxSignalBody = 256 << 10

// readOffer reads and checks the JSON offer of a signaling request.
func readOffer(w http.ResponseWriter, r *http.Request) (signalRequest, bool) {
	var req signalRequest
	if ct := r.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		http.Error(w, "content type must be application/json", http.StatusUnsupportedMediaType)
		return req, false
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxSignalBody))
	if err != nil {
		http.Error(w, "body too large or unreadable", http.StatusBadRequest)
		return req, false
	}
	if err := json.Unmarshal(body, &req); err != nil || req.Type != "offer" || req.SDP == "" {
		http.Error(w, "expected a JSON offer: {type, sdp}", http.StatusBadRequest)
		return req, false
	}
	return req, true
}

func writeAnswer(w http.ResponseWriter, a *webrtc.SessionDescription, err error) {
	if err != nil {
		http.Error(w, "negotiation failed: "+err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(map[string]string{"type": "answer", "sdp": a.SDP})
}

// newMux serves the speaker side: the capture test page, the speaker page and the signaling.
func newMux(store *reportStore, h *hub) http.Handler { return newMuxLinks(store, h, nil) }

// newMuxLinks is newMux with the speaker link checked against links: /s/<id> and /signal accept only
// the current id. A nil links accepts every id (spike pages and tests).
func newMuxLinks(store *reportStore, h *hub, links *linkStore) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /s/test", servePage("test.html"))
	mux.HandleFunc("GET /s/send", servePage("send.html"))
	mux.HandleFunc("GET /s/motion", servePage("motion.html"))
	// The speaker link is /s/<id>. The literal /s/test, /s/send and /s/motion above win over this
	// pattern. Which ids are accepted is decided in step 4 (New link); until then any valid id works.
	mux.HandleFunc("GET /s/{id}", func(w http.ResponseWriter, r *http.Request) {
		if !links.Valid(r.PathValue("id")) {
			http.NotFound(w, r)
			return
		}
		h.event(evSpeakerPage)
		serveSpeaker(w, r)
	})
	mux.HandleFunc("GET /assets/speaker-logic.js", serveScript("speaker-logic.js"))
	mux.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })
	mux.HandleFunc("POST /signal", func(w http.ResponseWriter, r *http.Request) {
		req, ok := readOffer(w, r)
		if !ok {
			return
		}
		if links != nil && !links.Valid(req.Link) {
			http.Error(w, "this link is no longer valid", http.StatusForbidden)
			return
		}
		h.event(evSignalling)
		answer, err := h.AcceptSpeaker(webrtc.SessionDescription{Type: webrtc.SDPTypeOffer, SDP: req.SDP}, req.Labels)
		writeAnswer(w, answer, err)
	})
	mux.HandleFunc("POST /report", func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<10))
		if err != nil {
			http.Error(w, "body too large or unreadable", http.StatusBadRequest)
			return
		}
		var v map[string]any
		if err := json.Unmarshal(body, &v); err != nil {
			http.Error(w, "invalid JSON object", http.StatusBadRequest)
			return
		}
		compact, _ := json.Marshal(v)
		store.add(compact)
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		io.WriteString(w, "ok")
	})
	return mux
}

// newSceneMux serves the OBS side: the scene page and the viewer signaling.
func newSceneMux(h *hub, statsOut io.Writer) http.Handler {
	mux := http.NewServeMux()
	var statsMu sync.Mutex
	mux.HandleFunc("POST /stats", func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 16<<10))
		if err != nil {
			http.Error(w, "body too large or unreadable", http.StatusBadRequest)
			return
		}
		var v map[string]any
		if err := json.Unmarshal(body, &v); err != nil {
			http.Error(w, "invalid JSON object", http.StatusBadRequest)
			return
		}
		compact, _ := json.Marshal(v)
		statsMu.Lock()
		fmt.Fprintf(statsOut, "%s scene-stats %s\n", time.Now().Format("15:04:05.000"), compact)
		statsMu.Unlock()
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("GET /scene", servePage("scene.html"))
	mux.HandleFunc("GET /assets/scene-logic.js", serveScript("scene-logic.js"))
	mux.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })
	// /presence tells the page whether a speaker is streaming, so it can empty the scene when the
	// speaker leaves (the received tracks stay open and would show the last frame).
	mux.HandleFunc("GET /presence", func(w http.ResponseWriter, r *http.Request) {
		live, epoch := h.Presence()
		writeJSON(w, map[string]any{"live": live, "epoch": epoch})
	})
	mux.HandleFunc("POST /view", func(w http.ResponseWriter, r *http.Request) {
		req, ok := readOffer(w, r)
		if !ok {
			return
		}
		answer, err := h.AcceptViewer(webrtc.SessionDescription{Type: webrtc.SDPTypeOffer, SDP: req.SDP})
		writeAnswer(w, answer, err)
	})
	return mux
}

// serveScene runs the plain HTTP server of the OBS page on ln until it fails or is closed. The
// listener must be on a loopback address (checked by the caller).
func serveScene(ln net.Listener, h *hub, statsOut io.Writer) error {
	srv := &http.Server{Handler: newSceneMux(h, statsOut), ReadHeaderTimeout: 10 * time.Second}
	err := srv.Serve(ln)
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

// serve runs the HTTPS server on ln until it fails or is closed.
func serve(ln net.Listener, cert tls.Certificate, store *reportStore, h *hub) error {
	return serveCerts(ln, func() (*tls.Certificate, error) { return &cert, nil }, store, h, nil)
}

// serveCerts is serve with a certificate chosen per connection, so a regenerated certificate
// reaches the next new connection without restarting the listener.
func serveCerts(ln net.Listener, getCert func() (*tls.Certificate, error), store *reportStore, h *hub, links *linkStore) error {
	srv := &http.Server{
		Handler: newMuxLinks(store, h, links),
		TLSConfig: &tls.Config{
			GetCertificate: func(*tls.ClientHelloInfo) (*tls.Certificate, error) { return getCert() },
			MinVersion:     tls.VersionTLS12,
		},
		ReadHeaderTimeout: 10 * time.Second,
	}
	err := srv.ServeTLS(ln, "", "")
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}
