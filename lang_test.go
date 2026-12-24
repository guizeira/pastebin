package main

import (
	"os"
	"testing"
)

func TestNormalizeLang(t *testing.T) {
	cases := map[string]string{
		"bash":    "bash",
		"SH":      "bash",
		"python":  "python",
		"py":      "python",
		"sql":     "sql",
		"mysql":   "sql",
		"yml":     "yaml",
		"log":     "text",
		"unknown": "bash",
		"":        "bash",
	}
	for in, want := range cases {
		if got := normalizeLang(in); got != want {
			t.Fatalf("normalizeLang(%q)=%q want %q", in, got, want)
		}
	}
}

func TestResolveLang(t *testing.T) {
	if got := resolveLang("python", "bash", "print(1)"); got != "python" {
		t.Fatalf("query should win, got %q", got)
	}
	if got := resolveLang("", "sql", "select 1"); got != "sql" {
		t.Fatalf("stored should win, got %q", got)
	}
	if got := resolveLang("", "", "\x1b[31mred\x1b[0m"); got != "bash" {
		t.Fatalf("ANSI content should default bash, got %q", got)
	}
}

func TestPasteURL(t *testing.T) {
	want := "https://paste.gfonseca.online/abc123"
	if got := pasteURL("https://paste.gfonseca.online", "abc123"); got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestEveryLangHasGrammar(t *testing.T) {
	builtIn := map[string]bool{"text": true, "html": true, "javascript": true}
	for _, l := range langs {
		if builtIn[l.ID] {
			continue
		}
		if _, err := os.Stat("static/prism-" + l.ID + ".min.js"); err != nil {
			t.Errorf("%s: %v", l.ID, err)
		}
	}
}
