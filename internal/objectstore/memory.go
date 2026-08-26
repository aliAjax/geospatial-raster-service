package objectstore

import (
	"context"
	"io"
	"sync"
)

type Store struct {
	mu      sync.RWMutex
	objects map[string][]byte
}

func New() *Store { return &Store{objects: map[string][]byte{}} }
func (s *Store) Put(ctx context.Context, key string, r io.Reader) error {
	b, err := io.ReadAll(io.LimitReader(r, 1<<30))
	if err != nil {
		return err
	}
	if len(b) == 0 {
		return wrapErr(ctx, ErrEmptyObject, key)
	}
	s.mu.Lock()
	s.objects[key] = append([]byte(nil), b...)
	s.mu.Unlock()
	return nil
}
func (s *Store) Get(ctx context.Context, key string) ([]byte, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	b, ok := s.objects[key]
	if !ok {
		return nil, wrapErr(ctx, ErrObjectNotFound, key)
	}
	return append([]byte(nil), b...), nil
}
func (s *Store) Delete(ctx context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.objects, key)
	return nil
}
