package storage

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

// KVStore is a durable, thread-safe log-structured key-value database combining
// an in-memory index, a CRC32 Write-Ahead Log, and atomic log compaction.
type KVStore struct {
	mu            sync.RWMutex
	walPath       string
	wal           *WAL
	index         map[string][]byte
	recoveredTail bool
}

func OpenKVStore(walPath string) (*KVStore, error) {
	wal, err := OpenWAL(walPath)
	if err != nil {
		return nil, err
	}
	recs, truncated, err := wal.Replay()
	if err != nil {
		_ = wal.Close()
		return nil, err
	}

	idx := make(map[string][]byte, len(recs))
	for _, r := range recs {
		switch r.Op {
		case OpPut:
			valCopy := make([]byte, len(r.Value))
			copy(valCopy, r.Value)
			idx[string(r.Key)] = valCopy
		case OpDelete:
			delete(idx, string(r.Key))
		}
	}

	return &KVStore{
		walPath:       walPath,
		wal:           wal,
		index:         idx,
		recoveredTail: truncated,
	}, nil
}

func (db *KVStore) RecoveredCorruptTail() bool { return db.recoveredTail }

func (db *KVStore) Set(key string, value []byte) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	if err := db.wal.Append(Record{Op: OpPut, Key: []byte(key), Value: value}); err != nil {
		return err
	}
	valCopy := make([]byte, len(value))
	copy(valCopy, value)
	db.index[key] = valCopy
	return nil
}

func (db *KVStore) Get(key string) ([]byte, bool) {
	db.mu.RLock()
	defer db.mu.RUnlock()
	v, ok := db.index[key]
	if !ok {
		return nil, false
	}
	out := make([]byte, len(v))
	copy(out, v)
	return out, true
}

func (db *KVStore) Delete(key string) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	if err := db.wal.Append(Record{Op: OpDelete, Key: []byte(key)}); err != nil {
		return err
	}
	delete(db.index, key)
	return nil
}

// ScanPrefix returns all live keys starting with `prefix` in deterministic lexicographical order.
func (db *KVStore) ScanPrefix(prefix string) []string {
	db.mu.RLock()
	defer db.mu.RUnlock()

	var keys []string
	for k := range db.index {
		if strings.HasPrefix(k, prefix) {
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)
	return keys
}

// Compact writes a fresh minimal WAL containing only currently live keys to a temporary
// file, fsyncs it, and atomically swaps it over the active WAL to reclaim disk space.
func (db *KVStore) Compact() error {
	db.mu.Lock()
	defer db.mu.Unlock()

	if db.wal.file == nil {
		return os.ErrClosed
	}
	dir, err := os.Open(filepath.Dir(db.walPath))
	if err != nil {
		return err
	}
	defer dir.Close()

	file, err := os.CreateTemp(filepath.Dir(db.walPath), ".wal-compact-*")
	if err != nil {
		return err
	}
	tmp := &WAL{path: file.Name(), file: file}
	defer func() {
		if tmp != db.wal {
			_ = tmp.Close()
			_ = os.Remove(tmp.path)
		}
	}()
	keys := db.sortedKeys()
	for _, key := range keys {
		if err := tmp.Append(Record{Op: OpPut, Key: []byte(key), Value: db.index[key]}); err != nil {
			return err
		}
	}
	if err := file.Sync(); err != nil {
		return err
	}
	if err := os.Rename(tmp.path, db.walPath); err != nil {
		return err
	}
	previous := db.wal
	tmp.path = db.walPath
	db.wal = tmp
	return errors.Join(dir.Sync(), previous.Close())
}

func (db *KVStore) sortedKeys() []string {
	keys := make([]string, 0, len(db.index))
	for key := range db.index {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}

func (db *KVStore) WALSize() (int64, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()
	return db.wal.Size()
}

func (db *KVStore) Close() error {
	db.mu.Lock()
	defer db.mu.Unlock()
	return db.wal.Close()
}
