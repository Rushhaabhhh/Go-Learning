package generics

import "iter"

// Filter lazily yields only elements from seq where pred(v) is true.
// Respects early termination (`break`) by checking the return value of yield.
func Filter[V any](seq iter.Seq[V], pred func(V) bool) iter.Seq[V] {
	return func(yield func(V) bool) {
		for v := range seq {
			if pred(v) {
				if !yield(v) {
					return
				}
			}
		}
	}
}

// Map lazily transforms each element of seq using fn without intermediate slice allocation.
func Map[In, Out any](seq iter.Seq[In], fn func(In) Out) iter.Seq[Out] {
	return func(yield func(Out) bool) {
		for v := range seq {
			if !yield(fn(v)) {
				return
			}
		}
	}
}

// Take yields at most n elements from seq, stopping upstream iteration immediately once n is reached.
func Take[V any](seq iter.Seq[V], n int) iter.Seq[V] {
	return func(yield func(V) bool) {
		if n <= 0 {
			return
		}
		count := 0
		for v := range seq {
			if !yield(v) {
				return
			}
			count++
			if count >= n {
				return
			}
		}
	}
}

// Chunk groups elements from seq into fixed-size batches (last batch may be smaller).
func Chunk[V any](seq iter.Seq[V], size int) iter.Seq[[]V] {
	return func(yield func([]V) bool) {
		if size <= 0 {
			return
		}
		batch := make([]V, 0, size)
		for v := range seq {
			batch = append(batch, v)
			if len(batch) == size {
				if !yield(batch) {
					return
				}
				batch = make([]V, 0, size)
			}
		}
		if len(batch) > 0 {
			yield(batch)
		}
	}
}

// Naturals returns an infinite lazy iterator yielding start, start+1, start+2, ...
func Naturals(start int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := start; ; i++ {
			if !yield(i) {
				return
			}
		}
	}
}
