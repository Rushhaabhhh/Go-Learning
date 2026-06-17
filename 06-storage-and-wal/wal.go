// Package storage implements a crash-safe binary Write-Ahead Log (WAL) with IEEE
// CRC32 checksums, torn-tail recovery, and a Bitcask-style compacted KVStore.
package storage

import (
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
)

const (
	OpPut    byte = 1
	OpDelete byte = 2

	walHeaderSize = 8 // 4B payloadLen + 4B IEEE CRC32
)

var ErrCorruptRecord = errors.New("corrupt WAL record")

// Record is a single logical mutation appended to the Write-Ahead Log.
type Record struct {
	Op    byte
	Key   []byte
	Value []byte
}

func encodePayload(r Record) []byte {
	// Payload layout: [1B op][4B keyLen][keyBytes][valBytes]
	buf := make([]byte, 1+4+len(r.Key)+len(r.Value))
	buf[0] = r.Op
	binary.BigEndian.PutUint32(buf[1:5], uint32(len(r.Key)))
	copy(buf[5:5+len(r.Key)], r.Key)
	copy(buf[5+len(r.Key):], r.Value)
	return buf
}

func decodePayload(payload []byte) (Record, error) {
	if len(payload) < 5 {
		return Record{}, ErrCorruptRecord
	}
	op := payload[0]
	if op != OpPut && op != OpDelete {
		return Record{}, fmt.Errorf("%w: unknown op %d", ErrCorruptRecord, op)
	}
	keyLen := int(binary.BigEndian.Uint32(payload[1:5]))
	if 5+keyLen > len(payload) {
		return Record{}, ErrCorruptRecord
	}
	key := make([]byte, keyLen)
	copy(key, payload[5:5+keyLen])
	val := make([]byte, len(payload)-(5+keyLen))
	copy(val, payload[5+keyLen:])
	return Record{Op: op, Key: key, Value: val}, nil
}

func encodeFrame(rec Record) []byte {
	payload := encodePayload(rec)
	frame := make([]byte, walHeaderSize+len(payload))
	binary.BigEndian.PutUint32(frame[0:4], uint32(len(payload)))
	binary.BigEndian.PutUint32(frame[4:8], crc32.ChecksumIEEE(payload))
	copy(frame[walHeaderSize:], payload)
	return frame
}
