// Package mockprovider imitates an SMS/email provider with injectable faults,
// so the sender's retry, rate-limit and idempotency logic is exercised for real.
package mockprovider

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

type Config struct {
	FailRate      float64 // share of requests answered 500/503
	RateLimitRate float64 // share answered 429 at random
	TimeoutRate   float64 // share delivered, then answered too late (lost response)
	TimeoutSleep  time.Duration
	LatencyMin    time.Duration
	LatencyMax    time.Duration
	MaxRPS        int // per channel; 0 = unlimited
	Seed          uint64
}

type Stats struct {
	Deliveries  map[string]int `json:"deliveries"`   // idempotency key -> deliveries
	ByRecipient map[string]int `json:"by_recipient"` // "channel:to" -> deliveries
	Replayed    int            `json:"replayed"`     // repeated idempotency keys answered without a new delivery
	RateLimited int            `json:"rate_limited"`
	Failed      int            `json:"failed"`
}

type Server struct {
	cfg      Config
	mu       sync.Mutex
	rnd      *rand.Rand
	limiters map[string]*rate.Limiter
	ids      map[string]string // idempotency key -> provider message id
	stats    Stats
	mux      *http.ServeMux
}

func New(cfg Config) *Server {
	s := &Server{cfg: cfg, rnd: rand.New(rand.NewPCG(cfg.Seed, 1)), limiters: map[string]*rate.Limiter{}, mux: http.NewServeMux()}
	s.reset()
	if cfg.MaxRPS > 0 {
		for _, ch := range []string{"sms", "email"} {
			s.limiters[ch] = rate.NewLimiter(rate.Limit(cfg.MaxRPS), cfg.MaxRPS)
		}
	}
	s.mux.HandleFunc("POST /sms", s.send("sms"))
	s.mux.HandleFunc("POST /email", s.send("email"))
	s.mux.HandleFunc("GET /stats", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		json.NewEncoder(w).Encode(s.stats)
	})
	s.mux.HandleFunc("POST /reset", func(w http.ResponseWriter, r *http.Request) { s.mu.Lock(); s.reset(); s.mu.Unlock() })
	s.mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })
	return s
}

func (s *Server) reset() {
	s.ids = map[string]string{}
	s.stats = Stats{Deliveries: map[string]int{}, ByRecipient: map[string]int{}}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) { s.mux.ServeHTTP(w, r) }

func (s *Server) send(channel string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get("Idempotency-Key")
		var msg struct{ To, Subject, Body string }
		if key == "" || json.NewDecoder(r.Body).Decode(&msg) != nil || msg.To == "" || msg.Body == "" ||
			(channel == "email" && msg.Subject == "") {
			http.Error(w, `{"error":"bad_request"}`, http.StatusBadRequest)
			return
		}

		s.mu.Lock()
		if id, ok := s.ids[key]; ok { // replay: same answer, no second delivery
			s.stats.Replayed++
			s.mu.Unlock()
			reply(w, http.StatusAccepted, id)
			return
		}
		lim := s.limiters[channel]
		roll := s.rnd.Float64()
		switch {
		case lim != nil && !lim.Allow(), roll < s.cfg.RateLimitRate:
			s.stats.RateLimited++
			s.mu.Unlock()
			w.Header().Set("Retry-After", "1")
			reply(w, http.StatusTooManyRequests, "")
			return
		case roll < s.cfg.RateLimitRate+s.cfg.FailRate:
			s.stats.Failed++
			status := http.StatusInternalServerError
			if s.rnd.IntN(2) == 0 {
				status = http.StatusServiceUnavailable
			}
			s.mu.Unlock()
			reply(w, status, "")
			return
		}
		id := fmt.Sprintf("prov-%s-%d", channel, len(s.ids)+1)
		s.ids[key] = id
		s.stats.Deliveries[key]++
		s.stats.ByRecipient[channel+":"+msg.To]++
		timeout := roll < s.cfg.RateLimitRate+s.cfg.FailRate+s.cfg.TimeoutRate
		latency := s.cfg.LatencyMin
		if d := s.cfg.LatencyMax - s.cfg.LatencyMin; d > 0 {
			latency += time.Duration(s.rnd.Int64N(int64(d)))
		}
		s.mu.Unlock()

		if timeout {
			latency = s.cfg.TimeoutSleep // delivered, but the client gives up before this answer
		}
		select {
		case <-time.After(latency):
		case <-r.Context().Done():
			return
		}
		reply(w, http.StatusAccepted, id)
	}
}

func reply(w http.ResponseWriter, status int, id string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if id != "" {
		fmt.Fprintf(w, `{"id":%q}`, id)
	} else {
		fmt.Fprintf(w, `{"error":%q}`, http.StatusText(status))
	}
}
