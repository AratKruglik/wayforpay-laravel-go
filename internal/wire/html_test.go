package wire

import "testing"

func TestEscapeHTMLMatchFixtures(t *testing.T) {
	for _, row := range fixtureRows(t, decodeOrdered(t, readFixture(t, "html.json"))) {
		input := field(row, "input").(string)
		if got, want := EscapeHTML(input), field(row, "escaped").(string); got != want {
			t.Errorf("EscapeHTML(%q) = %q, want %q", input, got, want)
		}
	}
}
