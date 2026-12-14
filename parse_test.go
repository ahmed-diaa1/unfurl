package main

import "testing"

func TestParseURLTrimsWhitespace(t *testing.T) {
	for _, raw := range []string{" example.com/path", "example.com/path ", "\texample.com/path\t"} {
		u, err := parseURL(raw)
		if err != nil {
			t.Fatalf("parseURL(%q): %v", raw, err)
		}
		if u.Host != "example.com" {
			t.Errorf("parseURL(%q) host = %q, want example.com", raw, u.Host)
		}
		if u.Path != "/path" {
			t.Errorf("parseURL(%q) path = %q, want /path", raw, u.Path)
		}
	}
}
