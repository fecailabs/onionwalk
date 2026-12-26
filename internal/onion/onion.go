package onion

import (
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strings"
)

var hrefPattern = regexp.MustCompile(`(?i)<a\b[^>]*?\shref\s*=\s*(?:"([^"]*)"|'([^']*)')`)
var titlePattern = regexp.MustCompile(`(?is)<title[^>]*>\s*(.*?)\s*</title>`)

func IsOnionHost(host string) bool {
	host = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(host), "."))
	return strings.HasSuffix(host, ".onion") && len(host) > len(".onion")
}

func ParseURL(raw string) (*url.URL, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, fmt.Errorf("invalid onion URL: empty address")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("invalid onion URL %q: %v", raw, err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, fmt.Errorf("invalid onion URL %q: scheme must be http or https", raw)
	}
	if u.Host == "" {
		return nil, fmt.Errorf("invalid onion URL %q: missing host", raw)
	}
	u.Host = strings.ToLower(u.Host)
	if !IsOnionHost(u.Hostname()) {
		return nil, fmt.Errorf("invalid onion URL %q: host is not a .onion address", raw)
	}
	return u, nil
}

func BaseURL(raw string) (*url.URL, error) {
	raw = strings.TrimSpace(raw)
	u, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("invalid base URL %q: %v", raw, err)
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, fmt.Errorf("invalid base URL %q: absolute http address required", raw)
	}
	return u, nil
}

func Hrefs(doc string) []string {
	matches := hrefPattern.FindAllStringSubmatch(doc, -1)
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		value := m[1]
		if value == "" {
			value = m[2]
		}
		out = append(out, value)
	}
	return out
}

func Resolve(base *url.URL, raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	lower := strings.ToLower(trimmed)
	for _, blocked := range []string{"#", "javascript:", "mailto:", "tel:", "data:"} {
		if strings.HasPrefix(lower, blocked) {
			return ""
		}
	}
	ref, err := url.Parse(trimmed)
	if err != nil {
		return ""
	}
	if ref.IsAbs() {
		return finalize(ref)
	}
	if base != nil {
		return finalize(base.ResolveReference(ref))
	}
	if ref.Scheme == "" && ref.Host == "" {
		ref.Fragment = ""
		ref.RawFragment = ""
		return ref.String()
	}
	return ""
}

func finalize(u *url.URL) string {
	if u.Scheme != "http" && u.Scheme != "https" {
		return ""
	}
	u.Fragment = ""
	u.RawFragment = ""
	return u.String()
}

func AllLinks(doc string, base *url.URL) []string {
	seen := make(map[string]bool)
	var out []string
	for _, raw := range Hrefs(doc) {
		resolved := Resolve(base, raw)
		if resolved == "" || seen[resolved] {
			continue
		}
		seen[resolved] = true
		out = append(out, resolved)
	}
	return out
}

func OnionLinks(doc string, base *url.URL) []string {
	var out []string
	for _, link := range AllLinks(doc, base) {
		u, err := url.Parse(link)
		if err != nil || !IsOnionHost(u.Hostname()) {
			continue
		}
		out = append(out, link)
	}
	return out
}

func Title(doc string) string {
	m := titlePattern.FindStringSubmatch(doc)
	if m == nil {
		return ""
	}
	return strings.Join(strings.Fields(html.UnescapeString(m[1])), " ")
}
