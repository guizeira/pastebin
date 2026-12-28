package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestClassifyAction(t *testing.T) {
	cases := []struct {
		method, path, want string
	}{
		{"GET", "/", "home"},
		{"POST", "/paste", "create"},
		{"GET", "/paste", "other"},
		{"GET", "/healthz", "health"},
		{"GET", "/static/style.css", "static"},
		{"GET", "/aa95331f8061023c", "view"},
		{"HEAD", "/aa95331f8061023c", "head"},
		{"POST", "/aa95331f8061023c", "burn"},
		{"DELETE", "/aa95331f8061023c", "delete"},
		{"GET", "/aa95331f8061023c/raw", "view"},
		{"GET", "/not-a-paste-id", "other"},
	}
	for _, c := range cases {
		r := httptest.NewRequest(c.method, c.path, nil)
		if got := classifyAction(r); got != c.want {
			t.Errorf("classifyAction(%s %s) = %q, want %q", c.method, c.path, got, c.want)
		}
	}
}

func TestLogfmtValue(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"", `""`},
		{"curl/8.4.0", "curl/8.4.0"},
		{"Mozilla/5.0 (X11)", `"Mozilla/5.0 (X11)"`},
		{`has"quote`, `"has\"quote"`},
		{"line\nbreak", `"line break"`},
		{`a\b`, `"a\\b"`},
	}
	for _, c := range cases {
		if got := logfmtValue(c.in); got != c.want {
			t.Errorf("logfmtValue(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// Paste IDs must never reach the access log. classifyAction is the only path
// that sees them, and it must return a label that does not contain the ID.
func TestClassifyActionDoesNotLeakPasteID(t *testing.T) {
	const id = "aa95331f8061023c"
	for _, method := range []string{"GET", "HEAD", "POST", "DELETE"} {
		for _, suffix := range []string{"", "/raw"} {
			r := httptest.NewRequest(method, "/"+id+suffix, nil)
			if got := classifyAction(r); strings.Contains(got, id) {
				t.Errorf("classifyAction(%s /%s%s) = %q leaks the paste ID", method, id, suffix, got)
			}
		}
	}
}
