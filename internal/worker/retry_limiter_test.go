package worker

import (
	"context"
	"errors"
	"testing"
	"time"
)

var errBoom = errors.New("boom")

func TestRetrySkipsFnWhenCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	called := false
	err := (RetryPolicy{MaxAttempts: 3, BaseDelay: time.Millisecond, MaxDelay: time.Millisecond}).Do(ctx, func(ctx context.Context) error {
		called = true
		return nil
	})
	if err == nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context canceled, got %v", err)
	}
	if called {
		t.Fatal("fn must not be called when context already cancelled")
	}
}

func TestRetryWrapsLastErrorOnDeadline(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	err := (RetryPolicy{MaxAttempts: 3, BaseDelay: 100 * time.Millisecond, MaxDelay: 100 * time.Millisecond}).Do(ctx, func(ctx context.Context) error {
		return errBoom
	})
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, errBoom) {
		t.Fatalf("expected wrapped errBoom, got %v", err)
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected deadline exceeded, got %v", err)
	}
}

func TestAcquireCancelledWrapsContext(t *testing.T) {
	l := NewLimiter(1)
	_ = l.Acquire(context.Background())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := l.Acquire(ctx)
	if err == nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context canceled, got %v", err)
	}
}

func TestAcquireTimeoutReturnsDeadline(t *testing.T) {
	l := NewLimiter(1)
	_ = l.Acquire(context.Background())
	err := l.AcquireTimeout(context.Background(), 10*time.Millisecond)
	if err != context.DeadlineExceeded {
		t.Fatalf("expected context.DeadlineExceeded identity, got %v", err)
	}
}
