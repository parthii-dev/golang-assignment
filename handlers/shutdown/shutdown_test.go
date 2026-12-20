package shutdown

import (
	"sync"
	"testing"
)

func TestTriggerRequestIsIdempotent(t *testing.T) {
	tr := NewTrigger()

	select {
	case <-tr.Done():
		t.Fatal("Done closed before Request")
	default:
	}

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); tr.Request() }()
	}
	wg.Wait()

	select {
	case <-tr.Done():
	default:
		t.Fatal("Done not closed after Request")
	}
}
