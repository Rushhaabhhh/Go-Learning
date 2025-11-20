// Package generics provides zero-dependency generic data structures (RingBuffer,
// Set, binary min-heap PriorityQueue, O(1) LRUCache) and Go 1.23+ iter.Seq combinators.
package generics

// RingBuffer is a fixed-capacity circular FIFO queue backed by a single slice.
type RingBuffer[T any] struct {
	buf   []T
	head  int
	count int
}

func NewRingBuffer[T any](capacity int) *RingBuffer[T] {
	if capacity <= 0 {
		capacity = 1
	}
	return &RingBuffer[T]{buf: make([]T, capacity)}
}

func (r *RingBuffer[T]) Len() int { return r.count }
func (r *RingBuffer[T]) Cap() int { return len(r.buf) }

// Push appends v. If the ring is full, it overwrites the oldest element and returns false.
func (r *RingBuffer[T]) Push(v T) (grew bool) {
	if r.count == len(r.buf) {
		r.buf[r.head] = v
		r.head = (r.head + 1) % len(r.buf)
		return false
	}
	tail := (r.head + r.count) % len(r.buf)
	r.buf[tail] = v
	r.count++
	return true
}

func (r *RingBuffer[T]) Pop() (T, bool) {
	var zero T
	if r.count == 0 {
		return zero, false
	}
	v := r.buf[r.head]
	r.buf[r.head] = zero // release pointer references for GC
	r.head = (r.head + 1) % len(r.buf)
	r.count--
	return v, true
}

// Set is a generic hash set using zero-byte struct{} values (0 bytes per value slot).
type Set[T comparable] map[T]struct{}

func NewSet[T comparable](items ...T) Set[T] {
	s := make(Set[T], len(items))
	for _, it := range items {
		s[it] = struct{}{}
	}
	return s
}

func (s Set[T]) Add(v T)      { s[v] = struct{}{} }
func (s Set[T]) Remove(v T)   { delete(s, v) }
func (s Set[T]) Has(v T) bool { _, ok := s[v]; return ok }
func (s Set[T]) Union(o Set[T]) Set[T] {
	out := make(Set[T], len(s)+len(o))
	for k := range s {
		out[k] = struct{}{}
	}
	for k := range o {
		out[k] = struct{}{}
	}
	return out
}
func (s Set[T]) Intersect(o Set[T]) Set[T] {
	out := make(Set[T])
	for k := range s {
		if o.Has(k) {
			out[k] = struct{}{}
		}
	}
	return out
}
