package state

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/kissune/kissth/internal/domain"
)

func TestWriteSchemeFile(t *testing.T) {
	dir := t.TempDir()
	f := Files{SchemesDir: dir}
	s := &domain.Scheme{Mode: "dark", Colours: map[string]string{"b": "222222", "a": "111111"}}

	if err := f.WriteSchemeFile(s); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "kissth", "auto", "dark.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if want := "a 111111\nb 222222\n"; string(got) != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestWriteLive(t *testing.T) {
	for _, atomic := range []bool{false, true} {
		path := filepath.Join(t.TempDir(), "scheme.json")
		f := Files{LivePath: path, Atomic: atomic}
		if err := f.WriteLive(&domain.Scheme{Name: "kissth"}); err != nil {
			t.Fatalf("atomic=%v: %v", atomic, err)
		}
		if _, err := os.Stat(path); err != nil {
			t.Errorf("atomic=%v: %v", atomic, err)
		}
	}
}
