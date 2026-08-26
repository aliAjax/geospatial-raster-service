package raster

import (
	"context"
	"fmt"
	"math"
)

type ResampleMethod string

const (
	MethodNearest  ResampleMethod = "nearest"
	MethodBilinear ResampleMethod = "bilinear"
	MethodAverage  ResampleMethod = "average"
)

type ResampleRequest struct {
	SrcWidth, SrcHeight, DstWidth, DstHeight uint64
	Method                                   ResampleMethod
	NoData                                   *float64
}
type ResampleResult struct {
	Values        []float64
	Width, Height uint64
	Skipped       uint64
}

func ValidateResample(r ResampleRequest) error {
	if r.SrcWidth == 0 || r.SrcHeight == 0 || r.DstWidth == 0 || r.DstHeight == 0 {
		return fmt.Errorf("resample dimensions must be positive")
	}
	if r.SrcWidth*r.SrcHeight > 1<<30 || r.DstWidth*r.DstHeight > 1<<30 {
		return ErrResourceLimit
	}
	switch r.Method {
	case MethodNearest, MethodBilinear, MethodAverage:
		return nil
	default:
		return fmt.Errorf("unsupported resample method %s", r.Method)
	}
}
func Resample(ctx context.Context, src []float64, r ResampleRequest) (ResampleResult, error) {
	if err := ValidateResample(r); err != nil {
		return ResampleResult{}, err
	}
	if uint64(len(src)) != r.SrcWidth*r.SrcHeight {
		return ResampleResult{}, fmt.Errorf("source buffer length mismatch")
	}
	out := make([]float64, r.DstWidth*r.DstHeight)
	skipped := uint64(0)
	for y := uint64(0); y < r.DstHeight; y++ {
		if y%64 == 0 {
			select {
			case <-ctx.Done():
				return ResampleResult{}, ctx.Err()
			default:
			}
		}
		for x := uint64(0); x < r.DstWidth; x++ {
			sx := float64(x) * float64(r.SrcWidth) / float64(r.DstWidth)
			sy := float64(y) * float64(r.SrcHeight) / float64(r.DstHeight)
			var v float64
			var isNoData bool
			switch r.Method {
			case MethodNearest:
				v, isNoData = nearest(src, r.SrcWidth, r.SrcHeight, sx, sy, r.NoData)
			case MethodBilinear:
				v, isNoData = bilinear(src, r.SrcWidth, r.SrcHeight, sx, sy, r.NoData)
			default:
				v, isNoData = windowAverage(src, r.SrcWidth, r.SrcHeight, sx, sy, r)
			}
			if isNoData {
				skipped++
				v = *r.NoData
			}
			out[x+y*r.DstWidth] = v
		}
	}
	return ResampleResult{Values: out, Width: r.DstWidth, Height: r.DstHeight, Skipped: skipped}, nil
}
func nearest(src []float64, w, h uint64, x, y float64, noData *float64) (float64, bool) {
	cx := uint64(math.Min(float64(w-1), math.Floor(x)))
	cy := uint64(math.Min(float64(h-1), math.Floor(y)))
	v := src[cy*w+cx]
	if noData != nil && v == *noData {
		return v, true
	}
	return v, false
}
func bilinear(src []float64, w, h uint64, x, y float64, noData *float64) (float64, bool) {
	x0 := uint64(math.Min(float64(w-1), math.Floor(x)))
	y0 := uint64(math.Min(float64(h-1), math.Floor(y)))
	x1 := uint64(math.Min(float64(w-1), float64(x0+1)))
	y1 := uint64(math.Min(float64(h-1), float64(y0+1)))
	q := [4]float64{src[y0*w+x0], src[y0*w+x1], src[y1*w+x0], src[y1*w+x1]}
	if noData != nil {
		for _, v := range q {
			if v == *noData {
				return *noData, true
			}
		}
	}
	fx, fy := x-float64(x0), y-float64(y0)
	return q[0]*(1-fx)*(1-fy) + q[1]*fx*(1-fy) + q[2]*(1-fx)*fy + q[3]*fx*fy, false
}
func windowAverage(src []float64, w, h uint64, x, y float64, r ResampleRequest) (float64, bool) {
	xRatio := float64(r.SrcWidth) / float64(r.DstWidth)
	yRatio := float64(r.SrcHeight) / float64(r.DstHeight)
	x0 := uint64(math.Min(float64(w-1), math.Floor(x)))
	y0 := uint64(math.Min(float64(h-1), math.Floor(y)))
	x1 := uint64(math.Min(float64(w), math.Ceil(x+xRatio)))
	y1 := uint64(math.Min(float64(h), math.Ceil(y+yRatio)))
	if x1 <= x0 {
		x1 = x0 + 1
	}
	if y1 <= y0 {
		y1 = y0 + 1
	}
	sum := 0.0
	count := 0
	for j := y0; j < y1; j++ {
		for i := x0; i < x1; i++ {
			v := src[j*w+i]
			if r.NoData != nil && v == *r.NoData {
				return *r.NoData, true
			}
			sum += v
			count++
		}
	}
	return sum / float64(count), false
}
