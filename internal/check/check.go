package check

import (
	"context"
	"sync"
	"time"

	"github.com/fecailabs/onionwalk/internal/fetch"
	"github.com/fecailabs/onionwalk/internal/onion"
)

const (
	defaultConcurrency = 4
	defaultTimeout     = 30 * time.Second
)

type Options struct {
	Targets     []string
	Concurrency int
	Timeout     time.Duration
	ProxyAddr   string
	ProxyUser   string
	ProxyPass   string
}

type Item struct {
	URL       string  `json:"url"`
	Online    bool    `json:"online"`
	Status    int     `json:"status"`
	Title     string  `json:"title"`
	ElapsedMS float64 `json:"elapsed_ms"`
	Error     string  `json:"error,omitempty"`
}

type Summary struct {
	Checked int    `json:"checked"`
	Online  int    `json:"online"`
	Offline int    `json:"offline"`
	Results []Item `json:"results"`
}

func Run(ctx context.Context, opts Options) *Summary {
	if opts.Concurrency < 1 {
		opts.Concurrency = defaultConcurrency
	}
	if opts.Timeout <= 0 {
		opts.Timeout = defaultTimeout
	}
	items := make([]Item, len(opts.Targets))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for w := 0; w < opts.Concurrency; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				items[i] = probe(ctx, opts, opts.Targets[i])
			}
		}()
	}
	for i := range opts.Targets {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	summary := &Summary{Checked: len(items), Results: items}
	for _, item := range items {
		if item.Online {
			summary.Online++
		} else {
			summary.Offline++
		}
	}
	return summary
}

func probe(ctx context.Context, opts Options, raw string) Item {
	start := time.Now()
	item := Item{URL: raw}
	u, err := onion.ParseURL(raw)
	if err != nil {
		item.Error = err.Error()
		item.ElapsedMS = milliseconds(time.Since(start))
		return item
	}
	client := &fetch.Client{
		ProxyAddr: opts.ProxyAddr,
		ProxyUser: opts.ProxyUser,
		ProxyPass: opts.ProxyPass,
		Timeout:   opts.Timeout,
	}
	resp, err := client.Get(ctx, u.String())
	item.ElapsedMS = milliseconds(time.Since(start))
	if err != nil {
		item.Error = err.Error()
		return item
	}
	item.Online = true
	item.Status = resp.Status
	item.Title = onion.Title(resp.Body)
	return item
}

func milliseconds(d time.Duration) float64 {
	return float64(d.Microseconds()) / 1000.0
}
