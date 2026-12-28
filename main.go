package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"html/template"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

var errorMessages = map[string]map[int]string{
	"en": {
		http.StatusBadRequest:            "Empty paste",
		http.StatusRequestEntityTooLarge: "Paste too large (max 10 MB)",
		http.StatusInternalServerError:   "Internal server error",
		http.StatusNotFound:              "Paste not found or expired",
		http.StatusTooManyRequests:       "Too many pastes, wait a moment",
		http.StatusInsufficientStorage:   "Storage is full, try again later",
	},
	"pt": {
		http.StatusBadRequest:            "Paste vazio",
		http.StatusRequestEntityTooLarge: "Paste muito grande (máx. 10 MB)",
		http.StatusInternalServerError:   "Erro interno do servidor",
		http.StatusNotFound:              "Paste não encontrado ou expirado",
		http.StatusTooManyRequests:       "Muitos pastes seguidos, aguarde um pouco",
		http.StatusInsufficientStorage:   "Armazenamento cheio, tente mais tarde",
	},
}

var invalidExpire = map[string]string{
	"en": "Invalid expire value (use 1d, 7d, 15d or burn)",
	"pt": "Valor de expire inválido (use 1d, 7d, 15d ou burn)",
}

var tplFuncs = template.FuncMap{
	"asset": func(path string) string { return path + "?v=" + assetVersion },
}

const (
	tplIndexName = "index.html"
	tplViewName  = "view.html"

	tplNoticeName = "notice.html"
)

var (
	tplIndex  = parsePage(tplIndexName)
	tplView   = parsePage(tplViewName)
	tplNotice = parsePage(tplNoticeName)
)

func parsePage(name string) *template.Template {
	return template.Must(template.New(name).Funcs(tplFuncs).ParseFiles(
		filepath.Join(tplDir, "partials.html"),
		filepath.Join(tplDir, name),
	))
}

// pageData carries values shared by every page.
type pageData struct {
	Langs   []langOption
	BaseURL string
	Host    string
}

func newPageData(r *http.Request) pageData {
	base := baseURL(r)
	host := base
	if i := strings.Index(host, "://"); i >= 0 {
		host = host[i+3:]
	}
	return pageData{Langs: langs, BaseURL: base, Host: host}
}

const deleteTokenHeader = "X-Paste-Delete-Token"

func renderHTML(w http.ResponseWriter, r *http.Request, tpl *template.Template, name string, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tpl.ExecuteTemplate(w, name, data); err != nil {
		log.Printf("template render error [%s]: %v", name, err)
		httpError(w, r, http.StatusInternalServerError, "Internal server error")
	}
}

func randomID() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func localeFromRequest(r *http.Request) string {
	accept := strings.ToLower(r.Header.Get("Accept-Language"))
	if strings.HasPrefix(accept, "pt") {
		return "pt"
	}
	return "en"
}

func httpError(w http.ResponseWriter, r *http.Request, status int, fallback string) {
	msg := fallback
	if localized, ok := errorMessages[localeFromRequest(r)][status]; ok {
		msg = localized
	}
	http.Error(w, msg, status)
}

// ---------------- CREATE PASTE (POST) ----------------

// limitCreation rejects clients that create too many pastes, before their
// upload is read.
func limitCreation(limiter *rateLimiter, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			if ok, wait := limiter.allow(clientIP(r), time.Now()); !ok {
				w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(wait.Seconds()))))
				httpError(w, r, http.StatusTooManyRequests, "Too many pastes, wait a moment")
				return
			}
		}
		next(w, r)
	}
}

func pasteHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w, http.MethodPost)
		return
	}

	meta, ok := parseExpire(r.URL.Query().Get("expire"), time.Now())
	if !ok {
		http.Error(w, invalidExpire[localeFromRequest(r)], http.StatusBadRequest)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxPasteBytes)

	lang := normalizeLang(r.URL.Query().Get("lang"))
	if hdr := r.Header.Get("X-Paste-Lang"); hdr != "" {
		lang = normalizeLang(hdr)
	}

	token, err := randomID()
	if err != nil {
		log.Printf("delete token: %v", err)
		httpError(w, r, http.StatusInternalServerError, "Internal server error")
		return
	}
	meta.DeleteHash = hashToken(token)

	id, err := savePaste(r.Body, lang, meta)
	if err != nil {
		var tooLarge *http.MaxBytesError
		switch {
		case errors.As(err, &tooLarge):
			httpError(w, r, http.StatusRequestEntityTooLarge, "Paste too large")
		case errors.Is(err, errEmptyPaste):
			httpError(w, r, http.StatusBadRequest, "Empty paste")
		case errors.Is(err, errStorageFull):
			log.Printf("paste refused: storage limit of %d MB reached", maxStorageMB)
			httpError(w, r, http.StatusInsufficientStorage, "Storage is full, try again later")
		default:
			log.Printf("save paste: %v", err)
			httpError(w, r, http.StatusInternalServerError, "Internal server error")
		}
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Paste-Expires", meta.ExpiresAt.Format(time.RFC3339))
	w.Header().Set(deleteTokenHeader, token)
	_, _ = io.WriteString(w, pasteURL(baseURL(r), id))
}

