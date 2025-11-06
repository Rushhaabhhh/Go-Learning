# Go Runtime & The G-M-P Work-Stealing Scheduler

Go achieves 100,000+ concurrent tasks on a handful of OS threads via an **M:N user-space scheduler** built directly into every Go binary.

---

## 1. The G-M-P Architecture

```mermaid
flowchart TD
    GRQ["Global Run Queue (GRQ)<br/>Mutex-Protected Overflow"]
    NET["Netpoller (epoll / kqueue / IOCP)<br/>Non-Blocking Socket & Timer Waiters"]

    subgraph CPU0["Logical Processor P0 (GOMAXPROCS)"]
        LRQ0["Local Run Queue (LRQ, max 256)"]
        M0["OS Thread M0"]
        G0["Running Goroutine G0 (2 KB initial stack)"]
        M0 --- G0
    end

    subgraph CPU1["Logical Processor P1"]
        LRQ1["Local Run Queue (LRQ, max 256)"]
        M1["OS Thread M1"]
        G1["Running Goroutine G1"]
        M1 --- G1
    end

    GRQ --> LRQ0
    NET -->|Ready I/O Goroutines| LRQ1
    LRQ0 -.->|Work Stealing (steal half)| LRQ1
```

| Entity | Meaning | Key Properties |
| :---: | :--- | :--- |
| **G** | **Goroutine** | Lightweight user-space execution context (~2 KB initial contiguous stack, grows/shrinks dynamically up to 1 GB). |
| **M** | **Machine (OS Thread)** | Real kernel thread managed by the OS scheduler (`pthread`). Must acquire a **P** to execute Go code. |
| **P** | **Processor (Logical Context)** | Holds a lock-free **Local Run Queue (LRQ)** of up to 256 runnable Gs + per-P memory cache (`mcache`). Count defaults to `GOMAXPROCS` (CPU cores). |

---

## 2. Work Stealing & Scheduling Order

When an **M** finishes or parks a goroutine, its attached **P** finds the next runnable **G** in this exact priority order:
1. Check `runnext` slot (1-element LIFO cache for hot ping-pong channel handoffs).
2. Every 61st tick, check the **Global Run Queue (GRQ)** to prevent starvation.
3. Pop from P's own **Local Run Queue (LRQ)** (lock-free, zero contention).
4. Poll the **Netpoller** for non-blocking network/timer completions.
5. **Work Stealing:** Randomly pick another **P** and steal **half** of its Local Run Queue!

---

## 3. Blocking System Calls vs. Network I/O

- **Network I/O & Timers (Fast Path — Netpoller):** When a goroutine reads from a TCP socket or sleeps, the runtime parks **G** onto the OS **Netpoller** (`epoll` on Linux, `kqueue` on macOS, `IOCP` on Windows). Neither **M** nor **P** blocks — **M** immediately runs another goroutine from **P**'s LRQ!
- **Blocking Cgo / File Syscalls (Hand-Off Path):** If **G** enters a blocking OS syscall (like disk `read` or `cgo`), **M** detaches from **P** (`handoffp`). Another idle **M** (or freshly spawned OS thread) picks up **P** so other goroutines keep executing without stalling that CPU core!

---

## 4. Asynchronous Preemption (Go 1.14+)

Prior to Go 1.14, tight CPU loops without function calls could starve other goroutines on the same **P** (cooperative preemption only happened at function prologues). Since Go 1.14, the background `sysmon` thread sends **`SIGURG`** signals to any goroutine running longer than **~10 ms**, asynchronously preempting it at safe points so latency stays predictable!
