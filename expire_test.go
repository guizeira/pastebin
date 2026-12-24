package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const (
	browserUA = "Mozilla/5.0"
	curlUA    = "curl/8.0"
)

func do(h http.Handler, method, path, ua string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, nil)
	r.Header.Set("User-Agent", ua)
	if ua == browserUA {
		r.Header.Set("Accept", "text/html")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

func create(t *testing.T, h http.Handler, expire string) string {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/paste?lang=sql&expire="+expire, strings.NewReader("s3cret")))
	if rec.Code != http.StatusOK {
		t.Fatalf("create: %d %s", rec.Code, rec.Body)
	}
	link := strings.SplitN(rec.Body.String(), "?", 2)[0]
	return link[strings.LastIndex(link, "/")+1:]
}

func fileCount(t *testing.T) int {
	t.Helper()
	entries, err := os.ReadDir(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	return len(entries)
}

func TestParseExpire(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for in, days := range map[string]int{"": 7, "1": 1, "1d": 1, "7d": 7, "15D": 15, "burn": 15} {
		m, ok := parseExpire(in, now)
		if !ok || !m.ExpiresAt.Equal(now.AddDate(0, 0, days)) || m.Burn != (in == "burn") {
			t.Fatalf("%q: got %+v ok=%v", in, m, ok)
		}
	}
	for _, in := range []string{"0", "30d", "never", "brun"} {
		if _, ok := parseExpire(in, now); ok {
			t.Fatalf("%q should be rejected", in)
		}
	}
}

func TestInvalidExpireIsRejected(t *testing.T) {
	withTempDataDir(t)
	rec := httptest.NewRecorder()
	newMux().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/paste?expire=brun", strings.NewReader("x")))
	if rec.Code != http.StatusBadRequest || fileCount(t) != 0 {
		t.Fatalf("status %d, files %d", rec.Code, fileCount(t))
	}
}

func TestExpiredPasteIsGone(t *testing.T) {
	withTempDataDir(t)
	h := newMux()
	id := create(t, h, "1d")
	if rec := do(h, http.MethodGet, "/"+id+"/raw", browserUA); rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "no-store, no-transform" {
		t.Fatalf("fresh paste: %d %v", rec.Code, rec.Header())
	}
	if err := saveMeta(id, pasteMeta{ExpiresAt: time.Now().Add(-time.Second)}); err != nil {
		t.Fatal(err)
	}
	rec := do(h, http.MethodGet, "/"+id, browserUA)
	if rec.Code != http.StatusNotFound || strings.Contains(rec.Body.String(), "s3cret") {
		t.Fatalf("expired paste served: %d", rec.Code)
	}
	if n := fileCount(t); n != 0 {
		t.Fatalf("%d files left", n)
	}
}

func TestSweep(t *testing.T) {
	withTempDataDir(t)
	h := newMux()
	create(t, h, "1d")
	create(t, h, "burn")
	keep := create(t, h, "15d")
	legacy := "0123456789abcdef"
	if err := os.WriteFile(pasteFilePath(legacy), []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	sweep(time.Now().Add(2 * day))
	if n := fileCount(t); n != 7 { // 2 pastes x (txt, lang, meta) + legacy
		t.Fatalf("after 2 days: %d files", n)
	}
	if err := saveMeta(keep, pasteMeta{ExpiresAt: time.Now().Add(100 * day)}); err != nil {
		t.Fatal(err)
	}
	sweep(time.Now().Add(16 * day))
	for _, id := range []string{keep, legacy} {
		if rec := do(h, http.MethodGet, "/"+id, curlUA); rec.Code != http.StatusOK {
			t.Fatalf("%s should survive: %d", id, rec.Code)
		}
	}
	if n := fileCount(t); n != 4 {
		t.Fatalf("after 16 days: %d files", n)
	}
}

func TestRemoveLeftovers(t *testing.T) {
	withTempDataDir(t)
	for _, n := range []string{uploadPrefix + "1", burnPrefix + "2"} {
		if err := os.WriteFile(filepath.Join(dataDir, n), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	removeLeftovers()
	if n := fileCount(t); n != 0 {
		t.Fatalf("%d leftovers", n)
	}
}

func TestBurnSurvivesPreviewsAndBurnsOnReveal(t *testing.T) {
	withTempDataDir(t)
	h := newMux()
	id := create(t, h, "burn")

	for _, c := range [][3]string{
		{http.MethodGet, "/" + id, browserUA},
		{http.MethodGet, "/" + id + "/raw", browserUA},
		{http.MethodGet, "/" + id, "WhatsApp/2.0"},
		{http.MethodGet, "/" + id + "/raw", "Slackbot-LinkExpanding 1.0"},
		{http.MethodHead, "/" + id, curlUA},
	} {
		rec := do(h, c[0], c[1], c[2])
		if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), "s3cret") {
			t.Fatalf("%v: status %d or content leaked", c, rec.Code)
		}
	}

	rec := do(h, http.MethodPost, "/"+id, browserUA)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "s3cret") || !strings.Contains(rec.Body.String(), `data-syntax="sql"`) {
		t.Fatalf("reveal: %d", rec.Code)
	}
	if rec := do(h, http.MethodPost, "/"+id, browserUA); rec.Code != http.StatusNotFound {
		t.Fatalf("second reveal: %d", rec.Code)
	}
	if n := fileCount(t); n != 0 {
		t.Fatalf("%d files left", n)
	}
}

func TestBurnIsServedOnlyOnce(t *testing.T) {
	withTempDataDir(t)
	h := newMux()
	id := create(t, h, "burn")

	var served atomic.Int32
	var wg sync.WaitGroup
	for range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if body, _ := io.ReadAll(do(h, http.MethodGet, "/"+id+"/raw", curlUA).Body); string(body) == "s3cret" {
				served.Add(1)
			}
		}()
	}
	wg.Wait()
	if n := served.Load(); n != 1 {
		t.Fatalf("served %d times", n)
	}
}

func TestPostOnRegularPasteNotAllowed(t *testing.T) {
	withTempDataDir(t)
	h := newMux()
	if rec := do(h, http.MethodPost, "/"+create(t, h, "7d"), browserUA); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status %d", rec.Code)
	}
}

func TestDeleteNeedsToken(t *testing.T) {
	withTempDataDir(t)
	h := newMux()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/paste?expire=burn", strings.NewReader("x")))
	link, token := rec.Body.String(), rec.Header().Get(deleteTokenHeader)
	path := link[strings.LastIndex(link, "/"):]

	del := func(tok string) int {
		r := httptest.NewRequest(http.MethodDelete, path, nil)
		r.Header.Set(deleteTokenHeader, tok)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)
		return rec.Code
	}
	for _, bad := range []string{"", "wrong"} {
		if code := del(bad); code != http.StatusForbidden {
			t.Fatalf("token %q: status %d", bad, code)
		}
	}
	if code := del(token); code != http.StatusNoContent || fileCount(t) != 0 {
		t.Fatalf("delete: status %d, %d files left", code, fileCount(t))
	}
	if code := del(token); code != http.StatusNotFound {
		t.Fatalf("second delete: status %d", code)
	}
}

func TestLegacyPasteCannotBeDeleted(t *testing.T) {
	withTempDataDir(t)
	id := "0123456789abcdef"
	if err := os.WriteFile(pasteFilePath(id), []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if rec := do(newMux(), http.MethodDelete, "/"+id, browserUA); rec.Code != http.StatusForbidden {
		t.Fatalf("status %d", rec.Code)
	}
}
