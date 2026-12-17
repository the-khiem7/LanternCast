package main

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestCertSANsAndValidity(t *testing.T) {
	extra := []net.IP{net.ParseIP("192.168.1.10")}
	for _, ips := range [][]net.IP{nil, extra} {
		_, c, err := generateCert(ips)
		if err != nil {
			t.Fatal(err)
		}
		if c.Subject.CommonName != "LanternCast spike" {
			t.Errorf("subject = %q", c.Subject.CommonName)
		}
		if len(c.DNSNames) != 1 || c.DNSNames[0] != "localhost" {
			t.Errorf("DNS names = %v", c.DNSNames)
		}
		want := []string{"127.0.0.1", "::1"}
		for _, ip := range ips {
			want = append(want, ip.String())
		}
		var got []string
		for _, ip := range c.IPAddresses {
			got = append(got, ip.String())
		}
		if strings.Join(got, ",") != strings.Join(want, ",") {
			t.Errorf("IPs = %v, want %v", got, want)
		}
		d := c.NotAfter.Sub(c.NotBefore)
		if d < 24*time.Hour || d > 24*time.Hour+10*time.Minute {
			t.Errorf("validity = %v", d)
		}
		if c.NotAfter.Sub(time.Now()) > 24*time.Hour {
			t.Errorf("valid for more than 24 hours from now")
		}
		if len(c.ExtKeyUsage) != 1 || c.ExtKeyUsage[0] != x509.ExtKeyUsageServerAuth {
			t.Errorf("ext key usage = %v", c.ExtKeyUsage)
		}
		if c.PublicKeyAlgorithm != x509.ECDSA {
			t.Errorf("key algorithm = %v", c.PublicKeyAlgorithm)
		}
	}
}

func TestRefuseNonLoopback(t *testing.T) {
	for _, a := range []string{"0.0.0.0:8443", "192.168.1.10:8443", ":8443", "[::]:8443", "example.com:8443", "8443"} {
		if err := checkLoopback(a); err == nil {
			t.Errorf("%q accepted, want refusal", a)
		}
	}
	for _, a := range []string{"127.0.0.1:8443", "[::1]:8443", "localhost:8443", "127.0.0.1:0"} {
		if err := checkLoopback(a); err != nil {
			t.Errorf("%q refused: %v", a, err)
		}
	}
}

func startTestServer(t *testing.T, out *bytes.Buffer) (*http.Client, string, *reportStore) {
	t.Helper()
	cert, leaf, err := generateCert([]net.IP{net.ParseIP("192.168.1.10")})
	if err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	store := newReportStore(out)
	h, err := newHub(hubOptions{loopbackOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(h.Close)
	go serve(ln, cert, store, h)
	t.Cleanup(func() { ln.Close() })
	pool := x509.NewCertPool()
	pool.AddCert(leaf)
	client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: pool}}}
	return client, "https://" + ln.Addr().String(), store
}

func get(t *testing.T, c *http.Client, url string) (int, string) {
	t.Helper()
	resp, err := c.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

func TestRoutes(t *testing.T) {
	var out bytes.Buffer
	client, base, store := startTestServer(t, &out)

	if code, body := get(t, client, base+"/healthz"); code != 200 || body != "ok" {
		t.Errorf("healthz = %d %q", code, body)
	}
	code, page := get(t, client, base+"/s/test")
	if code != 200 {
		t.Fatalf("/s/test = %d", code)
	}
	for _, s := range []string{"getDisplayMedia", "getUserMedia", "enumerateDevices"} {
		if !strings.Contains(page, s) {
			t.Errorf("page lacks %s", s)
		}
	}

	resp, err := client.Post(base+"/report", "application/json", strings.NewReader(`{"test":"screen","ok":true}`))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Errorf("report status = %d", resp.StatusCode)
	}
	all := store.all()
	if len(all) != 1 {
		t.Fatalf("stored %d reports", len(all))
	}
	var v map[string]any
	json.Unmarshal(all[0], &v)
	if v["test"] != "screen" || v["ok"] != true {
		t.Errorf("stored = %s", all[0])
	}
	if !strings.Contains(out.String(), `"test":"screen"`) || strings.Count(out.String(), "\n") != 1 {
		t.Errorf("printed = %q", out.String())
	}

	resp, err = client.Post(base+"/report", "application/json", strings.NewReader(`not json`))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("bad report status = %d", resp.StatusCode)
	}
}

func TestKeepsLast50(t *testing.T) {
	s := newReportStore(io.Discard)
	for i := 0; i < 60; i++ {
		s.add(json.RawMessage(`{"n":` + string(rune('0'+i%10)) + `}`))
	}
	if n := len(s.all()); n != 50 {
		t.Errorf("kept %d", n)
	}
}

func TestParseLANIP(t *testing.T) {
	assigned := []net.IP{net.ParseIP("192.168.1.10"), net.ParseIP("10.1.2.3"), net.ParseIP("172.16.5.5"), net.ParseIP("8.8.8.8"), net.ParseIP("127.0.0.1"), net.ParseIP("169.254.1.1"), net.ParseIP("fe80::1")}
	for _, ok := range []string{"192.168.1.10", "10.1.2.3", "172.16.5.5"} {
		ip, err := parseLANIP(ok, assigned)
		if err != nil || ip.String() != ok {
			t.Errorf("%s: ip=%v err=%v", ok, ip, err)
		}
	}
	for _, bad := range []string{"8.8.8.8", "127.0.0.1", "169.254.1.1", "fe80::1", "::ffff:192.168.1.10", "example.com", "192.168.1.11", "172.32.0.1"} {
		if ip, err := parseLANIP(bad, assigned); err == nil || ip != nil {
			t.Errorf("%s: accepted (ip=%v)", bad, ip)
		}
	}
	if ip, err := parseLANIP("", assigned); ip != nil || err != nil {
		t.Errorf("empty: ip=%v err=%v", ip, err)
	}
}

func TestListenAddr(t *testing.T) {
	got, err := listenAddr(net.ParseIP("192.168.1.10"), "127.0.0.1:9000")
	if err != nil || got != "192.168.1.10:9000" {
		t.Errorf("got %q, %v", got, err)
	}
	if got, _ := listenAddr(net.ParseIP("10.1.2.3"), "localhost:8443"); got != "10.1.2.3:8443" {
		t.Errorf("got %q", got)
	}
	if _, err := listenAddr(net.ParseIP("10.1.2.3"), "nonsense"); err == nil {
		t.Error("expected error")
	}
}

func TestLANAddrStillRefusedInAddr(t *testing.T) {
	for _, a := range []string{"192.168.1.10:8443", "0.0.0.0:8443", "[::]:8443"} {
		if checkLoopback(a) == nil {
			t.Errorf("%s accepted", a)
		}
	}
}
