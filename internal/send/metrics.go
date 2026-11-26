package send

import (
	"maps"
	"sync"
)

// Metrics is a tiny counter set rendered as Prometheus text by the HTTP layer.
// Keys are full series names, e.g. `messages_sent_total{channel="sms"}`.
type Metrics struct {
	mu sync.Mutex
	m  map[string]float64
}

func NewMetrics() *Metrics { return &Metrics{m: map[string]float64{}} }

func (x *Metrics) Add(series string, v float64) {
	if x == nil {
		return
	}
	x.mu.Lock()
	x.m[series] += v
	x.mu.Unlock()
}

func (x *Metrics) Snapshot() map[string]float64 {
	x.mu.Lock()
	defer x.mu.Unlock()
	return maps.Clone(x.m)
}
