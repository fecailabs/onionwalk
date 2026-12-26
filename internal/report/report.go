package report

import (
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"text/tabwriter"

	"github.com/fecailabs/onionwalk/internal/check"
	"github.com/fecailabs/onionwalk/internal/crawl"
)

func WalkText(w io.Writer, res *crawl.Result) {
	pageBy := make(map[string]*crawl.Page, len(res.Pages))
	for _, page := range res.Pages {
		pageBy[page.URL] = page
	}
	label := func(u string) string {
		if page := pageBy[u]; page != nil && page.Error != "" {
			return u + " (failed)"
		}
		return u
	}
	lines := []string{label(res.Root)}
	var addChildren func(parent, prefix string)
	addChildren = func(parent, prefix string) {
		kids := res.Children[parent]
		for i, kid := range kids {
			branch, pad := "├── ", "│   "
			if i == len(kids)-1 {
				branch, pad = "└── ", "    "
			}
			lines = append(lines, prefix+branch+label(kid))
			addChildren(kid, prefix+pad)
		}
	}
	addChildren(res.Root, "")
	for _, line := range lines {
		fmt.Fprintln(w, line)
	}
	fmt.Fprintf(w, "\nvisited %d, failed %d, skipped %d (depth %d, max %d)\n",
		res.Visited, res.Failed, res.Skipped, res.Depth, res.Max)
}

func WalkJSON(w io.Writer, res *crawl.Result) error {
	return writeJSON(w, res)
}

func CheckText(w io.Writer, s *check.Summary) {
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	for _, item := range s.Results {
		verdict := "offline"
		if item.Online {
			verdict = "online"
		}
		status := "-"
		if item.Status > 0 {
			status = strconv.Itoa(item.Status)
		}
		note := item.Title
		if note == "" {
			note = truncate(item.Error, 64)
		}
		if note == "" {
			note = "-"
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%.1fms\t%s\n", verdict, item.URL, status, item.ElapsedMS, note)
	}
	tw.Flush()
	fmt.Fprintf(w, "\nchecked %d, online %d, offline %d\n", s.Checked, s.Online, s.Offline)
}

func CheckJSON(w io.Writer, s *check.Summary) error {
	return writeJSON(w, s)
}

type linksReport struct {
	Source string   `json:"source"`
	Title  string   `json:"title"`
	Count  int      `json:"count"`
	Links  []string `json:"links"`
}

func LinksText(w io.Writer, source, title string, links []string) {
	if title != "" {
		fmt.Fprintf(w, "title: %s\n", title)
	}
	for _, link := range links {
		fmt.Fprintln(w, link)
	}
}

func LinksJSON(w io.Writer, source, title string, links []string) error {
	if links == nil {
		links = []string{}
	}
	return writeJSON(w, linksReport{Source: source, Title: title, Count: len(links), Links: links})
}

func writeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	if n <= 3 {
		return s[:n]
	}
	return s[:n-3] + "..."
}
