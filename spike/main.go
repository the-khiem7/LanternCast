package main

import (
	"flag"
	"fmt"
	"net"
	"os"
	"sync"
	"time"
)

// logForwarding prints, every interval, the payload bytes and packets forwarded per track.
func logForwarding(h *hub, every time.Duration) {
	prev := map[string][2]uint64{}
	for range time.Tick(every) {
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

func main() {
	addr := flag.String("addr", "127.0.0.1:8443", "listen address; the host part must be a loopback address")
	lanIP := flag.String("lan-ip", "", "private IPv4 address of this machine to listen on instead of loopback (port taken from -addr)")
	obsAddr := flag.String("obs-addr", "127.0.0.1:8090", "listen address of the OBS page (plain HTTP); the host part must be a loopback address")
	mediaIPFlag := flag.String("media-ip", "", "private IPv4 address of this machine that the media (ICE UDP, ports 50000-50100) may use besides loopback; the web pages stay on loopback")
	mdns := flag.Bool("mdns", false, "resolve .local (mDNS) names in candidates; opens a UDP socket on the multicast address, which a firewall may ask about")
	flag.Parse()
	if err := checkLoopback(*addr); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(2)
	}
	var lan net.IP
	if *lanIP != "" {
		assigned, err := interfaceIPs()
		if err != nil {
			fmt.Fprintln(os.Stderr, "error: reading interface addresses:", err)
			os.Exit(2)
		}
		lan, err = parseLANIP(*lanIP, assigned)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(2)
		}
	}
	listen := *addr
	var extra []net.IP
	if lan != nil {
		var err error
		listen, err = listenAddr(lan, *addr)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(2)
		}
		extra = []net.IP{lan}
	}
	if err := checkLoopback(*obsAddr); err != nil {
		fmt.Fprintln(os.Stderr, "error: -obs-addr:", err)
		os.Exit(2)
	}
	cert, _, err := generateCert(extra)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error: certificate:", err)
		os.Exit(1)
	}
	network := "tcp"
	if lan != nil {
		network = "tcp4"
	}
	ln, err := net.Listen(network, listen)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	sceneLn, err := net.Listen("tcp", *obsAddr)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	var logMu sync.Mutex
	var mediaIP net.IP
	if *mediaIPFlag != "" {
		assigned, err := interfaceIPs()
		if err != nil {
			fmt.Fprintln(os.Stderr, "error: reading interface addresses:", err)
			os.Exit(2)
		}
		mediaIP, err = parseMediaIP(*mediaIPFlag, assigned)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(2)
		}
	}
	h, err := newHub(hubOptions{mdns: *mdns, loopbackOnly: true, mediaIP: mediaIP, logf: func(format string, args ...any) {
		logMu.Lock()
		defer logMu.Unlock()
		fmt.Printf("%s "+format+"\n", append([]any{time.Now().Format("15:04:05.000")}, args...)...)
	}})
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	go logForwarding(h, 5*time.Second)
	fmt.Printf("LanternCast spike listening on https://%s/s/send (speaker) and http://%s/scene (OBS page)\n", ln.Addr(), sceneLn.Addr())
	go func() {
		if err := serveScene(sceneLn, h, os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
	}()
	if err := serve(ln, cert, newReportStore(os.Stdout), h); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
