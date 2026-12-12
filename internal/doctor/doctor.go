// Package doctor checks the environment and tells how to fix it.
// It never runs anything privileged: it only prints the commands.
package doctor

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/Sanj1mi/kissth-go/internal/config"
	"github.com/Sanj1mi/kissth-go/internal/domain"
)

// Problem is one failed check.
type Problem struct {
	What string
	Fix  string // a command or a hint, may be empty
}

// Check returns every problem found; an empty result means all is well.
func Check(cfg config.Config) []Problem {
	var ps []Problem

	if _, err := exec.LookPath("caelestia"); err != nil {
		ps = append(ps, Problem{What: "caelestia is not in PATH"})
	}
	if !isDir(cfg.WallDir) {
		ps = append(ps, Problem{
			What: "wallpapers directory not found: " + cfg.WallDir,
			Fix:  "pass --wall-dir",
		})
	}
	if _, err := os.Stat(cfg.PathTxt()); err != nil {
		ps = append(ps, Problem{
			What: "current wallpaper file not found: " + cfg.PathTxt(),
			Fix:  "pass --state-dir or set a wallpaper once with caelestia",
		})
	}

	// Caelestia only lists schemes found under its own data directory, which
	// is root owned. A symlink there lets us keep our files in $HOME.
	target := filepath.Join(cfg.SchemesDir, domain.Name, domain.Flavour)
	if !isDir(target) {
		ps = append(ps, Problem{
			What: "scheme directory does not exist: " + target,
			Fix:  "mkdir -p " + target,
		})
	}
	for _, root := range systemSchemeDirs() {
		link := filepath.Join(root, domain.Name, domain.Flavour)
		if _, err := os.Stat(link); err == nil {
			continue
		}
		ps = append(ps, Problem{
			What: "caelestia does not see the kissth scheme in " + root,
			Fix: fmt.Sprintf("sudo mkdir -p %s && sudo ln -sfn %s %s",
				filepath.Join(root, domain.Name), target, link),
		})
	}
	return ps
}

func systemSchemeDirs() []string {
	dirs, _ := filepath.Glob("/usr/lib/python3*/site-packages/caelestia/data/schemes")
	return dirs
}

func isDir(p string) bool {
	info, err := os.Stat(p)
	return err == nil && info.IsDir()
}
