// Command kissth recolours Caelestia and nvim while you browse wallpapers.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/Sanj1mi/kissth-go/internal/adapter/caelestia"
	"github.com/Sanj1mi/kissth-go/internal/adapter/inotify"
	"github.com/Sanj1mi/kissth-go/internal/adapter/nvim"
	"github.com/Sanj1mi/kissth-go/internal/adapter/state"
	"github.com/Sanj1mi/kissth-go/internal/adapter/systemd"
	"github.com/Sanj1mi/kissth-go/internal/adapter/wallpapers"
	"github.com/Sanj1mi/kissth-go/internal/app"
	"github.com/Sanj1mi/kissth-go/internal/config"
	"github.com/Sanj1mi/kissth-go/internal/doctor"
)

// Set by the linker, see Makefile.
var version = "dev"

const usage = `usage: kissth <command> [flags]

commands:
  daemon       watch the launcher and apply schemes while previewing
  apply FILE   build and apply the scheme of one wallpaper
  doctor       check the environment
  enable       start the daemon at login (systemd user unit)
  disable      stop the daemon and remove the unit
  version      print the version

Run "kissth <command> -h" for flags.
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	if err := run(os.Args[1], os.Args[2:]); err != nil {
		fmt.Fprintln(os.Stderr, "kissth:", err)
		os.Exit(1)
	}
}

func run(cmd string, args []string) error {
	if cmd == "version" {
		fmt.Println(version)
		return nil
	}

	cfg := config.Default()
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	cfg.Bind(fs)
	switch cmd {
	case "daemon", "apply", "doctor", "enable", "disable":
		fs.Parse(args)
	case "-h", "--help", "help":
		fmt.Print(usage)
		return nil
	default:
		return fmt.Errorf("unknown command %q\n\n%s", cmd, usage)
	}

	level := slog.LevelInfo
	if cfg.Verbose {
		level = slog.LevelDebug
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level})))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	switch cmd {
	case "daemon":
		return daemon(ctx, cfg)
	case "apply":
		if fs.NArg() != 1 {
			return fmt.Errorf("apply needs exactly one wallpaper file")
		}
		path, err := filepath.Abs(fs.Arg(0))
		if err != nil {
			return err
		}
		return newService(cfg).Apply(ctx, path)
	case "doctor":
		return runDoctor(cfg)
	case "enable":
		return enable(cfg)
	default: // disable
		return systemd.Disable()
	}
}

func newService(cfg config.Config) *app.Service {
	return &app.Service{
		Sinks:   sinks(cfg),
		Palette: caelestia.Palette{Smart: cfg.Smart},
		Wallpapers: &wallpapers.Library{
			Dir:     cfg.WallDir,
			PathTxt: cfg.PathTxt(),
		},
		State: state.Files{
			LivePath:   cfg.SchemeJSON(),
			SchemesDir: cfg.SchemesDir,
			Atomic:     cfg.Atomic,
		},
		Switcher: caelestia.Switcher{},
	}
}

func sinks(cfg config.Config) []app.Sink {
	var out []app.Sink
	if cfg.Nvim {
		s, err := nvim.New(cfg.NvimDir, cfg.NvimTemplate)
		if err != nil {
			slog.Error("nvim disabled", "err", err)
		} else {
			out = append(out, s)
		}
	}
	return out
}

func daemon(ctx context.Context, cfg config.Config) error {
	previews, err := inotify.Previews(ctx, cfg.ImageCache(), cfg.MinWidth)
	if err != nil {
		return err
	}
	commits, err := inotify.Changes(ctx, cfg.PathTxt())
	if err != nil {
		return err
	}
	slog.Info("watching", "imagecache", cfg.ImageCache(), "wallpaper", cfg.PathTxt())

	newService(cfg).Run(ctx, app.Timing{
		PreviewDebounce: cfg.Debounce,
		CommitDelay:     cfg.CommitDelay,
	}, previews, commits)
	return nil
}

func runDoctor(cfg config.Config) error {
	problems := doctor.Check(cfg)
	if len(problems) == 0 {
		fmt.Println("all good")
		return nil
	}
	for _, p := range problems {
		fmt.Println("-", p.What)
		if p.Fix != "" {
			fmt.Println("    ", p.Fix)
		}
	}
	return fmt.Errorf("%d problem(s) found", len(problems))
}

// enable installs the unit with the paths the user passed, so the daemon
// started at login behaves like the one tested by hand.
func enable(cfg config.Config) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	def := config.Default()
	var flags []string
	add := func(name, val, defVal string) {
		if val != defVal {
			flags = append(flags, "-"+name+"="+val)
		}
	}
	add("wall-dir", cfg.WallDir, def.WallDir)
	add("state-dir", cfg.StateDir, def.StateDir)
	add("cache-dir", cfg.CacheDir, def.CacheDir)
	add("schemes-dir", cfg.SchemesDir, def.SchemesDir)
	if cfg.Atomic {
		flags = append(flags, "-atomic")
	}
	if cfg.Smart {
		flags = append(flags, "-smart")
	}
	if !cfg.Atomic {
		flags = append(flags, "-atomic=false")
	}
	if !cfg.Smart {
		flags = append(flags, "-smart=false")
	}

	return systemd.Enable(exe, flags)
}
