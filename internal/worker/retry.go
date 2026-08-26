package worker

import (
	"context"
	"errors"
	"math/rand"
	"time"
)

type RetryPolicy struct {
	MaxAttempts         int
	BaseDelay, MaxDelay time.Duration
}

func (p RetryPolicy) Do(ctx context.Context, fn func(context.Context) error) error {
	if p.MaxAttempts < 1 {
		p.MaxAttempts = 1
	}
	if p.BaseDelay <= 0 {
		p.BaseDelay = 50 * time.Millisecond
	}
	if p.MaxDelay <= 0 {
		p.MaxDelay = 5 * time.Second
	}
	var err error
	for i := 0; i < p.MaxAttempts; i++ {
		if err = ctx.Err(); err != nil {
			return err
		}
		if err = fn(ctx); err == nil {
			return nil
		}
		delay := p.BaseDelay * time.Duration(1<<minInt(i, 10))
		if delay > p.MaxDelay {
			delay = p.MaxDelay
		}
		delay += time.Duration(rand.Int63n(int64(delay/4 + 1)))
		select {
		case <-ctx.Done():
			if ctx.Err() == context.Canceled {
				return ctx.Err()
			}
			return errors.Join(ctx.Err(), err)
		case <-time.After(delay):
		}
	}
	return err
}
func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
