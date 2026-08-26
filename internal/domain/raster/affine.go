package raster

import (
	"fmt"
	"math"
)

type PixelCoordinate struct{ Col, Row float64 }

func (t AffineTransform) Validate() error {
	vals := []float64{t.OriginX, t.PixelWidth, t.RotateX, t.OriginY, t.RotateY, t.PixelHeight}
	for _, v := range vals {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return fmt.Errorf("non-finite affine transform")
		}
	}
	det := t.PixelWidth*t.PixelHeight - t.RotateX*t.RotateY
	if math.Abs(det) < 1e-15 {
		return fmt.Errorf("singular affine transform")
	}
	return nil
}
func (t AffineTransform) PixelToWorld(p PixelCoordinate) (float64, float64, error) {
	if e := t.Validate(); e != nil {
		return 0, 0, e
	}
	return t.OriginX + p.Col*t.PixelWidth + p.Row*t.RotateX, t.OriginY + p.Col*t.RotateY + p.Row*t.PixelHeight, nil
}
func (t AffineTransform) WorldToPixel(x, y float64) (PixelCoordinate, error) {
	if e := t.Validate(); e != nil {
		return PixelCoordinate{}, e
	}
	det := t.PixelWidth*t.PixelHeight - t.RotateX*t.RotateY
	dx, dy := x-t.OriginX, y-t.OriginY
	return PixelCoordinate{Col: (dx*t.PixelHeight - dy*t.RotateX) / det, Row: (dy*t.PixelWidth - dx*t.RotateY) / det}, nil
}
func (t AffineTransform) Resolution() (float64, float64) {
	return math.Hypot(t.PixelWidth, t.RotateX), math.Hypot(t.PixelHeight, t.RotateY)
}
func (t AffineTransform) Bounds(w, h uint64) ([4]float64, error) {
	ax, ay, e := t.PixelToWorld(PixelCoordinate{0, 0})
	if e != nil {
		return [4]float64{}, e
	}
	bx, by, e := t.PixelToWorld(PixelCoordinate{Col: float64(w), Row: float64(h)})
	if e != nil {
		return [4]float64{}, e
	}
	return [4]float64{math.Min(ax, bx), math.Min(ay, by), math.Max(ax, bx), math.Max(ay, by)}, nil
}
