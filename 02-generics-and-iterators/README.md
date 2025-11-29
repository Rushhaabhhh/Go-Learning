# Track 02 — Generics, Data Structures & Go 1.23+ Push Iterators

Implements reusable, type-safe generic collections and zero-intermediate-allocation lazy pipelines using Go 1.23's `iter.Seq` standard library package:

- [collections.go](collections.go) — `RingBuffer[T]`, `Set[T comparable]`, `PriorityQueue[T]` (binary heap with custom comparator), and $O(1)$ `LRUCache[K, V]`.
- [iterators.go](iterators.go) — Composable lazy `Filter`, `Map`, `Take`, `Chunk`, and infinite `Naturals` push iterators using `iter.Seq[V]`.
- [generics_test.go](generics_test.go) — Verification of wrap-around eviction, heap ordering, LRU refresh, and early-exit lazy pipelines.

```bash
go test -v ./02-generics-and-iterators/...
```
