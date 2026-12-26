package crawl

import (
	"context"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/fecailabs/onionwalk/internal/fake"
)

func startCrawlProxy(t *testing.T, cfg fake.SOCKSConfig) string {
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

func TestWalkDepthOne(t *testing.T) {
	proxy := startCrawlProxy(t, fake.SOCKSConfig{})
	res, err := Run(context.Background(), Options{
		Seed:        "http://foo.onion/",
		Depth:       1,
		Max:         25,
		Concurrency: 4,
		Timeout:     5 * time.Second,
		ProxyAddr:   proxy,
	})
	if err != nil {
		t.Fatalf("walk: %v", err)
	}
	if res.Visited != 4 || res.Failed != 0 || res.Skipped != 1 || res.Truncated {
		t.Fatalf("counts visited=%d failed=%d skipped=%d truncated=%v", res.Visited, res.Failed, res.Skipped, res.Truncated)
	}
	if len(res.Pages) != 4 {
		t.Fatalf("pages %d, want 4", len(res.Pages))
	}
	root := res.Pages[0]
	if root.URL != "http://foo.onion/" || root.Status != 200 || root.Title != "Root Onion" || root.Depth != 0 {
		t.Fatalf("root page %+v", root)
	}
	wantRootLinks := []string{"http://a.onion/", "http://b.onion/", "http://c.onion/"}
	if !reflect.DeepEqual(root.Links, wantRootLinks) {
		t.Fatalf("root links %v, want %v with external excluded", root.Links, wantRootLinks)
	}
	for i, wantURL := range []string{"http://a.onion/", "http://b.onion/", "http://c.onion/"} {
		page := res.Pages[i+1]
		if page.URL != wantURL || page.Depth != 1 {
			t.Fatalf("page %d = %s depth %d, want %s depth 1", i+1, page.URL, page.Depth, wantURL)
		}
	}
	if res.Pages[1].Title != "Alpha Onion" {
		t.Fatalf("alpha title %q, want Alpha Onion", res.Pages[1].Title)
	}
	wantAlphaLinks := []string{"http://foo.onion/", "http://a.onion/local"}
	if !reflect.DeepEqual(res.Pages[1].Links, wantAlphaLinks) {
		t.Fatalf("alpha links %v, want %v", res.Pages[1].Links, wantAlphaLinks)
	}
	wantChildren := []string{"http://a.onion/", "http://b.onion/", "http://c.onion/"}
	if !reflect.DeepEqual(res.Children["http://foo.onion/"], wantChildren) {
		t.Fatalf("root children %v, want %v", res.Children["http://foo.onion/"], wantChildren)
	}
	for _, p := range res.Pages {
		if p.ElapsedMS <= 0 {
			t.Fatalf("page %s elapsed %v, want positive", p.URL, p.ElapsedMS)
		}
	}
}

func TestWalkMaxCap(t *testing.T) {
	proxy := startCrawlProxy(t, fake.SOCKSConfig{})
	res, err := Run(context.Background(), Options{
		Seed: "http://foo.onion/", Depth: 1, Max: 2, Concurrency: 4,
		Timeout: 5 * time.Second, ProxyAddr: proxy,
	})
	if err != nil {
		t.Fatalf("walk: %v", err)
	}
	if res.Visited != 2 || !res.Truncated || res.Skipped != 3 {
		t.Fatalf("counts visited=%d skipped=%d truncated=%v", res.Visited, res.Skipped, res.Truncated)
	}
	got := []string{res.Pages[0].URL, res.Pages[1].URL}
	want := []string{"http://foo.onion/", "http://a.onion/"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("pages %v, want %v", got, want)
	}
}

func TestWalkDepthZero(t *testing.T) {
	proxy := startCrawlProxy(t, fake.SOCKSConfig{})
	res, err := Run(context.Background(), Options{
		Seed: "http://foo.onion/", Depth: 0, Max: 25, Concurrency: 4,
		Timeout: 5 * time.Second, ProxyAddr: proxy,
	})
	if err != nil {
		t.Fatalf("walk: %v", err)
	}
	if res.Visited != 1 || res.Skipped != 3 {
		t.Fatalf("counts visited=%d skipped=%d", res.Visited, res.Skipped)
	}
	if len(res.Children["http://foo.onion/"]) != 0 {
		t.Fatalf("root children %v, want none at depth 0", res.Children["http://foo.onion/"])
	}
}

func TestWalkRejectsBadSeed(t *testing.T) {
	for _, seed := range []string{"http://example.com/", "foo.onion", ""} {
		_, err := Run(context.Background(), Options{Seed: seed})
		if err == nil {
			t.Fatalf("walk accepted seed %q", seed)
		}
		if !strings.Contains(err.Error(), "invalid onion URL") {
			t.Fatalf("seed %q error %v, want invalid onion URL note", seed, err)
		}
	}
}

func TestWalkFailedPageCounted(t *testing.T) {
	proxy := startCrawlProxy(t, fake.SOCKSConfig{StallHosts: map[string]bool{"b.onion": true}})
	res, err := Run(context.Background(), Options{
		Seed: "http://foo.onion/", Depth: 1, Max: 25, Concurrency: 4,
		Timeout: 300 * time.Millisecond, ProxyAddr: proxy,
	})
	if err != nil {
		t.Fatalf("walk: %v", err)
	}
	if res.Failed != 1 || res.Visited != 4 {
		t.Fatalf("counts visited=%d failed=%d", res.Visited, res.Failed)
	}
	var beta *Page
	for _, p := range res.Pages {
		if p.URL == "http://b.onion/" {
			beta = p
		}
	}
	if beta == nil {
		t.Fatal("beta page missing from results")
	}
	if beta.Error == "" || !strings.Contains(beta.Error, "Client.Timeout") {
		t.Fatalf("beta error %q, want client timeout note", beta.Error)
	}
	if res.Children["http://foo.onion/"] == nil {
		t.Fatal("root children missing failed child")
	}
}
