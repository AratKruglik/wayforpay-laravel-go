package wire

import "testing"

func TestJSONEncodeMatchFixtures(t *testing.T) {
	for _, row := range stringRows(t) {
		if got := string(JSONEncode(row.input)); got != row.jsonEncode {
			t.Errorf("JSONEncode(%#v) = %s, want %s", row.input, got, row.jsonEncode)
		}
	}
}

func TestJSONEncode(t *testing.T) {
	ordered := &Array{}
	ordered.Set("b", 1)
	ordered.Set("a", 2)

	cases := []struct {
		name string
		in   any
		want string
	}{
		{"escapes slash and non-ASCII", "Київ/x", `"\u041a\u0438\u0457\u0432\/x"`},
		{"empty array is a list", &Array{}, `[]`},
		{"nil array is a list", (*Array)(nil), `[]`},
		{"keeps key order", ordered, `{"b":1,"a":2}`},
		{"int", 7, `7`},
	}
	for _, tc := range cases {
		if got := string(JSONEncode(tc.in)); got != tc.want {
			t.Errorf("%s: got %s, want %s", tc.name, got, tc.want)
		}
	}
}
