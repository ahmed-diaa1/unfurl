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

func TestParseURLWithoutScheme(t *testing.T) {
	cases := []string{
		"example.com/path",
		"example.com:8080/path",
		"example.com:8080",
		"localhost:9000/api",
	}
	for _, raw := range cases {
		u, err := parseURL(raw)
		if err != nil {
			t.Fatalf("parseURL(%q): %v", raw, err)
		}
		if u.Host == "" {
			t.Errorf("parseURL(%q) gave no host: %+v", raw, u)
		}
	}
}

func TestParseURLKeepsRealSchemes(t *testing.T) {
	u, err := parseURL("https://example.com:8443/x")
	if err != nil {
		t.Fatalf("parseURL: %v", err)
	}
	if u.Scheme != "https" || u.Host != "example.com:8443" {
		t.Errorf("got %s %s", u.Scheme, u.Host)
	}
}

func TestParseURLLowercasesHost(t *testing.T) {
	u, err := parseURL("HTTP://Example.COM/Path")
	if err != nil {
		t.Fatalf("parseURL: %v", err)
	}
	if u.Host != "example.com" {
		t.Errorf("host = %q, want example.com", u.Host)
	}
	if u.Path != "/Path" {
		t.Errorf("path = %q, the path should keep its case", u.Path)
	}
}
