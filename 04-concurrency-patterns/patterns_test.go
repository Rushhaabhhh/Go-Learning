package concpatterns

import (
	"context"
	"errors"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestWorkerPoolAndFanOutFanInPipeline(t *testing.T) {
	ctx := context.Background()
	jobs := Generate(ctx, 1, 2, 3, 4, 5, 6, 7, 8)
	results := WorkerPool(ctx, 4, jobs, func(_ context.Context, n int) int {
		return n * n
	})

	var got []int
	for v := range results {
		got = append(got, v)
	}
	slices.Sort(got)
	want := []int{1, 4, 9, 16, 25, 36, 49, 64}
	if !slices.Equal(got, want) {
		t.Fatalf("WorkerPool results = %v, want %v", got, want)
	}

	// FanOut (2 stages consuming same generator) -> FanIn
	src := Generate(ctx, 10, 20, 30, 40)
	w1 := Stage(ctx, src, func(n int) int { return n + 1 })
	w2 := Stage(ctx, src, func(n int) int { return n + 1 })
	merged := FanIn(ctx, w1, w2)

	var piped []int
	for v := range merged {
		piped = append(piped, v)
	}
	slices.Sort(piped)
	if !slices.Equal(piped, []int{11, 21, 31, 41}) {
		t.Fatalf("FanIn pipeline = %v, want [11 21 31 41]", piped)
	}
}

func TestErrGroupFailFastCancelsSiblings(t *testing.T) {
	boom := errors.New("downstream rpc failed")
	g, ctx := NewErrGroup(context.Background())

	var siblingCancelled atomic.Bool
	g.Go(func(c context.Context) error {
		<-c.Done()
		siblingCancelled.Store(true)
		return c.Err()
	})
	g.Go(func(_ context.Context) error {
		time.Sleep(10 * time.Millisecond)
		return boom
	})

	err := g.Wait()
	if !errors.Is(err, boom) {
		t.Fatalf("ErrGroup.Wait() = %v, want %v", err, boom)
	}
	if !siblingCancelled.Load() || ctx.Err() == nil {
		t.Fatalf("expected sibling goroutine context to be cancelled on first error")
	}
}

func TestSemaphoreBoundsMaxConcurrency(t *testing.T) {
	const limit = 3
	sem := NewSemaphore(limit)
	var current, peak atomic.Int32
	var wg sync.WaitGroup

	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := sem.Acquire(context.Background()); err != nil {
				t.Errorf("Acquire failed: %v", err)
				return
			}
			defer sem.Release()

			cur := current.Add(1)
			for {
				p := peak.Load()
				if cur <= p || peak.CompareAndSwap(p, cur) {
					break
				}
			}
			time.Sleep(5 * time.Millisecond)
			current.Add(-1)
		}()
	}
	wg.Wait()

	if peak.Load() > limit {
		t.Fatalf("concurrency peak %d exceeded semaphore limit %d", peak.Load(), limit)
	}
}

func TestPubSubBroadcastAndCleanUnsubscribe(t *testing.T) {
	ps := NewPubSub[string]()
	defer ps.Close()

	ch1, unsub1 := ps.Subscribe("orders", 4)
	ch2, unsub2 := ps.Subscribe("orders", 4)
	defer unsub2()

	if n := ps.Publish("orders", "order-1"); n != 2 {
		t.Fatalf("expected 2 deliveries, got %d", n)
	}
	if <-ch1 != "order-1" || <-ch2 != "order-1" {
		t.Fatalf("subscribers did not receive expected message")
	}

	// Unsubscribe ch1 cleanly; subsequent publishes go only to ch2
	unsub1()
	if _, open := <-ch1; open {
		t.Fatalf("expected unsubscribed channel to be closed")
	}
	if n := ps.Publish("orders", "order-2"); n != 1 {
		t.Fatalf("expected 1 delivery after unsub1, got %d", n)
	}
	if <-ch2 != "order-2" {
		t.Fatalf("ch2 missed order-2")
	}
}
