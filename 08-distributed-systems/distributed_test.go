package distsys

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

func TestConsistentHashRingBalanceAndMinimalRemapping(t *testing.T) {
	ring := NewHashRing(128)
	ring.AddNode("cache-1")
	ring.AddNode("cache-2")
	ring.AddNode("cache-3")

	const totalKeys = 3000
	before := make(map[string]string, totalKeys)
	counts := make(map[string]int)
	for i := 0; i < totalKeys; i++ {
		k := fmt.Sprintf("session:%d", i)
		owner, ok := ring.GetNode(k)
		if !ok {
			t.Fatal("empty ring")
		}
		before[k] = owner
		counts[owner]++
	}
	// Each of 3 nodes should own roughly 1/3 (~1000 keys; verify no severe skew)
	for node, cnt := range counts {
		if cnt < 700 || cnt > 1300 {
			t.Fatalf("skewed hash distribution on %s: %d / %d", node, cnt, totalKeys)
		}
	}

	// Add a 4th node: only ~25% (1/4) of keys should remap (far below naive modulo's ~75%)
	ring.AddNode("cache-4")
	moved := 0
	for i := 0; i < totalKeys; i++ {
		k := fmt.Sprintf("session:%d", i)
		after, _ := ring.GetNode(k)
		if after != before[k] {
			moved++
		}
	}
	if moved < 500 || moved > 1050 {
		t.Fatalf("expected ~25%% keys remapped (~750), got %d / %d", moved, totalKeys)
	}
}

func TestCircuitBreakerRetryAndBulkhead(t *testing.T) {
	now := time.Unix(1_750_000_000, 0)
	cb := NewCircuitBreaker(2, 10*time.Second, func() time.Time { return now })
	downstreamErr := errors.New("upstream 503")

	// 2 consecutive failures trip breaker Open
	_ = cb.Execute(func() error { return downstreamErr })
	_ = cb.Execute(func() error { return downstreamErr })
	if cb.State() != StateOpen {
		t.Fatalf("expected StateOpen, got %v", cb.State())
	}
	if err := cb.Execute(func() error { return nil }); !errors.Is(err, ErrCircuitOpen) {
		t.Fatalf("expected ErrCircuitOpen, got %v", err)
	}

	// Advance clock past cooldown -> HalfOpen probe succeeds -> Closed
	now = now.Add(11 * time.Second)
	if cb.State() != StateHalfOpen {
		t.Fatalf("expected StateHalfOpen after cooldown, got %v", cb.State())
	}
	if err := cb.Execute(func() error { return nil }); err != nil {
		t.Fatalf("expected probe to succeed: %v", err)
	}
	if cb.State() != StateClosed {
		t.Fatalf("expected StateClosed after successful probe, got %v", cb.State())
	}

	// RetryWithJitter succeeds on 3rd attempt
	attempts := 0
	err := RetryWithJitter(context.Background(), 4, time.Millisecond, 5*time.Millisecond, func(a int) error {
		attempts++
		if a < 2 {
			return downstreamErr
		}
		return nil
	})
	if err != nil || attempts != 3 {
		t.Fatalf("RetryWithJitter: err=%v attempts=%d, want nil & 3", err, attempts)
	}

	// Bulkhead rejects calls exceeding capacity
	bh := NewBulkhead(1)
	entered := make(chan struct{})
	release := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = bh.Execute(func() error {
			close(entered)
			<-release
			return nil
		})
	}()
	<-entered
	if err := bh.Execute(func() error { return nil }); !errors.Is(err, ErrBulkheadFull) {
		t.Fatalf("expected ErrBulkheadFull, got %v", err)
	}
	close(release)
	<-done
}

func TestRaftQuorumElectionPartitionAndStaleLeaderStepDown(t *testing.T) {
	cluster := NewRaftCluster("n1", "n2", "n3", "n4", "n5")

	// 1. Healthy cluster elects n1 in term 1 with 5/5 votes
	won, err := cluster.StartElection("n1")
	if err != nil || !won {
		t.Fatalf("expected n1 to win election: won=%v err=%v", won, err)
	}
	if cluster.Nodes["n1"].Role != RoleLeader || cluster.Nodes["n1"].CurrentTerm != 1 {
		t.Fatalf("unexpected n1 state: %+v", cluster.Nodes["n1"])
	}

	// 2. Network partition isolates n1; minority n1 cannot re-elect itself, while majority elects n2 in term 2
	cluster.Isolated["n1"] = true
	won2, err := cluster.StartElection("n2")
	if err != nil || !won2 {
		t.Fatalf("expected n2 to win majority election in term 2")
	}
	if cluster.Nodes["n2"].Role != RoleLeader || cluster.Nodes["n2"].CurrentTerm != 2 {
		t.Fatalf("unexpected n2 state: %+v", cluster.Nodes["n2"])
	}

	// 3. Partition heals: stale leader n1 sends heartbeat (term 1) -> discovers term 2 and steps down to Follower!
	cluster.Isolated["n1"] = false
	cluster.BroadcastHeartbeat("n1")
	if cluster.Nodes["n1"].Role != RoleFollower || cluster.Nodes["n1"].CurrentTerm != 2 {
		t.Fatalf("expected stale leader n1 to step down to Follower at term 2, got %+v", cluster.Nodes["n1"])
	}
}
