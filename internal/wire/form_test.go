package wire

import (
	"strconv"
	"testing"
	"time"
)

// forceObject mirrors JSON_FORCE_OBJECT, with which the fixtures were recorded.
func forceObject(v any) any {
	switch v := v.(type) {
	case []any:
		a := &Array{}
		for i, item := range v {
			a.Set(strconv.Itoa(i), forceObject(item))
		}
		return a
	case *Array:
		a := &Array{}
		for _, key := range v.Keys() {
			item, _ := v.Get(key)
			a.Set(key, forceObject(item))
		}
		return a
	default:
		return v
	}
}

func assertParseStr(t *testing.T, row *Array, maxVars int) {
	t.Helper()
	input := field(row, "input").(string)
	want := string(JSONEncode(forceObject(decodeOrdered(t, []byte(field(row, "result").(string))))))
	if got := string(JSONEncode(forceObject(ParseQuery([]byte(input), maxVars)))); got != want {
		t.Errorf("ParseQuery(%.60q) = %s, want %s", input, got, want)
	}
}

func TestParseQueryMatchFixtures(t *testing.T) {
	for _, row := range fixtureRows(t, decodeOrdered(t, readFixture(t, "parse_query.json"))) {
		assertParseStr(t, row, 1000)
	}
	limits := decodeOrdered(t, readFixture(t, "parse_query_limits.json")).(*Array)
	maxVars := int(field(limits, "max_input_vars").(int64))
	for _, row := range fixtureRows(t, field(limits, "rows")) {
		assertParseStr(t, row, maxVars)
	}
}

func TestParseQueryTurnsIndexedNamesIntoLists(t *testing.T) {
	got := string(JSONEncode(ParseQuery([]byte("a[]=1&a[]=2&b[x][]=3&c[0]=4&c[2]=5"), 1000)))
	if want := `{"a":["1","2"],"b":{"x":["3"]},"c":{"0":"4","2":"5"}}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestParseQueryStopsAtMaxVarsInLinearTime(t *testing.T) {
	input := []byte{}
	for range 100_000 {
		input = append(input, "a[]=1&"...)
	}
	started := time.Now()

	limited, _ := ParseQuery(input, 1000).Get("a")
	all, _ := ParseQuery(input, 1<<31).Get("a")

	if n := len(limited.([]any)); n != 1000 {
		t.Errorf("limited len = %d", n)
	}
	if n := len(all.([]any)); n != 100_000 {
		t.Errorf("all len = %d", n)
	}
	if elapsed := time.Since(started); elapsed > 2*time.Second {
		t.Errorf("took %v", elapsed)
	}
}

func TestParseMultipartFollowsQueryNamingRules(t *testing.T) {
	body := []byte("preamble\r\n--XyZ\r\nContent-Disposition: form-data; name=\"a.b\"\r\n\r\n  one  \r\n" +
		"--XyZ\r\nContent-Disposition: form-data; name=\"file\"; filename=\"x.txt\"\r\nContent-Type: text/plain\r\n\r\nskip\r\n" +
		"--XyZ\r\ncontent-disposition: form-data; name=list[]\r\n\r\n\r\n" +
		"--XyZ\r\nContent-Disposition: form-data; name=\"list[]\"\r\n\r\nline\r\nbreak\r\n--XyZ--\r\n")

	got := string(JSONEncode(ParseMultipart(body, `multipart/form-data; boundary="XyZ"`, 1000)))

	if want := `{"a_b":"  one  ","list":["","line\r\nbreak"]}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
	if n := ParseMultipart(body, "multipart/form-data; boundary=XyZ", 1).Len(); n != 1 {
		t.Errorf("maxVars 1 gave %d fields", n)
	}
	if n := ParseMultipart(body, "multipart/form-data", 1000).Len(); n != 0 {
		t.Errorf("no boundary gave %d fields", n)
	}
}
