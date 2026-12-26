package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeListFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "list.txt")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write list: %v", err)
	}
	return path
}

func TestCheckTextOutput(t *testing.T) {
	proxy := startTestProxy(t, socksConfigWithStall())
	list := writeListFile(t, "http://good.onion/\n\n# offline target below\nhttp://slow.onion/\n")
	code, out, _ := runCLI([]string{
		"check", "-f", list, "--proxy", proxy, "-t", "400ms", "-c", "2",
	})
	if code != 0 {
		t.Fatalf("exit code %d, want 0", code)
	}
	var lines []string
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		if line != "" {
			lines = append(lines, line)
		}
	}
	if len(lines) != 3 {
		t.Fatalf("lines %d, want 3: %q", len(lines), out)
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

func TestCheckJSONOutput(t *testing.T) {
	proxy := startTestProxy(t, socksConfigWithStall())
	list := writeListFile(t, "http://good.onion/\nhttp://slow.onion/\n")
	path := filepath.Join(t.TempDir(), "check.json")
	code, out, _ := runCLI([]string{
		"check", "-f", list, "--proxy", proxy, "-t", "400ms", "-c", "2",
		"--json", "-o", path,
	})
	if code != 0 {
		t.Fatalf("exit code %d, want 0", code)
	}
	if out != "" {
		t.Fatalf("stdout %q, want empty when -o is used", out)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read output: %v", err)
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
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if decoded.Checked != 2 || decoded.Online != 1 || decoded.Offline != 1 {
		t.Fatalf("summary %+v", decoded)
	}
	good := decoded.Results[0]
	if good.URL != "http://good.onion/" || good.Online != true || good.Status != 200 || good.Title != "Good Onion" || good.ElapsedMS <= 0 {
		t.Fatalf("good item %+v", good)
	}
	slow := decoded.Results[1]
	if slow.URL != "http://slow.onion/" || slow.Online != false || slow.Status != 0 || slow.Error == "" {
		t.Fatalf("slow item %+v", slow)
	}
}

func TestCheckRequiresListFile(t *testing.T) {
	code, _, errOut := runCLI([]string{"check"})
	if code != 2 {
		t.Fatalf("exit code %d, want 2", code)
	}
	if !strings.Contains(errOut, "check requires -f") {
		t.Fatalf("stderr %q, want list note", errOut)
	}
}

func TestCheckMissingListFile(t *testing.T) {
	proxy := startTestProxy(t, socksConfigWithStall())
	missing := filepath.Join(t.TempDir(), "absent.txt")
	code, _, errOut := runCLI([]string{"check", "-f", missing, "--proxy", proxy})
	if code != 1 {
		t.Fatalf("exit code %d, want 1", code)
	}
	if !strings.Contains(errOut, "read list") {
		t.Fatalf("stderr %q, want read list note", errOut)
	}
}

func TestCheckMalformedLineReportsOffline(t *testing.T) {
	proxy := startTestProxy(t, socksConfigWithStall())
	list := writeListFile(t, "http://good.onion/\nhttp://example.com/\n")
	code, out, _ := runCLI([]string{
		"check", "-f", list, "--proxy", proxy, "-t", "5s", "-q",
	})
	if code != 0 {
		t.Fatalf("exit code %d, want 0", code)
	}
	if !strings.Contains(out, "checked 2, online 1, offline 1") {
		t.Fatalf("output %q, want malformed entry counted offline", out)
	}
}
