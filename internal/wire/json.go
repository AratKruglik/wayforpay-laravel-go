package wire

import (
	"bytes"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode/utf16"
)

// JSONEncode encodes v as WayForPay receives it: "/" and non-ASCII escaped, floats in shortest form.
func JSONEncode(v any) []byte {
	return appendJSON(nil, v)
}

func appendJSON(out []byte, v any) []byte {
	switch v := v.(type) {
	case nil:
		return append(out, "null"...)
	case bool:
		return strconv.AppendBool(out, v)
	case int:
		return strconv.AppendInt(out, int64(v), 10)
	case int64:
		return strconv.AppendInt(out, v, 10)
	case float64:
		return append(out, formatFloat(v, 0, 'e')...)
	case string:
		return appendJSONString(out, v)
	case []any:
		out = append(out, '[')
		for i, item := range v {
			if i > 0 {
				out = append(out, ',')
			}
			out = appendJSON(out, item)
		}
		return append(out, ']')
	case *Array:
		if v.Len() == 0 {
			return append(out, "[]"...)
		}
		out = append(out, '{')
		for i, key := range v.keys {
			if i > 0 {
				out = append(out, ',')
			}
			out = appendJSONString(out, key)
			out = append(out, ':')
			out = appendJSON(out, v.values[key])
		}
		return append(out, '}')
	default:
		panic(fmt.Sprintf("wire: unsupported value type %T", v))
	}
}

func appendJSONString(out []byte, s string) []byte {
	out = append(out, '"')
	for _, r := range s {
		switch {
		case r == '"':
			out = append(out, `\"`...)
		case r == '\\':
			out = append(out, `\\`...)
		case r == '/':
			out = append(out, `\/`...)
		case r == '\b':
			out = append(out, `\b`...)
		case r == '\f':
			out = append(out, `\f`...)
		case r == '\n':
			out = append(out, `\n`...)
		case r == '\r':
			out = append(out, `\r`...)
		case r == '\t':
			out = append(out, `\t`...)
		case r < 0x20 || r > 0x7f:
			if hi, lo := utf16.EncodeRune(r); hi != '�' {
				out = fmt.Appendf(out, `\u%04x\u%04x`, hi, lo)
			} else {
				out = fmt.Appendf(out, `\u%04x`, r)
			}
		default:
			out = append(out, byte(r))
		}
	}
	return append(out, '"')
}

// maxJSONNesting is the deepest nesting a depth limit of 512 accepts.
const maxJSONNesting = 511

// JSONDecode decodes b with at most 512 levels of nesting: objects become *Array, lists []any, and a literal without
// '.', 'e' or 'E' that fits int64 becomes int64; every other number is float64. ok is false for invalid JSON.
func JSONDecode(b []byte) (v any, ok bool) {
	dec := jsontext.NewDecoder(bytes.NewReader(b), jsontext.AllowDuplicateNames(true))
	v, err := decodeJSONValue(dec, 0)
	if err != nil {
		return nil, false
	}
	if _, err := dec.ReadToken(); err != io.EOF {
		return nil, false
	}
	return v, true
}

var errTooDeep = errors.New("wire: json nesting exceeds depth 512")

func decodeJSONValue(dec *jsontext.Decoder, depth int) (any, error) {
	tok, err := dec.ReadToken()
	if err != nil {
		return nil, err
	}
	switch tok.Kind() {
	case 'n':
		return nil, nil
	case 'f', 't':
		return tok.Bool(), nil
	case '"':
		return tok.String(), nil
	case '0':
		literal := tok.String()
		if !strings.ContainsAny(literal, ".eE") {
			if n, err := strconv.ParseInt(literal, 10, 64); err == nil {
				return n, nil
			}
		}
		f, _ := strconv.ParseFloat(literal, 64)
		return f, nil
	case '[':
		if depth == maxJSONNesting {
			return nil, errTooDeep
		}
		list := []any{}
		for dec.PeekKind() != ']' {
			item, err := decodeJSONValue(dec, depth+1)
			if err != nil {
				return nil, err
			}
			list = append(list, item)
		}
		_, err := dec.ReadToken()
		return list, err
	case '{':
		if depth == maxJSONNesting {
			return nil, errTooDeep
		}
		obj := &Array{}
		for dec.PeekKind() != '}' {
			key, err := dec.ReadToken()
			if err != nil {
				return nil, err
			}
			name := key.String()
			item, err := decodeJSONValue(dec, depth+1)
			if err != nil {
				return nil, err
			}
			obj.Set(name, item)
		}
		_, err := dec.ReadToken()
		return obj, err
	default:
		return nil, fmt.Errorf("wire: unexpected json token %v", tok.Kind())
	}
}
