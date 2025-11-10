# Go Engineering Masterclass (`Go-Learning`)

A comprehensive, systems-first Go (Golang) curriculum progressing from **memory alignment & pointer mechanics** to **Go runtime internals (G-M-P scheduler, escape analysis, tri-color GC)**, **race-tested concurrency patterns**, **production HTTP/TCP networking**, **crash-safe WAL storage engines**, **zero-allocation optimization & fuzzing**, and **distributed systems (Consistent Hashing, Circuit Breakers, Raft)**.

Every single track uses **100% Go standard library** (zero external dependencies) and runs cleanly under `go test -race ./...`.

---

## Learning Roadmap

```mermaid
flowchart LR
    S0["GolangBasics/<br/>Variables, Structs, Pointers<br/>& Memory Notes"] --> T1["01-core-language<br/>Slices, Maps, Alignment<br/>Interfaces & Errors"]
    T1 --> T2["02-generics-and-iterators<br/>RingBuffer, Heap, LRU<br/>Go 1.23 iter.Seq"]
    T2 --> T3["03-concurrency-primitives<br/>ShardedMap, Singleflight<br/>TokenBucket, sync.Pool"]
    T3 --> T4["04-concurrency-patterns<br/>WorkerPool, Pipeline<br/>ErrGroup, PubSub"]
    T4 --> T5["05-http-and-networking<br/>ServeMux API, Middleware<br/>Binary TCP Framing"]
    T5 --> T6["06-storage-and-wal<br/>CRC32 Write-Ahead Log<br/>Crash Recovery & Compaction"]
    T6 --> T7["07-performance-and-testing<br/>Zero-Alloc Hot Paths<br/>Benchmarks & Fuzzing"]
    T7 --> T8["08-distributed-systems<br/>Consistent Hash Ring<br/>Circuit Breaker & Raft"]
```

---

## Track Directory

| Track | Package | Core Topics |
| :---: | :--- | :--- |
| **00** | [`GolangBasics/`](GolangBasics/README.md) | Starter notes: Go philosophy, stack frames vs heap, struct memory alignment, pointers |
| **01** | [`01-core-language/`](01-core-language/README.md) | Slice headers & aliasing traps, UTF-8 runes, struct padding (`unsafe.Sizeof`), interfaces, typed-nil, error wrapping, functional options |
| **02** | [`02-generics-and-iterators/`](02-generics-and-iterators/README.md) | Generic `RingBuffer[T]`, `Set[T]`, `PriorityQueue[T]`, $O(1)$ `LRUCache[K, V]`, Go 1.23+ `iter.Seq` lazy pipelines |
| **03** | [`03-concurrency-primitives/`](03-concurrency-primitives/README.md) | Lock-striped `ShardedMap`, `Singleflight` request coalescing, `TokenBucket` limiter, `sync.Pool` buffers, atomics |
| **04** | [`04-concurrency-patterns/`](04-concurrency-patterns/README.md) | Bounded `WorkerPool`, `FanOut`/`FanIn` pipelines, fail-fast `ErrGroup`, weighted `Semaphore`, typed `PubSub` broker |
| **05** | [`05-http-and-networking/`](05-http-and-networking/README.md) | Composable `http.Handler` middleware (`slog`, recovery, rate-limit), Go 1.22+ `ServeMux` REST API, length-prefixed binary TCP framing |
| **06** | [`06-storage-and-wal/`](06-storage-and-wal/README.md) | Append-only CRC32 Write-Ahead Log (WAL), torn-tail crash recovery, persistent `KVStore`, atomic log compaction |
| **07** | [`07-performance-and-testing/`](07-performance-and-testing/README.md) | Allocation profiling, `strings.Builder` & preallocation, zero-alloc log parser (`0 allocs/op`), `testing.B` benchmarks & `testing.F` fuzzing |
| **08** | [`08-distributed-systems/`](08-distributed-systems/README.md) | Consistent Hash Ring (virtual nodes), Circuit Breaker, Jittered Backoff Retry, Bulkhead, Raft leader-election simulator |

---

## Architecture & Deep-Dive Guides

- [Curated Go Learning Resources](docs/resources.md) — Official specs, Effective Go, Go Blog, books & GopherCon talks
- [01 — Go Runtime & G-M-P Scheduler](docs/architecture/01-runtime-gmp-scheduler.md)
- [02 — Memory, Escape Analysis & Tri-Color GC](docs/architecture/02-memory-escape-and-gc.md)
- [03 — Slices, Maps & Interface Internals](docs/architecture/03-interfaces-slices-maps.md)
- [04 — Concurrency & The Go Memory Model](docs/architecture/04-concurrency-and-memory-model.md)
- [05 — Production `net/http` & TCP Networking](docs/architecture/05-networking-and-http.md)
- [06 — Storage Engines, WAL & Serialization](docs/architecture/06-storage-and-serialization.md)
- [07 — Testing, Benchmarks, `pprof` & Fuzzing](docs/architecture/07-testing-profiling-pprof.md)
- [08 — Distributed Systems Engineering in Go](docs/architecture/08-distributed-systems-go.md)

---

## Quick Start

```bash
# Run all 8 tracks with the Go race detector enabled
go test -race -v ./...

# Run static analysis and formatting checks
go vet ./...
gofmt -l .

# Run allocation benchmarks in Track 07
go test -bench=. -benchmem ./07-performance-and-testing/...

# Run native Go fuzzer for 10 seconds
go test -fuzz=FuzzParseLogLine -fuzztime=10s ./07-performance-and-testing/...
```
