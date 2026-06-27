package storage

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestKVStorePersistenceAndPrefixScan(t *testing.T) {
	walPath := filepath.Join(t.TempDir(), "data.wal")

	db, err := OpenKVStore(walPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Set("user:1", []byte("alice")); err != nil {
		t.Fatal(err)
	}
	if err := db.Set("user:2", []byte("bob")); err != nil {
		t.Fatal(err)
	}
	if err := db.Set("order:1", []byte("100")); err != nil {
		t.Fatal(err)
	}
	if err := db.Delete("user:2"); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	// Reopen from disk — simulates clean restart & full WAL replay
	reopened, err := OpenKVStore(walPath)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()

	got, ok := reopened.Get("user:1")
	if !ok || !bytes.Equal(got, []byte("alice")) {
		t.Fatalf("expected user:1=alice, got (%q, %v)", got, ok)
	}
	if _, ok := reopened.Get("user:2"); ok {
		t.Fatalf("expected user:2 to remain deleted after replay")
	}
	if keys := reopened.ScanPrefix("user:"); !slices.Equal(keys, []string{"user:1"}) {
		t.Fatalf("ScanPrefix(user:) = %v, want [user:1]", keys)
	}
}

func TestWALTornTailRecoveryOnSimulatedCrash(t *testing.T) {
	walPath := filepath.Join(t.TempDir(), "crash.wal")

	db, err := OpenKVStore(walPath)
	if err != nil {
		t.Fatal(err)
	}
	_ = db.Set("k1", []byte("v1"))
	_ = db.Set("k2", []byte("v2"))
	_ = db.Close()

	// Simulate power loss mid-write by appending garbage/partial bytes to the WAL tail
	f, err := os.OpenFile(walPath, os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.Write([]byte{0x00, 0x00, 0x00, 0x20, 0xDE, 0xAD, 0xBE, 0xEF, 0x01, 0x02})
	_ = f.Close()

	// Reopen must recover k1 & k2 intact and truncate the torn tail!
	recovered, err := OpenKVStore(walPath)
	if err != nil {
		t.Fatal(err)
	}
	defer recovered.Close()

	if !recovered.RecoveredCorruptTail() {
		t.Fatalf("expected WAL replay to detect and truncate torn tail")
	}
	v2, ok := recovered.Get("k2")
	if !ok || !bytes.Equal(v2, []byte("v2")) {
		t.Fatalf("expected k2=v2 intact after crash recovery, got (%q, %v)", v2, ok)
	}
}

func TestKVStoreCompactionReclaimsOverwritesAndTombstones(t *testing.T) {
	walPath := filepath.Join(t.TempDir(), "compact.wal")

	db, err := OpenKVStore(walPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	// Overwrite the same key 50 times and create/delete 20 temporary keys
	payload := bytes.Repeat([]byte("A"), 200)
	for i := 0; i < 50; i++ {
		if err := db.Set("hot-key", payload); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 20; i++ {
		k := "temp-" + string(rune('a'+i))
		_ = db.Set(k, payload)
		_ = db.Delete(k)
	}

	sizeBefore, err := db.WALSize()
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Compact(); err != nil {
		t.Fatal(err)
	}
	sizeAfter, err := db.WALSize()
	if err != nil {
		t.Fatal(err)
	}
	if sizeAfter >= sizeBefore/10 {
		t.Fatalf("expected >90%% disk savings from compaction: before=%dB after=%dB", sizeBefore, sizeAfter)
	}

	got, ok := db.Get("hot-key")
	if !ok || !bytes.Equal(got, payload) {
		t.Fatalf("hot-key lost or corrupted after compaction")
	}
}
