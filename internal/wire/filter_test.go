package wire

import "testing"

func TestFiltersMatchFixtures(t *testing.T) {
	fixture := decodeOrdered(t, readFixture(t, "filters.json")).(*Array)
	for _, row := range fixtureRows(t, field(fixture, "url")) {
		input := field(row, "input").(string)
		if got, want := ValidateURL(input), field(row, "valid").(bool); got != want {
			t.Errorf("ValidateURL(%q) = %v, want %v", input, got, want)
		}
	}
	for _, row := range fixtureRows(t, field(fixture, "email")) {
		input := field(row, "input").(string)
		if got, want := ValidateEmail(input), field(row, "valid").(bool); got != want {
			t.Errorf("ValidateEmail(%q) = %v, want %v", input, got, want)
		}
	}
}

func TestURLScheme(t *testing.T) {
	cases := []struct {
		in     string
		scheme string
		ok     bool
	}{
		{"https://example.com/x", "https", true},
		{"javascript:alert(1)", "javascript", true},
		{"//example.com", "", false},
		{"example.com:80", "", false},
		{"http:", "http", true},
	}
	for _, tc := range cases {
		if scheme, ok := URLScheme(tc.in); scheme != tc.scheme || ok != tc.ok {
			t.Errorf("URLScheme(%q) = %q, %v; want %q, %v", tc.in, scheme, ok, tc.scheme, tc.ok)
		}
	}
}
