package cli

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/fecailabs/onionwalk/internal/check"
	"github.com/fecailabs/onionwalk/internal/report"
)

func runCheck(args []string, stdout, stderr io.Writer) int {
	fs := newFlagSet("check", stderr)
	var listPath, proxyAddr, proxyAuth, outPath string
	var concurrency int
	var timeout time.Duration
	var jsonOut, quiet bool
	fs.StringVar(&listPath, "f", "", "file with one .onion URL per line")
	fs.IntVar(&concurrency, "c", 4, "number of concurrent probes")
	fs.DurationVar(&timeout, "t", 30*time.Second, "per request timeout")
	fs.StringVar(&proxyAddr, "proxy", "127.0.0.1:9050", "SOCKS5 proxy address")
	fs.StringVar(&proxyAuth, "proxy-auth", "", "SOCKS5 proxy username:password")
	fs.BoolVar(&jsonOut, "json", false, "print JSON instead of text")
	fs.StringVar(&outPath, "o", "", "write output to a file instead of stdout")
	fs.BoolVar(&quiet, "q", false, "suppress progress output")
	if code := parseFlags(fs, args, stderr); code != 0 {
		return code
	}
	if listPath == "" {
		fmt.Fprintln(stderr, "onionwalk: check requires -f")
		return 2
	}
	user, pass, err := splitAuth(proxyAuth)
	if err != nil {
		fmt.Fprintf(stderr, "onionwalk: %v\n", err)
		return 2
	}
	targets, err := readTargets(listPath)
	if err != nil {
		fmt.Fprintf(stderr, "onionwalk: read list: %v\n", err)
		return 1
	}
	summary := check.Run(context.Background(), check.Options{
		Targets:     targets,
		Concurrency: concurrency,
		Timeout:     timeout,
		ProxyAddr:   proxyAddr,
		ProxyUser:   user,
		ProxyPass:   pass,
	})
	var buf bytes.Buffer
	if jsonOut {
		if err := report.CheckJSON(&buf, summary); err != nil {
			fmt.Fprintf(stderr, "onionwalk: %v\n", err)
			return 1
		}
	} else {
		report.CheckText(&buf, summary)
	}
	return writeOutput(outPath, buf.Bytes(), stdout, stderr, quiet)
}

func readTargets(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		out = append(out, line)
	}
	return out, nil
}
