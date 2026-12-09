package wire

import (
	"bytes"
	"regexp"
	"strings"
)

// URLScheme returns the scheme of s; ok is false when it has none or s does not parse.
func URLScheme(s string) (scheme string, ok bool) {
	url, ok := parseURL([]byte(s))
	if !ok || url.scheme == nil {
		return "", false
	}
	return string(url.scheme), true
}

// ValidateURL reports whether s is an absolute URL with a scheme and a valid host.
func ValidateURL(s string) bool {
	const allowed = "$-_.+!*'(),{}|\\^~[]`<>#%\";/?:@&="
	b := []byte(s)
	// only URL-safe bytes may appear; any other byte fails validation.
	for _, c := range b {
		if !isAlnum(c) && strings.IndexByte(allowed, c) < 0 {
			return false
		}
	}
	url, ok := parseURL(b)
	if !ok || url.scheme == nil {
		return false
	}
	if bytes.EqualFold(url.scheme, []byte("http")) || bytes.EqualFold(url.scheme, []byte("https")) {
		if url.host == nil || (!isValidIPv6Hostname(url.host) && !validateHostname(url.host)) {
			return false
		}
	}
	if url.host == nil {
		switch string(url.scheme) {
		case "mailto", "news", "file":
		default:
			return false
		}
	}
	return (url.user == nil || isUserinfoValid(url.user)) && (url.pass == nil || isUserinfoValid(url.pass))
}

func isAlnum(c byte) bool {
	return '0' <= c && c <= '9' || 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z'
}

func isDigit(c byte) bool {
	return '0' <= c && c <= '9'
}

type urlParts struct {
	scheme, user, pass, host []byte
	port                     int64
}

func indexFrom(b []byte, from, to int, c byte) int {
	if i := bytes.IndexByte(b[from:to], c); i >= 0 {
		return from + i
	}
	return -1
}

func lastIndexFrom(b []byte, from, to int, c byte) int {
	if i := bytes.LastIndexByte(b[from:to], c); i >= 0 {
		return from + i
	}
	return -1
}

func firstOf(b []byte, from int, chars string) int {
	end := len(b)
	for i := range len(chars) {
		if at := indexFrom(b, from, len(b), chars[i]); at >= 0 && at < end {
			end = at
		}
	}
	return end
}

func startsWithDoubleSlash(b []byte, s int) bool {
	return s+1 < len(b) && b[s] == '/' && b[s+1] == '/'
}

func countDigits(b []byte, limit int) int {
	n := 0
	for n < len(b) && n < limit && isDigit(b[n]) {
		n++
	}
	return n
}

// strtol reads an optionally signed decimal after leading whitespace; ok is false without digits.
func strtol(buf []byte) (int64, bool) {
	i := 0
	for i < len(buf) && strings.IndexByte(" \t\n\v\f\r", buf[i]) >= 0 {
		i++
	}
	negative := i < len(buf) && buf[i] == '-'
	if i < len(buf) && (buf[i] == '-' || buf[i] == '+') {
		i++
	}
	digits := countDigits(buf[i:], len(buf))
	if digits == 0 {
		return 0, false
	}
	var n int64
	for _, d := range buf[i : i+digits] {
		n = n*10 + int64(d-'0')
	}
	if negative {
		n = -n
	}
	return n, true
}

type urlStep int

const (
	stepPort urlStep = iota
	stepHost
	stepPath
)

// parseURL splits a URL as far as ValidateURL and URLScheme need it.
func parseURL(b []byte) (urlParts, bool) {
	ue := len(b)
	var ret urlParts
	s := 0
	step, portAt := stepPath, 0

	e := indexFrom(b, 0, ue, ':')
	switch {
	case e > s:
		schemeIsValid := true
		for _, c := range b[s:e] {
			if !isAlnum(c) && c != '+' && c != '.' && c != '-' {
				schemeIsValid = false
				break
			}
		}
		switch {
		case !schemeIsValid:
			queryOrFragment := firstOf(b, s, "?#")
			if e+1 < ue && e < queryOrFragment {
				step, portAt = stepPort, e
			} else if startsWithDoubleSlash(b, s) {
				s += 2
				step = stepHost
			}
		case e+1 == ue:
			ret.scheme = b[s:e]
			return ret, true
		case b[e+1] != '/':
			p := e + 1 + countDigits(b[e+1:], ue)
			if (p == ue || b[p] == '/') && p-e < 7 {
				step, portAt = stepPort, e
			} else {
				ret.scheme = b[s:e]
			}
		default:
			ret.scheme = b[s:e]
			if e+2 < ue && b[e+2] == '/' {
				s = e + 3
				if !(bytes.EqualFold(ret.scheme, []byte("file")) && e+3 < ue && b[e+3] == '/') {
					step = stepHost
				}
			}
		}
	case e == s:
		step, portAt = stepPort, e
	case startsWithDoubleSlash(b, s):
		s += 2
		step = stepHost
	}

	switch step {
	case stepPath:
		return ret, true
	case stepPort:
		p := portAt + 1
		pp := p + countDigits(b[p:], 6)
		switch {
		case pp-p > 0 && pp-p < 6 && (pp == ue || b[pp] == '/'):
			port, ok := strtol(b[p:pp])
			if !ok || port < 0 || port > 65535 {
				return urlParts{}, false
			}
			ret.port = port
			if startsWithDoubleSlash(b, s) {
				s += 2
			}
		case p == pp && pp == ue:
			return urlParts{}, false
		case startsWithDoubleSlash(b, s):
			s += 2
		default:
			return ret, true
		}
	}

	e = firstOf(b, s, "/?#")

	if at := lastIndexFrom(b, s, e, '@'); at >= 0 {
		if colon := indexFrom(b, s, at, ':'); colon >= 0 {
			ret.user = b[s:colon]
			ret.pass = b[colon+1 : at]
		} else {
			ret.user = b[s:at]
		}
		s = at + 1
	}

	colon := -1
	if !(s < ue && b[s] == '[' && b[e-1] == ']') {
		colon = lastIndexFrom(b, s, e, ':')
	}

	hostEnd := e
	if colon >= 0 {
		if ret.port == 0 {
			digits := b[colon+1 : e]
			if len(digits) > 5 {
				return urlParts{}, false
			}
			if len(digits) > 0 {
				port, ok := strtol(digits)
				if !ok || port < 0 || port > 65535 {
					return urlParts{}, false
				}
				ret.port = port
			}
		}
		hostEnd = colon
	}

	if hostEnd < s+1 {
		return urlParts{}, false
	}
	ret.host = b[s:hostEnd]
	return ret, true
}

