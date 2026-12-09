package wire

import "strings"

var htmlReplacer = strings.NewReplacer("&", "&amp;", `"`, "&quot;", "'", "&#039;", "<", "&lt;", ">", "&gt;")

// EscapeHTML escapes &, ", ', < and > for an HTML attribute and replaces invalid UTF-8 with U+FFFD.
func EscapeHTML(s string) string {
	return htmlReplacer.Replace(strings.ToValidUTF8(s, "�"))
}
