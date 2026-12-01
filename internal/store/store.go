package store

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

var (
	ErrNotFound = errors.New("ideatree session file not found")
	ErrExists   = errors.New("ideatree session file already exists")
)

const (
	lockTimeout     = 4 * time.Second
	lockStaleAfter  = 15 * time.Second
	readMaxAttempts = 6
)

type Store struct {
	mu   sync.RWMutex
	path string
}

func New(treePath string) *Store {
	return &Store{path: treePath}
}

func DefaultPath(workDir string) string {
	return filepath.Join(workDir, DefaultDir, DefaultFile)
}

func (s *Store) Path() string {
	return s.path
}

func (s *Store) Dir() string {
	return filepath.Dir(s.path)
}

func (s *Store) Exists() bool {
	_, err := os.Stat(s.path)
	return err == nil
}

func (s *Store) Init(topic, rootSummary string, force bool) (*Tree, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := os.MkdirAll(s.Dir(), 0o755); err != nil {
		return nil, fmt.Errorf("create ideas directory: %w", err)
	}

	unlock, err := s.acquireLock()
	if err != nil {
		return nil, err
	}
	defer unlock()

	if !force && s.Exists() {
		return nil, fmt.Errorf("%w: %s", ErrExists, s.path)
	}

	tree := NewTree(topic, rootSummary)
	if err := s.writeUnlocked(tree); err != nil {
		return nil, err
	}
	return tree, nil
}

func (s *Store) Load() (*Tree, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.loadUnlocked()
}

func (s *Store) loadUnlocked() (*Tree, error) {
	var data []byte
	var err error
	for attempt := 0; attempt < readMaxAttempts; attempt++ {
		data, err = os.ReadFile(s.path)
		if err == nil {
			break
		}
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("%w: %s", ErrNotFound, s.path)
		}
		time.Sleep(time.Duration(10*(attempt+1)) * time.Millisecond)
	}
	if err != nil {
		return nil, fmt.Errorf("read tree file: %w", err)
	}

	var tree Tree
	if err := json.Unmarshal(data, &tree); err != nil {
		return nil, fmt.Errorf("parse tree json: %w", err)
	}
	if err := tree.Validate(); err != nil {
		return nil, fmt.Errorf("invalid tree state: %w", err)
	}
	return &tree, nil
}

func (s *Store) Mutate(fn func(*Tree) error) (*Tree, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := os.MkdirAll(s.Dir(), 0o755); err != nil {
		return nil, fmt.Errorf("create ideas directory: %w", err)
	}

	unlock, err := s.acquireLock()
	if err != nil {
		return nil, err
	}
	defer unlock()

	tree, err := s.loadUnlocked()
	if err != nil {
		return nil, err
	}

	if err := fn(tree); err != nil {
		return nil, err
	}

	tree.Rev++
	tree.UpdatedAt = time.Now().UTC()

	if err := tree.Validate(); err != nil {
		return nil, fmt.Errorf("mutation produced invalid tree: %w", err)
	}

	if err := s.writeUnlocked(tree); err != nil {
		return nil, err
	}
	return tree, nil
}

func (s *Store) writeUnlocked(tree *Tree) error {
	payload, err := json.MarshalIndent(tree, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal tree json: %w", err)
	}
	payload = append(payload, '\n')

	suffix := randomHex(4)
	tmpPath := filepath.Join(s.Dir(), fmt.Sprintf(".%s.%d.%s.tmp", filepath.Base(s.path), os.Getpid(), suffix))

	f, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}

	writeErr := func() error {
		if _, err := f.Write(payload); err != nil {
			return err
		}
		if err := f.Sync(); err != nil {
			return err
		}
		return f.Close()
	}()
	if writeErr != nil {
		_ = f.Close()
		_ = os.Remove(tmpPath)
		return fmt.Errorf("write temp file: %w", writeErr)
	}

	if err := atomicReplace(tmpPath, s.path); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("atomic replace tree file: %w", err)
	}
	return nil
}

func (s *Store) acquireLock() (func(), error) {
	lockPath := s.path + ".lock"
	deadline := time.Now().Add(lockTimeout)

	for {
		f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err == nil {
			_, _ = fmt.Fprintf(f, "pid=%d\ntime=%s\n", os.Getpid(), time.Now().UTC().Format(time.RFC3339Nano))
			_ = f.Close()
			return func() {
				_ = os.Remove(lockPath)
			}, nil
		}

		if !errors.Is(err, os.ErrExist) {
			return nil, fmt.Errorf("acquire lock %s: %w", lockPath, err)
		}

		// Clean up stale lock if previous owner died abruptly.
		if info, statErr := os.Stat(lockPath); statErr == nil {
			if time.Since(info.ModTime()) > lockStaleAfter {
				_ = os.Remove(lockPath)
				continue
			}
		}

		if time.Now().After(deadline) {
			return nil, fmt.Errorf("timed out waiting for lock %s", lockPath)
		}
		time.Sleep(15 * time.Millisecond)
	}
}

func randomHex(n int) string {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(buf)
}
