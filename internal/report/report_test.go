package report

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/fecailabs/onionwalk/internal/check"
	"github.com/fecailabs/onionwalk/internal/crawl"
)

func sampleResult() *crawl.Result {
	return &crawl.Result{
		Root:    "http://foo.onion/",
		Depth:   1,
		Max:     25,
		Visited: 4,
		Failed:  0,
		Skipped: 1,
		Pages: []*crawl.Page{
			{URL: "http://foo.onion/", Status: 200, Title: "Root Onion", Links: []string{"http://a.onion/", "http://b.onion/", "http://c.onion/"}, Depth: 0, ElapsedMS: 1.2},
			{URL: "http://a.onion/", Status: 200, Title: "Alpha Onion", Depth: 1, ElapsedMS: 0.8},
			{URL: "http://b.onion/", Status: 200, Title: "Beta Onion", Depth: 1, ElapsedMS: 0.9},
			{URL: "http://c.onion/", Status: 200, Title: "Gamma Onion", Depth: 1, ElapsedMS: 1.1},
		},
		Children: map[string][]string{
			"http://foo.onion/": {"http://a.onion/", "http://b.onion/", "http://c.onion/"},
		},
	}
}

func TestWalkTextTreeExact(t *testing.T) {
	var out bytes.Buffer
	WalkText(&out, sampleResult())
	want := "http://foo.onion/\n├── http://a.onion/\n├── http://b.onion/\n└── http://c.onion/\n\nvisited 4, failed 0, skipped 1 (depth 1, max 25)\n"
	if out.String() != want {
		t.Fatalf("output %q, want %q", out.String(), want)
	}
}

func TestWalkTextNestedTree(t *testing.T) {
	res := &crawl.Result{
		Root: "http://foo.onion/", Depth: 2, Max: 25, Visited: 2, Skipped: 0,
		Pages: []*crawl.Page{
			{URL: "http://foo.onion/", Status: 200},
			{URL: "http://a.onion/", Status: 200},
			{URL: "http://d.onion/", Status: 200},
		},
		Children: map[string][]string{
			"http://foo.onion/": {"http://a.onion/"},
			"http://a.onion/":   {"http://d.onion/"},
		},
	}
	var out bytes.Buffer
	WalkText(&out, res)
	want := "http://foo.onion/\n└── http://a.onion/\n    └── http://d.onion/\n\nvisited 2, failed 0, skipped 0 (depth 2, max 25)\n"
	if out.String() != want {
		t.Fatalf("output %q, want %q", out.String(), want)
	}
}

func TestWalkTextFailedMarker(t *testing.T) {
	res := sampleResult()
	res.Failed = 1
	res.Pages[2].Error = "fetch failed"
	var out bytes.Buffer
	WalkText(&out, res)
	if !strings.Contains(out.String(), "├── http://b.onion/ (failed)") {
		t.Fatalf("output %q misses failed marker", out.String())
	}
	if !strings.Contains(out.String(), "visited 4, failed 1, skipped 1") {
		t.Fatalf("output %q misses failed count", out.String())
	}
}

