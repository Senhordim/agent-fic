package auth

import "testing"

func TestNormalizeEmail(t *testing.T) {
	if got := NormalizeEmail("  Ana@Example.COM "); got != "ana@example.com" {
		t.Errorf("NormalizeEmail = %q, want ana@example.com", got)
	}
}

func TestValidateEmail(t *testing.T) {
	cases := map[string]bool{
		"a@b.co":       true,
		"a@b":          false,
		"a b@c.com":    false,
		"":             false,
		"@b.com":       false,
		"a@.com":       false,
		"a@b.":         false,
		"a@@b.com":     false,
		"a@b@c.com":    false,
		"ana@casa.com": true,
	}
	for in, want := range cases {
		if got := ValidateEmail(in); got != want {
			t.Errorf("ValidateEmail(%q) = %v, want %v", in, got, want)
		}
	}
}
