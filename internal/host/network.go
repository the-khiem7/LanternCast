package host

import (
	"crypto/tls"
	"net"
	"sort"
	"sync"
	"time"
)

// DefaultPollInterval is how often the network is read. The host window shows a change within
// 5 seconds (docs/sketches/README.md, part 3), so one poll must be well under that.
const DefaultPollInterval = 2 * time.Second

// Iface is one address of one network interface, as read from the operating system.
type Iface struct {
	Name string
	IP   net.IP
	Up   bool
}

// IfaceSource lists the addresses of this machine. Tests inject a fake one; the default reads the
// interfaces (read-only, no socket is opened).
type IfaceSource func() ([]Iface, error)

// SystemIfaces reads the interface addresses of this machine.
func SystemIfaces() ([]Iface, error) {
	ifs, err := net.Interfaces()
	if err != nil {
		return nil, err
	}
	var out []Iface
	for _, ifc := range ifs {
		addrs, err := ifc.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			if n, ok := a.(*net.IPNet); ok {
				out = append(out, Iface{Name: ifc.Name, IP: n.IP, Up: ifc.Flags&net.FlagUp != 0})
			}
		}
	}
	return out, nil
}

// NetworkInfo is the host's LAN state. Addrs holds every private IPv4 address of an interface that
// is up, in the order the system lists the interfaces. Active is the first of them (the address the
// speaker link uses) and is nil when there is none, for example with no network at all.
type NetworkInfo struct {
	Addrs  []net.IP
	Active net.IP
	Name   string // interface name of Active
}

// Equal reports whether both describe the same addresses in the same order.
func (n NetworkInfo) Equal(o NetworkInfo) bool {
	if len(n.Addrs) != len(o.Addrs) {
		return false
	}
	for i := range n.Addrs {
		if !n.Addrs[i].Equal(o.Addrs[i]) {
			return false
		}
	}
	return true
}

// DetectNetwork keeps the private IPv4 addresses of interfaces that are up, without duplicates.
func DetectNetwork(src IfaceSource) (NetworkInfo, error) {
	list, err := src()
	if err != nil {
		return NetworkInfo{}, err
	}
	var info NetworkInfo
	seen := map[string]bool{}
	for _, i := range list {
		ip := i.IP.To4()
		if !i.Up || ip == nil || !isPrivateIPv4(ip) || seen[ip.String()] {
			continue
		}
		seen[ip.String()] = true
		info.Addrs = append(info.Addrs, ip)
		if info.Active == nil {
			info.Active, info.Name = ip, i.Name
		}
	}
	return info, nil
}

// WatchNetwork reads the network every interval and calls onChange with the new state whenever the
// address set differs from the last one read. It calls onChange once at the start with the first
// state. A failed read is skipped. It returns when done is closed.
func WatchNetwork(src IfaceSource, interval time.Duration, onChange func(NetworkInfo), done <-chan struct{}) {
	if interval <= 0 {
		interval = DefaultPollInterval
	}
	var last NetworkInfo
	first := true
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		if info, err := DetectNetwork(src); err == nil && (first || !info.Equal(last)) {
			first, last = false, info
			onChange(info)
		}
		select {
		case <-done:
			return
		case <-t.C:
		}
	}
}

// certStore holds the current certificate and regenerates it when the address set changes.
type certStore struct {
	mu   sync.Mutex
	ips  []net.IP
	cert *tls.Certificate
}

// update makes sure the certificate covers loopback, localhost and every ip in ips, and reports
// whether it generated a new one. The same set (in any order) keeps the current certificate.
func (c *certStore) update(ips []net.IP) (bool, error) {
	set := sortedUnique(ips)
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cert != nil && sameIPs(c.ips, set) {
		return false, nil
	}
	cert, _, err := generateCert(set)
	if err != nil {
		return false, err
	}
	c.ips, c.cert = set, &cert
	return true, nil
}

// get returns the current certificate; it is the TLS GetCertificate source.
func (c *certStore) get() (*tls.Certificate, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.cert, nil
}

func sortedUnique(ips []net.IP) []net.IP {
	seen := map[string]bool{}
	var out []net.IP
	for _, ip := range ips {
		if ip == nil || seen[ip.String()] {
			continue
		}
		seen[ip.String()] = true
		out = append(out, ip)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].String() < out[j].String() })
	return out
}

func sameIPs(a, b []net.IP) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !a[i].Equal(b[i]) {
			return false
		}
	}
	return true
}
