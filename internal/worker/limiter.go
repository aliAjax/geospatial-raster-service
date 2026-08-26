package worker

import (
	"context"
	"fmt"
	"time"
)

type Limiter struct{ tokens chan struct{} }

func NewLimiter(n int) *Limiter {
	if n < 1 {
		n = 1
	}
	return &Limiter{tokens: make(chan struct{}, n)}
}
func (l *Limiter) Acquire(ctx context.Context) error {
	select {
	case l.tokens <- struct{}{}:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("acquire: %w", ctx.Err())
	}
}
func (l *Limiter) Release() {
	select {
	case <-l.tokens:
	default:
	}
}
func (l *Limiter) AcquireTimeout(ctx context.Context, d time.Duration) error {
	c, cancel := context.WithTimeout(ctx, d)
	defer cancel()
	return l.Acquire(c)
}
