package httpapi

import (
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"

	"github.com/sadicelik/smart-campaign-composer/internal/store"
)

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	status, out := 200, map[string]string{"db": "ok", "workers": "ok"}
	if err := s.DB.Ping(r.Context()); err != nil {
		status, out["db"] = 503, "down"
	}
	if s.Workers != nil && !s.Workers.Healthy() {
		status, out["workers"] = 503, "stalled"
	}
	writeJSON(w, status, out)
}

// metrics renders counters plus live queue depth in Prometheus text format.
func (s *Server) metrics(w http.ResponseWriter, r *http.Request) {
	m := s.Metrics.Snapshot()
	for _, ch := range []string{"sms", "email"} {
		for _, name := range []string{"messages_sent_total", "messages_failed_total"} {
			k := fmt.Sprintf("%s{channel=%q}", name, ch)
			m[k] += 0 // always expose the series, even before the first send
		}
	}
	depth, err := store.QueueDepth(r.Context(), s.DB)
	if err != nil {
		internal(w, err)
		return
	}
	for ch, n := range depth {
		m[fmt.Sprintf("queue_depth{channel=%q}", ch)] = float64(n)
	}
	var b strings.Builder
	for _, k := range slices.Sorted(maps.Keys(m)) {
		fmt.Fprintf(&b, "%s %g\n", k, m[k])
	}
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	w.Write([]byte(b.String()))
}
