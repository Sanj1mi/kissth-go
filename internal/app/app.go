// Package app contains the use cases. It knows nothing about inotify, files
// or the caelestia binary: those are reached through the interfaces below.
package app

import (
	"context"
	"fmt"
	"log/slog"
	"sync"

	"github.com/Sanj1mi/kissth-go/internal/domain"
)

// Palette builds a scheme from an image.
type Palette interface {
	FromImage(ctx context.Context, path string) (*domain.Scheme, error)
}

// Wallpapers resolves wallpaper identities.
type Wallpapers interface {
	// Resolve maps the content hash used in Caelestia's image cache to a file.
	Resolve(hash string) (path string, ok bool)
	// Hash returns the content hash of a file.
	Hash(path string) (string, error)
	// Current returns the path of the confirmed wallpaper.
	Current() (string, error)
}

// State stores schemes where the shell and nvim read them.
type State interface {
	// WriteLive replaces scheme.json; the shell and nvim pick it up.
	WriteLive(s *domain.Scheme) error
	// WriteSchemeFile stores s as the persistent kissth scheme.
	WriteSchemeFile(s *domain.Scheme) error
}

// Switcher makes Caelestia adopt the persistent kissth scheme
// (templates, terminal sequences and so on).
type Switcher interface {
	Switch(ctx context.Context, mode string) error
}

// Service implements preview and commit.
type Service struct {
	Sinks      []Sink
	Palette    Palette
	Wallpapers Wallpapers
	State      State
	Switcher   Switcher

	mu      sync.Mutex
	cache   map[string]*domain.Scheme // by wallpaper hash
	applied string                    // hash currently in scheme.json
}

// Preview applies the scheme of the wallpaper with the given hash. Esc in the
// launcher reopens the confirmed wallpaper, so a rollback is a preview too.
func (s *Service) Preview(ctx context.Context, hash string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if hash == s.applied {
		return nil
	}
	path, ok := s.Wallpapers.Resolve(hash)
	if !ok {
		return fmt.Errorf("unknown wallpaper %.8s", hash)
	}
	scheme, err := s.scheme(ctx, hash, path)
	if err != nil {
		return err
	}
	if err := s.State.WriteLive(scheme); err != nil {
		return err
	}
	// Enter makes the shell run `caelestia wallpaper -f`, which re-applies the
	// persistent scheme. Keep it in sync with what is on screen.
	if err := s.State.WriteSchemeFile(scheme); err != nil {
		return err
	}

	s.fanOut(ctx, scheme)

	s.applied = hash
	slog.Debug("preview applied", "wallpaper", path,
		"mode", scheme.Mode, "variant", scheme.Variant, "primary", scheme.Colours["primary"])
	return nil
}

// Commit persists the scheme of the confirmed wallpaper.
func (s *Service) Commit(ctx context.Context) error {
	path, err := s.Wallpapers.Current()
	if err != nil {
		return err
	}
	return s.Apply(ctx, path)
}

// Apply persists the scheme of the given wallpaper and switches to it.
func (s *Service) Apply(ctx context.Context, path string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	hash, err := s.Wallpapers.Hash(path)
	if err != nil {
		return err
	}
	scheme, err := s.scheme(ctx, hash, path)
	if err != nil {
		return err
	}
	if err := s.State.WriteSchemeFile(scheme); err != nil {
		return err
	}
	if err := s.Switcher.Switch(ctx, scheme.Mode); err != nil {
		return err
	}

	s.fanOut(ctx, scheme)

	s.applied = hash
	slog.Info("scheme committed", "wallpaper", path, "mode", scheme.Mode)
	return nil
}

func (s *Service) scheme(ctx context.Context, hash, path string) (*domain.Scheme, error) {
	if sc, ok := s.cache[hash]; ok {
		return sc, nil
	}
	sc, err := s.Palette.FromImage(ctx, path)
	if err != nil {
		return nil, err
	}
	if s.cache == nil {
		s.cache = make(map[string]*domain.Scheme)
	}
	s.cache[hash] = sc
	return sc, nil
}

// Sink receives every scheme that goes live, for example an editor theme.
// A failing sink is logged and never blocks the others.
type Sink interface {
	Apply(ctx context.Context, s *domain.Scheme) error
}

func (s *Service) fanOut(ctx context.Context, sc *domain.Scheme) {
	for _, sink := range s.Sinks {
		if err := sink.Apply(ctx, sc); err != nil {
			slog.Error("sink", "err", err)
		}
	}
}
