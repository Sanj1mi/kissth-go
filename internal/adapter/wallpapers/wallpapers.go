// Package wallpapers maps Caelestia's image cache names to wallpaper files.
package wallpapers

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type entry struct {
	hash  string
	size  int64
	mtime time.Time
}

// Library indexes wallpapers by the sha256 of their content, the same key
// Caelestia uses in its image cache. Files are re-hashed only when their
// size or modification time change.
type Library struct {
	Dir     string // searched recursively
	PathTxt string // file holding the confirmed wallpaper

	mu     sync.Mutex
	files  map[string]entry // by path
	byHash map[string]string
}

func (l *Library) Resolve(hash string) (string, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if p, ok := l.byHash[hash]; ok {
		return p, true
	}
	l.scan() // a miss usually means a new wallpaper
	p, ok := l.byHash[hash]
	return p, ok
}

func (l *Library) Hash(path string) (string, error) { return hashFile(path) }

func (l *Library) Current() (string, error) {
	b, err := os.ReadFile(l.PathTxt)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(b)), nil
}

func (l *Library) scan() {
	files := make(map[string]entry, len(l.files))
	byHash := make(map[string]string, len(l.files))

	filepath.WalkDir(l.Dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !isImage(p) {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		e, ok := l.files[p]
		if !ok || e.size != info.Size() || !e.mtime.Equal(info.ModTime()) {
			h, err := hashFile(p)
			if err != nil {
				return nil
			}
			e = entry{hash: h, size: info.Size(), mtime: info.ModTime()}
		}
		files[p] = e
		byHash[e.hash] = p
		return nil
	})
	l.files, l.byHash = files, byHash
}

func isImage(p string) bool {
	switch strings.ToLower(filepath.Ext(p)) {
	case ".jpg", ".jpeg", ".png", ".webp":
		return true
	}
	return false
}

func hashFile(p string) (string, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
