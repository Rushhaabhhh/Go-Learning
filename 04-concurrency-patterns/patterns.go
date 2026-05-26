// Package concpatterns implements idiomatic Go concurrency architectures:
// bounded WorkerPool, FanOut/FanIn pipelines, fail-fast ErrGroup, weighted
// Semaphore, and non-blocking PubSub — all context-aware and leak-free.
package concpatterns

import (
	"context"
	"sync"
)

// The pool owns the results channel and closes it after all workers exit.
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

// PubSub is a thread-safe typed topic broker with non-blocking delivery so slow
// subscribers never deadlock publishers.
type PubSub[T any] struct {
	mu     sync.RWMutex
	closed bool
	subs   map[string]map[chan T]struct{}
}

func NewPubSub[T any]() *PubSub[T] {
	return &PubSub[T]{
		subs: make(map[string]map[chan T]struct{}),
	}
}

// Subscribe registers a buffered subscriber channel on `topic` and returns
// the read-only channel along with an idempotent unsubscribe function.
func (ps *PubSub[T]) Subscribe(topic string, bufSize int) (<-chan T, func()) {
	if bufSize <= 0 {
		bufSize = 1
	}
	ch := make(chan T, bufSize)

	ps.mu.Lock()
	if ps.closed {
		close(ch)
		ps.mu.Unlock()
		return ch, func() {}
	}
	if ps.subs[topic] == nil {
		ps.subs[topic] = make(map[chan T]struct{})
	}
	ps.subs[topic][ch] = struct{}{}
	ps.mu.Unlock()

	var once sync.Once
	unsub := func() {
		once.Do(func() {
			ps.mu.Lock()
			if topicSubs, ok := ps.subs[topic]; ok {
				if _, exists := topicSubs[ch]; exists {
					delete(topicSubs, ch)
					close(ch)
				}
			}
			ps.mu.Unlock()
		})
	}
	return ch, unsub
}

// Publish sends msg to all current subscribers on `topic`. Returns the count of
// subscribers that accepted the message without blocking.
func (ps *PubSub[T]) Publish(topic string, msg T) int {
	ps.mu.RLock()
	defer ps.mu.RUnlock()
	if ps.closed {
		return 0
	}
	delivered := 0
	for ch := range ps.subs[topic] {
		select {
		case ch <- msg:
			delivered++
		default:
			// Slow consumer dropped rather than stalling the broker
		}
	}
	return delivered
}

func (ps *PubSub[T]) Close() {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	if ps.closed {
		return
	}
	ps.closed = true
	for topic, topicSubs := range ps.subs {
		for ch := range topicSubs {
			close(ch)
		}
		delete(ps.subs, topic)
	}
}
