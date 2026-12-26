package cli

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/fecailabs/onionwalk/internal/crawl"
	"github.com/fecailabs/onionwalk/internal/report"
)

func runWalk(args []string, stdout, stderr io.Writer) int {
	fs := newFlagSet("walk", stderr)
	var seed, proxyAddr, proxyAuth, outPath string
	var jsonOut, quiet bool
	opts := crawl.Options{}
	fs.StringVar(&seed, "url", "", "seed .onion URL to start the walk")
	fs.IntVar(&opts.Depth, "depth", 1, "maximum crawl depth")
	fs.IntVar(&opts.Max, "max", 25, "maximum number of pages to fetch")
	fs.IntVar(&opts.Concurrency, "c", 4, "number of concurrent fetches")
	fs.DurationVar(&opts.Timeout, "t", 30*time.Second, "per request timeout")
	fs.StringVar(&proxyAddr, "proxy", "127.0.0.1:9050", "SOCKS5 proxy address")
	fs.StringVar(&proxyAuth, "proxy-auth", "", "SOCKS5 proxy username:password")
	fs.BoolVar(&jsonOut, "json", false, "print JSON instead of text")
	fs.StringVar(&outPath, "o", "", "write output to a file instead of stdout")
	fs.BoolVar(&quiet, "q", false, "suppress progress output")
	if code := parseFlags(fs, args, stderr); code != 0 {
		return code
	}
	if seed == "" {
		fmt.Fprintln(stderr, "onionwalk: walk requires --url")
		return 2
	}
	user, pass, err := splitAuth(proxyAuth)
	if err != nil {
		fmt.Fprintf(stderr, "onionwalk: %v\n", err)
		return 2
	}
	opts.Seed = seed
	opts.ProxyAddr = proxyAddr
	opts.ProxyUser = user
	opts.ProxyPass = pass
	if !quiet {
		opts.Log = stderr
	}
	res, err := crawl.Run(context.Background(), opts)
	if err != nil {
		fmt.Fprintf(stderr, "onionwalk: %v\n", err)
		return 2
	}
	var buf bytes.Buffer
	if jsonOut {
		if err := report.WalkJSON(&buf, res); err != nil {
			fmt.Fprintf(stderr, "onionwalk: %v\n", err)
			return 1
		}
	} else {
		report.WalkText(&buf, res)
	}
	if code := writeOutput(outPath, buf.Bytes(), stdout, stderr, quiet); code != 0 {
		return code
	}
	if len(res.Pages) > 0 && res.Pages[0].Error != "" {
		return 1
	}
	return 0
}

func splitAuth(raw string) (string, string, error) {
	if raw == "" {
		return "", "", nil
	}
	user, pass, ok := strings.Cut(raw, ":")
	if !ok {
		return "", "", fmt.Errorf("--proxy-auth must be user:pass")
	}
	return user, pass, nil
}
