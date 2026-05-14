// Package concpatterns implements idiomatic Go concurrency architectures:
// bounded WorkerPool, FanOut/FanIn pipelines, fail-fast ErrGroup, weighted
// Semaphore, and non-blocking PubSub — all context-aware and leak-free.
package concpatterns

import (
	"context"
	"sync"
)

// WorkerPool processes items from `jobs` across `numWorkers` bounded goroutines,
// returning a closed-on-completion results channel. Honors ctx cancellation cleanly.
func WorkerPool[In, Out any](
	ctx context.Context,
	numWorkers int,
	jobs <-chan In,
	workerFn func(context.Context, In) Out,
) <-chan Out {
	if numWorkers <= 0 {
		numWorkers = 1
	}
	results := make(chan Out)
	var wg sync.WaitGroup
	wg.Add(numWorkers)

	for i := 0; i < numWorkers; i++ {
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case job, ok := <-jobs:
					if !ok {
						return
					}
					res := workerFn(ctx, job)
					select {
					case <-ctx.Done():
						return
					case results <- res:
					}
				}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(results)
	}()
	return results
}

// Generate emits values onto a channel and exits promptly if ctx is cancelled.
func Generate[T any](ctx context.Context, values ...T) <-chan T {
	out := make(chan T)
	go func() {
		defer close(out)
		for _, v := range values {
			select {
			case <-ctx.Done():
				return
			case out <- v:
			}
		}
	}()
	return out
}

// Stage transforms each element from `in` using `fn`, respecting ctx cancellation.
func Stage[In, Out any](ctx context.Context, in <-chan In, fn func(In) Out) <-chan Out {
	out := make(chan Out)
	go func() {
		defer close(out)
		for {
			select {
			case <-ctx.Done():
				return
			case v, ok := <-in:
				if !ok {
					return
				}
				select {
				case <-ctx.Done():
					return
				case out <- fn(v):
				}
			}
		}
	}()
	return out
}

// FanIn multiplexes multiple input channels onto a single output channel,
// closing the output once all inputs drain or ctx is cancelled.
func FanIn[T any](ctx context.Context, channels ...<-chan T) <-chan T {
	out := make(chan T)
	var wg sync.WaitGroup
	wg.Add(len(channels))

	for _, ch := range channels {
		go func(c <-chan T) {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case v, ok := <-c:
					if !ok {
						return
					}
					select {
					case <-ctx.Done():
						return
					case out <- v:
					}
				}
			}
		}(ch)
	}

	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}

// ErrGroup coordinates a group of goroutines working on subtasks of a common task,
// cancelling the derived context on the very first non-nil error (std-only mirror of x/sync/errgroup).
type ErrGroup struct {
	ctx     context.Context
	cancel  context.CancelFunc
	wg      sync.WaitGroup
	errOnce sync.Once
	err     error
}

func NewErrGroup(parent context.Context) (*ErrGroup, context.Context) {
	ctx, cancel := context.WithCancel(parent)
	return &ErrGroup{ctx: ctx, cancel: cancel}, ctx
}

func (g *ErrGroup) Go(fn func(context.Context) error) {
	g.wg.Add(1)
	go func() {
		defer g.wg.Done()
		if err := fn(g.ctx); err != nil {
			g.errOnce.Do(func() {
				g.err = err
				g.cancel()
			})
		}
	}()
}

func (g *ErrGroup) Wait() error {
	g.wg.Wait()
	g.cancel()
	return g.err
}

// Semaphore bounds concurrent resource usage using a buffered token channel.
type Semaphore struct {
	tokens chan struct{}
}

func NewSemaphore(limit int) *Semaphore {
	if limit <= 0 {
		limit = 1
	}
	return &Semaphore{tokens: make(chan struct{}, limit)}
}

func (s *Semaphore) Acquire(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case s.tokens <- struct{}{}:
		return nil
	}
}

func (s *Semaphore) Release() {
	select {
	case <-s.tokens:
	default:
		panic("concpatterns: Semaphore.Release called without matching Acquire")
	}
}
