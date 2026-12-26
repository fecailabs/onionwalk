package fetch

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/fecailabs/onionwalk/internal/fake"
)

func startFetchProxy(t *testing.T, cfg fake.SOCKSConfig) *fake.SOCKSServer {
	t.Helper()
	backend, addr := fake.StartHTTP(fake.Routes())
	t.Cleanup(backend.Close)
	cfg.Backend = addr
	proxy, err := fake.StartSOCKS(cfg)
	if err != nil {
		t.Fatalf("start fake socks proxy: %v", err)
	}
	t.Cleanup(func() { proxy.Close() })
	return proxy
}

func TestGetThroughFakeProxy(t *testing.T) {
	proxy := startFetchProxy(t, fake.SOCKSConfig{})
	client := &Client{ProxyAddr: proxy.Addr(), Timeout: 5 * time.Second}
	resp, err := client.Get(context.Background(), "http://foo.onion/")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if resp.Status != 200 {
		t.Fatalf("status %d, want 200", resp.Status)
	}
	if !strings.Contains(resp.Body, "Root Onion") {
		t.Fatalf("body misses fixture title: %q", resp.Body)
	}
	if resp.FinalURL != "http://foo.onion/" {
		t.Fatalf("final url %q, want http://foo.onion/", resp.FinalURL)
	}
	if resp.Elapsed <= 0 {
		t.Fatalf("elapsed %v, want positive", resp.Elapsed)
	}
}

func TestGetNotFoundStatus(t *testing.T) {
	proxy := startFetchProxy(t, fake.SOCKSConfig{})
	client := &Client{ProxyAddr: proxy.Addr(), Timeout: 5 * time.Second}
	resp, err := client.Get(context.Background(), "http://unknown.onion/")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if resp.Status != 404 {
		t.Fatalf("status %d, want 404", resp.Status)
	}
}

func TestGetTimeoutOnStalledProxy(t *testing.T) {
	proxy := startFetchProxy(t, fake.SOCKSConfig{StallHosts: map[string]bool{"slow.onion": true}})
	client := &Client{ProxyAddr: proxy.Addr(), Timeout: 300 * time.Millisecond}
	start := time.Now()
	_, err := client.Get(context.Background(), "http://slow.onion/")
	elapsed := time.Since(start)
	if err == nil {
		t.Fatal("get succeeded against stalled proxy, want timeout")
	}
	if !strings.Contains(err.Error(), "Client.Timeout") {
		t.Fatalf("error %v, want client timeout note", err)
	}
	if elapsed > 2*time.Second {
		t.Fatalf("elapsed %v, want the client timeout to fire promptly", elapsed)
	}
}
