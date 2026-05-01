# Go Concurrency & The Go Memory Model

> *"Do not communicate by sharing memory; instead, share memory by communicating."* — Rob Pike

Use **channels** to orchestrate ownership transfer, work distribution, and cancellation signals; use **`sync.Mutex` / `sync/atomic`** to guard short-lived in-memory state (caches, counters, sharded maps).

---

## 1. Channel Internals (`runtime.hchan`) & State Matrix

A Go channel is a runtime-managed struct (`hchan`) containing a **circular ring buffer**, a mutex lock, and two doubly-linked wait queues (`sendq` and `recvq`) of parked goroutines (`sudog`).

| Operation | `nil` Channel | Open Channel | Closed Channel |
| :--- | :--- | :--- | :--- |
| **`ch <- v` (Send)** | Blocks forever | Sends (blocks if full) | **PANICS!** |
| **`<-ch` (Receive)** | Blocks forever | Receives (blocks if empty) | Returns `(zero, false)` immediately |
| **`close(ch)`** | **PANICS!** | Closes & wakes all receivers | **PANICS!** |

**Golden Channel Ownership Rule:** Only the **sender** (never the receiver) should close a channel, because closing signals "no more values will be sent."

---

## 2. Go Memory Model — Happens-Before Guarantees

Without explicit synchronization, compilers and CPUs may reorder memory reads/writes across goroutines (causing undefined data races). The Go Memory Model guarantees visibility (`A` happens-before `B`) across these primitives:

1. **Goroutine creation:** The `go` statement happens-before the new goroutine starts executing.
2. **Buffered channel:** The $k$-th send happens-before the $k$-th receive completes; the $k$-th receive happens-before the $(k + C)$-th send completes.
3. **Unbuffered channel:** Receive **completes** happens-before send completes (strict rendezvous).
4. **Channel close:** `close(ch)` happens-before any receive returning the zero value because the channel is closed.
5. **Mutexes:** For any `sync.Mutex` or `sync.RWMutex`, call $n$ to `Unlock()` happens-before call $m$ to `Lock()` returns ($n < m$).
6. **`sync.Once`:** A single call to `f()` inside `once.Do(f)` happens-before any `once.Do(f)` call returns.
7. **`sync/atomic`:** Sequentially consistent atomic operations establish happens-before edges.

Always test concurrent code with **`go test -race ./...`** (ThreadSanitizer instrumentation).

---

## 3. Preventing Goroutine Leaks

> *"Never start a goroutine without knowing how it will stop."* — Dave Cheney

```mermaid
flowchart LR
    CTX["context.Context (Cancel / Timeout)"] --> PROD["Producer Goroutine<br/>select { case out <- v: case <-ctx.Done(): return }"]
    CTX --> WORK["Worker Pool (N bounded workers)"]
    PROD --> WORK
    WORK --> WG["sync.WaitGroup.Wait() -> close(results)"]
```

Every blocking channel send or receive inside a spawned goroutine MUST be paired with `case <-ctx.Done(): return` (or a buffered channel sized for the exact number of writers) so cancelled callers never orphan goroutines forever.

---

## 4. Hands-On Code

- Track 03: [`03-concurrency-primitives`](../../03-concurrency-primitives/README.md) — `ShardedMap`, `Singleflight`, `TokenBucket`, `BufferPool`, atomics.
- Track 04: [`04-concurrency-patterns`](../../04-concurrency-patterns/README.md) — `WorkerPool`, `FanOut`/`FanIn` pipelines, `ErrGroup`, `Semaphore`, `PubSub`.
