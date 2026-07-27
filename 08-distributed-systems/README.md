# Track 08 — Distributed Systems Engineering in Go

Pure-Go implementations of four cloud-native infrastructure building blocks:

- [consistent_hash.go](consistent_hash.go) — `HashRing` with configurable virtual nodes and FNV-1a binary search routing.
- [resilience.go](resilience.go) — Three-state `CircuitBreaker` (`Closed → Open → HalfOpen`), context-aware `RetryWithJitter`, and `Bulkhead` concurrency isolation.
- [raft_election.go](raft_election.go) — Deterministic `RaftCluster` & `RaftNode` simulator verifying quorum majority voting, network partitions, term monotonicity, and stale-leader step-down.
- [distributed_test.go](distributed_test.go) — Full test suite verified under `go test -race`.

```bash
go test -race -v ./08-distributed-systems/...
```
