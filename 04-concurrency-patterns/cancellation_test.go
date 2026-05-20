package concpatterns

import (
	"context"
	"testing"
)

func TestSemaphoreCanceledAcquire(t *testing.T) {
	sem := NewSemaphore(1)
	if err := sem.Acquire(context.Background()); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := sem.Acquire(ctx); err != context.Canceled {
		t.Fatalf("got %v", err)
	}
	sem.Release()
}
