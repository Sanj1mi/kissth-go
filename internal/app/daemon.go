package app

import (
	"context"
	"log/slog"
	"time"
)

// Timing controls how events are coalesced.
type Timing struct {
	PreviewDebounce time.Duration // quiet time before a preview is applied
	CommitDelay     time.Duration // wait after path.txt changes before committing
}

// Run reacts to preview and commit events until ctx is done.
// previews carries wallpaper hashes, commits carries bare signals.
func (s *Service) Run(ctx context.Context, t Timing, previews <-chan string, commits <-chan struct{}) {
	previewTimer := newStoppedTimer()
	commitTimer := newStoppedTimer()
	defer previewTimer.Stop()
	defer commitTimer.Stop()

	var pending string
	for {
		select {
		case <-ctx.Done():
			return
		case h, ok := <-previews:
			if !ok {
				return
			}
			pending = h
			previewTimer.Reset(t.PreviewDebounce)
		case <-commits:
			commitTimer.Reset(t.CommitDelay)
		case <-previewTimer.C:
			if err := s.Preview(ctx, pending); err != nil {
				slog.Error("preview", "err", err)
			}
		case <-commitTimer.C:
			if err := s.Commit(ctx); err != nil {
				slog.Error("commit", "err", err)
			}
		}
	}
}

func newStoppedTimer() *time.Timer {
	t := time.NewTimer(time.Hour)
	if !t.Stop() {
		<-t.C
	}
	return t
}
