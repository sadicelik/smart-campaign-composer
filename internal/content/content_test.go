package content

import (
	"strings"
	"testing"
)

func valid() Content {
	return Content{
		"tr": {SMS: SMS{Body: "Merhaba {{first_name}}, sepetin seni bekliyor! %30 indirim bugün."},
			Email: Email{Subject: "{{first_name}}, sepetine %30 indirim", Body: "Merhaba {{first_name}},\nSepetindeki ürünler seni bekliyor."}},
		"en": {SMS: SMS{Body: "Hi {{first_name}}, your cart is waiting. 30% off today."},
			Email: Email{Subject: "{{first_name}}, 30% off your cart", Body: "Hi {{first_name}},\nYour cart is waiting."}},
	}
}

var longest = Longest{"first_name": 12, "city": 9}

func hasErr(errs []FieldError, path string) bool {
	for _, e := range errs {
		if e.Path == path {
			return true
		}
	}
	return false
}

func TestValidateOK(t *testing.T) {
	if errs := Validate(valid(), []string{"tr", "en"}, longest, false); len(errs) != 0 {
		t.Fatalf("want valid, got %v", errs)
	}
}

func TestSMSLengthAfterExpansion(t *testing.T) {
	// {{first_name}} is 14 runes; longest first_name is 12, so expansion removes 2.
	c := valid()
	v := c["tr"]
	v.SMS.Body = "{{first_name}}" + strings.Repeat("ş", 148) // 162 runes → 160 after expansion
	c["tr"] = v
	if errs := Validate(c, []string{"tr", "en"}, longest, false); hasErr(errs, "tr.sms.body") {
		t.Fatalf("160 after expansion must pass: %v", errs)
	}
	v.SMS.Body = "{{first_name}}" + strings.Repeat("ş", 149) // 163 → 161
	c["tr"] = v
	if errs := Validate(c, []string{"tr", "en"}, longest, false); !hasErr(errs, "tr.sms.body") {
		t.Fatal("161 after expansion must fail")
	}
}

func TestSubjectLength(t *testing.T) {
	c := valid()
	v := c["en"]
	v.Email.Subject = "{{first_name}}" + strings.Repeat("a", 69) // 83 → 81
	c["en"] = v
	if errs := Validate(c, []string{"tr", "en"}, longest, false); !hasErr(errs, "en.email.subject") {
		t.Fatal("subject of 81 after expansion must fail")
	}
}

func TestPlaceholders(t *testing.T) {
	for _, bad := range []string{"Hi {{ first_name }}", "Hi {{first_name}", "Hi {{last_name}}", "Hi {first_name}}", "{{}}"} {
		c := valid()
		v := c["en"]
		v.SMS.Body = bad
		c["en"] = v
		if errs := Validate(c, []string{"tr", "en"}, longest, false); !hasErr(errs, "en.sms.body") {
			t.Errorf("%q must be rejected", bad)
		}
	}
	names, malformed := Placeholders("Hi {{first_name}} from {{city}}")
	if malformed || len(names) != 2 || names[0] != "first_name" || names[1] != "city" {
		t.Fatalf("Placeholders = %v, %v", names, malformed)
	}
}

func TestLanguagesMustMatchAudience(t *testing.T) {
	c := valid()
	delete(c, "en")
	if errs := Validate(c, []string{"tr", "en"}, longest, false); !hasErr(errs, "en") {
		t.Fatal("missing en must fail")
	}
	if errs := Validate(valid(), []string{"tr"}, longest, false); !hasErr(errs, "en") {
		t.Fatal("extra en must fail")
	}
}

func TestEmailBodySafety(t *testing.T) {
	for _, body := range []string{"<script>alert(1)</script>", "<iframe src=x>", "click javascript:alert(1)"} {
		c := valid()
		v := c["en"]
		v.Email.Body = body
		c["en"] = v
		if errs := Validate(c, []string{"tr", "en"}, longest, true); !hasErr(errs, "en.email.body") {
			t.Errorf("%q must be rejected", body)
		}
	}
	c := valid()
	v := c["en"]
	v.Email.Body = "See https://shop.example.com"
	c["en"] = v
	if errs := Validate(c, []string{"tr", "en"}, longest, false); !hasErr(errs, "en.email.body") {
		t.Error("link without allowLinks must fail")
	}
	if errs := Validate(c, []string{"tr", "en"}, longest, true); hasErr(errs, "en.email.body") {
		t.Error("link with allowLinks must pass")
	}
}

func TestEmptyFields(t *testing.T) {
	c := valid()
	v := c["tr"]
	v.SMS.Body = "  "
	c["tr"] = v
	if errs := Validate(c, []string{"tr", "en"}, longest, false); !hasErr(errs, "tr.sms.body") {
		t.Fatal("blank sms must fail")
	}
}

func TestRender(t *testing.T) {
	got := Render("Merhaba {{first_name}}, {{city}}!", map[string]string{"first_name": "Şule", "city": "İzmir"})
	if got != "Merhaba Şule, İzmir!" {
		t.Fatalf("Render = %q", got)
	}
}