var (
	errEmptyPaste  = errors.New("empty paste")
	errStorageFull = errors.New("storage full")
)

var quota = &storageQuota{max: int64(maxStorageMB) << 20}

// savePaste writes the body to a temp file and only moves it into place once
// it is complete, so failed or oversized uploads never leave partial pastes.
// Metadata is written first: the paste must never be readable without it.
func savePaste(body io.Reader, lang string, meta pasteMeta) (string, error) {
	tmp, err := os.CreateTemp(dataDir, uploadPrefix+"*")
	if err != nil {
		return "", err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName) // no-op after a successful rename

	n, err := io.Copy(tmp, body)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return "", err
	}
	if n == 0 {
		return "", errEmptyPaste
	}
	if !quota.reserve(n) {
		return "", errStorageFull
	}
	if err := os.Chmod(tmpName, 0o644); err != nil {
		return "", err
	}

	for range 5 {
		id, err := randomID()
		if err != nil {
			return "", err
		}
		final := pasteFilePath(id)
		if _, err := os.Stat(final); err == nil {
			continue // extremely unlikely collision
		}
		if err := saveMeta(id, meta); err != nil {
			_ = removePaste(id)
			return "", err
		}
		if err := savePasteLang(id, lang); err != nil {
			log.Printf("save lang: %v", err)
		}
		if err := os.Rename(tmpName, final); err != nil {
			_ = removePaste(id)
			return "", err
		}
		return id, nil
	}
	return "", errors.New("could not allocate paste id")
}

// ---------------- GET PASTE / VIEW ----------------

func methodNotAllowed(w http.ResponseWriter, allow string) {
	w.Header().Set("Allow", allow)
	http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
}

// wantsPlainText reports whether the client is a terminal (cURL/Wget).
func wantsPlainText(r *http.Request) bool {
	ua := strings.ToLower(r.UserAgent())
	return strings.Contains(ua, "curl") || strings.Contains(ua, "wget")
}

func getPaste(w http.ResponseWriter, r *http.Request) {
	isRead := r.Method == http.MethodGet || r.Method == http.MethodHead
	path := strings.TrimPrefix(r.URL.Path, "/")

	if path == "" {
		if !isRead {
			methodNotAllowed(w, "GET, HEAD")
			return
		}
		renderHTML(w, r, tplIndex, tplIndexName, newPageData(r))
		return
	}
	if !isRead && r.Method != http.MethodPost && r.Method != http.MethodDelete {
		methodNotAllowed(w, "GET, HEAD")
		return
	}

	// Pastes are private-by-link and may disappear: never cache or index them.
	// no-transform also stops Cloudflare from rewriting e-mail addresses.
	w.Header().Set("Cache-Control", "no-store, no-transform")
	w.Header().Set("X-Robots-Tag", "noindex, nofollow")

	id := strings.TrimSuffix(path, "/raw")
	if !validPasteID(id) {
		pasteNotFound(w, r)
		return
	}
	meta, err := loadMeta(id)
	if err != nil {
		pasteOpenError(w, r, err)
		return
	}
	if meta.expired(time.Now()) {
		if err := removePaste(id); err != nil {
			log.Printf("remove expired paste: %v", err)
		}
		pasteNotFound(w, r)
		return
	}

	if r.Method == http.MethodDelete {
		deletePaste(w, r, id, meta)
		return
	}
	if meta.Burn {
		getBurnPaste(w, r, id)
		return
	}
	if !isRead {
		// Reloading a burned paste re-sends the POST: say it is gone.
		if _, err := os.Stat(pasteFilePath(id)); err != nil {
			pasteOpenError(w, r, err)
			return
		}
		methodNotAllowed(w, "GET, HEAD")
		return
	}

	// "/id/raw" or a terminal client (cURL/Wget) gets the raw text.
	if strings.HasSuffix(path, "/raw") || wantsPlainText(r) {
		f, err := os.Open(pasteFilePath(id))
		if err != nil {
			pasteOpenError(w, r, err)
			return
		}
		defer f.Close()
		st, err := f.Stat()
		if err != nil {
			pasteOpenError(w, r, err)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		http.ServeContent(w, r, "", st.ModTime(), f)
		return
	}

	content, err := os.ReadFile(pasteFilePath(id))
	if err != nil {
		pasteOpenError(w, r, err)
		return
	}
	renderPaste(w, r, id, string(content), loadPasteLang(id), meta)
}

// deletePaste lets whoever holds the delete token remove a paste early.
func deletePaste(w http.ResponseWriter, r *http.Request, id string, meta pasteMeta) {
	if _, err := os.Stat(pasteFilePath(id)); err != nil {
		pasteOpenError(w, r, err)
		return
	}
	if !meta.canDelete(r.Header.Get(deleteTokenHeader)) {
		http.Error(w, http.StatusText(http.StatusForbidden), http.StatusForbidden)
		return
	}
	if err := removePaste(id); err != nil {
		log.Printf("delete paste: %v", err)
		httpError(w, r, http.StatusInternalServerError, "Internal server error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// getBurnPaste serves a burn-after-reading paste. Only a terminal GET or an
// explicit POST (the reveal button) consumes it: chat apps and scanners fetch
// links automatically and would otherwise destroy it before anyone reads it.
func getBurnPaste(w http.ResponseWriter, r *http.Request, id string) {
	terminalGet := r.Method == http.MethodGet && wantsPlainText(r)

	if r.Method != http.MethodPost && !terminalGet {
		if _, err := os.Stat(pasteFilePath(id)); err != nil {
			pasteOpenError(w, r, err)
			return
		}
		renderNotice(w, r, http.StatusOK, id, true)
		return
	}

	lang := loadPasteLang(id) // burning also removes the stored language
	content, err := burnPaste(id)
	if err != nil {
		pasteOpenError(w, r, err)
		return
	}
	if wantsPlainText(r) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write(content)
		return
	}
	renderPaste(w, r, id, string(content), lang, pasteMeta{Burn: true})
}

func renderPaste(w http.ResponseWriter, r *http.Request, id, content, storedLang string, meta pasteMeta) {
	view := struct {
		pageData
		ID          string
		Content     string
		ContentHTML template.HTML
		HasANSI     bool
		Lang        string
		Burned      bool
		ExpiresAt   string
	}{
		pageData: newPageData(r),
		ID:       id,
		Content:  content,
		Lang:     resolveLang(r.URL.Query().Get("lang"), storedLang, content),
		Burned:   meta.Burn,
	}
	if !meta.ExpiresAt.IsZero() {
		view.ExpiresAt = meta.ExpiresAt.Format(time.RFC3339)
	}

	// Colored terminal output is independent of the syntax highlighter choice.
	if hasANSI(content) {
		view.HasANSI = true
		view.ContentHTML = template.HTML(ansiToHTML(content))
	}

	renderHTML(w, r, tplView, tplViewName, view)
}

// renderNotice shows the burn confirmation (burn) or the "not found" page.
func renderNotice(w http.ResponseWriter, r *http.Request, status int, id string, burn bool) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	data := struct {
		pageData
		ID   string
		Lang string
		Burn bool
	}{newPageData(r), id, r.URL.Query().Get("lang"), burn}
	if err := tplNotice.ExecuteTemplate(w, tplNoticeName, data); err != nil {
		log.Printf("template render error [%s]: %v", tplNoticeName, err)
	}
}

func pasteNotFound(w http.ResponseWriter, r *http.Request) {
	if !wantsPlainText(r) && strings.Contains(r.Header.Get("Accept"), "text/html") {
		renderNotice(w, r, http.StatusNotFound, "", false)
		return
	}
	httpError(w, r, http.StatusNotFound, "Paste not found or expired")
}

func pasteOpenError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, os.ErrNotExist) {
		pasteNotFound(w, r)
		return
	}
	log.Printf("read paste: %v", err)
	httpError(w, r, http.StatusInternalServerError, "Internal server error")
}

