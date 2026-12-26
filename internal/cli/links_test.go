package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const sampleHTML = `<!doctype html>
<html>
<head><title>Root Onion</title></head>
<body>
<a href="http://a.onion/">alpha</a>
<a href="/local">local</a>
<a href="http://foo.onion/local">dup local</a>
<a href='http://b.onion/'>beta</a>
<a href="http://a.onion/#top">alpha dup</a>
<a href="http://example.com/external">offshore</a>
<a href="#skip">anchor</a>
<a href="mailto:x@y.z">mail</a>
</body>
</html>`

func writeHTMLFile(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "page.html")
	if err := os.WriteFile(path, []byte(sampleHTML), 0o644); err != nil {
		t.Fatalf("write html: %v", err)
	}
	return path
}

func TestLinksOfflineExtraction(t *testing.T) {
	path := writeHTMLFile(t)
	code, out, _ := runCLI([]string{"links", "-f", path, "--url", "http://foo.onion/"})
	if code != 0 {
		t.Fatalf("exit code %d, want 0", code)
	}
	want := "title: Root Onion\nhttp://a.onion/\nhttp://foo.onion/local\nhttp://b.onion/\nhttp://example.com/external\n"
	if out != want {
		t.Fatalf("output %q, want %q", out, want)
	}
}

func TestLinksWithoutBaseKeepsRelative(t *testing.T) {
	path := writeHTMLFile(t)
	code, out, _ := runCLI([]string{"links", "-f", path, "-q"})
	if code != 0 {
		t.Fatalf("exit code %d, want 0", code)
	}
	want := "title: Root Onion\nhttp://a.onion/\n/local\nhttp://foo.onion/local\nhttp://b.onion/\nhttp://example.com/external\n"
	if out != want {
		t.Fatalf("output %q, want %q", out, want)
	}
}

func TestLinksJSONOutput(t *testing.T) {
	path := writeHTMLFile(t)
	code, out, _ := runCLI([]string{"links", "-f", path, "--url", "http://foo.onion/", "--json"})
	if code != 0 {
		t.Fatalf("exit code %d, want 0", code)
	}
	var decoded struct {
		Source string   `json:"source"`
		Title  string   `json:"title"`
		Count  int      `json:"count"`
		Links  []string `json:"links"`
	}
	if err := json.Unmarshal([]byte(out), &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if decoded.Title != "Root Onion" || decoded.Count != 4 {
		t.Fatalf("decoded %+v", decoded)
	}
	want := []string{"http://a.onion/", "http://foo.onion/local", "http://b.onion/", "http://example.com/external"}
	if !reflect.DeepEqual(decoded.Links, want) {
		t.Fatalf("links %v, want %v", decoded.Links, want)
	}
	if !strings.Contains(decoded.Source, "page.html") {
		t.Fatalf("source %q, want page.html path", decoded.Source)
	}
}

func TestLinksRequiresHTMLFile(t *testing.T) {
	code, _, errOut := runCLI([]string{"links"})
	if code != 2 {
		t.Fatalf("exit code %d, want 2", code)
	}
	if !strings.Contains(errOut, "links requires -f") {
		t.Fatalf("stderr %q, want html note", errOut)
	}
}

func TestLinksMissingHTMLFile(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "absent.html")
	code, _, errOut := runCLI([]string{"links", "-f", missing})
	if code != 1 {
		t.Fatalf("exit code %d, want 1", code)
	}
	if !strings.Contains(errOut, "read html") {
		t.Fatalf("stderr %q, want read html note", errOut)
	}
}

func TestLinksRejectsBadBaseURL(t *testing.T) {
	path := writeHTMLFile(t)
	code, _, errOut := runCLI([]string{"links", "-f", path, "--url", "notaurl"})
	if code != 2 {
		t.Fatalf("exit code %d, want 2", code)
	}
	if !strings.Contains(errOut, "invalid base URL") {
		t.Fatalf("stderr %q, want base url note", errOut)
	}
}
