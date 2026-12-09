package wire

import (
	"math"
	"testing"
)

func fixtureRows(t *testing.T, v any) []*Array {
	t.Helper()
	list, ok := v.([]any)
	if !ok || len(list) == 0 {
		t.Fatalf("fixture rows: %#v", v)
	}
	rows := make([]*Array, len(list))
	for i, r := range list {
		rows[i] = r.(*Array)
	}
	return rows
}

func field(row *Array, key string) any {
	v, _ := row.Get(key)
	return v
}

func TestJSONDecodeMatchFixtures(t *testing.T) {
	for _, row := range fixtureRows(t, decodeOrdered(t, readFixture(t, "json_strings.json"))) {
		raw := field(row, "json").(string)
		v, ok := JSONDecode([]byte(raw))
		if !ok {
			t.Fatalf("JSONDecode(%s) failed", raw)
		}
		if got, want := String(v), field(row, "string").(string); got != want {
			t.Errorf("String(JSONDecode(%s)) = %q, want %q", raw, got, want)
		}
	}
}

func TestJSONDecode(t *testing.T) {
	v, ok := JSONDecode([]byte(`{"b":1,"a":1.0,"b":"x","l":[true,null,-0]}`))
	if !ok {
		t.Fatal("valid JSON rejected")
	}
	if got := string(JSONEncode(v)); got != `{"b":"x","a":1,"l":[true,null,0]}` {
		t.Errorf("round trip = %s", got)
	}
	a := v.(*Array)
	if _, isFloat := field(a, "a").(float64); !isFloat {
		t.Errorf("1.0 decoded as %T, want float64", field(a, "a"))
	}
	for _, bad := range []string{``, `{`, `{} x`, `[1,]`, "\"\xff\"", `nul`} {
		if _, ok := JSONDecode([]byte(bad)); ok {
			t.Errorf("JSONDecode(%q) accepted", bad)
		}
	}
}

func TestJSONDecodeDepth(t *testing.T) {
	cases := map[string]bool{"json_depth_512.json": true, "json_depth_513.json": false}
	for name, want := range cases {
		fixture := decodeOrdered(t, readFixture(t, "webhook/"+name)).(*Array)
		body := field(fixture, "raw_body").(string)
		if _, ok := JSONDecode([]byte(body)); ok != want {
			t.Errorf("%s: ok = %v, want %v", name, ok, want)
		}
	}
}

func TestIntConversion(t *testing.T) {
	cases := []struct {
		in   any
		want int64
	}{
		{int64(1101), 1101},
		{int64(-5), -5},
		{1101.9, 1101},
		{-1.9, -1},
		{1e19, -8_446_744_073_709_551_616},
		{18_446_744_073_709_551_615.0, 0},
		{math.NaN(), 0},
		{"1101", 1101},
		{" \t1101abc", 1101},
		{"+7", 7},
		{"-7.9", -7},
		{"1e3", 1000},
		{".5", 0},
		{"abc", 0},
		{"", 0},
		{"9999999999999999999", math.MaxInt64},
		{"-9999999999999999999", math.MinInt64},
		{true, 1},
		{false, 0},
		{nil, 0},
		{[]any{}, 0},
		{[]any{int64(0)}, 1},
		{&Array{}, 0},
	}
	for _, tc := range cases {
		if got := Int(tc.in); got != tc.want {
			t.Errorf("Int(%#v) = %d, want %d", tc.in, got, tc.want)
		}
	}
}

func TestIsNumeric(t *testing.T) {
	cases := map[string]bool{"1": true, " 1.5 ": true, "1e3": true, ".5": true, "-0": true, "abc": false, "": false, "1x": false, "0x1A": false, ".": false}
	for in, want := range cases {
		if got := IsNumeric(in); got != want {
			t.Errorf("IsNumeric(%q) = %v, want %v", in, got, want)
		}
	}
	if !IsNumeric(int64(1)) || !IsNumeric(1.5) || IsNumeric(nil) || IsNumeric(true) {
		t.Error("IsNumeric on non-strings")
	}
}
