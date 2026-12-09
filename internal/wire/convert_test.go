package wire

import (
	"testing"
)

type stringRow struct {
	input      any
	want       any // nil: the value has no string form
	jsonEncode string
}

func stringRows(t *testing.T) []stringRow {
	t.Helper()
	rows := decodeOrdered(t, readFixture(t, "strings.json")).([]any)
	out := make([]stringRow, 0, len(rows))
	for _, r := range rows {
		row := r.(*Array)
		input, _ := row.Get("input")
		s, _ := row.Get("string")
		j, _ := row.Get("json")
		out = append(out, stringRow{input, s, j.(string)})
	}
	if len(out) == 0 {
		t.Fatal("empty fixture")
	}
	return out
}

func TestStringMatchFixtures(t *testing.T) {
	for _, row := range stringRows(t) {
		if row.want == nil {
			assertPanics(t, func() { String(row.input) })
			continue
		}
		if got := String(row.input); got != row.want {
			t.Errorf("String(%#v) = %q, want %q", row.input, got, row.want)
		}
	}
}

func assertPanics(t *testing.T, f func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Error("did not panic")
		}
	}()
	f()
}

func TestJoin(t *testing.T) {
	got := Join(";", []any{"a", int64(1), 1.5, true, false, nil})
	if want := "a;1;1.5;1;;"; got != want {
		t.Errorf("Join = %q, want %q", got, want)
	}
}

func TestArrayMergeAndUnion(t *testing.T) {
	a := &Array{}
	a.Set("b", 1)
	a.Set("a", 2)
	a.Set("b", 3)
	assertKeys(t, a, "b", "a")
	if v, _ := a.Get("b"); v != 3 {
		t.Errorf("b = %v, want 3", v)
	}

	other := &Array{}
	other.Set("a", 20)
	other.Set("c", 30)

	union := &Array{}
	union.Merge(a)
	union.Union(other)
	assertKeys(t, union, "b", "a", "c")
	if v, _ := union.Get("a"); v != 2 {
		t.Errorf("union kept a = %v, want 2", v)
	}

	merged := &Array{}
	merged.Merge(a)
	merged.Merge(other)
	assertKeys(t, merged, "b", "a", "c")
	if v, _ := merged.Get("a"); v != 20 {
		t.Errorf("merge a = %v, want 20", v)
	}
	if m := merged.Map(); len(m) != 3 || m["c"] != 30 {
		t.Errorf("Map() = %v", m)
	}
}

func assertKeys(t *testing.T, a *Array, want ...string) {
	t.Helper()
	got := a.Keys()
	if len(got) != len(want) {
		t.Fatalf("keys = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("keys = %v, want %v", got, want)
		}
	}
}
