# Storage Internals, Write-Ahead Logs (WAL) & Compaction

Nearly every durable database (PostgreSQL, etcd, Raft logs, RocksDB, Bitcask, SQLite) relies on an **append-only Write-Ahead Log (WAL)** to turn random in-memory writes into fast sequential disk I/O with crash durability.

---

## 1. Binary WAL Record Format

```
+----------------+----------------+--------+----------------+-----------+------------+
| Payload Length |  IEEE CRC32    |   Op   |   Key Length   | Key Bytes | Val Bytes  |
|   (4B uint32)  |  (4B uint32)   | (1B)   |  (4B uint32)   | (N bytes) | (M bytes)  |
+----------------+----------------+--------+----------------+-----------+------------+
|<------- 8-byte Header --------->|<------------------- Payload -------------------->|
```

### Why Every Single Field Matters
1. **Sequential Append + `fsync`:** Appending to the end of a file avoids random disk seeks, and calling `file.Sync()` flushes OS page caches to durable storage before acknowledging a write.
2. **CRC32 Checksum:** Detects bit flips and **torn writes** (when power fails halfway through writing a record to disk!).
3. **Crash Recovery Replay:** On restart, the engine scans sequentially from offset `0`. When it hits a truncated header/payload or CRC mismatch at the tail, it truncates the WAL cleanly back to the last valid record offset.

---

## 2. Log Compaction (Bitcask / LSM-Tree Pattern)

```mermaid
flowchart LR
    WAL1["Active WAL (4 MB)<br/>k1=v1, k1=v2, k2=v9, DEL(k2), k1=v3"] --> COMP["Compact()<br/>Write only live keys to wal.compact.tmp<br/>+ fsync()"]
    COMP --> SWAP["Atomic os.Rename(tmp, wal.log)<br/>Reclaim dead overwrites & tombstones"]
    SWAP --> WAL2["Compacted WAL (32 B)<br/>k1=v3"]
```

Without compaction, an append-only log grows forever even if you update the same 10 keys a million times. Compaction writes a clean snapshot of only currently live keys into a temporary file, `fsync`s it, and atomically replaces the old WAL via `os.Rename`.

---

## 3. Production `database/sql` Pooling Checklist

When connecting Go services to Postgres/MySQL/SQLite:
- Always configure `db.SetMaxOpenConns(n)`, `db.SetMaxIdleConns(n)`, and `db.SetConnMaxLifetime(d)` (default `MaxOpenConns` is unlimited, which can overwhelm database backends under spikes!).
- Always pass `ctx` (`QueryContext` / `ExecContext`) so cancelled HTTP requests abort slow SQL queries.
- Always `defer rows.Close()` and check `rows.Err()` after iterating `rows.Next()`.

See the complete crash-safe WAL + compacted KV store in [`06-storage-and-wal/`](../../06-storage-and-wal/README.md).
