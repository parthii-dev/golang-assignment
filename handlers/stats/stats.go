// Package stats records request counts and response times.
package stats

import (
	"sync"
	"time"
)

// Stats is a snapshot of recorded requests.
type Stats struct {
	TotalRequests       int64 `json:"total"`
	AverageResponseTime int64 `json:"average"` // milliseconds
}

// Recorder accumulates request durations. The zero value is ready to use
// and it is safe for concurrent use.
type Recorder struct {
	mu    sync.Mutex
	count int64
	total time.Duration
}

// Record adds one request that took d.
func (r *Recorder) Record(d time.Duration) {
	r.mu.Lock()
	r.count++
	r.total += d
	r.mu.Unlock()
}

// Snapshot returns the total number of recorded requests and their average
// duration in milliseconds.
func (r *Recorder) Snapshot() Stats {
	r.mu.Lock()
	count, total := r.count, r.total
	r.mu.Unlock()

	s := Stats{TotalRequests: count}
	if count > 0 {
		s.AverageResponseTime = (total / time.Duration(count)).Milliseconds()
	}
	return s
}