func isUserinfoValid(s []byte) bool {
	const valid = "-._~!$&'()*+,;=:"
	at := func(i int) byte {
		if i < len(s) {
			return s[i]
		}
		return 0
	}
	for i := 0; i < len(s); {
		switch {
		case isAlnum(s[i]) || strings.IndexByte(valid, s[i]) >= 0:
			i++
		case s[i] == '%' && isDigit(at(i+1)) && isHex(at(i+2)):
			i += 3
		default:
			return false
		}
	}
	return true
}

func isValidIPv6Hostname(s []byte) bool {
	return len(s) >= 2 && s[0] == '[' && s[len(s)-1] == ']' && validateIPv6(s[1:len(s)-1])
}

// validateHostname reads bytes past the end as C's NUL terminator.
func validateHostname(domain []byte) bool {
	at := func(i int) byte {
		if i >= 0 && i < len(domain) {
			return domain[i]
		}
		return 0
	}
	e := len(domain)
	if e > 0 && domain[e-1] == '.' {
		e--
	}
	if e > 253 || at(0) == '.' || !isAlnum(at(0)) {
		return false
	}

	labelLen := 1
	for s, c := range domain[:e] {
		if c == '.' {
			if at(s+1) == '.' || !isAlnum(at(s-1)) || !isAlnum(at(s+1)) {
				return false
			}
			labelLen = 1
			continue
		}
		if labelLen > 63 || ((c != '-' || at(s+1) == 0) && !isAlnum(c)) {
			return false
		}
		labelLen++
	}
	return true
}

func validateIPv4(b []byte) bool {
	parts := 0
	for i := 0; i < len(b); {
		if !isDigit(b[i]) {
			return false
		}
		leadingZero := b[i] == '0'
		length, num := 1, int(b[i]-'0')
		i++
		for i < len(b) && isDigit(b[i]) {
			num = num*10 + int(b[i]-'0')
			i++
			length++
			if num > 255 || length > 3 {
				return false
			}
		}
		if leadingZero && (num != 0 || length > 1) {
			return false
		}
		parts++
		if parts == 4 {
			return i == len(b)
		}
		if i >= len(b) || b[i] != '.' {
			return false
		}
		i++
	}
	return false
}

func validateIPv6(b []byte) bool {
	if bytes.IndexByte(b, ':') < 0 {
		return false
	}
	end, blocks := len(b), 0
	if dot := bytes.IndexByte(b, '.'); dot >= 0 {
		ipv4 := dot
		for ipv4 > 0 && b[ipv4-1] != ':' {
			ipv4--
		}
		if !validateIPv4(b[ipv4:]) {
			return false
		}
		end = ipv4
		if end < 2 {
			return false
		}
		if b[ipv4-2] != ':' {
			end--
		}
		blocks = 2
	}

	compressed := false
	for i := 0; i < end; {
		if b[i] == ':' {
			i++
			if i >= end {
				return false
			}
			if b[i] == ':' {
				if compressed {
					return false
				}
				compressed = true
				blocks++
				i++
				if i == end {
					if blocks > 8 {
						return false
					}
					break
				}
			} else if i-1 == 0 {
				return false
			}
		}
		digits := 0
		for i+digits < end && isHex(b[i+digits]) {
			digits++
		}
		i += digits
		if digits < 1 || digits > 4 {
			return false
		}
		blocks++
		if blocks > 8 {
			return false
		}
	}
	return (compressed && blocks <= 8) || blocks == 8
}

