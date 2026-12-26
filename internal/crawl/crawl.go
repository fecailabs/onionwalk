package crawl

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"sync"
	"time"

	"github.com/fecailabs/onionwalk/internal/fetch"
	"github.com/fecailabs/onionwalk/internal/onion"
)

const (
	defaultMax        = 25
	defaultConcurrent = 4
	defaultTimeout    = 30 * time.Second
)

type Options struct {
	Seed        string
	Depth       int
	Max         int
	Concurrency int
	Timeout     time.Duration
	ProxyAddr   string
	ProxyUser   string
	ProxyPass   string
	Log         io.Writer
}

type Page struct {
	URL       string   `json:"url"`
	Status    int      `json:"status"`
	Title     string   `json:"title"`
	Links     []string `json:"links"`
	Depth     int      `json:"depth"`
	ElapsedMS float64  `json:"elapsed_ms"`
	Error     string   `json:"error,omitempty"`
}

type Result struct {
	Root       string              `json:"root"`
	Depth      int                 `json:"depth"`
	Max        int                 `json:"max"`
	Pages      []*Page             `json:"pages"`
	Visited    int                 `json:"visited"`
	Failed     int                 `json:"failed"`
	Skipped    int                 `json:"skipped"`
	Truncated  bool                `json:"truncated"`
	DurationMS float64             `json:"duration_ms"`
	Children   map[string][]string `json:"-"`
}

type job struct {
	url   string
	depth int
}

func Run(ctx context.Context, opts Options) (*Result, error) {
	seed, err := onion.ParseURL(opts.Seed)
	if err != nil {
		return nil, err
	}
	if opts.Depth < 0 {
		opts.Depth = 0
	}
	if opts.Max < 1 {
		opts.Max = defaultMax
	}
	if opts.Concurrency < 1 {
		opts.Concurrency = defaultConcurrent
	}
	if opts.Timeout <= 0 {
		opts.Timeout = defaultTimeout
	}
	start := time.Now()
	rootURL := seed.String()
	seen := map[string]bool{rootURL: true}
	fetchedSet := map[string]bool{}
	parentOf := map[string]string{}
	pages := make([]*Page, 0)
	pending := []job{{url: rootURL, depth: 0}}
	visited, failed, skipped := 0, 0, 0
	truncated := false
	client := &fetch.Client{
		ProxyAddr: opts.ProxyAddr,
		ProxyUser: opts.ProxyUser,
		ProxyPass: opts.ProxyPass,
		Timeout:   opts.Timeout,
	}
	logMu := sync.Mutex{}
	for len(pending) > 0 {
		allowance := opts.Max - visited
		if allowance <= 0 {
			skipped += len(pending)
			truncated = true
			break
		}
		batch := pending
		if len(batch) > allowance {
			skipped += len(batch) - allowance
			truncated = true
			batch = batch[:allowance]
		}
		results := fetchBatch(ctx, client, opts, batch, &logMu)
		next := []job{}
		for i, page := range results {
			pages = append(pages, page)
			fetchedSet[page.URL] = true
			visited++
			if page.Error != "" {
				failed++
				continue
			}
			childDepth := batch[i].depth + 1
			for _, link := range page.Links {
				if seen[link] {
					continue
				}
				seen[link] = true
				parentOf[link] = page.URL
				if childDepth <= opts.Depth {
					next = append(next, job{url: link, depth: childDepth})
				} else {
					skipped++
				}
			}
		}
		pending = next
	}
	children := map[string][]string{}
	for _, page := range pages {
		for _, link := range page.Links {
			if fetchedSet[link] && parentOf[link] == page.URL {
				children[page.URL] = append(children[page.URL], link)
			}
		}
	}
	return &Result{
		Root:       rootURL,
		Depth:      opts.Depth,
		Max:        opts.Max,
		Pages:      pages,
		Visited:    visited,
		Failed:     failed,
		Skipped:    skipped,
		Truncated:  truncated,
		DurationMS: milliseconds(time.Since(start)),
		Children:   children,
	}, nil
}

func fetchBatch(ctx context.Context, client *fetch.Client, opts Options, batch []job, logMu *sync.Mutex) []*Page {
	results := make([]*Page, len(batch))
	var wg sync.WaitGroup
	sem := make(chan struct{}, opts.Concurrency)
	for i, target := range batch {
		wg.Add(1)
		go func(index int, target job) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			results[index] = fetchPage(ctx, client, target)
			logPage(logMu, opts.Log, results[index])
		}(i, target)
	}
	wg.Wait()
	return results
}

func fetchPage(ctx context.Context, client *fetch.Client, target job) *Page {
	start := time.Now()
	page := &Page{URL: target.url, Depth: target.depth, Links: []string{}}
	resp, err := client.Get(ctx, target.url)
	page.ElapsedMS = milliseconds(time.Since(start))
	if err != nil {
		page.Error = err.Error()
		return page
	}
	page.Status = resp.Status
	page.Title = onion.Title(resp.Body)
	if u, perr := url.Parse(target.url); perr == nil {
		if links := onion.OnionLinks(resp.Body, u); len(links) > 0 {
			page.Links = links
		}
	}
	return page
}

func logPage(mu *sync.Mutex, w io.Writer, page *Page) {
	if w == nil {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	if page.Error != "" {
		fmt.Fprintf(w, "[fetch] error %s (%.1fms) %s\n", page.URL, page.ElapsedMS, page.Error)
		return
	}
	fmt.Fprintf(w, "[fetch] %d %s (%.1fms)\n", page.Status, page.URL, page.ElapsedMS)
}

func milliseconds(d time.Duration) float64 {
	return float64(d.Microseconds()) / 1000.0
}
