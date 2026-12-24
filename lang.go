package main

import (
	"os"
	"path/filepath"
	"strings"
)

const defaultLang = "bash"

type langOption struct {
	ID, Label, Ext string
}

// langs lists the available formats. Except for text, html and javascript
// (built into prism.js), each ID needs a static/prism-<id>.min.js file.
var langs = []langOption{
	{"text", "Plain text", "txt"},
	{"bash", "Bash", "sh"},
	{"diff", "Diff", "diff"},
	{"docker", "Dockerfile", "dockerfile"},
	{"go", "Go", "go"},
	{"html", "HTML / XML", "html"},
	{"ini", "INI", "ini"},
	{"javascript", "JavaScript", "js"},
	{"json", "JSON", "json"},
	{"nginx", "Nginx", "conf"},
	{"php", "PHP", "php"},
	{"python", "Python", "py"},
	{"sql", "SQL", "sql"},
	{"yaml", "YAML", "yaml"},
}

var supportedLangs = func() map[string]bool {
	m := make(map[string]bool, len(langs))
	for _, l := range langs {
		m[l.ID] = true
	}
	return m
}()

func normalizeLang(lang string) string {
	lang = strings.ToLower(strings.TrimSpace(lang))
	switch lang {
	case "py", "python3":
		lang = "python"
	case "sh", "shell", "zsh":
		lang = "bash"
	case "pgsql", "mysql", "mariadb":
		lang = "sql"
	case "txt", "plain", "log":
		lang = "text"
	case "yml":
		lang = "yaml"
	case "js":
		lang = "javascript"
	case "xml":
		lang = "html"
	case "dockerfile":
		lang = "docker"
	case "golang":
		lang = "go"
	}
	if supportedLangs[lang] {
		return lang
	}
	return defaultLang
}

func langFilePath(id string) string {
	return filepath.Join(dataDir, id+".lang")
}

func savePasteLang(id, lang string) error {
	lang = normalizeLang(lang)
	return os.WriteFile(langFilePath(id), []byte(lang+"\n"), 0644)
}

func loadPasteLang(id string) string {
	b, err := os.ReadFile(langFilePath(id))
	if err != nil {
		return ""
	}
	return normalizeLang(string(b))
}

func resolveLang(queryLang, storedLang, content string) string {
	if q := strings.TrimSpace(queryLang); q != "" {
		return normalizeLang(q)
	}
	if storedLang != "" {
		return normalizeLang(storedLang)
	}
	if hasANSI(content) {
		return "bash"
	}
	return defaultLang
}

func pasteURL(base, id string) string {
	return strings.TrimRight(base, "/") + "/" + id
}
