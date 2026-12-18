package host

import (
	"crypto/tls"
	"net/http"
	"os"
	"testing"
)

type fakeAddr string

func (a fakeAddr) Network() string { return "tcp" }
func (a fakeAddr) String() string  { return string(a) }

func insecureClient() *http.Client {
	return &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
}

func statusOf(t *testing.T, c *http.Client, url string) int {
	t.Helper()
	resp, err := c.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	return resp.StatusCode
}

func readFrontend(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile("../../frontend/dist/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
