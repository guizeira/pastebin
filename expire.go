package main

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	day = 24 * time.Hour

	defaultExpire = "7d"

	// burnMaxAge bounds how long a never-opened burn-after-reading paste lives.
	burnMaxAge = 15 * day

	sweepInterval = 10 * time.Minute

	uploadPrefix = ".upload-"
	burnPrefix   = ".burn-"
)

// pasteMeta is stored next to each paste. Pastes created before expiration
// existed have no metadata file and never expire.
type pasteMeta struct {
	ExpiresAt time.Time `json:"expires_at"`
	Burn      bool      `json:"burn,omitempty"`

	// DeleteHash is the SHA-256 of the token that lets the author delete the
	// paste early. The token itself is only ever sent to the author.
	DeleteHash string `json:"delete_hash,omitempty"`
}

func (m pasteMeta) expired(now time.Time) bool {
	return !m.ExpiresAt.IsZero() && !now.Before(m.ExpiresAt)
}

// parseExpire turns the "expire" option into metadata. Unknown values are
// rejected so a typo never yields a paste that outlives what was asked for.
func parseExpire(v string, now time.Time) (pasteMeta, bool) {
	v = strings.ToLower(strings.TrimSpace(v))
	if v == "" {
		v = defaultExpire
	}
	now = now.UTC().Truncate(time.Second)
	switch v {
	case "1", "1d":
		return pasteMeta{ExpiresAt: now.Add(day)}, true
	case "7", "7d":
		return pasteMeta{ExpiresAt: now.Add(7 * day)}, true
	case "15", "15d":
		return pasteMeta{ExpiresAt: now.Add(15 * day)}, true
	case "burn":
		return pasteMeta{ExpiresAt: now.Add(burnMaxAge), Burn: true}, true
	}
	return pasteMeta{}, false
}

func pasteFilePath(id string) string { return filepath.Join(dataDir, id+".txt") }
func metaFilePath(id string) string  { return filepath.Join(dataDir, id+".meta") }

func saveMeta(id string, m pasteMeta) error {
	b, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return os.WriteFile(metaFilePath(id), b, 0o644)
}

// loadMeta returns zero metadata for legacy pastes. Any other failure is an
// error: serving a paste whose limits are unknown could leak it.
func loadMeta(id string) (pasteMeta, error) {
	var m pasteMeta
	b, err := os.ReadFile(metaFilePath(id))
	if errors.Is(err, fs.ErrNotExist) {
		return m, nil
	}
	if err != nil {
		return m, err
	}
	return m, json.Unmarshal(b, &m)
}

// removePaste deletes the content before the metadata, so a paste is never
// readable without the limits that apply to it.
func removePaste(id string) error {
	if err := os.Remove(pasteFilePath(id)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	_ = os.Remove(langFilePath(id))
	_ = os.Remove(metaFilePath(id))
	return nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func (m pasteMeta) canDelete(token string) bool {
	return m.DeleteHash != "" && token != "" &&
		subtle.ConstantTimeCompare([]byte(hashToken(token)), []byte(m.DeleteHash)) == 1
}

// burnPaste returns the content and destroys it. The rename is atomic, so of
// several simultaneous readers exactly one succeeds; the others get ErrNotExist.
func burnPaste(id string) ([]byte, error) {
	claimed := filepath.Join(dataDir, burnPrefix+id)
	if err := os.Rename(pasteFilePath(id), claimed); err != nil {
		return nil, err
	}
	content, err := os.ReadFile(claimed)
	if rerr := os.Remove(claimed); err == nil {
		err = rerr
	}
	_ = removePaste(id)
	return content, err
}

// removeLeftovers deletes files from uploads or burns interrupted by a crash.
// It must only run at startup, when no request can be using them.
func removeLeftovers() {
	for _, prefix := range []string{uploadPrefix, burnPrefix} {
		files, _ := filepath.Glob(filepath.Join(dataDir, prefix+"*"))
		for _, f := range files {
			if err := os.Remove(f); err != nil {
				log.Printf("remove leftover: %v", err)
			}
		}
	}
}

// sweep removes expired pastes.
func sweep(now time.Time) {
	entries, err := os.ReadDir(dataDir)
	if err != nil {
		log.Printf("sweep: %v", err)
		return
	}
	removed := 0
	for _, e := range entries {
		id, ok := strings.CutSuffix(e.Name(), ".meta")
		if !ok || !validPasteID(id) {
			continue
		}
		m, err := loadMeta(id)
		if err != nil {
			log.Printf("sweep: read metadata: %v", err)
			continue
		}
		if !m.expired(now) {
			continue
		}
		if err := removePaste(id); err != nil {
			log.Printf("sweep: remove paste: %v", err)
			continue
		}
		removed++
	}
	if removed > 0 {
		log.Printf("sweep: removed %d expired paste(s)", removed)
	}
}

func sweepLoop() {
	for {
		sweep(time.Now())
		quota.rescan()
		time.Sleep(sweepInterval)
	}
}
