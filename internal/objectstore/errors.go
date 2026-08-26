package objectstore

import (
	"context"
	"errors"
	"fmt"
)

// Sentinel errors let callers distinguish failure modes via errors.Is/As.
var (
	ErrObjectNotFound = errors.New("object not found")
	ErrEmptyObject    = errors.New("empty object")
	ErrInvalidRange   = errors.New("invalid range")
)

type requestIDKey struct{}

// WithRequestID stores a request id in the context so store methods can
// attach it to the errors they return. It is a no-op wrapper when id is empty.
func WithRequestID(ctx context.Context, id string) context.Context {
	if id == "" {
		return ctx
	}
	return context.WithValue(ctx, requestIDKey{}, id)
}

// RequestIDFrom returns the request id stored in ctx, or "" if absent.
func RequestIDFrom(ctx context.Context) string {
	v, _ := ctx.Value(requestIDKey{}).(string)
	return v
}

// wrappedError wraps a sentinel with an optional request id so that
// errors.Is(err, ErrObjectNotFound) still resolves to the sentinel while
// Error() surfaces the id for operators reading logs.
type wrappedError struct {
	sentinel   error
	requestID  string
	detail     string
}

func (e *wrappedError) Error() string {
	msg := e.sentinel.Error()
	if e.detail != "" {
		msg = fmt.Sprintf("%s: %s", msg, e.detail)
	}
	if e.requestID != "" {
		return fmt.Sprintf("%s [request_id=%s]", msg, e.requestID)
	}
	return msg
}

func (e *wrappedError) Unwrap() error { return e.sentinel }

// wrapErr returns a typed error carrying the sentinel and the request id (if
// any) from ctx. detail is extra human context (e.g. the object key); pass ""
// when there is nothing to add. The returned error satisfies errors.Is for
// the sentinel and renders request id in its message.
func wrapErr(ctx context.Context, sentinel error, detail string) error {
	return &wrappedError{
		sentinel:  sentinel,
		requestID: RequestIDFrom(ctx),
		detail:    detail,
	}
}
