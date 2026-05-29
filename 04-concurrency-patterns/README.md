# Track 04 — Concurrency Patterns & Context Cancellation

Idiomatic, leak-free Go concurrency architectures built with channels, `context.Context`, and `sync.WaitGroup`:

```mermaid
flowchart LR
    GEN["Generate(ctx, jobs)"] --> W1["Worker 1"]
    GEN --> W2["Worker 2"]
    GEN --> WN["Worker N"]
    W1 --> FI["FanIn(ctx)"]
    W2 --> FI
    WN --> FI
    FI --> OUT["Closed Results Channel"]
```

- [patterns.go](patterns.go) — `WorkerPool`, `Generate` / `Stage` / `FanIn` pipelines, fail-fast `ErrGroup`, context-aware `Semaphore`, and non-blocking `PubSub[T]`.
- [patterns_test.go](patterns_test.go) — Race-detector stress tests for cancellation, backpressure, concurrency limits, and safe unsubscribes.

```bash
go test -race -v ./04-concurrency-patterns/...
```

See the [shutdown checklist](shutdown.md) when composing stages.
