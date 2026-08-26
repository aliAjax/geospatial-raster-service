package raster

import (
	"context"
	"testing"
)

func TestResampleAverageWindow(t *testing.T) {
	src := []float64{1, 2, 3, 4}
	out, err := Resample(context.Background(), src, ResampleRequest{SrcWidth: 2, SrcHeight: 2, DstWidth: 1, DstHeight: 1, Method: MethodAverage})
	if err != nil {
		t.Fatal(err)
	}
	if out.Values[0] != 2.5 {
		t.Fatalf("expected average 2.5, got %v", out.Values[0])
	}
}

func TestResampleBilinearPropagatesNoData(t *testing.T) {
	nd := -9999.0
	src := []float64{1, 2, 3, -9999}
	out, err := Resample(context.Background(), src, ResampleRequest{SrcWidth: 2, SrcHeight: 2, DstWidth: 1, DstHeight: 1, Method: MethodBilinear, NoData: &nd})
	if err != nil {
		t.Fatal(err)
	}
	if out.Values[0] != -9999 {
		t.Fatalf("expected no-data -9999 to propagate, got %v", out.Values[0])
	}
}

func TestMosaicAccumulatesConflicts(t *testing.T) {
	a := MosaicInput{ID: "a", Window: Window{0, 0, 2, 1}, Values: []float64{10, 11}}
	b := MosaicInput{ID: "b", Window: Window{0, 0, 2, 1}, Values: []float64{99, 88}}
	out, err := Mosaic(context.Background(), []MosaicInput{a, b}, Window{0, 0, 2, 1})
	if err != nil {
		t.Fatal(err)
	}
	if out.Conflicts != 2 {
		t.Fatalf("expected 2 conflicts, got %d", out.Conflicts)
	}
}

func TestMosaicKeepsAllSources(t *testing.T) {
	a := MosaicInput{ID: "a", Window: Window{0, 0, 1, 1}, Values: []float64{10}}
	b := MosaicInput{ID: "b", Window: Window{0, 0, 1, 1}, Values: []float64{99}}
	out, err := Mosaic(context.Background(), []MosaicInput{a, b}, Window{0, 0, 1, 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Sources) != 2 {
		t.Fatalf("expected 2 sources, got %d", len(out.Sources))
	}
}
