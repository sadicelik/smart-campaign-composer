package audience

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func TestDescribe(t *testing.T) {
	got := Describe(sampleRule())
	want := []string{
		"city is İstanbul",
		"added to cart in the last 30 days",
		"did not purchase in the last 30 days",
		"channels: sms, email",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("Describe = %q, want %q", got, want)
	}
}

func TestDescribeLanguagesByName(t *testing.T) {
	r := Rule{Conditions: []Condition{
		{Field: "language", Op: "eq", Value: json.RawMessage(`"de"`)},
		{Field: "language", Op: "in", Value: json.RawMessage(`["tr","en"]`)},
	}, Channels: []string{"sms"}}
	got := Describe(r)[:2]
	want := []string{"language is German", "language is one of Turkish, English"}
	if !slices.Equal(got, want) {
		t.Fatalf("Describe = %q, want %q", got, want)
	}
}

func TestSchemaUsesWhitelist(t *testing.T) {
	raw := Schema()
	var v map[string]any
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("schema is not JSON: %v", err)
	}
	s := string(raw)
	for _, want := range []string{`"cart_add"`, `"did_not"`, `"between"`, `"unsupported"`, `"additionalProperties":false`} {
		if !strings.Contains(s, want) {
			t.Errorf("schema missing %s", want)
		}
	}
}
