# Changelog

All notable additions to **Go-Learning** are documented here.

## Unreleased — Go Engineering Masterclass Expansion

### Architecture & Reference Guides (`docs/`)
- Added curated resource hub ([docs/resources.md](docs/resources.md)) linking official Go specs, Effective Go, Go Memory Model, GC Guide, Ardan Labs, Dave Cheney, and GopherCon talks.
- Added 8 deep-dive architecture guides covering the G-M-P scheduler, escape analysis & tri-color GC, slice/map/interface memory layouts, concurrency & memory model, `net/http` & TCP framing, WAL storage & compaction, `pprof`/benchmarking/fuzzing, and distributed systems engineering.

### 8 Executable Standard-Library Go Tracks
- **Track 01 (`01-core-language`):** Struct alignment savings (`24B → 16B`), 3-index slice aliasing safety, UTF-8 rune reversal, sorted map iteration, typed-nil interface trap, `%w` error wrapping (`Is`/`As`/`Join`), and functional options.
- **Track 02 (`02-generics-and-iterators`):** Generic `RingBuffer[T]`, `Set[T]`, binary min-heap `PriorityQueue[T]`, $O(1)$ `LRUCache[K, V]`, and Go 1.23+ `iter.Seq` lazy pipelines (`Filter`, `Map`, `Take`, `Chunk`, `Naturals`).
- **Track 03 (`03-concurrency-primitives`):** Lock-striped `ShardedMap`, `Singleflight` request coalescing, deterministic `TokenBucket` rate limiter, and bounded `sync.Pool` `BufferPool`.
- **Track 04 (`04-concurrency-patterns`):** Context-aware `WorkerPool`, `Generate`/`Stage`/`FanIn` pipelines, fail-fast `ErrGroup`, `Semaphore`, and non-blocking `PubSub[T]`.
- **Track 05 (`05-http-and-networking`):** Composable HTTP middleware (`WithRequestID`, `WithRecovery`, `WithLogging`, `WithRateLimit`), Go 1.22+ `ServeMux` Task REST API with strict JSON validation, and length-prefixed binary TCP framing over loopback.
- **Track 06 (`06-storage-and-wal`):** Append-only binary WAL with IEEE CRC32 checksums, `fsync` durability, torn-tail crash recovery, and Bitcask-style `KVStore` with atomic log compaction.
- **Track 07 (`07-performance-and-testing`):** Allocation benchmarks (`JoinNaive` vs `JoinBuilderPrealloc`), zero-alloc `ParseLogLineZeroAlloc` verified via `testing.AllocsPerRun`, and native Go `FuzzParseLogLine`.
- **Track 08 (`08-distributed-systems`):** Consistent Hash Ring with virtual nodes, three-state `CircuitBreaker`, `RetryWithJitter`, `Bulkhead`, and deterministic `RaftCluster` leader-election simulator.

### Repository Infrastructure
- Added root `go.mod` (`module github.com/Rushhaabhhh/Go-Learning`), master `README.md`, `.gitignore`, MIT `LICENSE`, and GitHub Actions CI (`.github/workflows/ci.yml`).
- Preserved existing `GolangBasics/` starter module and 735-line notes untouched.
