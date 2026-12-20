package password

import (
	"errors"
	"strconv"
	"sync"
	"testing"
	"time"
)

func TestAddReturnsSequentialIDs(t *testing.T) {
	s := NewStore(0, nil)
	for i := 1; i <= 10; i++ {
		if id := s.Add("hash" + strconv.Itoa(i)); id != i {
			t.Fatalf("id = %d, want %d", id, i)
		}
	}
}

func TestGet(t *testing.T) {
	s := NewStore(0, nil)
	id := s.Add("abc")
	got, err := s.Get(id)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "abc" {
		t.Errorf("hash = %q, want %q", got, "abc")
	}
}

func TestGetUnknownID(t *testing.T) {
	s := NewStore(0, nil)
	s.Add("abc")
	for _, id := range []int{-1, 0, 2} {
		if _, err := s.Get(id); !errors.Is(err, ErrNotFound) {
			t.Errorf("Get(%d) err = %v, want ErrNotFound", id, err)
		}
	}
}

func TestGetRespectsDelay(t *testing.T) {
	now := time.Unix(0, 0)
	s := NewStore(5*time.Second, func() time.Time { return now })
	id := s.Add("abc")

	now = now.Add(4999 * time.Millisecond)
	if _, err := s.Get(id); !errors.Is(err, ErrNotReady) {
		t.Fatalf("before delay: err = %v, want ErrNotReady", err)
	}

	now = now.Add(time.Millisecond)
	if got, err := s.Get(id); err != nil || got != "abc" {
		t.Fatalf("after delay: got (%q, %v), want (\"abc\", nil)", got, err)
	}
}

func TestConcurrentAddAndGet(t *testing.T) {
	const total = 1000
	s := NewStore(0, nil)

	var (
		wg   sync.WaitGroup
		mu   sync.Mutex
		seen = make(map[int]bool, total)
	)
	for i := 0; i < total; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			id := s.Add("hash" + strconv.Itoa(i))
			if _, err := s.Get(id); err != nil {
				t.Errorf("Get(%d): %v", id, err)
			}
			mu.Lock()
			seen[id] = true
			mu.Unlock()
		}(i)
	}
	wg.Wait()

	for id := 1; id <= total; id++ {
		if !seen[id] {
			t.Fatalf("id %d was never issued", id)
		}
	}
}
