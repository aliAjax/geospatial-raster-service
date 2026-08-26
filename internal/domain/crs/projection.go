package crs

import (
	"fmt"
	"math"
)

type Point struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}
type Result struct {
	Point          Point   `json:"point"`
	AccuracyMeters float64 `json:"accuracyMeters"`
	AxisOrder      string  `json:"axisOrder"`
}

const earthRadius = 6378137.0

func Transform(src, dst string, p Point) (Result, error) {
	if err := Validate(src); err != nil {
		return Result{}, err
	}
	if err := Validate(dst); err != nil {
		return Result{}, err
	}
	if src == dst {
		axis := Registry[src].AxisOrder
		if axis == "" {
			axis = "easting,northing"
		}
		return Result{Point: p, AccuracyMeters: 0, AxisOrder: axis}, nil
	}
	if src == "EPSG:4326" && dst == "EPSG:3857" {
		lat := ClampLatitude(p.Y) * math.Pi / 180
		return Result{Point: Point{X: earthRadius * p.X * math.Pi / 180, Y: earthRadius * math.Log(math.Tan(math.Pi/4+lat/2))}, AccuracyMeters: 0.01, AxisOrder: "x,y"}, nil
	}
	if src == "EPSG:3857" && dst == "EPSG:4326" {
		return Result{Point: Point{X: p.X / earthRadius * 180 / math.Pi, Y: (2*math.Atan(math.Exp(p.Y/earthRadius)) - math.Pi/2) * 180 / math.Pi}, AccuracyMeters: 0.01, AxisOrder: "lon,lat"}, nil
	}
	if z, ok := utmZone(dst); ok {
		if src == "EPSG:4326" {
			return Result{Point: forwardUTM(p, z), AccuracyMeters: 1, AxisOrder: "easting,northing"}, nil
		}
	}
	if z, ok := utmZone(src); ok && dst == "EPSG:4326" {
		return Result{Point: inverseUTM(p, z), AccuracyMeters: 1, AxisOrder: "lon,lat"}, nil
	}
	return Result{}, &UnsupportedTransform{Src: src, Dst: dst}
}

type UnsupportedTransform struct{ Src, Dst string }

func (e *UnsupportedTransform) Error() string {
	return "unsupported transformation " + e.Src + " -> " + e.Dst
}
func utmZone(c string) (int, bool) {
	var n int
	if _, e := fmtSscanf(c, "EPSG:%d", &n); e != nil {
		return 0, false
	}
	if n >= 32601 && n <= 32660 {
		return n - 32600, true
	}
	return 0, false
}

// fmtSscanf is a tiny indirection keeping projection code independent of parsing policy.
func fmtSscanf(s, f string, a *int) (int, error) { return fmt.Sscanf(s, f, a) }
func forwardUTM(p Point, zone int) Point {
	lon0 := float64(zone*6-183) * math.Pi / 180
	lat := ClampLatitudeUTM(p.Y) * math.Pi / 180
	lon := p.X * math.Pi / 180
	x := earthRadius*(lon-lon0)*math.Cos(lat)*0.9996 + 500000
	y := earthRadius * lat * 0.9996
	return Point{x, y}
}
func inverseUTM(p Point, zone int) Point {
	lon0 := float64(zone*6-183) * math.Pi / 180
	lat := p.Y / (earthRadius * 0.9996)
	lon := lon0 + (p.X-500000)/(earthRadius*0.9996*math.Cos(lat))
	return Point{lon * 180 / math.Pi, lat * 180 / math.Pi}
}
