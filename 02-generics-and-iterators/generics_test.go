package generics

import (
	"reflect"
	"slices"
	"testing"
)

func TestRingBufferWrapAround(t *testing.T) {
	rb := NewRingBuffer[int](3)
	rb.Push(1)
	rb.Push(2)
	rb.Push(3)
	// Capacity is 3; pushing 4 overwrites oldest element (1)
	if grew := rb.Push(4); grew {
		t.Fatalf("expected overwrite when ring buffer is full")
	}
	var got []int
	for {
		v, ok := rb.Pop()
		if !ok {
			break
		}
		got = append(got, v)
	}
	if !reflect.DeepEqual(got, []int{2, 3, 4}) {
		t.Fatalf("got %v, want [2 3 4]", got)
	}
}

func TestSetAndPriorityQueue(t *testing.T) {
	a := NewSet("go", "rust", "c")
	b := NewSet("rust", "zig")
	if !a.Intersect(b).Has("rust") || len(a.Intersect(b)) != 1 {
		t.Fatalf("unexpected intersection: %v", a.Intersect(b))
	}
	if len(a.Union(b)) != 4 {
		t.Fatalf("unexpected union size: %d", len(a.Union(b)))
	}

	pq := NewPriorityQueue(func(x, y int) bool { return x < y })
	for _, n := range []int{42, 7, 19, 3, 25} {
		pq.Push(n)
	}
	var sorted []int
	for pq.Len() > 0 {
		v, _ := pq.Pop()
		sorted = append(sorted, v)
	}
	if !reflect.DeepEqual(sorted, []int{3, 7, 19, 25, 42}) {
		t.Fatalf("min-heap pop order = %v, want [3 7 19 25 42]", sorted)
	}
}

func TestLRUCacheEvictionAndRefresh(t *testing.T) {
	cache := NewLRUCache[string, int](2)
	cache.Put("a", 1)
	cache.Put("b", 2)

	// Touch "a" so "b" becomes least-recently-used
	if v, ok := cache.Get("a"); !ok || v != 1 {
		t.Fatalf("expected a=1, got %d (%v)", v, ok)
	}

	if evicted := cache.Put("c", 3); !evicted {
		t.Fatalf("expected eviction when inserting 3rd item into cap-2 cache")
	}
	if _, ok := cache.Get("b"); ok {
		t.Fatalf("expected 'b' to be evicted")
	}
	if v, ok := cache.Get("c"); !ok || v != 3 {
		t.Fatalf("expected c=3, got %d (%v)", v, ok)
	}
}

func TestLazyIteratorPipelineOverInfiniteSequence(t *testing.T) {
	// Infinite stream -> keep evens -> square -> take first 5 -> chunk by 2
	evens := Filter(Naturals(1), func(n int) bool { return n%2 == 0 })
	squares := Map(evens, func(n int) int { return n * n })
	firstFive := Take(squares, 5)
	got := slices.Collect(Chunk(firstFive, 2))

	want := [][]int{{4, 16}, {36, 64}, {100}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("lazy pipeline = %v, want %v", got, want)
	}
}
