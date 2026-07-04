# Distributed Systems Engineering in Go

Go is the lingua franca of cloud-native infrastructure (Kubernetes, etcd, CockroachDB, Consul, Prometheus, NATS). Track 08 implements four foundational distributed-systems primitives from first principles.

---

## 1. Consistent Hashing with Virtual Nodes

Naive modulo sharding (`hash(key) % N`) remaps nearly **100% of all keys** whenever a single cache or storage node joins or crashes!

- **Consistent Hashing** places both nodes and keys on a `uint32` ring (`0 .. 2^32-1`) and routes each key clockwise to the next node via binary search ($O(\log(N \cdot V))$).
- **Virtual Nodes (`replicas`, e.g., 64–150 per physical server)** eliminate hot spots and guarantee uniform key distribution while keeping remapping near the theoretical optimum of **$1 / N$**.

---

## 2. Resilience Patterns: Circuit Breaker, Jittered Retry & Bulkhead

```mermaid
stateDiagram-v2
    [*] --> Closed
    Closed --> Open: consecutiveFailures >= threshold
    Open --> HalfOpen: elapsed >= cooldown
    HalfOpen --> Closed: probe succeeds
    HalfOpen --> Open: probe fails
```

- **Circuit Breaker:** Fails fast (`ErrCircuitOpen`) when a downstream dependency is degraded, preventing thread/goroutine pile-ups and cascading outages.
- **Exponential Backoff with Full Jitter:** Plain exponential backoff causes synchronized retry storms ("thundering herd"); multiplying by random jitter in `[0, min(cap, base * 2^attempt)]` spreads retries evenly over time while respecting `ctx.Done()`.
- **Bulkhead:** Caps concurrent calls to a single dependency so one slow downstream service cannot exhaust the entire server's connection pool.

---

## 3. Raft Leader Election & Consensus Safety

```mermaid
stateDiagram-v2
    [*] --> Follower
    Follower --> Candidate: election timeout (term++, vote self)
    Candidate --> Leader: receives votes from > N/2 nodes
    Candidate --> Follower: sees term >= currentTerm or Leader heartbeat
    Leader --> Follower: discovers higher term
```

Key Raft safety invariants verified in [`08-distributed-systems/raft_election.go`](../../08-distributed-systems/raft_election.go):
1. **Election Safety:** At most **one** leader can be elected in any given term (guaranteed by strict majority quorum $\lfloor N/2 \rfloor + 1$ and one vote per node per term).
2. **Term Monotonicity:** Any node seeing an RPC with `term > currentTerm` immediately updates its term and reverts to `Follower`.
3. **Split-Vote Recovery:** Randomized election timeouts break symmetric split votes cleanly in subsequent terms.

---

## 4. Hands-On Code

Explore [`08-distributed-systems/`](../../08-distributed-systems/README.md) for runnable implementations and `-race` verified tests.
