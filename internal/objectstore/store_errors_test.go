package objectstore

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestGetWrapsNotFoundSentinel(t *testing.T) {
	s := New()
	_, err := s.Get(context.Background(), "missing")
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, ErrObjectNotFound) {
		t.Fatalf("expected ErrObjectNotFound, got %v", err)
	}
}

func TestPutRejectsEmptyObject(t *testing.T) {
	s := New()
	err := s.Put(context.Background(), "k", strings.NewReader(""))
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, ErrEmptyObject) {
		t.Fatalf("expected ErrEmptyObject, got %v", err)
	}
}

func TestRangeWrapsInvalidRangeSentinel(t *testing.T) {
	s := New()
	_ = s.Put(context.Background(), "k", strings.NewReader("abcdef"))
	_, err := s.Range(context.Background(), "k", 5, 2)
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, ErrInvalidRange) {
		t.Fatalf("expected ErrInvalidRange, got %v", err)
	}
}
