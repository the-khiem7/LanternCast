package main

import (
	"flag"
	"fmt"
	"net"
	"os"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8443", "listen address; the host part must be a loopback address")
	lanIP := flag.String("lan-ip", "", "private IPv4 address of this machine to listen on instead of loopback (port taken from -addr)")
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
	fmt.Printf("LanternCast spike listening on https://%s/s/test\n", ln.Addr())
	if err := serve(ln, cert, newReportStore(os.Stdout)); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
