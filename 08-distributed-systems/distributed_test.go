package distsys

import (
	"fmt"
	"testing"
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
