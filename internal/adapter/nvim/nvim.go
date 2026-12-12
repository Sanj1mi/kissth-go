// Package nvim renders the scheme into a Neovim colorscheme file and asks
// running Neovim instances to reload it.
package nvim

import (
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"
	"text/template"
	"time"

	"github.com/Sanj1mi/kissth-go/internal/domain"
)

//go:embed default.lua.tmpl
var defaultTemplate string

// ColorschemeName is what `:colorscheme` takes and the file is called.
const ColorschemeName = "kissth_auto"

const reloadTimeout = time.Second

// Sink writes <Dir>/kissth_auto.lua and reloads running instances.
type Sink struct {
	Dir  string // Neovim's colors directory
	tmpl *template.Template
}

// New parses the template at path, or the built-in one if path is empty.
func New(dir, path string) (*Sink, error) {
	src := defaultTemplate
	if path != "" {
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		src = string(b)
	}
	// A missing colour role fails the render instead of producing "<no value>".
	t, err := template.New("nvim").Option("missingkey=error").Parse(src)
	if err != nil {
		return nil, fmt.Errorf("parse nvim template: %w", err)
	}
	return &Sink{Dir: dir, tmpl: t}, nil
}

// Apply renders the scheme, replaces the file and reloads Neovim.
func (s *Sink) Apply(ctx context.Context, sc *domain.Scheme) error {
	out, err := s.render(sc)
	if err != nil {
		return err
	}
	if err := writeFile(filepath.Join(s.Dir, ColorschemeName+".lua"), out); err != nil {
		return err
	}
	reload(ctx)
	return nil
}

type termColour struct {
	N   int
	Hex string
}

// data is what the template sees. C holds every colour role with a leading
// '#'. Term and TermN are convenience views of term0..term15.
type data struct {
	Name, Mode                                             string
	C                                                      map[string]string
	Term                                                   []termColour
	Term0, Term1, Term2, Term3, Term4, Term5, Term6, Term7 string
}

func (s *Sink) render(sc *domain.Scheme) ([]byte, error) {
	d := data{Name: ColorschemeName, Mode: sc.Mode, C: make(map[string]string, len(sc.Colours))}
	for k, v := range sc.Colours {
		d.C[k] = "#" + v
	}
	for i := 0; i < 16; i++ {
		hex, ok := d.C["term"+strconv.Itoa(i)]
		if !ok {
			return nil, fmt.Errorf("scheme has no term%d", i)
		}
		d.Term = append(d.Term, termColour{N: i, Hex: hex})
	}
	t := d.Term
	d.Term0, d.Term1, d.Term2, d.Term3 = t[0].Hex, t[1].Hex, t[2].Hex, t[3].Hex
	d.Term4, d.Term5, d.Term6, d.Term7 = t[4].Hex, t[5].Hex, t[6].Hex, t[7].Hex

	var buf bytes.Buffer
	if err := s.tmpl.Execute(&buf, d); err != nil {
		return nil, fmt.Errorf("render nvim template: %w", err)
	}
	return buf.Bytes(), nil
}

func writeFile(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".kissth-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // no-op after a successful rename
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// reload tells every running Neovim to load the colorscheme. Dead sockets and
// a missing nvim binary are not errors: nobody is listening.
func reload(ctx context.Context) {
	bin, err := exec.LookPath("nvim")
	if err != nil {
		return
	}
	var wg sync.WaitGroup
	for _, sock := range sockets() {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ctx, cancel := context.WithTimeout(ctx, reloadTimeout)
			defer cancel()
			cmd := exec.CommandContext(ctx, bin, "--server", sock,
				"--remote-send", "<Cmd>colorscheme "+ColorschemeName+"<CR>")
			if err := cmd.Run(); err != nil {
				slog.Debug("nvim reload", "socket", sock, "err", err)
			}
		}()
	}
	wg.Wait()
}

// Default server addresses: $XDG_RUNTIME_DIR/nvim.<pid>.0, or a directory
// under /tmp when there is no runtime dir.
func sockets() []string {
	var patterns []string
	if rt := os.Getenv("XDG_RUNTIME_DIR"); rt != "" {
		patterns = append(patterns, filepath.Join(rt, "nvim.*.0"))
	}
	patterns = append(patterns, "/tmp/nvim.*/*/nvim.*.0")

	var out []string
	for _, p := range patterns {
		m, _ := filepath.Glob(p)
		out = append(out, m...)
	}
	return out
}
