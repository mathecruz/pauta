package board

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
)

// Store keeps a board in memory and in a JSON file. It assumes a single
// process owns the file.
type Store struct {
	path string

	mu   sync.Mutex
	b    *Board
	subs map[chan struct{}]struct{}
}

// Open reads the board at path. A missing file yields a new board, written on
// the first change; an unreadable one is an error, so it is never overwritten.
func Open(path string) (*Store, error) {
	s := &Store{path: path, b: New(), subs: map[chan struct{}]struct{}{}}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	var b Board
	if err := json.Unmarshal(data, &b); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if err := b.Validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	s.b = b.Clone()
	return s, nil
}

// Snapshot returns a copy of the board.
func (s *Store) Snapshot() *Board {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Clone()
}

// Change applies fn to a copy, saves it and only then makes it current, so an
// error in fn or on disk leaves the board as it was.
func (s *Store) Change(fn func(*Board) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := s.b.Clone()
	if err := fn(next); err != nil {
		return err
	}
	next.Rev++
	if err := save(s.path, next); err != nil {
		return fmt.Errorf("não foi possível salvar: %w", err)
	}
	s.b = next
	for ch := range s.subs {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
	return nil
}

// Subscribe returns a channel that receives after changes, and a function to
// stop. Bursts coalesce into one pending notification.
func (s *Store) Subscribe() (<-chan struct{}, func()) {
	ch := make(chan struct{}, 1)
	s.mu.Lock()
	s.subs[ch] = struct{}{}
	s.mu.Unlock()
	return ch, func() {
		s.mu.Lock()
		delete(s.subs, ch)
		s.mu.Unlock()
	}
}

func save(path string, b *Board) error {
	data, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".pauta-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(append(data, '\n'))
	err = errors.Join(err, tmp.Sync(), tmp.Close())
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
