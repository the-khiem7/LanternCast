package main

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
	"strings"
	"sync"
	"time"
)

//go:embed web/test.html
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
		Subject:               pkix.Name{CommonName: "LanternCast spike"},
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

func newMux(store *reportStore) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /s/test", func(w http.ResponseWriter, r *http.Request) {
		page, err := webFS.ReadFile("web/test.html")
		if err != nil {
			http.Error(w, "page missing", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(page)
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

// serve runs the HTTPS server on ln until it fails or is closed.
func serve(ln net.Listener, cert tls.Certificate, store *reportStore) error {
	srv := &http.Server{
		Handler:           newMux(store),
		TLSConfig:         &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12},
		ReadHeaderTimeout: 10 * time.Second,
	}
	err := srv.ServeTLS(ln, "", "")
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}
