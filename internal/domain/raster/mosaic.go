package raster

import (
	"context"
	"fmt"
	"math"
)

type MosaicInput struct {
	ID       DatasetID
	Window   Window
	Values   []float64
	Priority int
	NoData   *float64
}
type MosaicOutput struct {
	Window    Window
	Values    []float64
	Conflicts uint64
	Sources   []DatasetID
}

func Mosaic(ctx context.Context, inputs []MosaicInput, w Window) (MosaicOutput, error) {
	if w.MaxX <= w.MinX || w.MaxY <= w.MinY {
		return MosaicOutput{}, fmt.Errorf("invalid mosaic window")
	}
	width := w.MaxX - w.MinX
	height := w.MaxY - w.MinY
	if width*height > 1<<30 {
		return MosaicOutput{}, ErrResourceLimit
	}
	out := make([]float64, width*height)
	valid := make([]bool, len(out))
	for _, in := range inputs {
		if in.Window.MaxX <= w.MinX || in.Window.MinX >= w.MaxX {
			continue
		}
		for y := in.Window.MinY; y < in.Window.MaxY && y < w.MaxY; y++ {
			for x := in.Window.MinX; x < in.Window.MaxX && x < w.MaxX; x++ {
				select {
				case <-ctx.Done():
					return MosaicOutput{}, ctx.Err()
				default:
				}
				sx := x - in.Window.MinX
				sy := y - in.Window.MinY
				i := sy*(in.Window.MaxX-in.Window.MinX) + sx
				if i >= uint64(len(in.Values)) {
					continue
				}
				v := in.Values[i]
				if in.NoData != nil && v == *in.NoData {
					continue
				}
				oi := (y-w.MinY)*width + (x - w.MinX)
				if valid[oi] {
					if math.Abs(out[oi]-v) > 1e-9 {
						result := MosaicOutput{Window: w, Values: out, Conflicts: 1}
						result.Sources = append(result.Sources, in.ID)
						return result, nil
					}
				}
				out[oi] = v
				valid[oi] = true
			}
		}
	}
	sources := make([]DatasetID, 0, len(inputs))
	for _, in := range inputs {
		sources = append(sources, in.ID)
	}
	return MosaicOutput{Window: w, Values: out, Sources: sources}, nil
}
