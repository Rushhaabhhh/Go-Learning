# Track 07 — Performance Engineering, Benchmarking & Native Fuzzing

Hands-on demonstrations of measuring and eliminating Go heap allocations:

- [alloc_patterns.go](alloc_patterns.go) — Side-by-side `JoinNaive` vs `JoinBuilderPrealloc`, slice preallocation, and zero-allocation `ParseLogLineZeroAlloc` using `strings.Cut`.
- [perf_test.go](perf_test.go) — `testing.AllocsPerRun` regression guard enforcing **0 allocs/op**, `testing.B` benchmarks with `b.ReportAllocs()`, and native Go `FuzzParseLogLine(f *testing.F)`.

```bash
go test -v ./07-performance-and-testing/...
go test -bench=. -benchmem ./07-performance-and-testing/...
go test -fuzz=FuzzParseLogLine -fuzztime=5s ./07-performance-and-testing/...
```
