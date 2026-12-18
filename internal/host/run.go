package host

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
	"time"
)

// Default listen addresses. The speaker link uses 8443 and the OBS page 8090 (roadmap, Phase 2).
const (
	DefaultSpeakerAddr = "127.0.0.1:8443"
	DefaultOBSAddr     = "127.0.0.1:8090"
)

// Config says where the host app listens. The zero value is replaced by the loopback defaults.
// The addresses in Addr and OBSAddr must be loopback addresses. LAN (or the spike's LANIP and
// MediaIP) is the explicit opt-in for a LAN run; with all three unset no socket is opened on a
// non-loopback address.
type Config struct {
	// Addr is the HTTPS listen address of the speaker page; the host part must be loopback.
	Addr string
	// OBSAddr is the plain HTTP listen address of the OBS page; the host part must be loopback.
	OBSAddr string
	// LAN makes the speaker link and the signalling listen on the active private IPv4 address of
	// the network watcher (read once at start), and the media (ICE UDP, 50000 to 50100) use that
	// address. The OBS page stays on loopback. Off by default; no firewall rule is created.
	LAN bool
	// TimingLog, when set, gets one line per step of a speaker's arrival (timing.go).
	TimingLog io.Writer
	// LANIP is a private IPv4 address of this machine to listen on instead of loopback.
	LANIP string
	// MediaIP is a private IPv4 address of this machine that the media (ICE UDP, ports
	// 50000-50100) may use.
	MediaIP string
	// MDNS resolves .local names in candidates; it opens a UDP socket on the multicast address.
	MDNS bool
	// Log receives one line per event; nil discards the lines.
	Log io.Writer
	// Ifaces reads the machine's addresses; nil reads the real interfaces. Tests inject a fake.
	Ifaces IfaceSource
	// PollInterval is how often the network is read; zero means DefaultPollInterval.
	PollInterval time.Duration
	// OnNetwork is called with the first network state and again whenever the address set
	// changes. The certificate is already regenerated when it is called. It runs on one goroutine.
	OnNetwork func(NetworkInfo)
}

// Server is a running host app: the HTTPS speaker server, the OBS page server and the forwarding hub.
type Server struct {
	// SpeakerAddr and OBSAddr are the addresses the listeners got (a port 0 in Config is resolved).
	SpeakerAddr net.Addr
	OBSAddr     net.Addr

	hub    *hub
	lanIP  net.IP // the address a LAN run listens on, or nil
	desc   string // the startup line: which addresses and ports are open
	links  *linkStore
	stMu   sync.Mutex
	live   bool
	ver    uint64
	certs  *certStore
	netMu  sync.Mutex
	netNow NetworkInfo
	lns    []net.Listener
	done   chan struct{}
	wg     sync.WaitGroup
	once   sync.Once
	errMu  sync.Mutex
	runErr error
}

// logForwarding prints, every interval, the payload bytes and packets forwarded per track.
func logForwarding(h *hub, every time.Duration, done <-chan struct{}) {
	prev := map[string][2]uint64{}
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-done:
			return
		case <-t.C:
		}
		cur := h.forwardStats()
		for _, l := range slotLabels {
			c, p := cur[l], prev[l]
			if c[1] == p[1] {
				continue
			}
			secs := every.Seconds()
			h.opts.logf("forwarded %s: %d packets, %.2f Mbps payload in the last %.0f s", l, c[1]-p[1], float64(c[0]-p[0])*8/secs/1e6, secs)
		}
		prev = cur
	}
}

