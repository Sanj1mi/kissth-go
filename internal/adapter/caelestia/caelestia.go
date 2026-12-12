// Package caelestia talks to the caelestia command line tool.
package caelestia

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"

	"github.com/Sanj1mi/kissth-go/internal/domain"
)

const bin = "caelestia"

// Palette asks `caelestia wallpaper -p` for a scheme. The set of colour keys
// is whatever the installed version returns, so nothing is hardcoded here.
type Palette struct {
	// Smart lets caelestia choose dark or light by wallpaper brightness.
	Smart bool
}

func (p Palette) FromImage(ctx context.Context, path string) (*domain.Scheme, error) {
	args := []string{"wallpaper", "-p", path}
	if !p.Smart {
		args = append(args, "-N")
	}
	out, err := exec.CommandContext(ctx, bin, args...).Output()
	if err != nil {
		return nil, fmt.Errorf("caelestia wallpaper -p: %w", err)
	}
	var s domain.Scheme
	if err := json.Unmarshal(out, &s); err != nil {
		return nil, fmt.Errorf("parse palette: %w", err)
	}
	s.Name, s.Flavour = domain.Name, domain.Flavour
	return &s, nil
}

// Switcher runs `caelestia scheme set` for the persistent kissth scheme.
type Switcher struct{}

func (Switcher) Switch(ctx context.Context, mode string) error {
	cmd := exec.CommandContext(ctx, bin, "scheme", "set",
		"-n", domain.Name, "-f", domain.Flavour, "-m", mode)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("caelestia scheme set: %w: %s", err, out)
	}
	return nil
}
