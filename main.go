package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/parthi-jaganathan/golang-assignment/handlers"
	"github.com/parthi-jaganathan/golang-assignment/handlers/password"
	"github.com/parthi-jaganathan/golang-assignment/handlers/shutdown"
	"github.com/parthi-jaganathan/golang-assignment/handlers/stats"
)

const (
	address         = ":8081"
	hashDelay       = 5 * time.Second  // how long after POST /hash the hash becomes retrievable
	shutdownTimeout = 30 * time.Second // how long to wait for in-flight requests on shutdown
)

func main() {
	sigCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	trigger := shutdown.NewTrigger()
	app := handlers.New(password.NewStore(hashDelay, nil), &stats.Recorder{}, trigger.Request)

	server := &http.Server{
		Addr:              address,
		Handler:           app.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serveErr := make(chan error, 1)
	go func() {
		log.Printf("server listening on %s", address)
		if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			serveErr <- err
		}
	}()

	select {
	case err := <-serveErr:
		log.Fatalf("server failed: %v", err)
	case <-sigCtx.Done():
		log.Println("received signal, shutting down")
	case <-trigger.Done():
		log.Println("shutdown requested, shutting down")
	}

	if err := shutdown.Graceful(server, shutdownTimeout); err != nil {
		log.Fatalf("graceful shutdown failed: %v", err)
	}
	log.Println("server stopped")
}