// Start validates cfg, creates the certificate and the hub, opens both listeners and serves in
// the background. It returns once the listeners are open. Call Close to stop.
func Start(cfg Config) (*Server, error) {
	if cfg.Addr == "" {
		cfg.Addr = DefaultSpeakerAddr
	}
	if cfg.OBSAddr == "" {
		cfg.OBSAddr = DefaultOBSAddr
	}
	logOut := cfg.Log
	if logOut == nil {
		logOut = io.Discard
	}
	src := cfg.Ifaces
	if src == nil {
		src = SystemIfaces
	}
	plan, err := planRun(cfg, src)
	if err != nil {
		return nil, err
	}
	lan, mediaIP := plan.lan, plan.media
	certs := &certStore{}
	info, _ := DetectNetwork(src) // a failed read leaves the certificate with loopback only
	if _, err := certs.update(append(append([]net.IP{}, plan.certIPs...), info.Addrs...)); err != nil {
		return nil, fmt.Errorf("certificate: %w", err)
	}
	network := "tcp"
	if lan != nil {
		network = "tcp4"
	}
	ln, err := net.Listen(network, plan.speaker)
	if err != nil {
		return nil, err
	}
	sceneLn, err := net.Listen("tcp", cfg.OBSAddr)
	if err != nil {
		ln.Close()
		return nil, err
	}
	links, err := newLinkStore()
	if err != nil {
		ln.Close()
		sceneLn.Close()
		return nil, err
	}
	s := &Server{SpeakerAddr: ln.Addr(), OBSAddr: sceneLn.Addr(), certs: certs, netNow: info, links: links, lns: []net.Listener{ln, sceneLn}, done: make(chan struct{})}
	var logMu sync.Mutex
	timing := newTimingLog(cfg.TimingLog)
	h, err := newHub(hubOptions{timing: timing, onStream: s.setLive, mdns: cfg.MDNS, loopbackOnly: true, mediaIP: mediaIP, mediaOnly: lan != nil && mediaIP != nil, logf: func(format string, args ...any) {
		logMu.Lock()
		defer logMu.Unlock()
		fmt.Fprintf(logOut, "%s "+format+"\n", append([]any{time.Now().Format("15:04:05.000")}, args...)...)
	}})
	if err != nil {
		ln.Close()
		sceneLn.Close()
		return nil, err
	}
	s.hub = h
	s.lanIP = lan
	s.desc = describeOpen(ln.Addr(), sceneLn.Addr(), h.opts)
	timing.event(evStart, s.desc)
	if lan != nil && mediaIP == nil {
		h.opts.logf("warning: LANIP without MediaIP keeps the media on loopback, so a speaker on another machine cannot connect")
	}
	h.opts.logf("%s", s.desc)
	s.wg.Add(4)
	go func() {
		defer s.wg.Done()
		WatchNetwork(src, cfg.PollInterval, func(n NetworkInfo) {
			regenerated, err := certs.update(append(append([]net.IP{}, plan.certIPs...), n.Addrs...))
			if err != nil {
				h.opts.logf("certificate: %v", err)
			}
			s.netMu.Lock()
			s.netNow = n
			s.netMu.Unlock()
			s.bump()
			if s.lanIP != nil && (n.Active == nil || !n.Active.Equal(s.lanIP)) {
				h.opts.logf("warning: the network changed (active %v) but this run listens on %v; restart LanternCast to follow it", n.Active, s.lanIP)
			}
			if regenerated {
				h.opts.logf("network changed: active %v, certificate regenerated for %d address(es)", n.Active, len(n.Addrs))
			}
			if cfg.OnNetwork != nil {
				cfg.OnNetwork(n)
			}
		}, s.done)
	}()
	go func() { defer s.wg.Done(); logForwarding(h, 5*time.Second, s.done) }()
	go func() { defer s.wg.Done(); s.fail(serveScene(sceneLn, h, logOut)) }()
	go func() { defer s.wg.Done(); s.fail(serveCerts(ln, certs.get, newReportStore(logOut), h, links)) }()
	return s, nil
}

// Network returns the last network state read.
func (s *Server) Network() NetworkInfo {
	s.netMu.Lock()
	defer s.netMu.Unlock()
	return s.netNow
}

// Certificate returns the certificate the speaker server presents to a new connection.
func (s *Server) Certificate() *tls.Certificate {
	c, _ := s.certs.get()
	return c
}

func (s *Server) fail(err error) {
	if err == nil || errors.Is(err, net.ErrClosed) {
		return
	}
	s.errMu.Lock()
	if s.runErr == nil {
		s.runErr = err
	}
	s.errMu.Unlock()
}

// Close stops the listeners and the hub and waits for the serving goroutines. It returns the
// first serving error, if any. It is safe to call more than once.
func (s *Server) Close(ctx context.Context) error {
	s.once.Do(func() {
		close(s.done)
		for _, ln := range s.lns {
			ln.Close()
		}
		s.hub.Close()
	})
	finished := make(chan struct{})
	go func() { s.wg.Wait(); close(finished) }()
	select {
	case <-finished:
	case <-ctx.Done():
		return ctx.Err()
	}
	s.errMu.Lock()
	defer s.errMu.Unlock()
	return s.runErr
}

// Describe returns the startup line: which addresses and ports the app opens.
func (s *Server) Describe() string { return s.desc }

// runPlan is what Start will open, decided without opening anything.
type runPlan struct {
	addrPlan
	mediaPortMin, mediaPortMax int
}

// planRun checks the configuration and decides the addresses. With cfg.LAN it takes the active
// private IPv4 address from src for the speaker listener and for the media; the OBS page stays on
// loopback. It opens no socket, so the tests can run it with a fake address list.
func planRun(cfg Config, src IfaceSource) (runPlan, error) {
	if cfg.Addr == "" {
		cfg.Addr = DefaultSpeakerAddr
	}
	if cfg.OBSAddr == "" {
		cfg.OBSAddr = DefaultOBSAddr
	}
	list, err := src()
	if err != nil {
		return runPlan{}, fmt.Errorf("reading interface addresses: %w", err)
	}
	var assigned []net.IP
	for _, i := range list {
		assigned = append(assigned, i.IP)
	}
	lanIP, mediaIP := cfg.LANIP, cfg.MediaIP
	if cfg.LAN {
		if lanIP != "" || mediaIP != "" {
			return runPlan{}, errors.New("LAN cannot be combined with LANIP or MediaIP")
		}
		info, err := DetectNetwork(func() ([]Iface, error) { return list, nil })
		if err != nil {
			return runPlan{}, err
		}
		if info.Active == nil {
			return runPlan{}, errors.New("a LAN run was asked for, but no private IPv4 address of an active network was found")
		}
		lanIP, mediaIP = info.Active.String(), info.Active.String()
	}
	p, err := planAddrs(cfg.Addr, cfg.OBSAddr, lanIP, mediaIP, assigned)
	if err != nil {
		return runPlan{}, err
	}
	return runPlan{addrPlan: p, mediaPortMin: mediaPortMin, mediaPortMax: mediaPortMax}, nil
}
