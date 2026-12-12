package nvim

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Sanj1mi/kissth-go/internal/domain"
)

// every key the built-in template uses, plus term0..15
func scheme() *domain.Scheme {
	c := map[string]string{}
	for _, k := range []string{
		"surface", "surfaceContainer", "surfaceContainerLow", "surfaceContainerHigh",
		"onSurface", "onSurfaceVariant", "outline", "outlineVariant",
		"primary", "onPrimary", "primaryContainer", "onPrimaryContainer",
		"secondaryContainer", "onSecondaryContainer",
		"tertiary", "onTertiary", "tertiaryContainer", "onTertiaryContainer",
		"error", "errorContainer", "onErrorContainer",
		"successContainer", "onSuccessContainer",
	} {
		c[k] = "123456"
	}
	for i := 0; i < 16; i++ {
		c["term"+string(rune('a'+i))] = "" // noise that must be ignored
	}
	for _, n := range []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15"} {
		c["term"+n] = "abcdef"
	}
	return &domain.Scheme{Name: "kissth", Mode: "dark", Colours: c}
}

func TestApplyWritesColorscheme(t *testing.T) {
	dir := t.TempDir()
	s, err := New(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir()) // no sockets, nothing to reload
	if err := s.Apply(context.Background(), scheme()); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "kissth_auto.lua"))
	if err != nil {
		t.Fatal(err)
	}
	out := string(b)
	for _, want := range []string{
		`vim.g.colors_name = "kissth_auto"`,
		`vim.o.background = "dark"`,
		`vim.g.terminal_color_15 = "#abcdef"`,
		`hl("Normal",`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q", want)
		}
	}
	if strings.Contains(out, "<no value>") || strings.Contains(out, "{{") {
		t.Error("unrendered template output")
	}
	if left, _ := filepath.Glob(filepath.Join(dir, ".kissth-*")); len(left) != 0 {
		t.Errorf("temp files left: %v", left)
	}
}

func TestMissingRoleFails(t *testing.T) {
	s, err := New(t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	sc := scheme()
	delete(sc.Colours, "primary")
	if err := s.Apply(context.Background(), sc); err == nil {
		t.Error("want error when a colour role is missing")
	}
}

func TestMissingTermFails(t *testing.T) {
	s, _ := New(t.TempDir(), "")
	sc := scheme()
	delete(sc.Colours, "term7")
	if err := s.Apply(context.Background(), sc); err == nil {
		t.Error("want error when term7 is missing")
	}
}
