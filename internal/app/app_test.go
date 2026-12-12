package app

import (
	"context"
	"errors"
	"testing"

	"github.com/Sanj1mi/kissth-go/internal/domain"
)

type fakePalette struct{ calls int }

func (f *fakePalette) FromImage(_ context.Context, path string) (*domain.Scheme, error) {
	f.calls++
	return &domain.Scheme{Name: domain.Name, Mode: "dark", Colours: map[string]string{"primary": "ffffff"}}, nil
}

type fakeWalls struct{ byHash map[string]string }

func (f fakeWalls) Resolve(h string) (string, bool) { p, ok := f.byHash[h]; return p, ok }
func (f fakeWalls) Hash(p string) (string, error) {
	for h, path := range f.byHash {
		if path == p {
			return h, nil
		}
	}
	return "", errors.New("no such file")
}
func (f fakeWalls) Current() (string, error) { return f.byHash["cur"], nil }

type fakeState struct{ live, files int }

func (f *fakeState) WriteLive(*domain.Scheme) error       { f.live++; return nil }
func (f *fakeState) WriteSchemeFile(*domain.Scheme) error { f.files++; return nil }

type fakeSwitcher struct{ modes []string }

func (f *fakeSwitcher) Switch(_ context.Context, mode string) error {
	f.modes = append(f.modes, mode)
	return nil
}

func newService() (*Service, *fakePalette, *fakeState, *fakeSwitcher) {
	p, st, sw := &fakePalette{}, &fakeState{}, &fakeSwitcher{}
	s := &Service{
		Palette:    p,
		Wallpapers: fakeWalls{byHash: map[string]string{"a": "/w/a.jpg", "b": "/w/b.jpg", "cur": "/w/a.jpg"}},
		State:      st,
		Switcher:   sw,
	}
	return s, p, st, sw
}

func TestPreviewSkipsAppliedAndCaches(t *testing.T) {
	ctx := context.Background()
	s, pal, st, _ := newService()

	for _, h := range []string{"a", "a", "b", "a"} {
		if err := s.Preview(ctx, h); err != nil {
			t.Fatal(err)
		}
	}
	// a, (dup skipped), b, a again: three writes, two palette computations.
	if st.live != 3 {
		t.Errorf("live writes = %d, want 3", st.live)
	}
	if pal.calls != 2 {
		t.Errorf("palette calls = %d, want 2", pal.calls)
	}
}

func TestPreviewUnknownHash(t *testing.T) {
	s, _, st, _ := newService()
	if err := s.Preview(context.Background(), "zzz"); err == nil {
		t.Error("want error for unknown hash")
	}
	if st.live != 0 {
		t.Error("nothing must be written")
	}
}

func TestCommit(t *testing.T) {
	s, _, st, sw := newService()
	if err := s.Commit(context.Background()); err != nil {
		t.Fatal(err)
	}
	if st.files != 1 || len(sw.modes) != 1 || sw.modes[0] != "dark" {
		t.Errorf("files=%d modes=%v", st.files, sw.modes)
	}
}
