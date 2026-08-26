package objectstore

import (
	"context"
	"fmt"
)

func (s *Store) Range(ctx context.Context, key string, start, end uint64) ([]byte, error) {
	b, e := s.Get(ctx, key)
	if e != nil {
		return nil, e
	}
	if start > end || start >= uint64(len(b)) {
		return nil, wrapErr(ctx, ErrInvalidRange, fmt.Sprintf("key=%s start=%d end=%d", key, start, end))
	}
	if end > uint64(len(b)) {
		end = uint64(len(b))
	}
	return b[start:end], nil
}
func (s *Store) Exists(ctx context.Context, key string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.objects[key]
	return ok
}
func (s *Store) Size(ctx context.Context, key string) (uint64, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	b, ok := s.objects[key]
	if !ok {
		return 0, wrapErr(ctx, ErrObjectNotFound, key)
	}
	return uint64(len(b)), nil
}
