// Package audience validates LLM-produced segment rules and turns them into
// parameterized SQL. Rule JSON never reaches SQL directly: only whitelisted
// fields, operators and events below become SQL text; all values are $n parameters.
package audience

import (
	"encoding/json"
	"fmt"
	"slices"
)

type Condition struct {
	Field      string          `json:"field,omitempty"`
	Event      string          `json:"event,omitempty"`
	Op         string          `json:"op"`
	Value      json.RawMessage `json:"value,omitempty"`
	WithinDays int             `json:"within_days,omitempty"`
}

type Rule struct {
	Conditions  []Condition `json:"conditions"`
	Channels    []string    `json:"channels"`
	Unsupported []string    `json:"unsupported"`
}

type FieldError struct {
	Path string `json:"path"`
	Msg  string `json:"msg"`
}

func (e FieldError) String() string { return e.Path + ": " + e.Msg }

// Whitelists shared by the validator, the SQL builder and the LLM JSON schema.
var (
	FieldOps = map[string][]string{
		"city":     {"eq", "in"},
		"age":      {"gte", "lte", "between"},
		"language": {"eq", "in"},
	}
	Events    = []string{"cart_add", "purchase", "product_view"}
	EventOps  = []string{"did", "did_not"}
	Channels  = []string{"sms", "email"}
	Languages = []string{"tr", "en", "de"}
)

const (
	MinDays, MaxDays = 1, 365
	MinAge, MaxAge   = 13, 120
)

// Validate checks r against the whitelist. It does not judge Unsupported:
// callers must refuse a rule whose Unsupported list is non-empty.
func Validate(r Rule) []FieldError {
	var errs []FieldError
	add := func(path, format string, a ...any) {
		errs = append(errs, FieldError{path, fmt.Sprintf(format, a...)})
	}

	if len(r.Channels) == 0 {
		add("channels", "at least one channel is required")
	}
	for i, ch := range r.Channels {
		if !slices.Contains(Channels, ch) {
			add(fmt.Sprintf("channels[%d]", i), "unknown channel %q (allowed: %v)", ch, Channels)
		} else if slices.Contains(r.Channels[:i], ch) {
			add(fmt.Sprintf("channels[%d]", i), "channel %q is listed twice", ch)
		}
	}

	for i, c := range r.Conditions {
		p := fmt.Sprintf("conditions[%d]", i)
		switch {
		case c.Field != "" && c.Event != "":
			add(p, "set either field or event, not both")
		case c.Field != "":
			ops, ok := FieldOps[c.Field]
			if !ok {
				add(p+".field", "unknown field %q", c.Field)
				continue
			}
			if !slices.Contains(ops, c.Op) {
				add(p+".op", "op %q not allowed for %s (allowed: %v)", c.Op, c.Field, ops)
				continue
			}
			if msg := checkValue(c); msg != "" {
				add(p+".value", "%s", msg)
			}
		case c.Event != "":
			if !slices.Contains(Events, c.Event) {
				add(p+".event", "unknown event %q (allowed: %v)", c.Event, Events)
			}
			if !slices.Contains(EventOps, c.Op) {
				add(p+".op", "op %q not allowed for events (allowed: %v)", c.Op, EventOps)
			}
			if c.WithinDays < MinDays || c.WithinDays > MaxDays {
				add(p+".within_days", "must be %d-%d, got %d", MinDays, MaxDays, c.WithinDays)
			}
		default:
			add(p, "set field or event")
		}
	}
	return errs
}

func checkValue(c Condition) string {
	switch c.Field + "." + c.Op {
	case "city.eq":
		var s string
		if json.Unmarshal(c.Value, &s) != nil || FoldTR(s) == "" {
			return "must be a non-empty string"
		}
	case "city.in":
		var ss []string
		if json.Unmarshal(c.Value, &ss) != nil || len(ss) == 0 || len(ss) > 50 {
			return "must be a list of 1-50 strings"
		}
		for _, s := range ss {
			if FoldTR(s) == "" {
				return "must not contain empty strings"
			}
		}
	case "age.gte", "age.lte":
		var n int
		if json.Unmarshal(c.Value, &n) != nil || n < MinAge || n > MaxAge {
			return fmt.Sprintf("must be an integer %d-%d", MinAge, MaxAge)
		}
	case "age.between":
		var ns []int
		if json.Unmarshal(c.Value, &ns) != nil || len(ns) != 2 || ns[0] > ns[1] || ns[0] < MinAge || ns[1] > MaxAge {
			return fmt.Sprintf("must be [min, max] with %d <= min <= max <= %d", MinAge, MaxAge)
		}
	case "language.eq":
		var s string
		if json.Unmarshal(c.Value, &s) != nil || !slices.Contains(Languages, s) {
			return fmt.Sprintf("must be one of %v", Languages)
		}
	case "language.in":
		var ss []string
		if json.Unmarshal(c.Value, &ss) != nil || len(ss) == 0 {
			return fmt.Sprintf("must be a list of languages from %v", Languages)
		}
		for i, s := range ss {
			if !slices.Contains(Languages, s) || slices.Contains(ss[:i], s) {
				return fmt.Sprintf("must be a list of distinct languages from %v", Languages)
			}
		}
	}
	return ""
}
