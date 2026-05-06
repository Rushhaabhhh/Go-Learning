package concprimitives

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestShardedMapConcurrentStress(t *testing.T) {
	sm := NewShardedMap[int](32)
	const workers = 16
	const perWorker = 100

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < perWorker; i++ {
				k := fmt.Sprintf("w%d-k%d", id, i)
				sm.Set(k, i)
				if v, ok := sm.Get(k); !ok || v != i {
					t.Errorf("unexpected get(%s) = (%d, %v)", k, v, ok)
				}
			}
		}(w)
	}
	wg.Wait()

	if got := sm.Len(); got != workers*perWorker {
		t.Fatalf("ShardedMap.Len() = %d, want %d", got, workers*perWorker)
	}
}

func TestSingleflightCoalescesThunderingHerd(t *testing.T) {
	sf := NewSingleflight[string]()
	var executions atomic.Int32
	gate := make(chan struct{})

	const callers = 24
	var wg sync.WaitGroup
	var sharedCount atomic.Int32

	for i := 0; i < callers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			val, err, shared := sf.Do("hot-user-profile", func() (string, error) {
				executions.Add(1)
				<-gate
				return "profile-payload", nil
			})
			if err != nil || val != "profile-payload" {
				t.Errorf("unexpected result: (%q, %v)", val, err)
			}
			if shared {
				sharedCount.Add(1)
			}
		}()
	}

	// Let goroutines pile onto the single in-flight call, then release it
	time.Sleep(15 * time.Millisecond)
	close(gate)
	wg.Wait()

	if got := executions.Load(); got != 1 {
		t.Fatalf("expected fn to execute exactly once, executed %d times", got)
	}
	if sharedCount.Load() == 0 {
		t.Fatalf("expected at least some waiters to share the in-flight call")
	}
}

func TestTokenBucketDeterministicRefill(t *testing.T) {
	now := time.Unix(1_750_000_000, 0)
	tb := NewTokenBucket(2.0, 3.0, func() time.Time { return now }) // 2 req/s, burst 3

	// Consume full initial burst of 3
	for i := 0; i < 3; i++ {
		if !tb.Allow() {
			t.Fatalf("expected burst token %d to be allowed", i)
		}
	}
	if tb.Allow() {
		t.Fatalf("expected 4th immediate request to be rate-limited")
	}

	// Advance clock by 1 second -> +2 tokens refilled
	now = now.Add(1 * time.Second)
	if !tb.Allow() || !tb.Allow() {
		t.Fatalf("expected 2 refilled tokens after 1s")
	}
	if tb.Allow() {
		t.Fatalf("expected 3rd request after 1s to be rejected")
	}
}

func TestBufferPoolGuardsAgainstOversizedBuffers(t *testing.T) {
	bp := NewBufferPool(64, 1024)

	small := bp.Get()
	small.WriteString("hello")
	bp.Put(small)

	huge := bp.Get()
	huge.Grow(4096) // exceeds maxCap 1024 -> should be discarded
	bp.Put(huge)

	reused, discarded := bp.Stats()
	if reused != 1 || discarded != 1 {
		t.Fatalf("Stats() = (reused=%d, discarded=%d), want (1, 1)", reused, discarded)
	}
}
