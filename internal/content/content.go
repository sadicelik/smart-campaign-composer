// Package content validates SMS and email copy, whoever wrote it (LLM or marketer).
package content

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/sadicelik/smart-campaign-composer/internal/audience"
)

const (
	MaxSMS     = 160
	MaxSubject = 80
	MaxBody    = 5000
)

type SMS struct {
	Body string `json:"body"`
}

type Email struct {
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

type Variant struct {
	SMS   SMS   `json:"sms"`
	Email Email `json:"email"`
}

// Content holds one Variant per audience language ("tr", "en", "de").
type Content map[string]Variant

type FieldError = audience.FieldError

// Longest maps a placeholder name to the longest rune length of its value in the audience.
type Longest map[string]int

var (
	// Copy is plain text: any tag-like "<x", "</" or "<!" is rejected, as is a javascript: URL.
	markupRe = regexp.MustCompile(`<[A-Za-z/!]|(?i)javascript:`)
	// linkCandRe finds things that might be links; isLink decides. RE2 has no lookahead,
	// so the whole dotted host is matched greedily and judged in code.
	linkCandRe = regexp.MustCompile(`(?i)(?:https?:)?//\S+|\bwww\.\S+|\b[a-z0-9_-]+(?:\.[a-z0-9_-]+)+(?:(?::\d+)?[/?#]\S*|:\d+)?`)
	ipv4Re     = regexp.MustCompile(`^\d{1,3}(?:\.\d{1,3}){3}$`)
	// Bare-host suffixes that count as a link even without a path. English words
	// (shop, online, click…) are left out so "out.Shop now" stays plain copy.
	linkSuffixes = []string{"com", "net", "org", "info", "biz", "io", "co", "me", "ly", "gl", "to", "gg", "dev", "ai", "xyz", "tr", "uk", "de", "eu", "us", "ru"}
)

// findLinks returns the links in s. A link is anything after a scheme or "//" (IP
// hosts included), anything starting with "www.", a dotted host followed by a port,
// path, query or fragment whose last label is letters (is.gd/x, evil.top:8080/x), or a bare host ending in a
// listed suffix (trendyol.com). Prices, times and "bitti.Hemen" are not links.
// shortcut: obfuscated links (bit[.]ly, full-width dots, IDN hosts) still pass; a real deployment would use a URL-extraction library.
func findLinks(s string) []string {
	var out []string
	for _, m := range linkCandRe.FindAllString(s, -1) {
		low := strings.ToLower(m)
		if strings.Contains(low, "//") || strings.HasPrefix(low, "www.") {
			out = append(out, m)
			continue
		}
		// A port, path, query or fragment after the host makes it a link, whatever the suffix.
		host, tail := low, ""
		if k := strings.IndexAny(low, ":/?#"); k >= 0 {
			host, tail = low[:k], low[k:]
		}
		labels := strings.Split(host, ".")
		if tail != "" && ipv4Re.MatchString(host) {
			out = append(out, m) // 192.168.0.1/x, 10.0.0.7:8080
			continue
		}
		last := labels[len(labels)-1]
		if strings.Trim(last, "abcdefghijklmnopqrstuvwxyz") != "" || len(last) < 2 {
			continue // "99.99", "v2.0", "3.5gb": last label is not a word
		}
		if tail != "" || slices.Contains(linkSuffixes, last) {
			out = append(out, m)
		}
	}
	return out
}

// BriefLinks returns the normalized links the marketer's brief contains; copy may use only these.
func BriefLinks(brief string) []string {
	var out []string
	for _, m := range findLinks(brief) {
		out = append(out, normLink(m))
	}
	return out
}

// normLink lowercases and drops scheme, "www." and trailing punctuation, so
// "HTTPS://Shop.example/sale." and "shop.example/sale" compare equal.
func normLink(s string) string {
	s = strings.ToLower(s)
	for _, p := range []string{"https://", "http://", "//"} {
		s = strings.TrimPrefix(s, p)
	}
	s = strings.TrimPrefix(s, "www.")
	return strings.TrimRight(s, ".,;:!?)'\"")
}

// Validate checks every field of both channels. See ValidateChannels.
func Validate(c Content, langs []string, longest Longest, brief string) []FieldError {
	return ValidateChannels(c, langs, []string{"sms", "email"}, longest, brief)
}

// ValidateChannels checks the limits of the channels that will be sent. langs must be
// exactly the audience languages. Copy may only contain links that appear in brief.
func ValidateChannels(c Content, langs, channels []string, longest Longest, brief string) []FieldError {
	allowed := BriefLinks(brief)
	var errs []FieldError
	add := func(path, format string, a ...any) {
		errs = append(errs, FieldError{Path: path, Msg: fmt.Sprintf(format, a...)})
	}
	for _, l := range langs {
		if _, ok := c[l]; !ok {
			add(l, "missing content for language %q", l)
		}
	}
	for l, v := range c {
		if !slices.Contains(langs, l) {
			add(l, "language %q is not in the audience", l)
			continue
		}
		text := func(path, s string, max int) {
			if strings.TrimSpace(s) == "" {
				add(path, "must not be empty")
				return
			}
			names, malformed := Placeholders(s)
			if malformed {
				add(path, "malformed placeholder; use exactly {{first_name}} or {{city}}")
			}
			for _, n := range names {
				if !slices.Contains(Allowed, n) {
					add(path, "unknown placeholder {{%s}} (allowed: first_name, city)", n)
				}
			}
			if n := expandedLen(s, longest); n > max {
				add(path, "%d characters after filling placeholders with the longest real values, max %d", n, max)
			}
			if markupRe.MatchString(s) {
				add(path, "must be plain text: no HTML tags or javascript: links")
			}
			for _, m := range findLinks(s) {
				if !slices.Contains(allowed, normLink(m)) {
					add(path, "link %q is not in the brief; only links the brief contains are allowed", m)
				}
			}
		}
		if slices.Contains(channels, "sms") {
			text(l+".sms.body", v.SMS.Body, MaxSMS)
		}
		if slices.Contains(channels, "email") {
			text(l+".email.subject", v.Email.Subject, MaxSubject)
			text(l+".email.body", v.Email.Body, MaxBody)
			if strings.ContainsAny(v.Email.Subject, "\r\n") {
				add(l+".email.subject", "must be one line")
			}
		}
	}
	slices.SortFunc(errs, func(a, b FieldError) int { return strings.Compare(a.Path, b.Path) })
	return errs
}

// Schema is the JSON Schema for the LLM: one variant object per language in langs.
func Schema(langs []string) json.RawMessage {
	str := map[string]any{"type": "string"}
	obj := func(props map[string]any) map[string]any {
		req := make([]string, 0, len(props))
		for k := range props {
			req = append(req, k)
		}
		slices.Sort(req)
		return map[string]any{"type": "object", "additionalProperties": false, "required": req, "properties": props}
	}
	variant := obj(map[string]any{
		"sms":   obj(map[string]any{"body": str}),
		"email": obj(map[string]any{"subject": str, "body": str}),
	})
	props := map[string]any{}
	for _, l := range langs {
		props[l] = variant
	}
	b, _ := json.Marshal(obj(props))
	return b
}
