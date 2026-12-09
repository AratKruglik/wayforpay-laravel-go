package wire

import (
	"bytes"
	"math"
	"strconv"
	"strings"
)

// maxInputNestingLevel caps how deeply bracketed field names may nest.
const maxInputNestingLevel = 64

// ParseQuery decodes an application/x-www-form-urlencoded body, with bracketed names building nested arrays, stopping after maxVars pairs.
// The top level is always an *Array; nested lists become []any.
func ParseQuery(body []byte, maxVars int) *Array {
	result := newFormArray()
	for pair := range bytes.SplitSeq(body, []byte("&")) {
		if len(pair) == 0 {
			continue
		}
		if maxVars <= 0 {
			break
		}
		maxVars--
		name, value, _ := bytes.Cut(pair, []byte("="))
		result.register(urlDecode(name), urlDecode(value))
	}
	return result.toArray()
}

// ParseMultipart returns the text fields of a multipart/form-data body with ParseQuery's naming rules; file parts are skipped.
func ParseMultipart(body []byte, contentType string, maxVars int) *Array {
	result := newFormArray()
	boundary, ok := multipartBoundary(contentType)
	if !ok {
		return result.toArray()
	}
	delimiter := []byte("--" + boundary)
	rest := body
	if at := bytes.Index(body, delimiter); at >= 0 {
		rest = body[at+len(delimiter):]
	}
	partEnd := []byte("\r\n--" + boundary)
	for !bytes.HasPrefix(rest, []byte("--")) && maxVars > 0 {
		part, ok := bytes.CutPrefix(rest, []byte("\r\n"))
		if !ok {
			break
		}
		end := bytes.Index(part, partEnd)
		if end < 0 {
			break
		}
		headers, value, ok := bytes.Cut(part[:end], []byte("\r\n\r\n"))
		if !ok {
			break
		}
		if name, ok := formDataName(string(headers)); ok {
			maxVars--
			result.register(name, string(value))
		}
		rest = part[end+len(partEnd):]
	}
	return result.toArray()
}

func multipartBoundary(contentType string) (string, bool) {
	at := strings.Index(contentType, "boundary")
	if at < 0 {
		return "", false
	}
	_, value, ok := strings.Cut(contentType[at:], "=")
	if !ok {
		return "", false
	}
	var boundary string
	if quoted, isQuoted := strings.CutPrefix(value, `"`); isQuoted {
		end := strings.IndexByte(quoted, '"')
		if end < 0 {
			return "", false
		}
		boundary = quoted[:end]
	} else {
		boundary, _, _ = strings.Cut(value, ",")
		boundary, _, _ = strings.Cut(boundary, ";")
	}
	// shortcut: boundaries over RFC 2046's 70 bytes are refused so the byte search stays linear.
	return boundary, boundary != "" && len(boundary) <= 70
}

func formDataName(headers string) (string, bool) {
	var disposition string
	found := false
	for line := range strings.SplitSeq(headers, "\r\n") {
		name, value, ok := strings.Cut(line, ":")
		if ok && strings.EqualFold(strings.TrimSpace(name), "content-disposition") {
			disposition, found = value, true
			break
		}
	}
	if !found {
		return "", false
	}
	name, hasName := "", false
	for param := range strings.SplitSeq(disposition, ";") {
		key, value, ok := strings.Cut(strings.TrimSpace(param), "=")
		if !ok {
			continue
		}
		value = strings.TrimSpace(value)
		if len(value) >= 2 && value[0] == '"' && value[len(value)-1] == '"' {
			value = value[1 : len(value)-1]
		}
		switch strings.ToLower(strings.TrimSpace(key)) {
		case "filename":
			return "", false
		case "name":
			name, hasName = value, true
		}
	}
	return name, hasName
}

func urlDecode(in []byte) string {
	out := make([]byte, 0, len(in))
	for i := 0; i < len(in); i++ {
		switch c := in[i]; {
		case c == '+':
			out = append(out, ' ')
		case c == '%' && i+2 < len(in) && isHex(in[i+1]) && isHex(in[i+2]):
			out = append(out, unhex(in[i+1])<<4|unhex(in[i+2]))
			i += 2
		default:
			out = append(out, c)
		}
	}
	return string(out)
}

