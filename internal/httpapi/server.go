// Package httpapi exposes the campaign workflow as JSON + SSE endpoints.
package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sadicelik/smart-campaign-composer/internal/compose"
	"github.com/sadicelik/smart-campaign-composer/internal/send"
)

type Server struct {
	DB      *pgxpool.Pool
	Gen     compose.Generator
	LLMName string
	Workers *send.Workers // nil in tests that don't send
	Metrics *send.Metrics
	// AllowedHosts are extra Host names (besides localhost) the API answers to.
	AllowedHosts []string
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/campaigns", s.createCampaign)
	mux.HandleFunc("GET /api/campaigns", s.listCampaigns)
	mux.HandleFunc("GET /api/campaigns/{id}", s.getCampaign)
	mux.HandleFunc("PUT /api/campaigns/{id}/rule", s.putRule)
	mux.HandleFunc("PUT /api/campaigns/{id}/brief", s.putBrief)
	mux.HandleFunc("PUT /api/campaigns/{id}/name", s.putName)
	mux.HandleFunc("GET /api/campaigns/{id}/generate", s.generate)
	mux.HandleFunc("GET /api/campaigns/{id}/variant", s.variant)
	mux.HandleFunc("PUT /api/campaigns/{id}/content", s.putContent)
	mux.HandleFunc("POST /api/campaigns/{id}/approve", s.approve)
	mux.HandleFunc("POST /api/campaigns/{id}/cancel", s.cancel)
	mux.HandleFunc("POST /api/campaigns/delete", s.deleteCampaigns)
	mux.HandleFunc("GET /api/campaigns/{id}/events", s.events)
	mux.HandleFunc("POST /api/campaigns/{id}/duplicate", s.duplicateCampaign)
	mux.HandleFunc("GET /api/segments", s.listSegments)
	mux.HandleFunc("POST /api/segments", s.createSegment)
	mux.HandleFunc("PUT /api/segments/{id}", s.updateSegment)
	mux.HandleFunc("DELETE /api/segments/{id}", s.deleteSegment)
	mux.HandleFunc("POST /api/audience/count", s.countRule)
	mux.HandleFunc("GET /api/templates", s.listTemplates)
	mux.HandleFunc("POST /api/templates", s.createTemplate)
	mux.HandleFunc("PUT /api/templates/{id}", s.updateTemplate)
	mux.HandleFunc("DELETE /api/templates/{id}", s.deleteTemplate)
	mux.HandleFunc("GET /api/settings", s.getSettings)
	mux.HandleFunc("PUT /api/settings", s.putSettings)
	mux.HandleFunc("GET /api/stats/stream", s.statsStream)
	mux.HandleFunc("GET /api/meta", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]string{"llm": s.LLMName})
	})
	mux.HandleFunc("GET /healthz", s.health)
	mux.HandleFunc("GET /metrics", s.metrics)
	return s.sameOrigin(mux)
}

type apiError struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
	Details any    `json:"details,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, status int, code, msg string, details any) {
	writeJSON(w, status, apiError{Error: code, Message: msg, Details: details})
}

// sameOrigin blocks requests from other sites. Without it any page the marketer
// visits could POST text/plain (no CORS preflight) or load /generate in an <img>,
// and create, generate and approve a send. Three checks:
//   - Host must be ours, which stops DNS rebinding (evil.example resolving to 127.0.0.1);
//   - a state-changing request must not carry a foreign Origin;
//   - and Sec-Fetch-Site must be same-origin, none or absent (covers <img>/<script>, which send no Origin).
func (s *Server) sameOrigin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.ownHost(r.Host) {
			fail(w, 403, "unknown_host", "this host name is not served here", nil)
			return
		}
		// GET /generate and /variant call the model and save, so they count as changes too.
		changes := r.Method != http.MethodGet || strings.HasSuffix(r.URL.Path, "/generate") || strings.HasSuffix(r.URL.Path, "/variant")
		if changes {
			o := r.Header.Get("Origin")
			u, err := url.Parse(o)
			if o != "" && (err != nil || u.Host != r.Host) || !slices.Contains([]string{"", "same-origin", "none"}, r.Header.Get("Sec-Fetch-Site")) {
				fail(w, 403, "cross_origin", "requests from other sites are not allowed", nil)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) ownHost(hostport string) bool {
	h := hostport
	if host, _, err := net.SplitHostPort(hostport); err == nil {
		h = host
	}
	h = strings.Trim(strings.ToLower(h), "[]")
	return h == "localhost" || h == "127.0.0.1" || h == "::1" || slices.Contains(s.AllowedHosts, h)
}

// readJSON decodes exactly one size-limited JSON value, rejecting unknown fields.
// Requiring application/json also forces a CORS preflight for cross-site callers.
func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	if mt, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); mt != "application/json" {
		fail(w, 415, "unsupported_media_type", "send Content-Type: application/json", nil)
		return false
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	err := dec.Decode(v)
	if err == nil {
		if _, tail := dec.Token(); tail != io.EOF {
			err = errors.New("body must be exactly one JSON object")
		}
	}
	if err != nil {
		fail(w, 400, "bad_request", err.Error(), nil)
		return false
	}
	return true
}

func pathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		fail(w, 404, "not_found", "no such campaign", nil)
	}
	return id, err == nil
}

// internal logs the cause and answers 404 for missing rows, 500 otherwise.
func internal(w http.ResponseWriter, err error) {
	if errors.Is(err, pgx.ErrNoRows) {
		fail(w, 404, "not_found", "no such campaign", nil)
		return
	}
	log.Printf("internal error: %v", err)
	fail(w, 500, "internal", "unexpected error", nil)
}

func (s *Server) count(name, labels string) {
	s.Metrics.Add(fmt.Sprintf("%s{%s}", name, labels), 1)
}
