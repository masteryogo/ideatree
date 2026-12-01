package store

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/fsnotify/fsnotify"
)

type WatchEvent struct {
	Tree *Tree
	Err  error
}

// Watch observes the directory containing tree.json and emits snapshots whenever
// the file is created or replaced with a new revision.
func (s *Store) Watch(ctx context.Context) (<-chan WatchEvent, error) {
	if err := os.MkdirAll(s.Dir(), 0o755); err != nil {
		return nil, fmt.Errorf("ensure watch directory: %w", err)
	}

	w, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, fmt.Errorf("create fsnotify watcher: %w", err)
	}

	if err := w.Add(s.Dir()); err != nil {
		_ = w.Close()
		return nil, fmt.Errorf("watch directory %s: %w", s.Dir(), err)
	}

	out := make(chan WatchEvent, 8)
	targetBase := strings.ToLower(filepath.Base(s.path))

	go func() {
		defer close(out)
		defer func() { _ = w.Close() }()

		var lastRev int64 = -1
		emit := func(force bool) {
			tree, loadErr := s.Load()
			if loadErr != nil {
				if errors.Is(loadErr, ErrNotFound) {
					return
				}
				select {
				case out <- WatchEvent{Err: loadErr}:
				case <-ctx.Done():
				}
				return
			}
			if !force && tree.Rev == lastRev {
				return
			}
			lastRev = tree.Rev
			select {
			case out <- WatchEvent{Tree: tree}:
			case <-ctx.Done():
			}
		}

		// Emit initial snapshot if available.
		emit(true)

		var debounceTimer *time.Timer
		var debounceCh <-chan time.Time
		triggerDebounce := func() {
			if debounceTimer == nil {
				debounceTimer = time.NewTimer(60 * time.Millisecond)
				debounceCh = debounceTimer.C
				return
			}
			if !debounceTimer.Stop() {
				select {
				case <-debounceTimer.C:
				default:
				}
			}
			debounceTimer.Reset(60 * time.Millisecond)
		}

		// Fallback ticker handles edge cases where atomic rename doesn't fire expected event.
		fallback := time.NewTicker(1500 * time.Millisecond)
		defer fallback.Stop()

		for {
			select {
			case <-ctx.Done():
				if debounceTimer != nil {
					debounceTimer.Stop()
				}
				return

			case ev, ok := <-w.Events:
				if !ok {
					return
				}
				if strings.ToLower(filepath.Base(ev.Name)) != targetBase {
					continue
				}
				if ev.Has(fsnotify.Write) || ev.Has(fsnotify.Create) || ev.Has(fsnotify.Rename) {
					triggerDebounce()
				}

			case watchErr, ok := <-w.Errors:
				if !ok {
					return
				}
				select {
				case out <- WatchEvent{Err: watchErr}:
				case <-ctx.Done():
					return
				}

			case <-debounceCh:
				debounceCh = nil
				debounceTimer = nil
				emit(false)

			case <-fallback.C:
				emit(false)
			}
		}
	}()

	return out, nil
}
