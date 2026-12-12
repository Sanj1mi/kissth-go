// Package config holds paths and tunables, and binds them to command line flags.
package config

import (
	"flag"
	"os"
	"path/filepath"
	"time"
)

// Config describes where Caelestia keeps its files and how the daemon behaves.
type Config struct {
	WallDir    string // wallpapers, searched recursively
	StateDir   string // caelestia state: scheme.json, wallpaper/path.txt
	CacheDir   string // caelestia cache: imagecache/
	SchemesDir string // user schemes, system schemes dir links here

	MinWidth    int           // previews narrower than this are thumbnails
	Debounce    time.Duration // quiet time before a preview is applied
	CommitDelay time.Duration // wait after path.txt changes before committing
	Atomic      bool          // write scheme.json via rename instead of in place
	Smart       bool          // let caelestia pick dark/light from the wallpaper
	Verbose     bool

	Nvim         bool   // generate the kissth_auto Neovim colorscheme
	NvimDir      string // Neovim's colors directory
	NvimTemplate string // custom template, empty means the built-in one
}

// Default returns the XDG based defaults used by Caelestia.
func Default() Config {
	home, _ := os.UserHomeDir()
	return Config{
		WallDir:     filepath.Join(home, "Pictures", "Wallpapers"),
		StateDir:    filepath.Join(xdg("XDG_STATE_HOME", home, ".local/state"), "caelestia"),
		CacheDir:    filepath.Join(xdg("XDG_CACHE_HOME", home, ".cache"), "caelestia"),
		SchemesDir:  filepath.Join(xdg("XDG_DATA_HOME", home, ".local/share"), "caelestia", "schemes"),
		MinWidth:    1000,
		Debounce:    100 * time.Millisecond,
		CommitDelay: 300 * time.Millisecond,
		Atomic:      true,
		Smart:       true,
		Nvim:        true,
		NvimDir:     filepath.Join(xdg("XDG_CONFIG_HOME", home, ".config"), "nvim", "colors"),
	}
}

// Bind registers a flag for every field of c.
func (c *Config) Bind(fs *flag.FlagSet) {
	fs.StringVar(&c.WallDir, "wall-dir", c.WallDir, "wallpapers directory")
	fs.StringVar(&c.StateDir, "state-dir", c.StateDir, "caelestia state directory")
	fs.StringVar(&c.CacheDir, "cache-dir", c.CacheDir, "caelestia cache directory")
	fs.StringVar(&c.SchemesDir, "schemes-dir", c.SchemesDir, "directory with user schemes")
	fs.IntVar(&c.MinWidth, "min-width", c.MinWidth, "minimal width of a full size preview, px")
	fs.DurationVar(&c.Debounce, "debounce", c.Debounce, "quiet time before a preview is applied")
	fs.DurationVar(&c.CommitDelay, "commit-delay", c.CommitDelay, "delay between wallpaper confirmation and commit")
	fs.BoolVar(&c.Atomic, "atomic", c.Atomic, "write scheme.json via rename")
	fs.BoolVar(&c.Smart, "smart", c.Smart, "let caelestia switch dark/light by wallpaper brightness")
	fs.BoolVar(&c.Verbose, "v", c.Verbose, "verbose logging")

	fs.BoolVar(&c.Nvim, "nvim", c.Nvim, "generate the kissth_auto Neovim colorscheme")
	fs.StringVar(&c.NvimDir, "nvim-dir", c.NvimDir, "Neovim colors directory")
	fs.StringVar(&c.NvimTemplate, "nvim-template", c.NvimTemplate, "custom Neovim template")
}

func (c Config) SchemeJSON() string { return filepath.Join(c.StateDir, "scheme.json") }
func (c Config) PathTxt() string    { return filepath.Join(c.StateDir, "wallpaper", "path.txt") }
func (c Config) ImageCache() string { return filepath.Join(c.CacheDir, "imagecache") }

func xdg(env, home, fallback string) string {
	if v := os.Getenv(env); v != "" {
		return v
	}
	return filepath.Join(home, fallback)
}
