package main

import (
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

// accessLogPath names the file where one line is appended per request. Empty
// turns access logging off.
var accessLogPath = envOr("ACCESS_LOG", "")

// accessLogger is set by initAccessLog when a path is configured. A nil
// logger means access logging is off and the middleware is a no-op.
var accessLogger *log.Logger

func initAccessLog() {
	if accessLogPath == "" {
		return
	}
	f, err := os.OpenFile(accessLogPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o640)
	if err != nil {
		log.Fatalf("open access log %s: %v", accessLogPath, err)
	}
	accessLogger = log.New(f, "", 0)
}

// accessLog writes one logfmt line per request to the access log. Paste IDs,
// links and tokens are kept out on purpose: see rule 7 in AGENTS.md.
func accessLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if accessLogger == nil {
			next.ServeHTTP(w, r)
			return
		}
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)

		action := classifyAction(r)
		// Static assets and health checks would drown out the useful lines.
		if action == "static" || action == "health" {
			return
		}
		accessLogger.Printf(
			"ts=%s ip=%s method=%s action=%s status=%d bytes=%d took_ms=%d ua=%s",
			start.UTC().Format(time.RFC3339),
			clientIP(r).String(),
			r.Method,
			action,
			rec.status,
			rec.bytes,
			time.Since(start).Milliseconds(),
			logfmtValue(r.Header.Get("User-Agent")),
		)
	})
}

// statusRecorder wraps http.ResponseWriter so the middleware can read the
// final status code and the number of bytes written to the response body.
type statusRecorder struct {
	http.ResponseWriter
	status      int
	bytes       int64
	wroteHeader bool
}

func (r *statusRecorder) WriteHeader(code int) {
	if !r.wroteHeader {
		r.status = code
		r.wroteHeader = true
	}
	r.ResponseWriter.WriteHeader(code)
}

func (r *statusRecorder) Write(b []byte) (int, error) {
	r.wroteHeader = true
	n, err := r.ResponseWriter.Write(b)
	r.bytes += int64(n)
	return n, err
}

// classifyAction maps a request to a short label, without exposing paste IDs.
func classifyAction(r *http.Request) string {
	p := strings.TrimPrefix(r.URL.Path, "/")
	switch {
	case p == "":
		return "home"
	case p == "paste":
		if r.Method == http.MethodPost {
			return "create"
		}
		return "other"
	case p == "healthz":
		return "health"
	case strings.HasPrefix(p, "static/"):
		return "static"
	}
	id := strings.TrimSuffix(p, "/raw")
	if validPasteID(id) {
		switch r.Method {
		case http.MethodDelete:
			return "delete"
		case http.MethodPost:
			return "burn"
		case http.MethodHead:
			return "head"
		case http.MethodGet:
			return "view"
		}
	}
	return "other"
}

// logfmtValue quotes a value for a logfmt line. It also strips line breaks so
// a User-Agent that contains them cannot inject fake log entries.
func logfmtValue(v string) string {
	v = strings.ReplaceAll(v, "\n", " ")
	v = strings.ReplaceAll(v, "\r", " ")
	if v == "" {
		return `""`
	}
	if strings.ContainsAny(v, ` "=\`) {
		v = strings.ReplaceAll(v, `\`, `\\`)
		v = strings.ReplaceAll(v, `"`, `\"`)
		return `"` + v + `"`
	}
	return v
}