func isHex(c byte) bool {
	return '0' <= c && c <= '9' || 'a' <= c && c <= 'f' || 'A' <= c && c <= 'F'
}

func unhex(c byte) byte {
	switch {
	case c <= '9':
		return c - '0'
	case c <= 'F':
		return c - 'A' + 10
	default:
		return c - 'a' + 10
	}
}

// formArray is an Array that tracks the next [] index.
type formArray struct {
	positions map[string]int
	keys      []string
	values    []any // string or *formArray
	nextIndex int64
	full      bool // the index passed math.MaxInt64, so [] appends are refused
}

// formIndex is one [...] segment; auto marks [].
type formIndex struct {
	key  string
	auto bool
}

func newFormArray() *formArray {
	return &formArray{positions: map[string]int{}}
}

func (a *formArray) register(name, value string) {
	name = strings.TrimLeft(name, " ")
	base, rest, hasRest := name, "", false
	if at := strings.IndexByte(name, '['); at >= 0 {
		base, rest, hasRest = name[:at], name[at:], true
	}
	base = strings.NewReplacer(" ", "_", ".", "_").Replace(base)
	var indices []formIndex

	for hasRest {
		if len(indices) == maxInputNestingLevel {
			return
		}
		inner := rest[1:]
		trimmed := strings.TrimPrefix(inner, " ")
		var after string
		if strings.HasPrefix(trimmed, "]") {
			indices = append(indices, formIndex{auto: true})
			after = trimmed[1:]
		} else if end := strings.IndexByte(inner, ']'); end >= 0 {
			indices = append(indices, formIndex{key: inner[:end]})
			after = inner[end+1:]
		} else {
			if len(indices) == 0 {
				base += "_" + strings.NewReplacer(" ", "_", ".", "_", "[", "_").Replace(inner)
			}
			break
		}
		rest, hasRest = after, strings.HasPrefix(after, "[")
	}

	if base == "" {
		return
	}
	a.insert(formIndex{key: base}, indices, value)
}

func (a *formArray) insert(index formIndex, rest []formIndex, value string) {
	position, ok := a.slot(index)
	if !ok {
		return
	}
	if len(rest) == 0 {
		a.values[position] = value
		return
	}
	child, isArray := a.values[position].(*formArray)
	if !isArray {
		child = newFormArray()
		a.values[position] = child
	}
	child.insert(rest[0], rest[1:], value)
}

func (a *formArray) slot(index formIndex) (int, bool) {
	key := index.key
	if index.auto {
		if a.full {
			return 0, false
		}
		key = strconv.FormatInt(a.nextIndex, 10)
	}
	if IsIntegerKey(key) && !a.full {
		if n, _ := strconv.ParseInt(key, 10, 64); n >= a.nextIndex {
			if n == math.MaxInt64 {
				a.full = true
			} else {
				a.nextIndex = n + 1
			}
		}
	}
	if position, ok := a.positions[key]; ok {
		return position, true
	}
	a.positions[key] = len(a.keys)
	a.keys = append(a.keys, key)
	a.values = append(a.values, "")
	return len(a.keys) - 1, true
}

func (a *formArray) toArray() *Array {
	out := &Array{}
	for i, key := range a.keys {
		out.Set(key, formValue(a.values[i]))
	}
	return out
}

func formValue(v any) any {
	child, ok := v.(*formArray)
	if !ok {
		return v
	}
	isList := len(child.keys) > 0
	for i, key := range child.keys {
		if key != strconv.Itoa(i) {
			isList = false
			break
		}
	}
	if !isList {
		return child.toArray()
	}
	list := make([]any, len(child.values))
	for i, item := range child.values {
		list[i] = formValue(item)
	}
	return list
}

// IsIntegerKey reports whether key is a canonical decimal integer within int64.
func IsIntegerKey(key string) bool {
	digits := strings.TrimPrefix(key, "-")
	if digits == "" || (digits[0] == '0' && key != "0") {
		return false
	}
	for i := range len(digits) {
		if digits[i] < '0' || digits[i] > '9' {
			return false
		}
	}
	_, err := strconv.ParseInt(key, 10, 64)
	return err == nil
}
