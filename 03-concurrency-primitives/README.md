# Track 03 — Concurrency Primitives & Lock-Contention Engineering

Zero-dependency implementations of core production synchronization primitives, all verified under `go test -race`:

- [sync_tools.go](sync_tools.go):
  - `ShardedMap[V]` — FNV-1a lock-striped map reducing multi-core `RWMutex` contention
  - `Singleflight[V]` — Request coalescing preventing thundering-herd cache stampedes
  - `TokenBucket` — Thread-safe rate limiter with injectable deterministic clock
  - `BufferPool` — `sync.Pool` wrapper with oversized-buffer discard protection + `atomic.Int64` stats
- [concurrency_test.go](concurrency_test.go) — Multi-goroutine stress tests under `-race`.

```bash
go test -race -v ./03-concurrency-primitives/...
```

## Race verification

Run go test -race -count=1 for tracks 03 and 04.
