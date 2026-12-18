package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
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
	},
	"pt": {
		http.StatusBadRequest:            "Paste vazio",
		http.StatusRequestEntityTooLarge: "Paste muito grande (máx. 10 MB)",
		http.StatusInternalServerError:   "Erro interno do servidor",
		http.StatusNotFound:              "Paste não encontrado ou expirado",
	},
}

var tplFuncs = template.FuncMap{
	"asset": func(path string) string { return path + "?v=" + assetVersion },
}

const (
	tplIndexName = "index.html"
	tplViewName  = "view.html"
)

var tplIndex = template.Must(
	template.New(tplIndexName).Funcs(tplFuncs).ParseFiles(filepath.Join(tplDir, tplIndexName)),
)
var tplView = template.Must(
	template.New(tplViewName).Funcs(tplFuncs).ParseFiles(filepath.Join(tplDir, tplViewName)),
)

// pageData carries values shared by every page.
type pageData struct {
	BaseURL string
	Host    string
}

func newPageData(r *http.Request) pageData {
	base := baseURL(r)
	host := base
	if i := strings.Index(host, "://"); i >= 0 {
		host = host[i+3:]
	}
	return pageData{BaseURL: base, Host: host}
}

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

func pasteHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxPasteBytes)

	lang := normalizeLang(r.URL.Query().Get("lang"))
	if hdr := r.Header.Get("X-Paste-Lang"); hdr != "" {
		lang = normalizeLang(hdr)
	}

	id, err := savePaste(r.Body)
	if err != nil {
		var tooLarge *http.MaxBytesError
		switch {
		case errors.As(err, &tooLarge):
			httpError(w, r, http.StatusRequestEntityTooLarge, "Paste too large")
		case errors.Is(err, errEmptyPaste):
			httpError(w, r, http.StatusBadRequest, "Empty paste")
		default:
			log.Printf("save paste: %v", err)
			httpError(w, r, http.StatusInternalServerError, "Internal server error")
		}
		return
	}

	if err := savePasteLang(id, lang); err != nil {
		log.Printf("save lang for %s: %v", id, err)
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = io.WriteString(w, pasteURL(baseURL(r), id, lang))
}

var errEmptyPaste = errors.New("empty paste")

// savePaste writes the body to a temp file and only moves it into place once
// it is complete, so failed or oversized uploads never leave partial pastes.
func savePaste(body io.Reader) (string, error) {
	tmp, err := os.CreateTemp(dataDir, ".upload-*")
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
	if err := os.Chmod(tmpName, 0o644); err != nil {
		return "", err
	}

	for range 5 {
		id, err := randomID()
		if err != nil {
			return "", err
		}
		final := filepath.Join(dataDir, id+".txt")
		if _, err := os.Stat(final); err == nil {
			continue // extremely unlikely collision
		}
		if err := os.Rename(tmpName, final); err != nil {
			return "", err
		}
		return id, nil
	}
	return "", errors.New("could not allocate paste id")
}

// ---------------- GET PASTE / VIEW ----------------

func getPaste(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/")

	if path == "" {
		renderHTML(w, r, tplIndex, tplIndexName, newPageData(r))
		return
	}

	// "/id/raw" or a terminal client (cURL/Wget) gets the raw text.
	isRaw := strings.HasSuffix(path, "/raw")
	userAgent := strings.ToLower(r.UserAgent())
	isTerminal := strings.Contains(userAgent, "curl") || strings.Contains(userAgent, "wget")

	id := strings.TrimSuffix(path, "/raw")
	if !validPasteID(id) {
		httpError(w, r, http.StatusNotFound, "Paste not found or expired")
		return
	}
	file := filepath.Join(dataDir, id+".txt")

	if isRaw || isTerminal {
		f, err := os.Open(file)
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

	contentBytes, err := os.ReadFile(file)
	if err != nil {
		pasteOpenError(w, r, err)
		return
	}

	content := string(contentBytes)
	lang := resolveLang(r.URL.Query().Get("lang"), loadPasteLang(id), content)

	view := struct {
		pageData
		ID          string
		Content     string
		ContentHTML template.HTML
		HasANSI     bool
		Lang        string
		Langs       []string
	}{
		pageData: newPageData(r),
		ID:       id,
		Content:  content,
		Lang:     lang,
		Langs:    []string{"bash", "sql", "python"},
	}

	// Colored terminal output is independent of the syntax highlighter choice.
	if hasANSI(content) {
		view.HasANSI = true
		view.ContentHTML = template.HTML(ansiToHTML(content))
	}

	renderHTML(w, r, tplView, tplViewName, view)
}

func pasteOpenError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, os.ErrNotExist) {
		httpError(w, r, http.StatusNotFound, "Paste not found or expired")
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
	mux.HandleFunc("/paste", pasteHandler)
	mux.HandleFunc("/healthz", healthHandler)
	mux.Handle("/static/", staticHandler())
	return securityHeaders(mux)
}

func main() {
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		log.Fatalf("create data dir %s: %v", dataDir, err)
	}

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
