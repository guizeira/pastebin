package main

import (
	"log"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
)

const (
	staticDir    = "./static"
	tplDir       = "./templates"
	assetVersion = "20261224i"

	maxPasteBytes = 10 << 20 // 10 MB
)

var (
	// dataDir is where pastes live. Mount a volume here in production.
	dataDir = envOr("DATA_DIR", "./data")

	// listenAddr is the address the HTTP server binds to.
	listenAddr = envOr("LISTEN_ADDR", ":8080")

	// baseURLOverride, when set (e.g. https://paste.example.com), is used to
	// build share links. When empty the URL is derived from the request.
	baseURLOverride = strings.TrimRight(strings.TrimSpace(os.Getenv("BASE_URL")), "/")

	// createPerMinute limits how many pastes each client can create. 0 disables it.
	createPerMinute = envInt("RATE_LIMIT_PER_MINUTE", 10)

	// maxStorageMB limits the disk space of all pastes together. 0 disables it.
	maxStorageMB = envInt("MAX_STORAGE_MB", 2048)

	pasteIDPattern = regexp.MustCompile(`^[0-9a-f]{16}$`)
	hostPattern    = regexp.MustCompile(`^[A-Za-z0-9.-]+(:[0-9]{1,5})?$`)
)

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	v := envOr(key, "")
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		log.Fatalf("%s must be a whole number, 0 or more (got %q)", key, v)
	}
	return n
}

func validPasteID(id string) bool {
	return pasteIDPattern.MatchString(id)
}

// baseURL returns the public origin (scheme://host) used in share links.
func baseURL(r *http.Request) string {
	if baseURLOverride != "" {
		return baseURLOverride
	}

	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	if p := firstHeaderValue(r.Header.Get("X-Forwarded-Proto")); p == "https" || p == "http" {
		scheme = p
	}

	host := r.Host
	if h := firstHeaderValue(r.Header.Get("X-Forwarded-Host")); h != "" {
		host = h
	}
	if !hostPattern.MatchString(host) {
		host = "localhost"
	}

	return scheme + "://" + strings.ToLower(host)
}

func firstHeaderValue(v string) string {
	if i := strings.IndexByte(v, ','); i >= 0 {
		v = v[:i]
	}
	return strings.ToLower(strings.TrimSpace(v))
}
