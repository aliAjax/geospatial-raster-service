package raster

import (
	"math"
	"sync"
)

type NoDataPolicy struct {
	Value     *float64
	Propagate bool
	Tolerance float64
}

func (p NoDataPolicy) IsNoData(v float64) bool {
	if math.IsNaN(v) {
		return true
	}
	if p.Value == nil {
		return false
	}
	return math.Abs(v-*p.Value) <= p.Tolerance
}
func (p NoDataPolicy) Merge(a, b float64) float64 {
	aND, bND := p.IsNoData(a), p.IsNoData(b)
	if aND && bND {
		return math.NaN()
	}
	if aND {
		return b
	}
	if bND {
		return a
	}
	return (a + b) / 2
}

type NoDataCounter struct {
	mu    sync.Mutex
	Count uint64
}

func (c *NoDataCounter) Observe(p NoDataPolicy, v float64) {
	if p.IsNoData(v) {
		c.mu.Lock()
		c.Count++
		c.mu.Unlock()
	}
}
func (c *NoDataCounter) Value() uint64 { c.mu.Lock(); defer c.mu.Unlock(); return c.Count }
