package cli

import (
	"bytes"
	"fmt"
	"io"
	"net/url"
	"os"

	"github.com/fecailabs/onionwalk/internal/onion"
	"github.com/fecailabs/onionwalk/internal/report"
)

func runLinks(args []string, stdout, stderr io.Writer) int {
	fs := newFlagSet("links", stderr)
	var htmlPath, rawBase, outPath string
	var jsonOut, quiet bool
	fs.StringVar(&htmlPath, "f", "", "saved HTML file to inspect")
	fs.StringVar(&rawBase, "url", "", "base URL for resolving relative links")
	fs.BoolVar(&jsonOut, "json", false, "print JSON instead of text")
	fs.StringVar(&outPath, "o", "", "write output to a file instead of stdout")
	fs.BoolVar(&quiet, "q", false, "suppress progress output")
	if code := parseFlags(fs, args, stderr); code != 0 {
		return code
	}
	if htmlPath == "" {
		fmt.Fprintln(stderr, "onionwalk: links requires -f")
		return 2
	}
	var base *url.URL
	if rawBase != "" {
		parsed, err := onion.BaseURL(rawBase)
		if err != nil {
			fmt.Fprintf(stderr, "onionwalk: %v\n", err)
			return 2
		}
		base = parsed
	}
	data, err := os.ReadFile(htmlPath)
	if err != nil {
		fmt.Fprintf(stderr, "onionwalk: read html: %v\n", err)
		return 1
	}
	doc := string(data)
	title := onion.Title(doc)
	links := onion.AllLinks(doc, base)
	var buf bytes.Buffer
	if jsonOut {
		if err := report.LinksJSON(&buf, htmlPath, title, links); err != nil {
			fmt.Fprintf(stderr, "onionwalk: %v\n", err)
			return 1
		}
	} else {
		report.LinksText(&buf, htmlPath, title, links)
	}
	return writeOutput(outPath, buf.Bytes(), stdout, stderr, quiet)
}
