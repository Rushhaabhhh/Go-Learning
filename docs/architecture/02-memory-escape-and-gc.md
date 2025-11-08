# Memory Management, Escape Analysis & Tri-Color Garbage Collection

Building on your alignment and stack/heap notes in [`GolangBasics/README.md`](../../GolangBasics/README.md), this guide explains **how the Go compiler decides stack vs. heap** and **how Go's concurrent GC keeps pauses under 500 microseconds**.

---

## 1. Escape Analysis (`go build -gcflags="-m"`)

In Go, taking the address of a variable (`&x`) does **NOT** automatically place it on the heap! The compiler runs static **escape analysis** to prove whether a pointer can outlive its stack frame.

### Common Reasons a Value Escapes to the Heap
1. **Returning a pointer** to a local variable (`return &user`).
2. **Assigning to an interface** (`fmt.Println(x)` boxes `x` into `any` if the callee retains or dynamically dispatches it).
3. **Sending a pointer on a channel** or capturing a variable mutated inside a goroutine closure.
4. **Dynamic slice capacity** (`make([]byte, n)` when `n` is unknown at compile time or exceeds ~64 KB).
5. **Storing a pointer inside a heap-allocated struct, map, or slice.**

Inspect escape decisions directly on any package in this repo:
```bash
go build -gcflags="-m" ./01-core-language
```

---

## 2. Struct Field Ordering & Alignment Padding

On 64-bit architectures, CPU word alignment requires:
- `bool` / `int8`: 1-byte boundary
- `int16`: 2-byte boundary
- `int32` / `float32`: 4-byte boundary
- `int64` / `float64` / pointers / `string` / slices: 8-byte boundary

```go
// Unaligned: 24 bytes (1 + 7 pad + 8 + 1 + 7 pad)
type BadLayout struct {
    FlagA bool   // offset 0  (1 byte + 7 padding)
    Count int64  // offset 8  (8 bytes)
    FlagB bool   // offset 16 (1 byte + 7 trailing padding)
}

// Aligned: 16 bytes (8 + 1 + 1 + 6 pad) — 33% RAM savings!
type GoodLayout struct {
    Count int64  // offset 0 (8 bytes)
    FlagA bool   // offset 8 (1 byte)
    FlagB bool   // offset 9 (1 byte + 6 trailing padding)
}
```
See live `unsafe.Sizeof` assertions in [`01-core-language/slices_maps.go`](../../01-core-language/slices_maps.go).

---

## 3. Concurrent Tri-Color Mark-and-Sweep GC

Go uses a **non-moving, concurrent, tri-color mark-and-sweep** garbage collector optimized for ultra-low tail latency (typically <0.5 ms Stop-The-World pauses):

```mermaid
flowchart LR
    STW1["1. Mark Setup (STW ~50µs)<br/>Enable Hybrid Write Barrier"] --> MARK["2. Concurrent Mark<br/>Workers scan roots: White -> Grey -> Black<br/>Mutators keep running"]
    MARK --> STW2["3. Mark Termination (STW ~50µs)<br/>Flush per-P caches, disable Write Barrier"]
    STW2 --> SWEEP["4. Concurrent Sweep<br/>Reclaim remaining White objects lazily"]
```

- **White:** Candidate for reclamation (unvisited).
- **Grey:** Reachable, but its child pointers have not been scanned yet.
- **Black:** Reachable and all direct child pointers have been scanned.
- **Hybrid Write Barrier:** Prevents a running goroutine from hiding a live White pointer behind an already-Black object during concurrent marking.

---

## 4. Tuning GC: `GOGC` & `GOMEMLIMIT`

| Knob | Default | Meaning |
| :--- | :---: | :--- |
| **`GOGC`** | `100` | Trigger next GC cycle when live heap grows by +100% (2× previous live heap). Higher = less CPU, more RAM. |
| **`GOMEMLIMIT`** (Go 1.19+) | `math.MaxInt64` | Soft memory ceiling (e.g., `GOMEMLIMIT=1800MiB` in a 2 GiB container). Allows setting `GOGC=off` or high `GOGC` while preventing OOM kills! |
