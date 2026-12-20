# Change notes

This file records what changed in the code-quality pass on the `improve-code-quality` branch, and why. For how the code fits together, see [How it works](README.md#how-it-works) in the README.

## Bug fixes

| What changed | Why |
|---|---|
| `POST /hash` sets the `Location` header **before** writing the response. | The header was set after `WriteHeader`/`Write`. Go sends headers at that point, so `Location` was silently dropped and clients never received it. |
| The 5-second delay moved from `GET /hash/{id}` to the stored hash. The store now records a "ready at" time on POST, and GET returns `404` until that time passes. | Every GET used to sleep for 5 seconds. This blocked a goroutine per request, inflated the `/stats` average, and didn't match the intended behaviour ("the hash is available 5 seconds after it was submitted"). |
| Stats are recorded only for successful (2xx) responses, through the `tracked` middleware in `handlers/httphandler.go`. | The old `defer` ran before validation, so `400` and `404` responses were counted too, contradicting the README's "successful requests only". |
| Shutdown uses `shutdown.Trigger` (a `sync.Once` that closes a channel) instead of sending on an unbuffered channel. | A second `/shutdown` request blocked forever on the channel send. `server.Shutdown` waits for active handlers, so that blocked handler made shutdown hang. |
| `server.Shutdown` gets a 30-second timeout (`context.WithTimeout`). | The old code used `context.WithCancel`, which never expires, so one stuck request could keep the process alive indefinitely. |
| SIGINT (Ctrl-C) and SIGTERM trigger the same graceful shutdown, using `signal.NotifyContext`. | Before, a signal killed the process immediately and dropped requests that were still in progress. This also covers `docker stop` and Kubernetes. |
| `http.ErrServerClosed` from `ListenAndServe` is no longer treated as an error, and a real startup failure (for example, the port is already in use) now exits with `log.Fatalf`. | Every normal shutdown used to log "something went wrong when starting server". |
| Makefile: each platform gets its own zip, the Windows binary is named `.exe`, and `.PHONY` was added. A `test` target was added and the stray `mkdir dist` in `build` was removed. | Both macOS binaries were zipped with `-j` under the same name `pass-server` into one zip, so the second binary overwrote the first. |
| Tests use isolated, injected stores, wait for their goroutines with `sync.WaitGroup`, and no longer capture loop variables. | `TestGetEmptyStats` failed because other tests left data in the global state. `go vet` failed on captured loop variables, and the "concurrent" tests finished before their goroutines ran, so they tested nothing. |

## Correctness and security

| What changed | Why |
|---|---|
| The body is parsed with `r.ParseForm()` / `r.PostForm.Get("password")`. | The old prefix check didn't URL-decode the value, so `password=a%20b` hashed the literal text `a%20b`. It also hashed everything after the prefix, so `password=x&foo=1` hashed `x&foo=1`. |
| The request body is capped at 1 MiB with `http.MaxBytesReader`; larger bodies get `413`. | `ioutil.ReadAll` on an unbounded body let any client exhaust the server's memory. |
| The password is no longer passed through `strings.TrimSpace`. | Trimming silently changed the password, so `" secret "` and `"secret"` produced the same hash. Now only an empty password is rejected. |
| Hashes and passwords are no longer logged. | Logs are often shipped and retained widely. Password hashes don't belong in them. |
| `http.Server` has `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout` and `IdleTimeout`. | Without timeouts, slow or idle clients can hold connections open indefinitely (slowloris). |
| `/shutdown` accepts `POST` only. | A `GET` must not change server state. Browsers, link previewers and crawlers can issue GETs unprompted. |
| A README note says unsalted SHA-512 is not suitable for real password storage. | It's fast and unsalted, so it's easy to brute-force. The assignment requires it, so it stays, but readers should know. bcrypt, scrypt or argon2 are the right tools for real password storage. |

## Simplification and idiomatic Go

| What changed | Why |
|---|---|
| Packages were renamed: `httphandler` → `handlers`, `passwordHandler` → `password`, `statsHandler` → `stats`, `shutdownHandler` → `shutdown`. `utils/` moved to `passwordutil/`. | Go package names are lowercase, single words, and match their directory. Mismatched names make imports confusing. |
| `password.Store` is one mutex plus a slice. The ID is the slice index + 1. | The old two-map "dedup" saved nothing, because Go strings already share memory. It took two locks per call and derived the ID from `len(map)`, which breaks if entries are ever deleted. |
| `stats.Recorder` keeps a `count` and a `time.Duration` total, and converts to milliseconds only in `Snapshot()`. | Each request used to be truncated to whole milliseconds before it was summed, so sub-millisecond requests counted as 0ms. A `map[string]int` for two fixed fields was also an unnecessary indirection. |
| Handlers are methods on `handlers.Server`, which receives its store, recorder and shutdown callback through `handlers.New`. | Package-level globals made tests interfere with each other. With injection, each test gets a fresh server and a fake clock. |
| `go.mod` now requires Go 1.22, and routes are declared as `"POST /hash"`, `"GET /hash/{id}"` and so on. | The mux now does method checks, path-parameter parsing (`r.PathValue("id")`), 404 and 405 itself. That removed the hand-written `if r.Method != ...` and `TrimPrefix` code. |
| The panic/recover block and `errorResponse` type were removed, along with the unused `defaultStatusCode`. | Nothing ever panicked with an `errorResponse`, and `net/http` already recovers from handler panics. |
| `ioutil.ReadAll` → `io.ReadAll` (now handled by `ParseForm`), `time.Now().Sub` → `time.Since`, and error strings start in lowercase. | `ioutil` is deprecated, and these follow standard Go style and lint rules (ST1005). |

## Tests and docs

- **New tests:** `handlers/httphandler_test.go` covers every endpoint through `httptest`. That includes the 5-second delay (with a fake clock, so the test doesn't actually wait), form decoding, bad input, oversized bodies, 404/405 routing, stats counting and repeated shutdown requests. `handlers/shutdown/shutdown_test.go` checks that `Trigger` is idempotent.
- **README:** the GOPATH / `go get` instructions are replaced with `go run .`, the `.bin/` path and the typos are fixed, and `sudo make` is dropped.

## Behaviour changes that may affect clients

- **`/shutdown` is `POST` only.** `GET` now returns `405`.
- **`POST /hash` needs a form body** (`Content-Type: application/x-www-form-urlencoded`, which `curl -d` sends). A raw body without that header is now rejected with `400`.
- **The `average` in `/stats` is usually `0`.** Without the artificial sleep, requests finish in well under a millisecond and the field is still whole milliseconds. Switching it to microseconds would make it more useful, if the API contract allows.
- **`GET /hash/{id}` responds immediately.** It returns `404` until 5 seconds after the POST, then the hash, instead of always waiting 5 seconds.