func TestWalkJSONShape(t *testing.T) {
	var out bytes.Buffer
	if err := WalkJSON(&out, sampleResult()); err != nil {
		t.Fatalf("WalkJSON: %v", err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(out.Bytes(), &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	for _, key := range []string{"root", "depth", "max", "pages", "visited", "failed", "skipped", "truncated", "duration_ms"} {
		if _, ok := decoded[key]; !ok {
			t.Fatalf("json misses key %q", key)
		}
	}
	if _, has := decoded["children"]; has {
		t.Fatal("json must not expose internal tree edges")
	}
	if decoded["root"] != "http://foo.onion/" {
		t.Fatalf("root %v", decoded["root"])
	}
	if decoded["visited"] != float64(4) || decoded["truncated"] != false {
		t.Fatalf("counts %v", decoded)
	}
	pages := decoded["pages"].([]any)
	if len(pages) != 4 {
		t.Fatalf("pages %d, want 4", len(pages))
	}
	first := pages[0].(map[string]any)
	if !reflect.DeepEqual(first["links"], []any{"http://a.onion/", "http://b.onion/", "http://c.onion/"}) {
		t.Fatalf("root links %v", first["links"])
	}
	if first["title"] != "Root Onion" || first["status"] != float64(200) {
		t.Fatalf("root page %v", first)
	}
}

func TestCheckTextColumns(t *testing.T) {
	summary := &check.Summary{
		Checked: 2,
		Online:  1,
		Offline: 1,
		Results: []check.Item{
			{URL: "http://good.onion/", Online: true, Status: 200, Title: "Good Onion", ElapsedMS: 12.3},
			{URL: "http://slow.onion/", ElapsedMS: 401.5, Error: "fetch http://slow.onion/: context deadline exceeded"},
		},
	}
	var out bytes.Buffer
	CheckText(&out, summary)
	var lines []string
	for _, line := range strings.Split(strings.TrimSpace(out.String()), "\n") {
		if line != "" {
			lines = append(lines, line)
		}
	}
	if len(lines) != 3 {
		t.Fatalf("lines %d, want 3: %q", len(lines), out.String())
	}
	if !strings.HasPrefix(lines[0], "online") || !strings.Contains(lines[0], "http://good.onion/") || !strings.Contains(lines[0], "Good Onion") {
		t.Fatalf("online line %q", lines[0])
	}
	if !strings.HasPrefix(lines[1], "offline") || !strings.Contains(lines[1], "http://slow.onion/") {
		t.Fatalf("offline line %q", lines[1])
	}
	if lines[2] != "checked 2, online 1, offline 1" {
		t.Fatalf("summary line %q", lines[2])
	}
}

func TestCheckJSONShape(t *testing.T) {
	summary := &check.Summary{
		Checked: 2, Online: 1, Offline: 1,
		Results: []check.Item{
			{URL: "http://good.onion/", Online: true, Status: 200, Title: "Good Onion", ElapsedMS: 5},
			{URL: "http://slow.onion/", ElapsedMS: 400, Error: "timed out"},
		},
	}
	var out bytes.Buffer
	if err := CheckJSON(&out, summary); err != nil {
		t.Fatalf("CheckJSON: %v", err)
	}
	var decoded struct {
		Checked int `json:"checked"`
		Online  int `json:"online"`
		Offline int `json:"offline"`
		Results []struct {
			URL       string  `json:"url"`
			Online    bool    `json:"online"`
			Status    int     `json:"status"`
			Title     string  `json:"title"`
			ElapsedMS float64 `json:"elapsed_ms"`
			Error     string  `json:"error"`
		} `json:"results"`
	}
	if err := json.Unmarshal(out.Bytes(), &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if decoded.Checked != 2 || decoded.Online != 1 || decoded.Offline != 1 || len(decoded.Results) != 2 {
		t.Fatalf("summary %+v", decoded)
	}
	if decoded.Results[0].Online != true || decoded.Results[0].Status != 200 || decoded.Results[0].Title != "Good Onion" || decoded.Results[0].ElapsedMS != 5 {
		t.Fatalf("good item %+v", decoded.Results[0])
	}
	if decoded.Results[0].Error != "" {
		t.Fatalf("good item error %q, want omitted", decoded.Results[0].Error)
	}
	if decoded.Results[1].Online != false || decoded.Results[1].Error == "" {
		t.Fatalf("slow item %+v", decoded.Results[1])
	}
}

func TestLinksText(t *testing.T) {
	var out bytes.Buffer
	LinksText(&out, "page.html", "Root Onion", []string{"http://a.onion/", "http://b.onion/"})
	want := "title: Root Onion\nhttp://a.onion/\nhttp://b.onion/\n"
	if out.String() != want {
		t.Fatalf("output %q, want %q", out.String(), want)
	}
}

func TestLinksTextNoTitle(t *testing.T) {
	var out bytes.Buffer
	LinksText(&out, "page.html", "", []string{"http://a.onion/"})
	want := "http://a.onion/\n"
	if out.String() != want {
		t.Fatalf("output %q, want %q", out.String(), want)
	}
}

func TestLinksJSONShape(t *testing.T) {
	var out bytes.Buffer
	if err := LinksJSON(&out, "page.html", "Root Onion", []string{"http://a.onion/", "http://b.onion/"}); err != nil {
		t.Fatalf("LinksJSON: %v", err)
	}
	var decoded struct {
		Source string   `json:"source"`
		Title  string   `json:"title"`
		Count  int      `json:"count"`
		Links  []string `json:"links"`
	}
	if err := json.Unmarshal(out.Bytes(), &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if decoded.Source != "page.html" || decoded.Title != "Root Onion" || decoded.Count != 2 {
		t.Fatalf("decoded %+v", decoded)
	}
	if !reflect.DeepEqual(decoded.Links, []string{"http://a.onion/", "http://b.onion/"}) {
		t.Fatalf("links %v", decoded.Links)
	}
}

func TestLinksJSONEmpty(t *testing.T) {
	var out bytes.Buffer
	if err := LinksJSON(&out, "page.html", "", nil); err != nil {
		t.Fatalf("LinksJSON: %v", err)
	}
	if !strings.Contains(out.String(), `"count": 0`) || !strings.Contains(out.String(), `"links": []`) {
		t.Fatalf("output %q, want empty links array", out.String())
	}
}

func TestTruncate(t *testing.T) {
	cases := []struct {
		in   string
		n    int
		want string
	}{
		{"short", 10, "short"},
		{"exactly-10", 10, "exactly-10"},
		{"this is a much longer error message", 13, "this is a ..."},
		{"abc", 3, "abc"},
		{"abcd", 2, "ab"},
	}
	for _, tc := range cases {
		if got := truncate(tc.in, tc.n); got != tc.want {
			t.Fatalf("truncate(%q, %d) = %q, want %q", tc.in, tc.n, got, tc.want)
		}
	}
}
