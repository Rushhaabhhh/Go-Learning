# Track 01 — Core Language Idioms, Alignment & Error Handling

Bridges `GolangBasics/` into production Go idioms:

- [slices_maps.go](slices_maps.go) — `unsafe.Sizeof` struct padding comparison (`24B → 16B`), 3-index full-slice expressions (`s[low:high:high]`) preventing backing-array corruption, UTF-8 rune reversal, and deterministic sorted map keys.
- [interfaces_errors.go](interfaces_errors.go) — Proof of the classic **typed-nil interface trap** vs safe `nil` return, `%w` wrapping with `errors.Is` / `errors.As` / `errors.Join`, and the **Functional Options** pattern.
- [core_test.go](core_test.go) — Table-driven unit tests verifying every invariant.

```bash
go test -v ./01-core-language/...
```
