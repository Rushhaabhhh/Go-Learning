package distsys

import (
	"context"
	"errors"
	"math/rand/v2"
	"sync"
	"time"
)

var (
	ErrCircuitOpen  = errors.New("circuit breaker is open")
	ErrBulkheadFull = errors.New("bulkhead concurrency limit reached")
)

type BreakerState int

const (
	StateClosed BreakerState = iota
	StateOpen
	StateHalfOpen
)

// CircuitBreaker protects downstream dependencies by tripping Open after
// `failureThreshold` consecutive errors and probing recovery after `cooldown`.
type CircuitBreaker struct {
	mu               sync.Mutex
	state            BreakerState
	failures         int
	failureThreshold int
	cooldown         time.Duration
	openedAt         time.Time
	now              func() time.Time
}

func NewCircuitBreaker(failureThreshold int, cooldown time.Duration, clock func() time.Time) *CircuitBreaker {
	if failureThreshold <= 0 {
		failureThreshold = 3
	}
	if clock == nil {
		clock = time.Now
	}
	return &CircuitBreaker{
		state:            StateClosed,
		failureThreshold: failureThreshold,
		cooldown:         cooldown,
		now:              clock,
	}
}

func (cb *CircuitBreaker) State() BreakerState {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	if cb.state == StateOpen && cb.now().Sub(cb.openedAt) >= cb.cooldown {
		return StateHalfOpen
	}
	return cb.state
}

func (cb *CircuitBreaker) Execute(fn func() error) error {
	cb.mu.Lock()
	if cb.state == StateOpen {
		if cb.now().Sub(cb.openedAt) < cb.cooldown {
			cb.mu.Unlock()
			return ErrCircuitOpen
		}
		cb.state = StateHalfOpen
	}
	cb.mu.Unlock()

	err := fn()

	cb.mu.Lock()
	defer cb.mu.Unlock()
	if err != nil {
		cb.failures++
		if cb.state == StateHalfOpen || cb.failures >= cb.failureThreshold {
			cb.state = StateOpen
			cb.openedAt = cb.now()
		}
		return err
	}
	cb.failures = 0
	cb.state = StateClosed
	return nil
}

// RetryWithJitter runs fn up to maxAttempts times with exponential backoff and
// full jitter in [0, min(maxDelay, baseDelay * 2^attempt)], stopping immediately
// if ctx is cancelled.
func RetryWithJitter(
	ctx context.Context,
	maxAttempts int,
	baseDelay, maxDelay time.Duration,
	fn func(attempt int) error,
) error {
	if maxAttempts <= 0 {
		maxAttempts = 1
	}
	var lastErr error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		lastErr = fn(attempt)
		if lastErr == nil {
			return nil
		}
		if attempt == maxAttempts-1 {
			break
		}
		ceiling := baseDelay << attempt
		if ceiling <= 0 || ceiling > maxDelay {
			ceiling = maxDelay
		}
		sleep := time.Duration(rand.Int64N(int64(ceiling) + 1))
		timer := time.NewTimer(sleep)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
	return lastErr
}

// Bulkhead isolates a downstream dependency by capping simultaneous executions
// without queuing unbounded callers.
type Bulkhead struct {
	slots chan struct{}
}

func NewBulkhead(maxConcurrent int) *Bulkhead {
	if maxConcurrent <= 0 {
		maxConcurrent = 1
	}
	return &Bulkhead{slots: make(chan struct{}, maxConcurrent)}
}

func (b *Bulkhead) Execute(fn func() error) error {
	select {
	case b.slots <- struct{}{}:
		defer func() { <-b.slots }()
		return fn()
	default:
		return ErrBulkheadFull
	}
}
