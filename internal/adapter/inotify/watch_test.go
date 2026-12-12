package inotify

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPreviewsEmitsFullSizeOnly(t *testing.T) {
	const h = "139a8405199d8825751caf7a8deaa217eaf553ccafcccca81b9b5b7555b85838"
	dir := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ch, err := Previews(ctx, dir, 1000)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{h + "@319x179-crop.png", h + "@2731x1536-crop.png"} {
		p := filepath.Join(dir, n)
		if err := os.WriteFile(p, nil, 0o644); err != nil {
			t.Fatal(err)
		}
		f, err := os.Open(p) // IN_OPEN
		if err != nil {
			t.Fatal(err)
		}
		f.Close()
	}

	select {
	case got := <-ch:
		if got != h {
			t.Errorf("got %q, want %q", got, h)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("no preview event")
	}
	cancel()
	select {
	case _, ok := <-ch:
		if ok {
			t.Error("unexpected extra event")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("channel not closed after cancel")
	}
}

func TestChanges(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "path.txt")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ch, err := Changes(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "other"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("/w/a.jpg"), 0o644); err != nil {
		t.Fatal(err)
	}
	select {
	case <-ch:
	case <-time.After(2 * time.Second):
		t.Fatal("no change event")
	}
}
