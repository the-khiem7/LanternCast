package host

import (
	"context"
	"net/http"
	"testing"
	"time"
)

func TestStartServesOBSPageAndCloses(t *testing.T) {
	s, err := Start(Config{Addr: "127.0.0.1:0", OBSAddr: "127.0.0.1:0"})
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.Get("http://" + s.OBSAddr.String() + "/scene")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("OBS page status %d", resp.StatusCode)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := s.Close(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(ctx); err != nil {
		t.Fatalf("second Close: %v", err)
	}
}

func TestStartRejectsNonLoopback(t *testing.T) {
	if s, err := Start(Config{Addr: "0.0.0.0:0"}); err == nil {
		s.Close(context.Background())
		t.Fatal("expected an error for a non-loopback address")
	}
}
