package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fecailabs/onionwalk/internal/fake"
)

func startTestProxy(t *testing.T, cfg fake.SOCKSConfig) string {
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

func runCLI(args []string) (int, string, string) {
	var out, errBuf bytes.Buffer
	code := Run(args, &out, &errBuf)
	return code, out.String(), errBuf.String()
}

func TestWalkTreeExactOutput(t *testing.T) {
	proxy := startTestProxy(t, fake.SOCKSConfig{})
	code, out, _ := runCLI([]string{
		"walk", "--url", "http://foo.onion/", "--depth", "1",
		"--proxy", proxy, "-t", "5s", "-q",
	})
	if code != 0 {
		t.Fatalf("exit code %d, want 0", code)
	}
	want := "http://foo.onion/\n├── http://a.onion/\n├── http://b.onion/\n└── http://c.onion/\n\nvisited 4, failed 0, skipped 1 (depth 1, max 25)\n"
	if out != want {
		t.Fatalf("output %q, want %q", out, want)
	}
}

func TestWalkMaxCapFlag(t *testing.T) {
	proxy := startTestProxy(t, fake.SOCKSConfig{})
	code, out, _ := runCLI([]string{
		"walk", "--url", "http://foo.onion/", "--depth", "1", "--max", "2",
		"--proxy", proxy, "-t", "5s", "-q",
	})
	if code != 0 {
		t.Fatalf("exit code %d, want 0", code)
	}
	want := "http://foo.onion/\n└── http://a.onion/\n\nvisited 2, failed 0, skipped 3 (depth 1, max 2)\n"
	if out != want {
		t.Fatalf("output %q, want %q", out, want)
	}
}

func TestWalkDepthZeroFlag(t *testing.T) {
	proxy := startTestProxy(t, fake.SOCKSConfig{})
	code, out, _ := runCLI([]string{
		"walk", "--url", "http://foo.onion/", "--depth", "0",
		"--proxy", proxy, "-t", "5s", "-q",
	})
	if code != 0 {
		t.Fatalf("exit code %d, want 0", code)
	}
	want := "http://foo.onion/\n\nvisited 1, failed 0, skipped 3 (depth 0, max 25)\n"
	if out != want {
		t.Fatalf("output %q, want %q", out, want)
	}
}

func TestWalkJSONOutput(t *testing.T) {
	proxy := startTestProxy(t, fake.SOCKSConfig{})
	code, out, _ := runCLI([]string{
		"walk", "--url", "http://foo.onion/", "--depth", "1",
		"--proxy", proxy, "-t", "5s", "-q", "--json",
	})
	if code != 0 {
		t.Fatalf("exit code %d, want 0", code)
	}
	var decoded struct {
		Root  string `json:"root"`
		Depth int    `json:"depth"`
		Max   int    `json:"max"`
		Pages []struct {
			URL       string   `json:"url"`
			Status    int      `json:"status"`
			Title     string   `json:"title"`
			Links     []string `json:"links"`
			Depth     int      `json:"depth"`
			ElapsedMS float64  `json:"elapsed_ms"`
			Error     string   `json:"error"`
		} `json:"pages"`
		Visited    int     `json:"visited"`
		Failed     int     `json:"failed"`
		Skipped    int     `json:"skipped"`
		Truncated  bool    `json:"truncated"`
		DurationMS float64 `json:"duration_ms"`
	}
	if err := json.Unmarshal([]byte(out), &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if decoded.Root != "http://foo.onion/" || decoded.Depth != 1 || decoded.Max != 25 {
		t.Fatalf("header %+v", decoded)
	}
	if decoded.Visited != 4 || decoded.Failed != 0 || decoded.Skipped != 1 || decoded.Truncated {
		t.Fatalf("counts %+v", decoded)
	}
	if len(decoded.Pages) != 4 {
		t.Fatalf("pages %d, want 4", len(decoded.Pages))
	}
	root := decoded.Pages[0]
	if root.Status != 200 || root.Title != "Root Onion" || root.Depth != 0 {
		t.Fatalf("root page %+v", root)
	}
	wantLinks := []string{"http://a.onion/", "http://b.onion/", "http://c.onion/"}
	if strings.Join(root.Links, ",") != strings.Join(wantLinks, ",") {
		t.Fatalf("root links %v, want %v with external excluded", root.Links, wantLinks)
	}
	if decoded.Pages[1].URL != "http://a.onion/" || decoded.Pages[1].Depth != 1 {
		t.Fatalf("second page %+v", decoded.Pages[1])
	}
}

func TestWalkRejectsNonOnionSeed(t *testing.T) {
	code, _, errOut := runCLI([]string{"walk", "--url", "http://example.com/", "-q"})
	if code != 2 {
		t.Fatalf("exit code %d, want 2", code)
	}
	if !strings.Contains(errOut, "not a .onion address") {
		t.Fatalf("stderr %q, want onion host note", errOut)
	}
	code, _, errOut = runCLI([]string{"walk", "--url", "foo.onion", "-q"})
	if code != 2 {
		t.Fatalf("exit code %d, want 2", code)
	}
	if !strings.Contains(errOut, "scheme must be http or https") {
		t.Fatalf("stderr %q, want scheme note", errOut)
	}
}

func TestWalkRequiresURL(t *testing.T) {
	code, _, errOut := runCLI([]string{"walk"})
	if code != 2 {
		t.Fatalf("exit code %d, want 2", code)
	}
	if !strings.Contains(errOut, "walk requires --url") {
		t.Fatalf("stderr %q, want url note", errOut)
	}
}

func TestWalkOutputFile(t *testing.T) {
	proxy := startTestProxy(t, fake.SOCKSConfig{})
	path := filepath.Join(t.TempDir(), "walk.json")
	code, out, errOut := runCLI([]string{
		"walk", "--url", "http://foo.onion/", "--depth", "1",
		"--proxy", proxy, "-t", "5s", "--json", "-o", path,
	})
	if code != 0 {
		t.Fatalf("exit code %d, want 0", code)
	}
	if out != "" {
		t.Fatalf("stdout %q, want empty when -o is used", out)
	}
	if !strings.Contains(errOut, "wrote "+path) {
		t.Fatalf("stderr %q, want wrote note", errOut)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read output: %v", err)
	}
	if !strings.Contains(string(data), `"visited": 4`) {
		t.Fatalf("output file %q, want visited 4", string(data))
	}
}

func TestWalkUnreachableProxy(t *testing.T) {
	code, out, _ := runCLI([]string{
		"walk", "--url", "http://foo.onion/", "--proxy", "127.0.0.1:1",
		"-t", "2s", "-q",
	})
	if code != 1 {
		t.Fatalf("exit code %d, want 1", code)
	}
	want := "http://foo.onion/ (failed)\n\nvisited 1, failed 1, skipped 0 (depth 1, max 25)\n"
	if out != want {
		t.Fatalf("output %q, want %q", out, want)
	}
}

func TestWalkProxyAuthEndToEnd(t *testing.T) {
	proxy := startTestProxy(t, fake.SOCKSConfig{RequireAuth: true, Username: "walker", Password: "s3cret"})
	code, out, _ := runCLI([]string{
		"walk", "--url", "http://foo.onion/", "--depth", "1",
		"--proxy", proxy, "--proxy-auth", "walker:s3cret", "-t", "5s", "-q",
	})
	if code != 0 {
		t.Fatalf("exit code %d, want 0", code)
	}
	if !strings.HasPrefix(out, "http://foo.onion/\n├── http://a.onion/") {
		t.Fatalf("output %q, want successful tree", out)
	}
	code, _, _ = runCLI([]string{
		"walk", "--url", "http://foo.onion/", "--depth", "1",
		"--proxy", proxy, "--proxy-auth", "walker:wrong", "-t", "5s", "-q",
	})
	if code != 1 {
		t.Fatalf("wrong password exit code %d, want 1", code)
	}
	code, _, errOut := runCLI([]string{
		"walk", "--url", "http://foo.onion/",
		"--proxy", proxy, "--proxy-auth", "walker-no-separator", "-q",
	})
	if code != 2 {
		t.Fatalf("malformed proxy-auth exit code %d, want 2", code)
	}
	if !strings.Contains(errOut, "--proxy-auth must be user:pass") {
		t.Fatalf("stderr %q, want proxy-auth note", errOut)
	}
}
