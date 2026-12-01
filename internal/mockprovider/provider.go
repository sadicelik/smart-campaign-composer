// Package mockprovider imitates an SMS/email provider with injectable faults,
// so the sender's retry, rate-limit and idempotency logic is exercised for real.
package mockprovider

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"math"
	"math/rand/v2"
	"net/http"
	"slices"
	"strconv"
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
	ClickRate     float64       // fixed click probability; 0 = ClickRateFor(campaign, variant)
	ClickDelayMin time.Duration // a simulated click shows on /events this long after delivery
	ClickDelayMax time.Duration
}

// Event is a simulated click on a delivered message, served by GET /events.
type Event struct {
	Seq               int       `json:"seq"`
	ProviderMessageID string    `json:"provider_message_id"`
	IdempotencyKey    string    `json:"idempotency_key"` // lets the sender match a click even if the send response was lost
	At                time.Time `json:"at"`
}

// ClickRateFor gives each (campaign, variant) a fixed simulated click rate between 2% and 12%,
// so A and B usually differ and a test has something to find.
func ClickRateFor(campaign, variant string) float64 {
	h := fnv.New32a()
	h.Write([]byte(campaign + ":" + variant))
	return 0.02 + 0.10*float64(h.Sum32())/math.MaxUint32
}

type Stats struct {
	Deliveries  map[string]int `json:"deliveries"`   // idempotency key -> deliveries
	ByRecipient map[string]int `json:"by_recipient"` // "channel:to" -> deliveries
	Replayed    int            `json:"replayed"`     // repeated idempotency keys answered without a new delivery
	RateLimited int            `json:"rate_limited"`
	Failed      int            `json:"failed"`
	Clicks      int            `json:"clicks"`    // simulated clicks scheduled
	BySender    map[string]int `json:"by_sender"` // "channel:from" -> deliveries
}

type Server struct {
	cfg      Config
	mu       sync.Mutex
	rnd      *rand.Rand
	limiters map[string]*rate.Limiter
	ids      map[string]string // idempotency key -> provider message id
	stats    Stats
	pending  []Event // clicks not yet due; Seq is assigned when they become visible
	events   []Event // visible clicks, in Seq order
	epoch    int64   // changes on every start and reset, so a client knows Seq restarted at 1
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
	s.mux.HandleFunc("GET /events", s.listEvents)
	s.mux.HandleFunc("POST /reset", func(w http.ResponseWriter, r *http.Request) { s.mu.Lock(); s.reset(); s.mu.Unlock() })
	s.mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })
	return s
}

func (s *Server) reset() {
	s.ids = map[string]string{}
	s.stats = Stats{Deliveries: map[string]int{}, ByRecipient: map[string]int{}, BySender: map[string]int{}}
	s.pending, s.events = nil, nil
	s.epoch = time.Now().UnixNano()
}

// listEvents returns visible clicks with seq > after, at most 1000. Due clicks get
// their seq here, in time order, so a client cursor never skips one still pending.
func (s *Server) listEvents(w http.ResponseWriter, r *http.Request) {
	after, _ := strconv.Atoi(r.URL.Query().Get("after"))
	s.mu.Lock()
	now := time.Now()
	slices.SortFunc(s.pending, func(a, b Event) int { return a.At.Compare(b.At) })
	n := 0
	for n < len(s.pending) && !s.pending[n].At.After(now) {
		e := s.pending[n]
		e.Seq = len(s.events) + 1
		s.events = append(s.events, e)
		n++
	}
	s.pending = s.pending[n:]
	out := []Event{}
	if after >= 0 && after < len(s.events) {
		out = append(out, s.events[after:min(len(s.events), after+1000)]...)
	}
	epoch := s.epoch
	s.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"events": out, "epoch": epoch})
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) { s.mux.ServeHTTP(w, r) }

func (s *Server) send(channel string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get("Idempotency-Key")
		var msg struct {
			To, From, Subject, Body string
			Tags                    map[string]string
		}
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
		from := msg.From
		if from == "" {
			from = "(none)" // still delivered: an older API mid-deploy must not lose messages for good
		}
		s.stats.BySender[channel+":"+from]++
		rate := s.cfg.ClickRate
		if rate == 0 {
			rate = ClickRateFor(msg.Tags["campaign"], msg.Tags["variant"])
		}
		if s.rnd.Float64() < rate { // only a first delivery reaches here, so a message is clicked at most once
			delay := s.cfg.ClickDelayMin
			if d := s.cfg.ClickDelayMax - s.cfg.ClickDelayMin; d > 0 {
				delay += time.Duration(s.rnd.Int64N(int64(d)))
			}
			s.pending = append(s.pending, Event{ProviderMessageID: id, IdempotencyKey: key, At: time.Now().Add(delay)})
			s.stats.Clicks++
		}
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
