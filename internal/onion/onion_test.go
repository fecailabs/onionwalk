package onion

import (
	"net/url"
	"reflect"
	"strings"
	"testing"
)

func TestIsOnionHost(t *testing.T) {
	cases := []struct {
		host string
		want bool
	}{
		{"foo.onion", true},
		{"FOO.ONION", true},
		{"a.b.onion", true},
		{"foo.onion.", true},
		{"foo.onion:8080", false},
		{"onion", false},
		{"foo.onionx", false},
		{"example.com", false},
		{".onion", false},
		{"", false},
	}
	for _, tc := range cases {
		if got := IsOnionHost(tc.host); got != tc.want {
			t.Fatalf("IsOnionHost(%q) = %v, want %v", tc.host, got, tc.want)
		}
	}
}

func TestParseURLAccepts(t *testing.T) {
	cases := []struct {
		raw  string
		want string
	}{
		{"http://foo.onion/", "http://foo.onion/"},
		{"https://foo.onion/x?q=1", "https://foo.onion/x?q=1"},
		{"http://foo.onion:8080/", "http://foo.onion:8080/"},
		{"  http://BAR.onion  ", "http://bar.onion"},
	}
	for _, tc := range cases {
		u, err := ParseURL(tc.raw)
		if err != nil {
			t.Fatalf("ParseURL(%q): %v", tc.raw, err)
		}
		if u.String() != tc.want {
			t.Fatalf("ParseURL(%q) = %q, want %q", tc.raw, u.String(), tc.want)
		}
	}
}

func TestParseURLRejects(t *testing.T) {
	cases := []struct {
		raw     string
		wantErr string
	}{
		{"", "invalid onion URL"},
		{"foo.onion", "scheme must be http or https"},
		{"ftp://foo.onion/", "scheme must be http or https"},
		{"http://example.com/", "not a .onion address"},
		{"http://onion/", "not a .onion address"},
		{"http://", "missing host"},
	}
	for _, tc := range cases {
		_, err := ParseURL(tc.raw)
		if err == nil {
			t.Fatalf("ParseURL(%q) accepted, want error containing %q", tc.raw, tc.wantErr)
		}
		if !strings.Contains(err.Error(), tc.wantErr) {
			t.Fatalf("ParseURL(%q) error %q, want it to contain %q", tc.raw, err.Error(), tc.wantErr)
		}
	}
}

func TestBaseURL(t *testing.T) {
	if _, err := BaseURL("http://foo.onion/dir/page"); err != nil {
		t.Fatalf("BaseURL valid: %v", err)
	}
	for _, raw := range []string{"", "foo.onion/x", "ftp://foo.onion/"} {
		if _, err := BaseURL(raw); err == nil {
			t.Fatalf("BaseURL(%q) accepted", raw)
		}
	}
}

func TestHrefs(t *testing.T) {
	doc := `<A HREF="http://a.onion/">upper</a>
<a data-href="decoy" href='/b.onion/'>single</a>
<a class="x" href="http://c.onion/">plain</a>
<a href=unquoted>skip</a>`
	want := []string{"http://a.onion/", "/b.onion/", "http://c.onion/"}
	got := Hrefs(doc)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Hrefs = %v, want %v", got, want)
	}
}

func TestResolve(t *testing.T) {
	base, _ := url.Parse("http://foo.onion/dir/page")
	cases := []struct {
		raw  string
		want string
	}{
		{"/root", "http://foo.onion/root"},
		{"sib.html", "http://foo.onion/dir/sib.html"},
		{"../up", "http://foo.onion/up"},
		{"//bar.onion/x", "http://bar.onion/x"},
		{"http://other.onion/a#frag", "http://other.onion/a"},
		{"javascript:void(0)", ""},
		{"#frag", ""},
		{"mailto:x@y.z", ""},
		{"", ""},
	}
	for _, tc := range cases {
		if got := Resolve(base, tc.raw); got != tc.want {
			t.Fatalf("Resolve(base, %q) = %q, want %q", tc.raw, got, tc.want)
		}
	}
	if got := Resolve(nil, "/x"); got != "/x" {
		t.Fatalf("Resolve(nil, %q) = %q, want raw relative kept", "/x", got)
	}
	if got := Resolve(nil, "javascript:x();"); got != "" {
		t.Fatalf("Resolve(nil, javascript) = %q, want empty", got)
	}
}

func TestAllLinksDedupe(t *testing.T) {
	doc := `<a href="/local">l</a>
<a href="http://foo.onion/local">dup</a>
<a href="http://a.onion/">a</a>
<a href="http://a.onion/#top">a dup</a>
<a href="http://example.com/x">ext</a>`
	base, _ := url.Parse("http://foo.onion/")
	want := []string{"http://foo.onion/local", "http://a.onion/", "http://example.com/x"}
	got := AllLinks(doc, base)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("AllLinks = %v, want %v", got, want)
	}
}

func TestOnionLinksFilter(t *testing.T) {
	doc := `<a href="/local">l</a>
<a href="http://a.onion/">a</a>
<a href="http://example.com/x">ext</a>`
	base, _ := url.Parse("http://foo.onion/")
	want := []string{"http://foo.onion/local", "http://a.onion/"}
	got := OnionLinks(doc, base)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("OnionLinks = %v, want %v", got, want)
	}
}

func TestTitle(t *testing.T) {
	cases := []struct {
		doc  string
		want string
	}{
		{"<title>  Hello\n\tWorld  </title>", "Hello World"},
		{"<TITLE>Up &amp; Away</TITLE>", "Up & Away"},
		{"<head><title data-x=\"1\">Deep</title></head>", "Deep"},
		{"<html><body>no title</body></html>", ""},
	}
	for _, tc := range cases {
		if got := Title(tc.doc); got != tc.want {
			t.Fatalf("Title(%q) = %q, want %q", tc.doc, got, tc.want)
		}
	}
}
