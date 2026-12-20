# golang-assignment

A small web server that hashes passwords with SHA-512 (base64-encoded) and reports statistics about the hash endpoints.

> **Note:** unsalted SHA-512 is not suitable for storing real user passwords. Use bcrypt, scrypt or argon2 for that. SHA-512 is used here because the assignment requires it.

## Endpoints

The server listens on port `8081`, which is set in `main.go`.

### `POST /hash`: submit a password

- Form-encoded body with a `password` field: `password={password}`. The value is URL-decoded, and whitespace counts as part of the password.
- Returns the request's sequence ID, plus a `Location` header pointing to `/hash/{id}`.
- The hash can be retrieved **5 seconds** after this request returns.

```
curl -i -d "password=angryMonkey" http://localhost:8081/hash
```

### `GET /hash/{id}`: retrieve a hash

- Returns the base64 SHA-512 hash for the given sequence ID.
- Returns `404` if the ID is unknown or the 5-second delay has not passed yet.

```
curl http://localhost:8081/hash/1
```

### `GET /stats`: endpoint statistics

```
curl http://localhost:8081/stats
{"total":4,"average":0}
```

- `total`: number of successful (2xx) requests to `/hash` and `/hash/{id}`.
- `average`: average response time of those requests, in milliseconds.

### `POST /shutdown`: graceful shutdown

- Returns `202 Accepted` immediately. The server then stops accepting new connections and waits up to 30 seconds for in-flight requests to finish.
- `SIGINT` (Ctrl-C) and `SIGTERM` shut the server down the same way.

```
curl -X POST http://localhost:8081/shutdown
```

Hashes and statistics are kept only in memory, so they are lost when the server stops.

## How it works

### Components

`main.go` wires everything together. The handlers depend only on the stores passed into `handlers.New`, so tests can build a server with a fake clock.

```mermaid
flowchart LR
    client([HTTP client])
    sig([SIGINT / SIGTERM])

    subgraph main["main.go"]
        srv["http.Server :8081<br/>with timeouts"]
        wait{{"select: signal,<br/>shutdown trigger,<br/>or serve error"}}
    end

    subgraph handlers["handlers (Server.Routes)"]
        mux["http.ServeMux<br/>404 / 405 built in"]
        tracked["tracked middleware<br/>times 2xx responses"]
        post["createHash<br/>POST /hash"]
        get["getHash<br/>GET /hash/{id}"]
        st["getStats<br/>GET /stats"]
        sd["requestShutdown<br/>POST /shutdown"]
    end

    util["passwordutil<br/>SHA-512 + base64"]
    store[("password.Store<br/>slice of hash + readyAt")]
    rec[("stats.Recorder<br/>count + total duration")]
    trig["shutdown.Trigger<br/>sync.Once, closes channel"]

    client --> srv --> mux
    mux --> tracked
    tracked --> post
    tracked --> get
    mux --> st
    mux --> sd

    post --> util
    post -- "Add(hash)" --> store
    get -- "Get(id)" --> store
    tracked -- "Record(d)" --> rec
    st -- "Snapshot()" --> rec
    sd -- "Request()" --> trig

    trig -. "Done()" .-> wait
    sig -.-> wait
    wait -. "shutdown.Graceful<br/>(30s timeout)" .-> srv
```

### Request lifecycle

```mermaid
sequenceDiagram
    autonumber
    participant C as Client
    participant H as handlers.Server
    participant P as password.Store
    participant R as stats.Recorder
    participant M as main

    C->>H: POST /hash (password=angryMonkey)
    H->>H: ParseForm, then SHA-512 + base64
    H->>P: Add(hash), readyAt = now + 5s
    P-->>H: id = 1
    H-->>C: 200 "1", Location: /hash/1
    H->>R: Record(duration)

    C->>H: GET /hash/1 (before 5s)
    H->>P: Get(1)
    P-->>H: ErrNotReady
    H-->>C: 404 (not recorded in stats)

    C->>H: GET /hash/1 (after 5s)
    H->>P: Get(1)
    P-->>H: hash
    H-->>C: 200 ZEHhWB65...gf7Q==
    H->>R: Record(duration)

    C->>H: GET /stats
    H->>R: Snapshot()
    H-->>C: {"total":2,"average":0}

    C->>H: POST /shutdown
    H-->>C: 202 Accepted
    H->>M: trigger.Request()
    M->>M: server.Shutdown (waits up to 30s for in-flight requests)
```

For the list of recent changes and the reasons behind them, see [CHANGES.md](CHANGES.md).

## Running

Requires Go 1.22 or newer.

```
git clone https://github.com/parthi-jaganathan/golang-assignment.git
cd golang-assignment
go run .
```

## Make targets

```
make test    # go vet + go test -race
make build   # cross-compile into ./bin/<os>-<arch>/pass-server
make pkg     # build, then zip each binary into ./dist
make clean   # remove ./bin and ./dist

./bin/macos-arm64/pass-server
```
