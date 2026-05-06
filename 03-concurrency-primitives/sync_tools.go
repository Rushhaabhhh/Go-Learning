// Package concprimitives implements production-grade low-level Go synchronization
// building blocks: ShardedMap, Singleflight, TokenBucket, and bounded sync.Pool.
package concprimitives

import (
	"bytes"
	"hash/fnv"
	"sync"
	"sync/atomic"
	"time"
)

// ShardedMap partitions keys across N independent RWMutex-guarded buckets to
// drastically reduce lock contention under concurrent multi-core workloads.
type ShardedMap[V any] struct {
	shards []mapShard[V]
}

type mapShard[V any] struct {
	mu   sync.RWMutex
	data map[string]V
}

func NewShardedMap[V any](numShards int) *ShardedMap[V] {
	if numShards <= 0 {
		numShards = 16
	}
	shards := make([]mapShard[V], numShards)
	for i := range shards {
		shards[i].data = make(map[string]V)
	}
	return &ShardedMap[V]{shards: shards}
}

func (m *ShardedMap[V]) shardFor(key string) *mapShard[V] {
	h := fnv.New32a()
	_, _ = h.Write([]byte(key))
	return &m.shards[int(h.Sum32())%len(m.shards)]
}

func (m *ShardedMap[V]) Set(key string, val V) {
	s := m.shardFor(key)
	s.mu.Lock()
	s.data[key] = val
	s.mu.Unlock()
}

func (m *ShardedMap[V]) Get(key string) (V, bool) {
	s := m.shardFor(key)
	s.mu.RLock()
	v, ok := s.data[key]
	s.mu.RUnlock()
	return v, ok
}

func (m *ShardedMap[V]) Delete(key string) {
	s := m.shardFor(key)
	s.mu.Lock()
	delete(s.data, key)
	s.mu.Unlock()
}

func (m *ShardedMap[V]) Len() int {
	total := 0
	for i := range m.shards {
		m.shards[i].mu.RLock()
		total += len(m.shards[i].data)
		m.shards[i].mu.RUnlock()
	}
	return total
}

// Singleflight suppresses duplicate concurrent work for the same key (preventing
// cache stampedes / thundering herds on expensive DB or RPC lookups).
type Singleflight[V any] struct {
	mu    sync.Mutex
	calls map[string]*flightCall[V]
}

type flightCall[V any] struct {
	wg  sync.WaitGroup
	val V
	err error
}

func NewSingleflight[V any]() *Singleflight[V] {
	return &Singleflight[V]{calls: make(map[string]*flightCall[V])}
}

// Do executes fn at most once for any concurrent callers sharing `key`.
// All waiting callers receive the identical (val, err) plus shared=true if deduplicated.
func (sf *Singleflight[V]) Do(key string, fn func() (V, error)) (val V, err error, shared bool) {
	sf.mu.Lock()
	if existing, ok := sf.calls[key]; ok {
		sf.mu.Unlock()
		existing.wg.Wait()
		return existing.val, existing.err, true
	}

	c := &flightCall[V]{}
	c.wg.Add(1)
	sf.calls[key] = c
	sf.mu.Unlock()

	defer func() {
		c.wg.Done()
		sf.mu.Lock()
		delete(sf.calls, key)
		sf.mu.Unlock()
	}()

	c.val, c.err = fn()
	return c.val, c.err, false
}

// TokenBucket is a thread-safe token-bucket rate limiter with an injectable clock
// for deterministic, zero-sleep testing.
type TokenBucket struct {
	mu         sync.Mutex
	ratePerSec float64
	capacity   float64
	tokens     float64
	lastRefill time.Time
	now        func() time.Time
}

func NewTokenBucket(ratePerSec, burst float64, clock func() time.Time) *TokenBucket {
	if clock == nil {
		clock = time.Now
	}
	return &TokenBucket{
		ratePerSec: ratePerSec,
		capacity:   burst,
		tokens:     burst,
		lastRefill: clock(),
		now:        clock,
	}
}

func (tb *TokenBucket) Allow() bool {
	return tb.AllowN(1)
}

func (tb *TokenBucket) AllowN(n float64) bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	curr := tb.now()
	elapsed := curr.Sub(tb.lastRefill).Seconds()
	if elapsed > 0 {
		tb.tokens += elapsed * tb.ratePerSec
		if tb.tokens > tb.capacity {
			tb.tokens = tb.capacity
		}
		tb.lastRefill = curr
	}
	if tb.tokens >= n {
		tb.tokens -= n
		return true
	}
	return false
}

// BufferPool wraps sync.Pool for bytes.Buffer reuse while discarding oversized
// buffers (> maxCap) so a single giant request cannot pin heap memory indefinitely.
type BufferPool struct {
	pool      sync.Pool
	maxCap    int
	reused    atomic.Int64
	discarded atomic.Int64
}

func NewBufferPool(initialCap, maxCap int) *BufferPool {
	bp := &BufferPool{maxCap: maxCap}
	bp.pool.New = func() any {
		return bytes.NewBuffer(make([]byte, 0, initialCap))
	}
	return bp
}

func (bp *BufferPool) Get() *bytes.Buffer {
	buf := bp.pool.Get().(*bytes.Buffer)
	buf.Reset()
	return buf
}

func (bp *BufferPool) Put(buf *bytes.Buffer) {
	if buf.Cap() > bp.maxCap {
		bp.discarded.Add(1)
		return
	}
	buf.Reset()
	bp.reused.Add(1)
	bp.pool.Put(buf)
}

func (bp *BufferPool) Stats() (reused, discarded int64) {
	return bp.reused.Load(), bp.discarded.Load()
}
