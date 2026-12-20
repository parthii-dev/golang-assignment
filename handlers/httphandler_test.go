package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/parthi-jaganathan/golang-assignment/handlers/password"
	"github.com/parthi-jaganathan/golang-assignment/handlers/stats"
)

const angryMonkeyHash = "ZEHhWB65gUlzdVwtDQArEyx+KVLzp/aTaRaPlBzYRIFj6vjFdqEb0Q5B8zVKCZ0vKbZPZklJz0Fd7su2A+gf7Q=="

type testEnv struct {
	handler      http.Handler
	now          time.Time
	rec          *stats.Recorder
	shutdownHits int
}

func newTestEnv() *testEnv {
	env := &testEnv{now: time.Unix(0, 0), rec: &stats.Recorder{}}
	store := password.NewStore(5*time.Second, func() time.Time { return env.now })
	env.handler = New(store, env.rec, func() { env.shutdownHits++ }).Routes()
	return env
}

func (e *testEnv) do(method, target string, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	rr := httptest.NewRecorder()
	e.handler.ServeHTTP(rr, req)
	return rr
}

func TestCreateAndGetHash(t *testing.T) {
	env := newTestEnv()

	rr := env.do(http.MethodPost, "/hash", "password=angryMonkey")
	if rr.Code != http.StatusOK {
		t.Fatalf("POST /hash status = %d, want 200", rr.Code)
	}
	if got := rr.Body.String(); got != "1" {
		t.Fatalf("POST /hash body = %q, want %q", got, "1")
	}
	if got := rr.Header().Get("Location"); got != "/hash/1" {
		t.Errorf("Location = %q, want /hash/1", got)
	}

	if rr := env.do(http.MethodGet, "/hash/1", ""); rr.Code != http.StatusNotFound {
		t.Errorf("GET before 5s: status = %d, want 404", rr.Code)
	}

	env.now = env.now.Add(5 * time.Second)
	rr = env.do(http.MethodGet, "/hash/1", "")
	if rr.Code != http.StatusOK || rr.Body.String() != angryMonkeyHash {
		t.Errorf("GET after 5s: (%d, %q), want (200, %q)", rr.Code, rr.Body.String(), angryMonkeyHash)
	}
}

func TestCreateHashDecodesForm(t *testing.T) {
	env := newTestEnv()
	env.do(http.MethodPost, "/hash", "password="+url.QueryEscape("angry Monkey&x"))
	env.do(http.MethodPost, "/hash", "password=angryMonkey&other=1")
	env.now = env.now.Add(5 * time.Second)

	if got := env.do(http.MethodGet, "/hash/2", "").Body.String(); got != angryMonkeyHash {
		t.Errorf("extra form fields changed the hashed password: got %q", got)
	}
	if got := env.do(http.MethodGet, "/hash/1", "").Body.String(); got == angryMonkeyHash {
		t.Error("escaped password was not decoded correctly")
	}
}

func TestCreateHashRejectsBadInput(t *testing.T) {
	env := newTestEnv()
	for _, body := range []string{"", "password=", "pass=abc"} {
		if rr := env.do(http.MethodPost, "/hash", body); rr.Code != http.StatusBadRequest {
			t.Errorf("body %q: status = %d, want 400", body, rr.Code)
		}
	}
	big := "password=" + strings.Repeat("a", maxBodyBytes)
	if rr := env.do(http.MethodPost, "/hash", big); rr.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("oversized body: status = %d, want 413", rr.Code)
	}
}

func TestGetHashUnknownID(t *testing.T) {
	env := newTestEnv()
	for _, path := range []string{"/hash/0", "/hash/1", "/hash/abc"} {
		if rr := env.do(http.MethodGet, path, ""); rr.Code != http.StatusNotFound {
			t.Errorf("GET %s: status = %d, want 404", path, rr.Code)
		}
	}
}

func TestRoutingErrors(t *testing.T) {
	env := newTestEnv()
	cases := []struct {
		method, path string
		want         int
	}{
		{http.MethodGet, "/", http.StatusNotFound},
		{http.MethodGet, "/unknown", http.StatusNotFound},
		{http.MethodGet, "/hash", http.StatusMethodNotAllowed},
		{http.MethodPost, "/hash/1", http.StatusMethodNotAllowed},
		{http.MethodPost, "/stats", http.StatusMethodNotAllowed},
		{http.MethodGet, "/shutdown", http.StatusMethodNotAllowed},
	}
	for _, c := range cases {
		if rr := env.do(c.method, c.path, ""); rr.Code != c.want {
			t.Errorf("%s %s: status = %d, want %d", c.method, c.path, rr.Code, c.want)
		}
	}
}

func TestStatsCountOnlySuccessfulRequests(t *testing.T) {
	env := newTestEnv()
	env.do(http.MethodPost, "/hash", "password=angryMonkey") // success
	env.do(http.MethodPost, "/hash", "password=")            // 400
	env.do(http.MethodGet, "/hash/1", "")                    // 404 (not ready)
	env.do(http.MethodGet, "/hash/99", "")                   // 404
	env.now = env.now.Add(5 * time.Second)
	env.do(http.MethodGet, "/hash/1", "") // success

	rr := env.do(http.MethodGet, "/stats", "")
	if ct := rr.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
	var got stats.Stats
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decoding stats: %v", err)
	}
	if got.TotalRequests != 2 {
		t.Errorf("total = %d, want 2", got.TotalRequests)
	}
}

func TestShutdown(t *testing.T) {
	env := newTestEnv()
	for i := 0; i < 2; i++ {
		if rr := env.do(http.MethodPost, "/shutdown", ""); rr.Code != http.StatusAccepted {
			t.Errorf("POST /shutdown status = %d, want 202", rr.Code)
		}
	}
	if env.shutdownHits != 2 {
		t.Errorf("shutdown callback called %d times, want 2", env.shutdownHits)
	}
}
