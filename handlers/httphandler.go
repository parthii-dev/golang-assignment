// Package handlers implements the HTTP API of the password hashing server.
package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/parthi-jaganathan/golang-assignment/handlers/password"
	"github.com/parthi-jaganathan/golang-assignment/handlers/stats"
	"github.com/parthi-jaganathan/golang-assignment/passwordutil"
)

// maxBodyBytes caps the size of a POST /hash request body.
const maxBodyBytes = 1 << 20 // 1 MiB

// Server holds the dependencies of the HTTP handlers.
type Server struct {
	hashes   *password.Store
	stats    *stats.Recorder
	shutdown func()
}

// New returns a Server. requestShutdown is called when a client asks the
// server to shut down; it must not block.
func New(hashes *password.Store, rec *stats.Recorder, requestShutdown func()) *Server {
	return &Server{hashes: hashes, stats: rec, shutdown: requestShutdown}
}

// Routes returns the HTTP handler for the API. Unknown paths get 404 and
// wrong methods get 405 from http.ServeMux.
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("POST /hash", s.tracked(http.HandlerFunc(s.createHash)))
	mux.Handle("GET /hash/{id}", s.tracked(http.HandlerFunc(s.getHash)))
	mux.HandleFunc("GET /stats", s.getStats)
	mux.HandleFunc("POST /shutdown", s.requestShutdown)
	return mux
}

// createHash hashes the form field "password" and returns the ID under which
// the hash can later be retrieved. The Location header points at that resource.
func (s *Server) createHash(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	if err := r.ParseForm(); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			http.Error(w, "Request body too large", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	hash, err := passwordutil.GeneratePasswordHash(r.PostForm.Get("password"))
	if err != nil {
		http.Error(w, "Invalid request payload: "+err.Error(), http.StatusBadRequest)
		return
	}

	id := strconv.Itoa(s.hashes.Add(hash))
	w.Header().Set("Location", "/hash/"+id)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	io.WriteString(w, id)
}

// getHash returns the hash stored under the {id} path value. It responds 404
// if the ID is unknown or the hash is not available yet.
func (s *Server) getHash(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	hash, err := s.hashes.Get(id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	io.WriteString(w, hash)
}

// getStats returns request statistics for the /hash endpoints as JSON.
func (s *Server) getStats(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(s.stats.Snapshot()); err != nil {
		log.Printf("stats: encoding response: %v", err)
	}
}

// requestShutdown asks the server to shut down gracefully and returns 202 immediately.
func (s *Server) requestShutdown(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusAccepted)
	io.WriteString(w, http.StatusText(http.StatusAccepted))
	s.shutdown()
}

// tracked records the duration of every successful (2xx) request handled by next.
func (s *Server) tracked(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(sw, r)
		if sw.status >= 200 && sw.status < 300 {
			s.stats.Record(time.Since(start))
		}
	})
}

// statusWriter captures the status code written by a handler.
type statusWriter struct {
	http.ResponseWriter
	status      int
	wroteHeader bool
}

func (w *statusWriter) WriteHeader(code int) {
	if !w.wroteHeader {
		w.status = code
		w.wroteHeader = true
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	w.wroteHeader = true
	return w.ResponseWriter.Write(b)
}
