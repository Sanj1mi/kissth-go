// Package state writes schemes to the places Caelestia and nvim read.
package state

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Sanj1mi/kissth-go/internal/domain"
)

// Files writes scheme.json and the persistent scheme files.
type Files struct {
	LivePath   string // scheme.json
	SchemesDir string // <dir>/kissth/auto/<mode>.txt
	// Atomic replaces scheme.json by rename. Off by default: a rename changes
	// the inode, and not every watcher follows that.
	Atomic bool
}

func (f Files) WriteLive(s *domain.Scheme) error {
	data, err := json.Marshal(s)
	if err != nil {
		return err
	}
	if !f.Atomic {
		return os.WriteFile(f.LivePath, data, 0o600)
	}
	tmp := f.LivePath + ".kissth.tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, f.LivePath)
}

func (f Files) WriteSchemeFile(s *domain.Scheme) error {
	dir := filepath.Join(f.SchemesDir, domain.Name, domain.Flavour)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	keys := make([]string, 0, len(s.Colours))
	for k := range s.Colours {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var b strings.Builder
	for _, k := range keys {
		fmt.Fprintf(&b, "%s %s\n", k, s.Colours[k])
	}
	tmp, err := os.CreateTemp(f.SchemesDir, ".kissth-*.tmp") // same filesystem, outside the scanned tree
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // no-op after a successful rename
	if _, err := tmp.WriteString(b.String()); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), filepath.Join(dir, s.Mode+".txt"))
}
