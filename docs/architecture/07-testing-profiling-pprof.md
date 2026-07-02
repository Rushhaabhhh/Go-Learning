# Testing, Benchmarking, `pprof` Profiling & Native Fuzzing

Go ships an entire performance and correctness engineering suite right inside the standard `go test` toolchain.

---

## 1. Idiomatic Go Testing Discipline

- **Table-Driven Tests + Subtests (`t.Run`):** Separate test inputs/expectations from assertion logic so adding edge cases takes one line.
- **Race Detector (`go test -race`):** Always run in CI — detects unsynchronized memory accesses across goroutines with zero false positives.
- **Zero-Allocation Regression Tests (`testing.AllocsPerRun`):** Assert `allocs == 0` directly in unit tests so a future refactor never accidentally introduces heap allocations on a hot path!
- **Temp Files (`t.TempDir()`):** Automatically creates and cleans up isolated per-test directories.

---

## 2. Benchmarking & `benchstat`

```bash
# Run benchmarks with allocation counts & bytes/op
go test -bench=. -benchmem -count=6 ./07-performance-and-testing/... | tee old.txt
```
- Always assign benchmark results to a package-level sink variable (`var sink int`) so the compiler cannot optimize away dead code!
- Never rely on a single benchmark run — collect `-count=6` or `-count=10` and compare with `benchstat old.txt new.txt`.

---

## 3. Production Profiling (`pprof` & `go tool trace`)

| Profile | Command | Diagnoses |
| :--- | :--- | :--- |
| **CPU** | `go test -cpuprofile=cpu.prof -bench=.` | Hot functions burning CPU cycles |
| **Heap / Allocs** | `go test -memprofile=mem.prof -bench=.` | High `alloc_space` / `alloc_objects` causing GC pressure |
| **Goroutines** | `http://localhost:6060/debug/pprof/goroutine?debug=2` | Goroutine leaks & deadlocked waiters |
| **Mutex / Block** | `-mutexprofile=mutex.prof -blockprofile=block.prof` | Lock contention & channel stalls |
| **Execution Tracer** | `go test -trace=trace.out` → `go tool trace trace.out` | G-M-P scheduling latency, GC STW pauses, network poll stalls |

---

## 4. Native Go Fuzzing (`testing.F`)

Since Go 1.18, coverage-guided fuzzing is built into `go test`:
```go
func FuzzParseLogLine(f *testing.F) {
    f.Add("INFO ts=1700000000 msg=ready")
    f.Fuzz(func(t *testing.T, line string) {
        _, _ = ParseLogLineZeroAlloc(line) // must never panic!
    })
}
```
Run locally with:
```bash
go test -fuzz=FuzzParseLogLine -fuzztime=10s ./07-performance-and-testing/...
```

See executable zero-alloc parsers, benchmarks, and fuzzers in [`07-performance-and-testing/`](../../07-performance-and-testing/README.md).
