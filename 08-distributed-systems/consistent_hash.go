// Package distsys implements core distributed systems primitives in pure Go:
// Consistent Hashing with virtual nodes, Circuit Breaker, Jittered Backoff Retry,
// Bulkhead isolation, and a deterministic Raft leader-election simulator.
package distsys

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"slices"
	"sort"
	"sync"
)

// HashRing implements Consistent Hashing with virtual nodes (replicas) to achieve
// uniform load balancing and minimal (~1/N) key remapping on topology changes.
type HashRing struct {
	mu       sync.RWMutex
	replicas int
	ring     []uint32
	owners   map[uint32]string
	nodes    map[string]struct{}
}

func NewHashRing(virtualNodesPerServer int) *HashRing {
	if virtualNodesPerServer <= 0 {
		virtualNodesPerServer = 64
	}
	return &HashRing{
		replicas: virtualNodesPerServer,
		owners:   make(map[uint32]string),
		nodes:    make(map[string]struct{}),
	}
}

// hashKey32 uses SHA-256 truncated to uint32 for strong avalanche uniformity
// across short sequential node labels (e.g., "cache-1#0", "cache-2#0").
func hashKey32(key string) uint32 {
	sum := sha256.Sum256([]byte(key))
	return binary.BigEndian.Uint32(sum[:4])
}

func (hr *HashRing) AddNode(node string) {
	hr.mu.Lock()
	defer hr.mu.Unlock()
	if _, exists := hr.nodes[node]; exists {
		return
	}
	hr.nodes[node] = struct{}{}
	for i := 0; i < hr.replicas; i++ {
		h := hashKey32(fmt.Sprintf("%s#%d", node, i))
		if _, collision := hr.owners[h]; !collision {
			hr.ring = append(hr.ring, h)
			hr.owners[h] = node
		}
	}
	slices.Sort(hr.ring)
}

func (hr *HashRing) RemoveNode(node string) {
	hr.mu.Lock()
	defer hr.mu.Unlock()
	if _, exists := hr.nodes[node]; !exists {
		return
	}
	delete(hr.nodes, node)
	filtered := hr.ring[:0]
	for _, h := range hr.ring {
		if hr.owners[h] == node {
			delete(hr.owners, h)
			continue
		}
		filtered = append(filtered, h)
	}
	hr.ring = filtered
}

// GetNode returns the responsible physical node clockwise from hash(key).
func (hr *HashRing) GetNode(key string) (string, bool) {
	hr.mu.RLock()
	defer hr.mu.RUnlock()
	if len(hr.ring) == 0 {
		return "", false
	}
	h := hashKey32(key)
	idx := sort.Search(len(hr.ring), func(i int) bool { return hr.ring[i] >= h })
	if idx == len(hr.ring) {
		idx = 0 // wrap around clockwise to first virtual node
	}
	return hr.owners[hr.ring[idx]], true
}
