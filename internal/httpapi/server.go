// Package httpapi exposes the campaign workflow as JSON + SSE endpoints.
package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"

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
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/campaigns", s.createCampaign)
	mux.HandleFunc("GET /api/campaigns", s.listCampaigns)
	mux.HandleFunc("GET /api/campaigns/{id}", s.getCampaign)
	mux.HandleFunc("PUT /api/campaigns/{id}/rule", s.putRule)
	mux.HandleFunc("GET /api/campaigns/{id}/generate", s.generate)
	mux.HandleFunc("PUT /api/campaigns/{id}/content", s.putContent)
	mux.HandleFunc("POST /api/campaigns/{id}/approve", s.approve)
	mux.HandleFunc("GET /api/campaigns/{id}/events", s.events)
	mux.HandleFunc("GET /api/stats/stream", s.statsStream)
	mux.HandleFunc("GET /api/meta", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]string{"llm": s.LLMName})
	})
	mux.HandleFunc("GET /healthz", s.health)
	mux.HandleFunc("GET /metrics", s.metrics)
	return mux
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

// readJSON decodes a size-limited body, rejecting unknown fields.
func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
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
