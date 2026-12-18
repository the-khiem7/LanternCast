package host

import (
	"context"
	"crypto/tls"
	"net"
	"sync"
	"testing"
	"time"
)

func ip(s string) net.IP { return net.ParseIP(s) }

func fakeIfaces(list ...Iface) IfaceSource {
	return func() ([]Iface, error) { return list, nil }
}

func TestDetectNetworkKeepsPrivateIPv4OfUpInterfaces(t *testing.T) {
	info, err := DetectNetwork(fakeIfaces(
		Iface{"lo", ip("127.0.0.1"), true},
		Iface{"down", ip("192.168.9.9"), false},
		Iface{"v6", ip("fe80::1"), true},
		Iface{"pub", ip("8.8.8.8"), true},
		Iface{"wifi", ip("192.168.1.10"), true},
		Iface{"hotspot", ip("172.20.10.2"), true},
		Iface{"dup", ip("192.168.1.10"), true},
	))
	if err != nil {
		t.Fatal(err)
	}
	if len(info.Addrs) != 2 || !info.Active.Equal(ip("192.168.1.10")) || info.Name != "wifi" {
		t.Fatalf("got %+v", info)
	}
}

func TestCertificateListsEveryIP(t *testing.T) {
	var cs certStore
	if _, err := cs.update([]net.IP{ip("192.168.1.10"), ip("10.0.0.5"), ip("172.20.10.2")}); err != nil {
		t.Fatal(err)
	}
	c, _ := cs.get()
	for _, want := range []string{"192.168.1.10", "10.0.0.5", "172.20.10.2", "127.0.0.1", "::1"} {
		found := false
		for _, got := range c.Leaf.IPAddresses {
			found = found || got.Equal(ip(want))
		}
		if !found {
			t.Errorf("certificate does not list %s: %v", want, c.Leaf.IPAddresses)
		}
	}
}

func TestCertStoreRegeneratesOnlyOnChange(t *testing.T) {
	var cs certStore
	cs.update([]net.IP{ip("192.168.1.10"), ip("10.0.0.5")})
	first, _ := cs.get()
	if changed, _ := cs.update([]net.IP{ip("10.0.0.5"), ip("192.168.1.10")}); changed {
		t.Fatal("same set in another order regenerated the certificate")
	}
	if changed, _ := cs.update([]net.IP{ip("172.20.10.2")}); !changed {
		t.Fatal("a changed set did not regenerate the certificate")
	}
	second, _ := cs.get()
	if first == second {
		t.Fatal("certificate pointer did not change")
	}
}

// tlsLeafIPs dials addr and returns the IPs on the certificate the server presents.
func tlsLeafIPs(t *testing.T, addr string) []net.IP {
	t.Helper()
	conn, err := tls.Dial("tcp", addr, &tls.Config{InsecureSkipVerify: true})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	return conn.ConnectionState().PeerCertificates[0].IPAddresses
}

func hasIP(list []net.IP, s string) bool {
	for _, i := range list {
		if i.Equal(ip(s)) {
			return true
		}
	}
	return false
}

func TestServerServesNewCertificateAfterAddressChange(t *testing.T) {
	var mu sync.Mutex
	list := []Iface{{"wifi", ip("192.168.1.10"), true}}
	src := func() ([]Iface, error) {
		mu.Lock()
		defer mu.Unlock()
		return append([]Iface(nil), list...), nil
	}
	events := make(chan NetworkInfo, 8)
	s, err := Start(Config{Addr: "127.0.0.1:0", OBSAddr: "127.0.0.1:0", Ifaces: src, PollInterval: 20 * time.Millisecond,
		OnNetwork: func(n NetworkInfo) { events <- n }})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close(context.Background())
	<-events // first state
	addr := s.SpeakerAddr.String()
	before := tlsLeafIPs(t, addr)
	if !hasIP(before, "192.168.1.10") || hasIP(before, "172.20.10.2") {
		t.Fatalf("before: %v", before)
	}
	mu.Lock()
	list = []Iface{{"hotspot", ip("172.20.10.2"), true}}
	mu.Unlock()
	select {
	case n := <-events:
		if !n.Active.Equal(ip("172.20.10.2")) {
			t.Fatalf("event %+v", n)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("no network change event")
	}
	after := tlsLeafIPs(t, addr) // a new connection
	if !hasIP(after, "172.20.10.2") || hasIP(after, "192.168.1.10") {
		t.Fatalf("after: %v", after)
	}
	if !s.Network().Active.Equal(ip("172.20.10.2")) {
		t.Fatalf("Network() = %+v", s.Network())
	}
}

func TestWatchNetworkFiresWithinFiveSeconds(t *testing.T) {
	var mu sync.Mutex
	cur := "192.168.1.10"
	src := func() ([]Iface, error) {
		mu.Lock()
		defer mu.Unlock()
		return []Iface{{"if", ip(cur), true}}, nil
	}
	events := make(chan NetworkInfo, 8)
	done := make(chan struct{})
	defer close(done)
	// The real default interval is 2 s; a short one keeps the test fast. The assertion on the
	// default below is what ties the 5 second limit of the sketch to the product.
	go WatchNetwork(src, 10*time.Millisecond, func(n NetworkInfo) { events <- n }, done)
	<-events
	mu.Lock()
	cur = "10.0.0.5"
	mu.Unlock()
	start := time.Now()
	select {
	case n := <-events:
		if !n.Active.Equal(ip("10.0.0.5")) {
			t.Fatalf("event %+v", n)
		}
		if time.Since(start) > time.Second {
			t.Fatalf("took %v", time.Since(start))
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no event within 5 s")
	}
	select {
	case n := <-events:
		t.Fatalf("unchanged network fired again: %+v", n)
	case <-time.After(60 * time.Millisecond):
	}
	if DefaultPollInterval >= 5*time.Second/2 {
		t.Fatalf("default interval %v leaves too little of the 5 s limit", DefaultPollInterval)
	}
}
