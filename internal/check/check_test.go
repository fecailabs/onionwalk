package check

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/fecailabs/onionwalk/internal/fake"
)

func startCheckProxy(t *testing.T, cfg fake.SOCKSConfig) string {
	t.Helper()
	backend, addr := fake.StartHTTP(fake.Routes())
	t.Cleanup(backend.Close)
	cfg.Backend = addr
	proxy, err := fake.StartSOCKS(cfg)
	if err != nil {
		t.Fatalf("start fake socks proxy: %v", err)
	}
	t.Cleanup(func() { proxy.Close() })
	return proxy.Addr()
}

func TestCheckVerdicts(t *testing.T) {
	proxy := startCheckProxy(t, fake.SOCKSConfig{StallHosts: map[string]bool{"slow.onion": true}})
	summary := Run(context.Background(), Options{
		Targets:     []string{"http://good.onion/", "http://slow.onion/"},
		Concurrency: 2,
		Timeout:     400 * time.Millisecond,
		ProxyAddr:   proxy,
	})
	if summary.Checked != 2 || summary.Online != 1 || summary.Offline != 1 {
		t.Fatalf("summary checked=%d online=%d offline=%d", summary.Checked, summary.Online, summary.Offline)
	}
	good := summary.Results[0]
	if good.URL != "http://good.onion/" || !good.Online || good.Status != 200 || good.Title != "Good Onion" {
		t.Fatalf("good result %+v", good)
	}
	if good.ElapsedMS <= 0 {
		t.Fatalf("good elapsed %v, want positive response time", good.ElapsedMS)
	}
	slow := summary.Results[1]
	if slow.URL != "http://slow.onion/" || slow.Online || slow.Status != 0 {
		t.Fatalf("slow result %+v", slow)
	}
	if slow.Error == "" {
		t.Fatal("slow result misses error note")
	}
	if slow.ElapsedMS <= 0 || slow.ElapsedMS > 2000 {
		t.Fatalf("slow elapsed %v, want recorded timeout duration", slow.ElapsedMS)
	}
}

func TestCheckInvalidTargets(t *testing.T) {
	proxy := startCheckProxy(t, fake.SOCKSConfig{})
	summary := Run(context.Background(), Options{
		Targets:   []string{"http://example.com/", "notaurl"},
		Timeout:   1 * time.Second,
		ProxyAddr: proxy,
	})
	if summary.Offline != 2 || summary.Online != 0 {
		t.Fatalf("summary online=%d offline=%d", summary.Online, summary.Offline)
	}
	for _, item := range summary.Results {
		if !strings.Contains(item.Error, "invalid onion URL") {
			t.Fatalf("item %s error %q, want invalid onion URL note", item.URL, item.Error)
		}
	}
}

func TestCheckEmptyList(t *testing.T) {
	summary := Run(context.Background(), Options{})
	if summary.Checked != 0 || summary.Online != 0 || summary.Offline != 0 {
		t.Fatalf("summary %+v, want all zero", summary)
	}
	if summary.Results == nil || len(summary.Results) != 0 {
		t.Fatalf("results %v, want empty slice", summary.Results)
	}
}
