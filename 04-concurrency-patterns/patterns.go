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
