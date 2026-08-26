package raster

import (
	"context"
	"math"
	"sort"
)

type Statistics struct {
	Count, Valid, NoData           uint64
	Min, Max, Mean, StdDev, Median float64
}

func Summarize(ctx context.Context, values []float64, noData *float64) (Statistics, error) {
	s := Statistics{Min: math.Inf(1), Max: math.Inf(-1)}
	valid := []float64{}
	for i, v := range values {
		if i%4096 == 0 {
			select {
			case <-ctx.Done():
				return s, ctx.Err()
			default:
			}
		}
		if math.IsNaN(v) || math.IsInf(v, 0) || (noData != nil && v == *noData) {
			s.NoData++
			continue
		}
		s.Valid++
		s.Count++
		valid = append(valid, v)
		s.Mean += v
		if v < s.Min {
			s.Min = v
		}
		if v > s.Max {
			s.Max = v
		}
	}
	if s.Valid == 0 {
		s.Min = 0
		s.Max = 0
		return s, nil
	}
	s.Mean /= float64(s.Valid)
	for _, v := range valid {
		s.StdDev += (v - s.Mean) * (v - s.Mean)
	}
	s.StdDev = math.Sqrt(s.StdDev / float64(s.Valid))
	sort.Float64s(valid)
	if len(valid)%2 == 0 {
		s.Median = (valid[len(valid)/2-1] + valid[len(valid)/2]) / 2
	} else {
		s.Median = valid[len(valid)/2]
	}
	return s, nil
}
