package wallpapers

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveFindsNewFiles(t *testing.T) {
	dir := t.TempDir()
	l := &Library{Dir: dir}

	p := filepath.Join(dir, "a.jpg")
	if err := os.WriteFile(p, []byte("first"), 0o644); err != nil {
		t.Fatal(err)
	}
	h, err := l.Hash(p)
	if err != nil {
		t.Fatal(err)
	}
	got, ok := l.Resolve(h)
	if !ok || got != p {
		t.Fatalf("Resolve = %q, %v; want %q", got, ok, p)
	}

	// A file added later is found on the next miss.
	p2 := filepath.Join(dir, "sub", "b.png")
	if err := os.MkdirAll(filepath.Dir(p2), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p2, []byte("second"), 0o644); err != nil {
		t.Fatal(err)
	}
	h2, _ := l.Hash(p2)
	if got, ok := l.Resolve(h2); !ok || got != p2 {
		t.Errorf("Resolve = %q, %v; want %q", got, ok, p2)
	}
}

func TestCurrent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "path.txt")
	if err := os.WriteFile(path, []byte("/w/a.jpg\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := (&Library{PathTxt: path}).Current()
	if err != nil || got != "/w/a.jpg" {
		t.Errorf("Current = %q, %v", got, err)
	}
}
