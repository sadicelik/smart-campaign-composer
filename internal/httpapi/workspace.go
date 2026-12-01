package httpapi

import (
	"errors"
	"net/http"
	"net/mail"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/sadicelik/smart-campaign-composer/internal/audience"
	"github.com/sadicelik/smart-campaign-composer/internal/content"
	"github.com/sadicelik/smart-campaign-composer/internal/send"
	"github.com/sadicelik/smart-campaign-composer/internal/store"
)

const maxName = 60

// validName allows 1-60 characters and no control characters (no CR/LF reaches a header).
func validName(s string) bool {
	n := utf8.RuneCountInString(strings.TrimSpace(s))
	return n >= 1 && n <= maxName && !strings.ContainsFunc(s, unicode.IsControl)
}

// smsSender follows alphanumeric sender-ID rules: 3-11 characters, starting with a letter.
var smsSender = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9 ]{2,10}$`)

// validFrom accepts only example.com addresses: nothing here ever reaches a real inbox.
func validFrom(addr string) bool {
	a, err := mail.ParseAddress(addr)
	if err != nil || a.Address != addr {
		return false
	}
	domain := strings.ToLower(addr[strings.LastIndex(addr, "@")+1:])
	return domain == "example.com" || strings.HasSuffix(domain, ".example.com")
}

// ruleOK checks a rule exactly as putRule does; false means it already answered.
func ruleOK(w http.ResponseWriter, r audience.Rule) bool {
	if len(r.Unsupported) > 0 {
		fail(w, 422, "invalid_rule", "remove unsupported parts first", r.Unsupported)
		return false
	}
	if errs := audience.Validate(r); len(errs) > 0 {
		fail(w, 422, "invalid_rule", "the rule is not valid", errs)
		return false
	}
	return true
}

// storeErr answers the store's sentinel errors; anything else is internal.
func storeErr(w http.ResponseWriter, err error, what string) {
	switch {
	case errors.Is(err, store.ErrNameTaken):
		fail(w, 409, "name_taken", "that name is already used", nil)
	case errors.Is(err, store.ErrNotFound):
		fail(w, 404, "not_found", "no such "+what, nil)
	default:
		internal(w, err)
	}
}

type segmentView struct {
	store.Segment
	Count audience.Counts `json:"count"`
}

func (s *Server) listSegments(w http.ResponseWriter, r *http.Request) {
	segs, err := store.ListSegments(r.Context(), s.DB)
	if err != nil {
		internal(w, err)
		return
	}
	out := make([]segmentView, 0, len(segs))
	for _, sg := range segs {
		c, err := audience.Count(r.Context(), s.DB, sg.Rule)
		if err != nil {
			internal(w, err)
			return
		}
		out = append(out, segmentView{sg, c})
	}
	writeJSON(w, 200, out)
}

type segmentIn struct {
	Name string
	Rule audience.Rule
}

func (s *Server) readSegment(w http.ResponseWriter, r *http.Request) (segmentIn, bool) {
	var in segmentIn
	if !readJSON(w, r, &in) {
		return in, false
	}
	if !validName(in.Name) {
		fail(w, 400, "bad_request", "name must be 1 to 60 characters", []audience.FieldError{{Path: "name", Msg: "1 to 60 characters"}})
		return in, false
	}
	in.Name = strings.TrimSpace(in.Name)
	return in, ruleOK(w, in.Rule)
}

func (s *Server) createSegment(w http.ResponseWriter, r *http.Request) {
	in, ok := s.readSegment(w, r)
	if !ok {
		return
	}
	sg, err := store.CreateSegment(r.Context(), s.DB, in.Name, in.Rule)
	if err != nil {
		storeErr(w, err, "segment")
		return
	}
	writeJSON(w, 201, sg)
}

func (s *Server) updateSegment(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	in, ok := s.readSegment(w, r)
	if !ok {
		return
	}
	sg, err := store.UpdateSegment(r.Context(), s.DB, id, in.Name, in.Rule)
	if err != nil {
		storeErr(w, err, "segment")
		return
	}
	writeJSON(w, 200, sg)
}

func (s *Server) deleteSegment(w http.ResponseWriter, r *http.Request) {
	if id, ok := pathID(w, r); ok {
		if err := store.DeleteSegment(r.Context(), s.DB, id); err != nil {
			storeErr(w, err, "segment")
			return
		}
		w.WriteHeader(204)
	}
}

// countRule counts a rule under consent without a campaign, with a few matching people to show.
func (s *Server) countRule(w http.ResponseWriter, r *http.Request) {
	var in struct{ Rule audience.Rule }
	if !readJSON(w, r, &in) || !ruleOK(w, in.Rule) {
		return
	}
	c, err := audience.Count(r.Context(), s.DB, in.Rule)
	if err != nil {
		internal(w, err)
		return
	}
	sample, err := audience.Sample(r.Context(), s.DB, in.Rule, 6)
	if err != nil {
		internal(w, err)
		return
	}
	writeJSON(w, 200, struct {
		audience.Counts
		Sample []audience.Person `json:"sample"`
	}{c, sample})
}

func (s *Server) listTemplates(w http.ResponseWriter, r *http.Request) {
	ts, err := store.ListTemplates(r.Context(), s.DB)
	if err != nil {
		internal(w, err)
		return
	}
	writeJSON(w, 200, ts)
}

func readTemplate(w http.ResponseWriter, r *http.Request) (name, brief string, ok bool) {
	var in struct{ Name, Brief string }
	if !readJSON(w, r, &in) {
		return "", "", false
	}
	var errs []audience.FieldError
	if !validName(in.Name) {
		errs = append(errs, audience.FieldError{Path: "name", Msg: "1 to 60 characters"})
	}
	if n := utf8.RuneCountInString(strings.TrimSpace(in.Brief)); n < 1 || n > maxBrief {
		errs = append(errs, audience.FieldError{Path: "brief", Msg: "1 to 2000 characters"})
	}
	if len(errs) > 0 {
		fail(w, 400, "bad_request", "check the highlighted fields", errs)
		return "", "", false
	}
	return strings.TrimSpace(in.Name), strings.TrimSpace(in.Brief), true
}

func (s *Server) createTemplate(w http.ResponseWriter, r *http.Request) {
	name, brief, ok := readTemplate(w, r)
	if !ok {
		return
	}
	t, err := store.CreateTemplate(r.Context(), s.DB, name, brief)
	if err != nil {
		storeErr(w, err, "template")
		return
	}
	writeJSON(w, 201, t)
}

func (s *Server) updateTemplate(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	name, brief, ok := readTemplate(w, r)
	if !ok {
		return
	}
	t, err := store.UpdateTemplate(r.Context(), s.DB, id, name, brief)
	if err != nil {
		storeErr(w, err, "template")
		return
	}
	writeJSON(w, 200, t)
}

func (s *Server) deleteTemplate(w http.ResponseWriter, r *http.Request) {
	if id, ok := pathID(w, r); ok {
		if err := store.DeleteTemplate(r.Context(), s.DB, id); err != nil {
			storeErr(w, err, "template")
			return
		}
		w.WriteHeader(204)
	}
}

// sendingRules are read-only and come from the code, so the Settings page cannot drift from it.
var sendingRules = map[string]any{
	"rate_per_channel": send.RatePerChannel,
	"max_attempts":     send.MaxAttempts,
	"retry":            "429 and 5xx, exponential backoff",
	"dedup":            "one message per campaign, person and channel",
	"schedule_window":  "1 minute to 30 days, Istanbul time",
	"sms_max":          content.MaxSMS,
	"subject_max":      content.MaxSubject,
	"body_max":         content.MaxBody,
}

func (s *Server) getSettings(w http.ResponseWriter, r *http.Request) {
	st, err := store.GetSettings(r.Context(), s.DB)
	if err != nil {
		internal(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"settings": st, "rules": sendingRules})
}

func (s *Server) putSettings(w http.ResponseWriter, r *http.Request) {
	var in struct {
		WorkspaceName    string `json:"workspace_name"`
		SMSSender        string `json:"sms_sender"`
		EmailFromName    string `json:"email_from_name"`
		EmailFromAddress string `json:"email_from_address"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	var errs []audience.FieldError
	if !validName(in.WorkspaceName) {
		errs = append(errs, audience.FieldError{Path: "workspace_name", Msg: "1 to 60 characters"})
	}
	if !smsSender.MatchString(in.SMSSender) {
		errs = append(errs, audience.FieldError{Path: "sms_sender", Msg: "3 to 11 letters, digits or spaces, starting with a letter"})
	}
	if !validName(in.EmailFromName) {
		errs = append(errs, audience.FieldError{Path: "email_from_name", Msg: "1 to 60 characters"})
	}
	if !validFrom(in.EmailFromAddress) {
		errs = append(errs, audience.FieldError{Path: "email_from_address", Msg: "an address at example.com or one of its subdomains"})
	}
	if len(errs) > 0 {
		fail(w, 400, "bad_request", "check the highlighted fields", errs)
		return
	}
	st, err := store.PutSettings(r.Context(), s.DB, store.Settings{
		WorkspaceName: strings.TrimSpace(in.WorkspaceName), SMSSender: in.SMSSender,
		EmailFromName: strings.TrimSpace(in.EmailFromName), EmailFromAddress: in.EmailFromAddress,
	})
	if err != nil {
		internal(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"settings": st})
}

func (s *Server) duplicateCampaign(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	nid, err := store.DuplicateCampaign(r.Context(), s.DB, id)
	if err != nil {
		storeErr(w, err, "campaign")
		return
	}
	s.respond(w, r.Context(), 201, nid, nil)
}
