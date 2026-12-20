package stats

import (
	"sync"
	"testing"
	"time"
)

func TestEmptySnapshot(t *testing.T) {
	var r Recorder
	if got := r.Snapshot(); got != (Stats{}) {
		t.Errorf("Snapshot() = %+v, want zero", got)
	}
}

func TestRecord(t *testing.T) {
	var r Recorder
	r.Record(10 * time.Millisecond)
	r.Record(20 * time.Millisecond)
	want := Stats{TotalRequests: 2, AverageResponseTime: 15}
	if got := r.Snapshot(); got != want {
		t.Errorf("Snapshot() = %+v, want %+v", got, want)
	}
}

func TestSubMillisecondDurationsAccumulate(t *testing.T) {
	var r Recorder
	// Each request is under 1ms, but the average across them must not be
	// lost to per-request truncation.
	r.Record(1500 * time.Microsecond)
	r.Record(1500 * time.Microsecond)
	if got := r.Snapshot().AverageResponseTime; got != 1 {
		t.Errorf("average = %d, want 1", got)
	}
}

func TestConcurrentRecord(t *testing.T) {
	const total = 1000
	var (
		r  Recorder
		wg sync.WaitGroup
	)
	for i := 0; i < total; i++ {
		wg.Add(2)
		go func() { defer wg.Done(); r.Record(10 * time.Millisecond) }()
		go func() { defer wg.Done(); _ = r.Snapshot() }()
	}
	wg.Wait()

	want := Stats{TotalRequests: total, AverageResponseTime: 10}
	if got := r.Snapshot(); got != want {
		t.Errorf("Snapshot() = %+v, want %+v", got, want)
	}
}
