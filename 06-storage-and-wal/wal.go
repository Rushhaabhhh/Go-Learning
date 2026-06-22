// Package storage implements a crash-safe binary Write-Ahead Log (WAL) with IEEE
// CRC32 checksums, torn-tail recovery, and a Bitcask-style compacted KVStore.
package storage

import (
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"os"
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

// WAL is an append-only crash-safe log file with fsync durability and CRC32 checks.
type WAL struct {
	path string
	file *os.File
}

func OpenWAL(path string) (*WAL, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0o600)
	if err != nil {
		return nil, err
	}
	return &WAL{path: path, file: f}, nil
}

func (w *WAL) Append(rec Record) error {
	if w.file == nil {
		return os.ErrClosed
	}
	if uint64(len(rec.Key))+uint64(len(rec.Value))+5 > uint64(^uint32(0)) {
		return ErrCorruptRecord
	}
	frame := encodeFrame(rec)

	if _, err := w.file.Write(frame); err != nil {
		return err
	}
	return w.file.Sync()
}

// Replay scans the WAL sequentially from offset 0, returning all valid records.
// If a torn write or checksum mismatch is detected at the tail, the file is cleanly
// truncated back to the last known-good offset and `truncatedTail` is true.
func (w *WAL) Replay() (records []Record, truncatedTail bool, err error) {
	rf, err := os.Open(w.path)
	if err != nil {
		return nil, false, err
	}
	defer rf.Close()

	info, err := rf.Stat()
	if err != nil {
		return nil, false, err
	}
	var validOffset int64
	var header [walHeaderSize]byte

	for {
		_, rerr := io.ReadFull(rf, header[:])
		if rerr == io.EOF {
			break
		}
		if rerr == io.ErrUnexpectedEOF {
			truncatedTail = true
			break
		}
		if rerr != nil {
			return nil, false, rerr
		}

		payloadLen := binary.BigEndian.Uint32(header[0:4])
		expectedCRC := binary.BigEndian.Uint32(header[4:8])

		if int64(payloadLen) > info.Size()-validOffset-walHeaderSize {
			truncatedTail = true
			break
		}
		payload := make([]byte, payloadLen)
		if _, rerr = io.ReadFull(rf, payload); rerr != nil {
			if rerr != io.ErrUnexpectedEOF && rerr != io.EOF {
				return nil, false, rerr
			}
			truncatedTail = true
			break
		}

		if crc32.ChecksumIEEE(payload) != expectedCRC {
			if validOffset+walHeaderSize+int64(payloadLen) < info.Size() {
				return nil, false, ErrCorruptRecord
			}
			truncatedTail = true
			break
		}

		rec, derr := decodePayload(payload)
		if derr != nil {
			return nil, false, derr
		}
		records = append(records, rec)
		validOffset += int64(walHeaderSize) + int64(payloadLen)
	}

	if truncatedTail {
		if err := w.file.Truncate(validOffset); err != nil {
			return nil, true, err
		}
		if err := w.file.Sync(); err != nil {
			return nil, true, err
		}
	}
	return records, truncatedTail, nil
}

func (w *WAL) Size() (int64, error) {
	info, err := os.Stat(w.path)
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}

func (w *WAL) Close() error {
	if w.file == nil {
		return nil
	}
	err := w.file.Close()
	w.file = nil
	return err
}

func encodeFrame(rec Record) []byte {
	payload := encodePayload(rec)
	frame := make([]byte, walHeaderSize+len(payload))
	binary.BigEndian.PutUint32(frame[0:4], uint32(len(payload)))
	binary.BigEndian.PutUint32(frame[4:8], crc32.ChecksumIEEE(payload))
	copy(frame[walHeaderSize:], payload)
	return frame
}
