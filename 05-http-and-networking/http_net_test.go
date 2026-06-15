package httpnet

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestTaskAPICrudMiddlewareAndPanicRecovery(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	api := NewTaskAPI()
	handler := Chain(
		api.Routes(),
		WithRequestID(),
		WithRecovery(logger),
		WithLogging(logger),
	)

	srv := httptest.NewServer(handler)
	defer srv.Close()

	// 1. Unknown JSON field rejected by DisallowUnknownFields
	badResp, err := srv.Client().Post(srv.URL+"/tasks", "application/json", strings.NewReader(`{"title":"ok","bogus":1}`))
	if err != nil {
		t.Fatal(err)
	}
	badResp.Body.Close()
	if badResp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for unknown field, got %d", badResp.StatusCode)
	}

	// 2. Create task
	resp, err := srv.Client().Post(srv.URL+"/tasks", "application/json", strings.NewReader(`{"title":"Learn Go net/http"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 Created, got %d", resp.StatusCode)
	}
	if resp.Header.Get("X-Request-ID") == "" {
		t.Fatalf("expected X-Request-ID header from middleware")
	}
	var created Task
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		t.Fatal(err)
	}

	// 3. Get by Go 1.22 path wildcard GET /tasks/{id}
	getResp, err := srv.Client().Get(srv.URL + "/tasks/" + created.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer getResp.Body.Close()
	if getResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", getResp.StatusCode)
	}

	// 4. Recovery middleware turns handler panic into clean 500 JSON
	panicResp, err := srv.Client().Get(srv.URL + "/panic")
	if err != nil {
		t.Fatal(err)
	}
	defer panicResp.Body.Close()
	if panicResp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("expected 500 from recovery middleware, got %d", panicResp.StatusCode)
	}
}

func TestRateLimitMiddleware(t *testing.T) {
	h := Chain(
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		}),
		WithRateLimit(2),
	)
	for i := 0; i < 3; i++ {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
		want := http.StatusOK
		if i == 2 {
			want = http.StatusTooManyRequests
		}
		if rec.Code != want {
			t.Fatalf("request %d: status = %d, want %d", i, rec.Code, want)
		}
	}
}

func TestFramedTCPEchoServerOverLoopback(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	srv, err := StartFramedEchoServer(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()

	conn, err := net.DialTimeout("tcp", srv.Addr(), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	messages := [][]byte{
		[]byte("frame-one"),
		bytes.Repeat([]byte("go-tcp-"), 512),
		[]byte("final-frame"),
	}
	for _, msg := range messages {
		if err := WriteFrame(conn, msg); err != nil {
			t.Fatalf("WriteFrame failed: %v", err)
		}
		got, err := ReadFrame(conn)
		if err != nil {
			t.Fatalf("ReadFrame failed: %v", err)
		}
		if !bytes.Equal(got, msg) {
			t.Fatalf("echo mismatch: got %d bytes, want %d bytes", len(got), len(msg))
		}
	}
}
