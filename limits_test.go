package main

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"
)

func TestClientIP(t *testing.T) {
	cases := []struct{ name, remote, xff, want string }{
		{"direct", "203.0.113.9:1234", "", "203.0.113.9"},
		{"direct client cannot spoof", "203.0.113.9:1234", "1.1.1.1", "203.0.113.9"},
		{"cloudflare and local proxy", "172.25.0.2:80", "203.0.113.9, 104.22.1.1", "203.0.113.9"},
		{"spoofed entry through cloudflare", "172.25.0.2:80", "1.1.1.1, 203.0.113.9, 104.22.1.1", "203.0.113.9"},
		{"local proxy only", "172.25.0.2:80", "203.0.113.9", "203.0.113.9"},
		{"garbage", "172.25.0.2:80", "nonsense, 104.22.1.1", "104.22.1.1"},
		{"ipv6", "172.25.0.2:80", "2001:db8::1, 2606:4700::1", "2001:db8::1"},
	}
	for _, c := range cases {
		r := httptest.NewRequest(http.MethodPost, "/paste", nil)
		r.RemoteAddr = c.remote
		if c.xff != "" {
			r.Header.Set("X-Forwarded-For", c.xff)
		}
		if got := clientIP(r).String(); got != c.want {
			t.Errorf("%s: got %s want %s", c.name, got, c.want)
		}
	}
}

func TestRateLimiter(t *testing.T) {
	l := newRateLimiter(10)
	now := time.Now()
	a, b := netip.MustParseAddr("203.0.113.1"), netip.MustParseAddr("203.0.113.2")
	for i := range 10 {
		if ok, _ := l.allow(a, now); !ok {
			t.Fatalf("request %d refused", i+1)
		}
	}
	ok, wait := l.allow(a, now)
	if ok || wait <= 0 || wait > 7*time.Second {
		t.Fatalf("11th request: ok=%v wait=%v", ok, wait)
	}
	if ok, _ := l.allow(b, now); !ok {
		t.Fatal("other clients must not be affected")
	}
	if ok, _ := l.allow(a, now.Add(7*time.Second)); !ok {
		t.Fatal("should recover after waiting")
	}
	l.allow(b, now.Add(5*time.Minute))
	if len(l.clients) != 1 {
		t.Fatalf("idle clients kept: %d", len(l.clients))
	}

	x, y := netip.MustParseAddr("2001:db8::1"), netip.MustParseAddr("2001:db8::2")
	l = newRateLimiter(1)
	l.allow(x, now)
	if ok, _ := l.allow(y, now); ok {
		t.Fatal("addresses of the same /64 must share the limit")
	}
}

func TestCreateIsRateLimited(t *testing.T) {
	withTempDataDir(t)
	h := newMux()
	post := func(ip string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "/paste", strings.NewReader("x"))
		r.RemoteAddr = "172.25.0.2:80"
		r.Header.Set("X-Forwarded-For", ip+", 104.22.1.1")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)
		return rec
	}
	for i := range createPerMinute {
		if rec := post("203.0.113.1"); rec.Code != http.StatusOK {
			t.Fatalf("paste %d: status %d", i+1, rec.Code)
		}
	}
	rec := post("203.0.113.1")
	if rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") == "" {
		t.Fatalf("status %d, headers %v", rec.Code, rec.Header())
	}
	if rec := post("203.0.113.2"); rec.Code != http.StatusOK {
		t.Fatalf("other client: status %d", rec.Code)
	}
}

func TestStorageLimit(t *testing.T) {
	withTempDataDir(t)
	old := quota
	t.Cleanup(func() { quota = old })
	quota = &storageQuota{max: 2 * (diskBlock + pasteOverhead)}
	h := newMux()

	id := create(t, h, "1d")
	create(t, h, "1d")
	post := func() int {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/paste", strings.NewReader("x")))
		return rec.Code
	}
	if code := post(); code != http.StatusInsufficientStorage {
		t.Fatalf("full: status %d", code)
	}
	if n := fileCount(t); n != 6 {
		t.Fatalf("a refused paste left files: %d", n)
	}
	if rec := do(h, http.MethodGet, "/"+id, curlUA); rec.Code != http.StatusOK {
		t.Fatalf("existing paste: status %d", rec.Code)
	}

	if err := removePaste(id); err != nil {
		t.Fatal(err)
	}
	quota.lastScan = time.Time{}
	if code := post(); code != http.StatusOK {
		t.Fatalf("after freeing space: status %d", code)
	}
}
