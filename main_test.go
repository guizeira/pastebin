package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func withTempDataDir(t *testing.T) {
	t.Helper()
	old := dataDir
	dataDir = t.TempDir()
	t.Cleanup(func() { dataDir = old })
}

func TestBaseURL(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Host = "paste.example.com"
	r.Header.Set("X-Forwarded-Proto", "https")
	if got := baseURL(r); got != "https://paste.example.com" {
		t.Fatalf("got %q", got)
	}

	r.Header.Set("X-Forwarded-Host", "evil.com/<script>")
	if got := baseURL(r); got != "https://localhost" {
		t.Fatalf("malformed host should be rejected, got %q", got)
	}
}

func TestCreateAndFetchPaste(t *testing.T) {
	withTempDataDir(t)
	h := newMux()

	req := httptest.NewRequest(http.MethodPost, "/paste?lang=py", strings.NewReader("print(1)\n"))
	req.Host = "paste.example.com"
	req.Header.Set("X-Forwarded-Proto", "https")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("create: status %d body %q", rec.Code, rec.Body.String())
	}
	link := rec.Body.String()
	if !strings.HasPrefix(link, "https://paste.example.com/") || !validPasteID(link[strings.LastIndex(link, "/")+1:]) {
		t.Fatalf("unexpected link %q", link)
	}
	id := strings.TrimPrefix(link, "https://paste.example.com/")

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/"+id+"/raw", nil))
	if rec.Code != http.StatusOK || rec.Body.String() != "print(1)\n" {
		t.Fatalf("raw: status %d body %q", rec.Code, rec.Body.String())
	}
}

func TestRejectsEmptyAndOversize(t *testing.T) {
	withTempDataDir(t)
	h := newMux()

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/paste", strings.NewReader("")))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("empty: status %d", rec.Code)
	}

	big := strings.NewReader(strings.Repeat("a", maxPasteBytes+1))
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/paste", big))
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversize: status %d", rec.Code)
	}

	entries, _ := os.ReadDir(dataDir)
	if len(entries) != 0 {
		t.Fatalf("failed uploads must not leave files, found %d", len(entries))
	}
}

func TestInvalidIDIsNotFound(t *testing.T) {
	withTempDataDir(t)
	h := newMux()
	for _, p := range []string{"/../main.go", "/abc", "/ZZZZZZZZZZZZZZZZ/raw", "/.upload-123"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, p, nil))
		if rec.Code != http.StatusNotFound && rec.Code/100 != 3 { // 3xx = mux path cleaning
			t.Fatalf("%s: status %d", p, rec.Code)
		}
	}
}

func TestSecurityHeadersOnEveryResponse(t *testing.T) {
	withTempDataDir(t)
	h := newMux()
	for _, path := range []string{"/", "/healthz", "/static/style.css", "/naoexiste"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		for _, name := range []string{"Permissions-Policy", "Content-Security-Policy", "X-Content-Type-Options", "Referrer-Policy"} {
			if rec.Header().Get(name) == "" {
				t.Errorf("%s: missing %s (status %d)", path, name, rec.Code)
			}
		}
	}
}