const (
	emailAtom   = `[\x21\x23-\x27\x2A\x2B\x2D\x2F-\x39\x3D\x3F\x5E-\x7E]+`
	emailQuoted = `\x22(?:[\x01-\x08\x0B\x0C\x0E-\x1F\x21\x23-\x5B\x5D-\x7F]|(?:\x5C[\x00-\x7F]))*\x22`
	emailIPv4   = `(?:(?:25[0-5])|(?:2[0-4][0-9])|(?:1[0-9]{2})|(?:[1-9]?[0-9]))(?:\.(?:(?:25[0-5])|(?:2[0-4][0-9])|(?:1[0-9]{2})|(?:[1-9]?[0-9]))){3}`
	emailHex    = `[a-f0-9]{1,4}`
)

// pcre anchors a case-insensitive pattern; ValidateEmail only feeds it ASCII, so Unicode case folding cannot widen it.
func pcre(pattern string) *regexp.Regexp {
	return regexp.MustCompile(`(?i)^(?:` + pattern + `)$`)
}

var (
	emailLocal  = pcre(`(?:` + emailAtom + `|` + emailQuoted + `)(?:\.(?:` + emailAtom + `|` + emailQuoted + `))*`)
	emailDomain = pcre(`(?:(?:xn--)?[a-z0-9]+(?:-+[a-z0-9]+)*\.)+(?:(?:[a-z][a-z0-9]*)|(?:(?:xn--)[a-z0-9]+))(?:-+[a-z0-9]+)*`)

	emailIPLiteral = []struct {
		pattern *regexp.Regexp
		check   func([]byte) bool
	}{
		{pcre(`\[IPv6:` + emailHex + `(?::` + emailHex + `){7}\]`), func([]byte) bool { return true }},
		{
			pcre(`\[IPv6:(?:` + emailHex + `(?::` + emailHex + `){0,5})?::(?:` + emailHex + `(?::` + emailHex + `){0,5})?\]`),
			func(d []byte) bool { return hexFollowedBy(d[6:], ":]") < 7 },
		},
		{pcre(`\[IPv6:` + emailHex + `(?::` + emailHex + `){5}:` + emailIPv4 + `\]`), func([]byte) bool { return true }},
		{
			pcre(`\[IPv6:(?:` + emailHex + `(?::` + emailHex + `){0,3})?::(?:` + emailHex + `(?::` + emailHex + `){0,3}:)?` + emailIPv4 + `\]`),
			func(d []byte) bool { return hexFollowedBy(d[6:], ":") < 5 },
		},
		{pcre(`\[` + emailIPv4 + `\]`), func([]byte) bool { return true }},
	}
)

// ValidateEmail reports whether s is an RFC 5321 address of ASCII characters.
// RE2 has no lookaround, so each negative lookahead of the reference pattern is checked in code.
func ValidateEmail(s string) bool {
	b := []byte(s)
	if len(b) > 320 {
		return false
	}
	for _, c := range b {
		if c >= 0x80 {
			return false
		}
	}
	at := bytes.LastIndexByte(b, '@')
	if at < 0 {
		return false
	}
	local, domain := b[:at], b[at+1:]
	if !localPartLookaheadsPass(b) || !emailLocal.Match(local) {
		return false
	}
	if domainNameMatches(domain) {
		return true
	}
	for _, branch := range emailIPLiteral {
		if branch.pattern.Match(domain) && branch.check(domain) {
			return true
		}
	}
	return false
}

func hexFollowedBy(s []byte, followers string) int {
	n := 0
	for i := 0; i+1 < len(s); i++ {
		if isHex(s[i]) && strings.IndexByte(followers, s[i+1]) >= 0 {
			n++
		}
	}
	return n
}

func domainNameMatches(domain []byte) bool {
	for label := range bytes.SplitSeq(domain, []byte(".")) {
		if len(label) >= 64 {
			return false
		}
	}
	return emailDomain.Match(domain)
}

// localPartLookaheadsPass: no 255 local-part units anywhere and no 65 before an @; a unit is "?\\[\x00-\x7E]"? or "?[^\\"]"?.
func localPartLookaheadsPass(b []byte) bool {
	maxUnits := make([]int, len(b)+1)
	for i := range maxUnits {
		maxUnits[i] = -1
	}
	maxUnits[0] = 0
	for i := range len(b) {
		units := maxUnits[i]
		if units < 0 {
			continue
		}
		if units >= 255 || (b[i] == '@' && units >= 65) {
			return false
		}
		for _, start := range []int{i, i + 1} {
			if start > i && b[i] != '"' {
				continue
			}
			var coreEnd int
			switch {
			case start < len(b) && b[start] == '\\' && start+1 < len(b) && b[start+1] <= 0x7e:
				coreEnd = start + 2
			case start < len(b) && b[start] != '\\' && b[start] != '"':
				coreEnd = start + 1
			default:
				continue
			}
			for _, end := range []int{coreEnd, coreEnd + 1} {
				if end > len(b) || (end > coreEnd && b[coreEnd] != '"') {
					continue
				}
				maxUnits[end] = max(maxUnits[end], units+1)
			}
		}
	}
	return maxUnits[len(b)] < 255
}
