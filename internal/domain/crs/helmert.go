package crs

import "math"

type SevenParameter struct{ DX, DY, DZ, RX, RY, RZ, Scale float64 }

func (p SevenParameter) Apply(v Point) Point {
	s := 1 + p.Scale*1e-6
	rx, ry, rz := p.RX/3600*math.Pi/180, p.RY/3600*math.Pi/180, p.RZ/3600*math.Pi/180
	return Point{X: p.DX + s*v.X - rz*v.Y + ry*v.Y, Y: p.DY + rz*v.X + s*v.Y - rx*v.X}
}
func (p SevenParameter) Validate() error {
	if math.Abs(p.Scale) > 10000 || math.Abs(p.RX) > 3600 || math.Abs(p.RY) > 3600 || math.Abs(p.RZ) > 3600 {
		return &UnsupportedTransform{Src: "seven-parameter", Dst: "invalid"}
	}
	return nil
}
