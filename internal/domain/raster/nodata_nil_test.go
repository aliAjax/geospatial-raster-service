package raster

import (
	"context"
	"math"
	"testing"
)

func TestIsNoDataNilValueDoesNotPanic(t *testing.T) {
	p := NoDataPolicy{Value: nil, Tolerance: 0}
	if p.IsNoData(12.5) {
		t.Fatal("expected false for nil noData value")
	}
}

func TestMergeNoDataFirstReturnsValid(t *testing.T) {
	p := NoDataPolicy{Value: floatPtr(-9999), Tolerance: 0}
	if got := p.Merge(-9999, 42); got != 42 {
		t.Fatalf("expected 42, got %v", got)
	}
}

func TestMergeNoDataSecondReturnsValid(t *testing.T) {
	p := NoDataPolicy{Value: floatPtr(-9999), Tolerance: 0}
	if got := p.Merge(42, -9999); got != 42 {
		t.Fatalf("expected 42, got %v", got)
	}
}

func TestSummarizeNilNoDataDoesNotPanic(t *testing.T) {
	_, err := Summarize(context.Background(), []float64{1, 2, 3, 4}, nil)
	if err != nil {
		t.Fatal(err)
	}
}

func TestSummarizeEvenMedianCorrect(t *testing.T) {
	s, err := Summarize(context.Background(), []float64{4, 1, 3, 2}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(s.Median-2.5) > 1e-9 {
		t.Fatalf("expected median 2.5, got %v", s.Median)
	}
}

func floatPtr(v float64) *float64 { return &v }

func TestMergeBothNoDataReturnsNaN(t *testing.T) {
	p := NoDataPolicy{Value: floatPtr(-9999), Tolerance: 0}
	if !math.IsNaN(p.Merge(-9999, -9999)) {
		t.Fatal("expected NaN when both inputs are no-data")
	}
}
