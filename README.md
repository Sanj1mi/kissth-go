# kissth

Recolours [Caelestia](https://github.com/caelestia-dots) and nvim while you
browse wallpapers in the launcher (`SUPER`, `>w`). Esc rolls back, Enter keeps.

## How it works

- Caelestia opens `~/.cache/caelestia/imagecache/<sha256>@<w>x<h>-crop.png`
  for the wallpaper under the cursor. `kissth` watches that directory with
  inotify (`IN_OPEN`), maps the hash to a file in `--wall-dir`, asks
  `caelestia wallpaper -p` for a palette and writes it to `scheme.json`.
  The shell and `colors/caelestia.lua` in nvim already watch that file.
- When `wallpaper/path.txt` changes (Enter) the scheme is saved as
  `<schemes-dir>/kissth/auto/<mode>.txt` and activated with
  `caelestia scheme set -n kissth -f auto -m <mode>`.

## Usage

    make install
    kissth doctor            # prints the one-time sudo ln -s, if needed
    kissth daemon -v         # try it by hand
    kissth enable            # systemd user unit, starts at login
    kissth disable
    kissth apply ~/Pictures/Wallpapers/amb_12.jpg

Flags (all commands): `--wall-dir --state-dir --cache-dir --schemes-dir
--min-width --debounce --commit-delay --atomic --smart -v`.

## Layout

    cmd/kissth            entry point, wiring
    internal/domain       Scheme type
    internal/app          use cases (preview, commit) and event loop
    internal/adapter/     caelestia CLI, inotify, files, wallpapers, systemd
    internal/config       paths and flags
    internal/doctor       environment checks

`app` depends only on `domain`; adapters implement the interfaces declared in
`app`. No third party dependencies.
