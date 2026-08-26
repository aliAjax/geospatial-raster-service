package observability

import (
	"fmt"
	"sync/atomic"
	"time"
)

type Metrics struct {
	Requests atomic.Uint64
	Errors   atomic.Uint64
	Jobs     atomic.Uint64
	Started  time.Time
}

func NewMetrics() *Metrics { return &Metrics{Started: time.Now()} }
func (m *Metrics) Snapshot() map[string]any {
	return map[string]any{"requests": m.Requests.Load(), "errors": m.Errors.Load(), "jobs": m.Jobs.Load(), "uptimeSeconds": int(time.Since(m.Started).Seconds())}
}
func (m *Metrics) String() string {
	s := m.Snapshot()
	return fmt.Sprintf("requests=%v errors=%v jobs=%v uptime_seconds=%v", s["requests"], s["errors"], s["jobs"], s["uptimeSeconds"])
}
