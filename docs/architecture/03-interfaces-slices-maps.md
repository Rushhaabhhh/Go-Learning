# Slices, Maps & Interface Internals in Go

Understanding the exact 2-word and 3-word runtime headers behind Go's built-in types eliminates the most subtle production bugs.

---

## 1. Slice Header (`reflect.SliceHeader`) — 24 Bytes on 64-bit

A slice is a tiny **3-word value descriptor** pointing into a backing array:
```
+----------+----------+----------+
| Data Ptr |   Len    |   Cap    |   (8B + 8B + 8B = 24 bytes)
+----------+----------+----------+
      |
      v
[ elem0 | elem1 | elem2 | spare3 | spare4 ]
```

### Critical Slice Traps
1. **Shared Backing Array Aliasing:** `sub := base[0:2]` shares `base`'s backing array! Calling `append(sub, 99)` **silently overwrites `base[2]`** because `cap(sub) > len(sub)`!
   - **Fix:** Always use a **full-slice expression** `sub := base[0:2:2]` (which caps `cap(sub) = 2`), forcing any `append` to allocate a fresh array.
2. **Memory Retention Leak:** Slicing a 10 MB buffer down to `header := bigBuf[:16]` keeps the entire 10 MB backing array pinned on the heap! Copy out with `slices.Clone(bigBuf[:16])`.
3. **Growth Formula (Go 1.18+):** Slices double capacity (`2×`) up to 256 elements, then smoothly transition toward `1.25×` growth for large slices.

---

## 2. Map Internals & Swiss Tables (Go 1.24+)

- Maps are reference headers pointing to a hash table on the heap (`map[K]V` passed to a function shares the underlying table; mutating keys is visible to the caller, though a `nil` map panics on write!).
- **Randomized Iteration Order:** Go intentionally randomizes map iteration start offsets on every loop so programs never accidentally depend on hash bucket ordering. Sort keys explicitly (`slices.Sort(maps.Keys(m))`) whenever deterministic output is required.
- **Not Safe for Concurrent Writes:** Concurrent map read + write crashes the runtime with an unrecoverable `fatal error: concurrent map read and map write` (not even `recover()` can catch it!). Protect with `sync.RWMutex`, sharded locks (Track 03), or `sync.Map`.
- **Swiss Tables (Go 1.24+):** Modern Go replaced legacy 8-slot `bmap` buckets with Swiss Table open-addressing + SIMD control bytes, cutting map CPU & memory overhead significantly.

---

## 3. Interface Headers (`eface` & `iface`) & The Typed-Nil Trap

Every Go interface variable is a **2-word (16-byte) fat pointer**:
```
+------------------+------------------+
|  Type Pointer    |   Data Pointer   |
|  (*_type / itab) |   (unsafe.Ptr)   |
+------------------+------------------+
```

### The Famous Typed-Nil Trap
An interface value is `== nil` **ONLY when BOTH words (`type` AND `data`) are `nil`**!

```go
func brokenCheck() error {
    var err *MyCustomError = nil
    return err // ⚠️ Returns interface{type: *MyCustomError, data: nil} != nil !!
}
```
Even though `err` is `nil`, returning it as `error` produces a **non-nil interface** carrying concrete type `*MyCustomError`, so `if err != nil` evaluates to **`true`**!
- **Fix:** Always return explicit `nil` (`return nil`), never a typed nil pointer variable!

---

## 4. Hands-On Code

See every one of these mechanics proven with tests in [`01-core-language/`](../../01-core-language/README.md).
