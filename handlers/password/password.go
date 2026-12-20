// Package password stores password hashes in memory under sequential IDs.
package password

import (
	"errors"
	"sync"
	"time"
)

var (
	// ErrNotFound is returned when no hash exists for the given ID.
	ErrNotFound = errors.New("hash not found")
	// ErrNotReady is returned when the hash exists but its availability delay has not elapsed.
	ErrNotReady = errors.New("hash not ready yet")
)

type entry struct {
	hash    string
	readyAt time.Time
}

// Store is a concurrency-safe, in-memory store of password hashes.
// IDs start at 1 and increase by one for every hash added.
type Store struct {
	mu      sync.RWMutex
	entries []entry
	delay   time.Duration
	now     func() time.Time
}

// NewStore returns a Store whose hashes become retrievable delay after they are added.
// now is the clock used; pass nil to use time.Now.
func NewStore(delay time.Duration, now func() time.Time) *Store {
	if now == nil {
		now = time.Now
	}
	return &Store{delay: delay, now: now}
}

// Add stores hash and returns its ID.
func (s *Store) Add(hash string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.entries = append(s.entries, entry{hash: hash, readyAt: s.now().Add(s.delay)})
	return len(s.entries)
}

// Get returns the hash stored under id. It returns ErrNotFound for an unknown id
// and ErrNotReady if the hash's availability delay has not yet elapsed.
func (s *Store) Get(id int) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if id < 1 || id > len(s.entries) {
		return "", ErrNotFound
	}
	e := s.entries[id-1]
	if s.now().Before(e.readyAt) {
		return "", ErrNotReady
	}
	return e.hash, nil
}
