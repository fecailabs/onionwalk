package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/fecailabs/onionwalk/internal/fake"
)

func socksConfigWithStall() fake.SOCKSConfig {
	return fake.SOCKSConfig{StallHosts: map[string]bool{"slow.onion": true}}
}

func TestVersionForms(t *testing.T) {
	for _, form := range []string{"-version", "--version", "version"} {
		var out, errBuf bytes.Buffer
		code := Run([]string{form}, &out, &errBuf)
		if code != 0 {
			t.Fatalf("%s: exit code %d, want 0", form, code)
		}
		if got := out.String(); got != "onionwalk 0.1.0\n" {
			t.Fatalf("%s: output %q, want %q", form, got, "onionwalk 0.1.0\n")
		}
	}
}

func TestUnknownMode(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := Run([]string{"frobnicate"}, &out, &errBuf)
	if code != 2 {
		t.Fatalf("exit code %d, want 2", code)
	}
	if !strings.Contains(errBuf.String(), `unknown mode "frobnicate"`) {
		t.Fatalf("stderr %q misses unknown mode note", errBuf.String())
	}
}

func TestHelpFlag(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := Run([]string{"--help"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("exit code %d, want 0", code)
	}
	for _, want := range []string{"walk", "check", "links", "--proxy"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("usage output misses %q", want)
		}
	}
}

func TestNoMode(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := Run(nil, &out, &errBuf)
	if code != 2 {
		t.Fatalf("exit code %d, want 2", code)
	}
	if !strings.Contains(errBuf.String(), "Usage:") {
		t.Fatalf("stderr %q misses usage", errBuf.String())
	}
}
