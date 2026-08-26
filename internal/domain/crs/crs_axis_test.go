package crs

import (
	"math"
	"testing"
)

func TestValidateRejectsOutOfRangeUTM(t *testing.T) {
	if err := Validate("EPSG:32661"); err == nil {
		t.Fatal("expected out-of-range UTM zone error")
	}
}

func TestSameUTMReportsAxisOrder(t *testing.T) {
	r, err := Transform("EPSG:32633", "EPSG:32633", Point{X: 500000, Y: 0})
	if err != nil {
		t.Fatal(err)
	}
	if r.AxisOrder != "easting,northing" {
		t.Fatalf("expected easting,northing, got %s", r.AxisOrder)
	}
}

func TestForwardUTMCentralMeridian(t *testing.T) {
	r, err := Transform("EPSG:4326", "EPSG:32633", Point{X: 15, Y: 0})
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(r.Point.X-500000) > 1 {
		t.Fatalf("expected easting near 500000, got %v", r.Point.X)
	}
}

func TestInverseUTMScale(t *testing.T) {
	r, err := Transform("EPSG:32633", "EPSG:4326", Point{X: 500000, Y: earthRadius * 0.9996})
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(r.Point.Y-57.2957795) > 0.01 {
		t.Fatalf("expected latitude near 57.2958, got %v", r.Point.Y)
	}
}
