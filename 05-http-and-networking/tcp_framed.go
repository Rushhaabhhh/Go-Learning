package httpnet

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
	"time"
)

const MaxTCPFrameBytes = 1 << 20 // 1 MiB frame ceiling

var ErrFrameTooLarge = errors.New("tcp frame exceeds maximum size")

// WriteFrame writes a 4-byte big-endian length prefix followed by payload to w.
func WriteFrame(w io.Writer, payload []byte) error {
	if len(payload) > MaxTCPFrameBytes {
		return ErrFrameTooLarge
	}
	var header [4]byte
	binary.BigEndian.PutUint32(header[:], uint32(len(payload)))
	if _, err := w.Write(header[:]); err != nil {
		return err
	}
	if len(payload) > 0 {
		if _, err := w.Write(payload); err != nil {
			return err
		}
	}
	return nil
}

// ReadFrame reads a single length-prefixed frame from r using io.ReadFull to
// handle arbitrary TCP stream fragmentation cleanly.
func ReadFrame(r io.Reader) ([]byte, error) {
	var header [4]byte
	if _, err := io.ReadFull(r, header[:]); err != nil {
		return nil, err
	}
	size := binary.BigEndian.Uint32(header[:])
	if size > MaxTCPFrameBytes {
		return nil, fmt.Errorf("%w: %d bytes", ErrFrameTooLarge, size)
	}
	buf := make([]byte, size)
	if _, err := io.ReadFull(r, buf); err != nil {
		return nil, err
	}
	return buf, nil
}

// FramedEchoServer runs a length-prefixed binary TCP echo server on an ephemeral loopback port.
type FramedEchoServer struct {
	ln net.Listener
	wg sync.WaitGroup
}

func StartFramedEchoServer(ctx context.Context) (*FramedEchoServer, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	srv := &FramedEchoServer{ln: ln}

	// Close listener automatically when ctx is cancelled
	go func() {
		<-ctx.Done()
		_ = ln.Close()
	}()

	srv.wg.Add(1)
	go func() {
		defer srv.wg.Done()
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			srv.wg.Add(1)
			go srv.handleConn(conn)
		}
	}()
	return srv, nil
}

func (s *FramedEchoServer) Addr() string { return s.ln.Addr().String() }

func (s *FramedEchoServer) Close() {
	_ = s.ln.Close()
	s.wg.Wait()
}

func (s *FramedEchoServer) handleConn(conn net.Conn) {
	defer s.wg.Done()
	defer conn.Close()

	for {
		_ = conn.SetDeadline(time.Now().Add(2 * time.Second))
		frame, err := ReadFrame(conn)
		if err != nil {
			return
		}
		if err := WriteFrame(conn, frame); err != nil {
			return
		}
	}
}
