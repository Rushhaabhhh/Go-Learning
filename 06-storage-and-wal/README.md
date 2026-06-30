# Track 06 — Storage Internals, CRC32 Write-Ahead Log & Compaction

A crash-safe, Bitcask-style log-structured key-value engine written in pure Go stdlib:

- [wal.go](wal.go) — Append-only binary WAL (`[4B len][4B IEEE CRC32][1B op][4B keyLen][key][val]`), `fsync` durability, and automatic torn-tail truncation on startup replay.
- [kvstore.go](kvstore.go) — Durable `KVStore` combining an in-memory map, WAL, lexicographical `ScanPrefix`, and atomic `Compact()` (temp file + `fsync` + `os.Rename`).
- [storage_test.go](storage_test.go) — `t.TempDir()` persistence, crash recovery, and >90% compaction reclamation tests.

```bash
go test -race -v ./06-storage-and-wal/...
```