// ---------------- STATIC ----------------

func staticHandler() http.Handler {
	fs := http.FileServer(http.Dir(staticDir))
	return http.StripPrefix("/static/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "" || strings.HasSuffix(r.URL.Path, "/") {
			http.NotFound(w, r) // no directory listings
			return
		}
		if strings.HasSuffix(r.URL.Path, ".css") {
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
		} else if strings.HasSuffix(r.URL.Path, ".js") {
			w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
		}
		w.Header().Set("Cache-Control", "public, max-age=3600")
		fs.ServeHTTP(w, r)
	}))
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("X-Frame-Options", "SAMEORIGIN")
		h.Set("Permissions-Policy", "accelerometer=(), browsing-topics=(), camera=(), geolocation=(), "+
			"gyroscope=(), magnetometer=(), microphone=(), payment=(), usb=()")
		// Inline styles are needed by the terminal color spans.
		h.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self' 'unsafe-inline'; "+
			"font-src 'self'; img-src 'self' data:; connect-src 'self'; form-action 'self'; "+
			"base-uri 'none'; frame-ancestors 'self'")
		next.ServeHTTP(w, r)
	})
}

func healthHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = io.WriteString(w, "ok\n")
}

func newMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", getPaste)
	mux.HandleFunc("/paste", limitCreation(newRateLimiter(createPerMinute), pasteHandler))
	mux.HandleFunc("/healthz", healthHandler)
	mux.Handle("/static/", staticHandler())
	return securityHeaders(accessLog(mux))
}

func main() {
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		log.Fatalf("create data dir %s: %v", dataDir, err)
	}

	initAccessLog()

	removeLeftovers()
	quota.rescan()
	go sweepLoop()

	srv := &http.Server{
		Addr:              listenAddr,
		Handler:           newMux(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       2 * time.Minute, // 10 MB uploads on slow links
		WriteTimeout:      2 * time.Minute,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    64 << 10,
	}

	go func() {
		log.Printf("pastebin listening on %s (data: %s, base url: %s)", listenAddr, dataDir, orAuto(baseURLOverride))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("listen: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}

func orAuto(s string) string {
	if s == "" {
		return "auto (from request)"
	}
	return s
}
