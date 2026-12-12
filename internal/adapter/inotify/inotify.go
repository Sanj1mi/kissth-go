// Package inotify turns kernel file events into channels. It uses the
// standard library only: x/fsnotify cannot report IN_OPEN.
package inotify

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"syscall"
)

// Previews emits the content hash of every wallpaper whose full size image
// Caelestia opens in its image cache, which happens while the launcher
// previews it. Thumbnails are skipped by minWidth.
func Previews(ctx context.Context, dir string, minWidth int) (<-chan string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	out := make(chan string, 16)
	err := watch(ctx, dir, syscall.IN_OPEN, func(name string) {
		hash, ok := previewHash(name, minWidth)
		if !ok {
			return
		}
		select {
		case out <- hash:
		default: // consumer is busy; a skipped preview is harmless
		}
	}, func() { close(out) })
	if err != nil {
		return nil, err
	}
	return out, nil
}

// Changes emits a signal each time the file is rewritten or replaced.
func Changes(ctx context.Context, path string) (<-chan struct{}, error) {
	out := make(chan struct{}, 1)
	base := filepath.Base(path)
	err := watch(ctx, filepath.Dir(path), syscall.IN_CLOSE_WRITE|syscall.IN_MOVED_TO, func(name string) {
		if name != base {
			return
		}
		select {
		case out <- struct{}{}:
		default:
		}
	}, func() { close(out) })
	if err != nil {
		return nil, err
	}
	return out, nil
}

// <sha256>@<width>x<height>-crop.png
var previewRe = regexp.MustCompile(`^([0-9a-f]{64})@(\d+)x\d+-crop\.png$`)

func previewHash(name string, minWidth int) (string, bool) {
	m := previewRe.FindStringSubmatch(name)
	if m == nil {
		return "", false
	}
	w, err := strconv.Atoi(m[2])
	if err != nil || w < minWidth {
		return "", false
	}
	return m[1], true
}

// watch calls fn for every event matching mask in dir until ctx is done,
// then calls done.
func watch(ctx context.Context, dir string, mask uint32, fn func(name string), done func()) error {
	fd, err := syscall.InotifyInit1(syscall.IN_CLOEXEC | syscall.IN_NONBLOCK)
	if err != nil {
		return fmt.Errorf("inotify init: %w", err)
	}
	if _, err := syscall.InotifyAddWatch(fd, dir, mask); err != nil {
		syscall.Close(fd)
		return fmt.Errorf("watch %s: %w", dir, err)
	}
	// A non-blocking fd goes through the runtime poller, so Close wakes Read.
	f := os.NewFile(uintptr(fd), "inotify")
	go func() {
		<-ctx.Done()
		f.Close()
	}()
	go func() {
		defer done()
		buf := make([]byte, 64*1024)
		for {
			n, err := f.Read(buf)
			if err != nil {
				return
			}
			parseEvents(buf[:n], mask, fn)
		}
	}()
	return nil
}

func parseEvents(buf []byte, mask uint32, fn func(name string)) {
	const header = syscall.SizeofInotifyEvent
	for len(buf) >= header {
		got := binary.NativeEndian.Uint32(buf[4:])
		size := int(binary.NativeEndian.Uint32(buf[12:]))
		if header+size > len(buf) {
			return
		}
		name := string(bytes.TrimRight(buf[header:header+size], "\x00"))
		buf = buf[header+size:]
		if got&mask != 0 {
			fn(name)
		}
	}
}
