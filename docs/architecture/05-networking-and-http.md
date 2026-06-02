# Production `net/http` Services & Binary TCP Networking

Go's `net/http` standard library is production-ready out of the box (backing Kubernetes API servers, Docker, Prometheus, and Cloudflare services). Understanding its lifecycle, timeouts, and stream framing is essential for every Go backend engineer.

---

## 1. Never Use `http.ListenAndServe` in Production

The package-level `http.ListenAndServe` uses a zero-value `http.Server` with **no timeouts** — making your service trivially vulnerable to Slowloris connection exhaustion! Always construct an explicit `*http.Server`:

```go
srv := &http.Server{
    Addr:              ":8080",
    Handler:           handler,
    ReadHeaderTimeout: 5 * time.Second,  // defends against Slowloris headers
    ReadTimeout:       15 * time.Second, // full request body ceiling
    WriteTimeout:      15 * time.Second, // response write deadline
    IdleTimeout:       60 * time.Second, // keep-alive socket eviction
}
```

---

## 2. Composable Middleware Pipeline (`func(http.Handler) http.Handler`)

```mermaid
flowchart LR
    REQ["HTTP Request"] --> RID["RequestID<br/>X-Request-ID"]
    RID --> REC["Recovery<br/>catch panic -> 500 JSON"]
    REC --> LOG["Structured Logging<br/>log/slog + status capture"]
    LOG --> RL["RateLimit<br/>TokenBucket -> 429"]
    RL --> MUX["Go 1.22+ ServeMux<br/>GET /tasks/{id}"]
```

### Go 1.22+ Enhanced `http.ServeMux`
Since Go 1.22, the standard library router supports HTTP method matching AND path wildcards natively without third-party routers:
- `mux.HandleFunc("GET /tasks/{id}", h.getTask)` -> read wildcard via `r.PathValue("id")`
- Automatic `405 Method Not Allowed` with `Allow` header when a path matches a different HTTP verb!

### Input Hardening Rules
1. Wrap every request body in `http.MaxBytesReader(w, r.Body, maxBytes)` to stop unbounded memory exhaustion.
2. Enable `dec.DisallowUnknownFields()` when decoding JSON API payloads so typos fail fast with `400 Bad Request`.
3. Drain and `Close()` client `resp.Body` on outbound `http.Client` calls so TCP keep-alive connections return cleanly to the `http.Transport` pool!

---

## 3. Graceful Shutdown

On `SIGINT` / `SIGTERM`, call `srv.Shutdown(ctx)` with a bounded drain deadline (e.g., 15 seconds):
1. Stops accepting new TCP connections immediately.
2. Waits for in-flight HTTP handlers to complete cleanly.
3. Closes idle keep-alive sockets without dropping active user requests.

---

## 4. TCP Stream Framing

TCP is a **byte stream**, NOT a message protocol: one `Write(100 bytes)` on the sender may arrive as two `Read`s of 40 + 60 bytes on the receiver (or coalesce with the next message!). Always frame messages explicitly — e.g., **4-byte big-endian length prefix + payload**, bounded by a maximum frame size (`maxFrameBytes`) to prevent OOM DoS attacks.

See executable code and live tests in [`05-http-and-networking/`](../../05-http-and-networking/README.md).
