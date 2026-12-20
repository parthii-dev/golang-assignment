// Package shutdown coordinates graceful server shutdown.
package shutdown

import (
	"context"
	"net/http"
	"sync"
	"time"
)

// Trigger is a one-shot shutdown signal. Request may be called any number of
// times from any goroutine; only the first call has an effect and it never blocks.
type Trigger struct {
	once sync.Once
	ch   chan struct{}
}

// NewTrigger returns a Trigger that has not fired.
func NewTrigger() *Trigger {
	return &Trigger{ch: make(chan struct{})}
}

// Request fires the trigger.
func (t *Trigger) Request() {
	t.once.Do(func() { close(t.ch) })
}

// Done returns a channel that is closed once Request has been called.
func (t *Trigger) Done() <-chan struct{} {
	return t.ch
}

// Graceful stops srv from accepting new connections and waits up to timeout
// for in-flight requests to finish.
func Graceful(srv *http.Server, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return srv.Shutdown(ctx)
}
