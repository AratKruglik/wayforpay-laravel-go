package wire

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// String formats v as WayForPay's signatures and forms expect: floats with 14 significant digits.
func String(v any) string {
	switch v := v.(type) {
	case nil:
		return ""
	case bool:
		if v {
			return "1"
		}
		return ""
	case int:
		return strconv.Itoa(v)
	case int64:
		return strconv.FormatInt(v, 10)
	case float64:
		return formatFloat(v, 14, 'E')
	case string:
		return v
	default:
		panic(fmt.Sprintf("wire: unsupported value type %T", v))
	}
}

// Join formats values with String and joins them with sep.
func Join(sep string, values []any) string {
	parts := make([]string, len(values))
	for i, v := range values {
		parts[i] = String(v)
	}
	return strings.Join(parts, sep)
}

// formatFloat formats value like C gcvt. ndigit 0 is dtoa mode 0 (shortest round-trip); otherwise mode 2.
func formatFloat(value float64, ndigit int, exponent byte) string {
	switch {
	case math.IsNaN(value):
		return "NAN"
	case math.IsInf(value, 1):
		return "INF"
	case math.IsInf(value, -1):
		return "-INF"
	}

	abs := math.Abs(value)
	precision := ndigit - 1
	if ndigit == 0 {
		precision = -1
	}
	scientific := strconv.FormatFloat(abs, 'e', precision, 64)
	mantissa, exp, _ := strings.Cut(scientific, "e")
	digits := strings.Replace(mantissa, ".", "", 1)
	if !keepsTrailingZeros(abs, ndigit) {
		for len(digits) > 1 && digits[len(digits)-1] == '0' {
			digits = digits[:len(digits)-1]
		}
	}
	e, _ := strconv.Atoi(exp)
	decpt := e + 1
	if ndigit == 0 {
		ndigit = 17
	}

	var out strings.Builder
	if math.Signbit(value) {
		out.WriteByte('-')
	}
	switch {
	case (decpt >= 0 && decpt > ndigit) || decpt < -3:
		out.WriteString(digits[:1])
		out.WriteByte('.')
		if len(digits) > 1 {
			out.WriteString(digits[1:])
		} else {
			out.WriteByte('0')
		}
		out.WriteByte(exponent)
		if decpt-1 < 0 {
			out.WriteByte('-')
		} else {
			out.WriteByte('+')
		}
		out.WriteString(strconv.Itoa(max(decpt-1, 1-decpt)))
	case decpt < 0:
		out.WriteString("0.")
		out.WriteString(strings.Repeat("0", -decpt))
		out.WriteString(digits)
	case len(digits) <= decpt:
		out.WriteString(digits)
		out.WriteString(strings.Repeat("0", decpt-len(digits)))
	default:
		if decpt == 0 {
			out.WriteByte('0')
		} else {
			out.WriteString(digits[:decpt])
		}
		out.WriteByte('.')
		out.WriteString(digits[decpt:])
	}
	return out.String()
}

// keepsTrailingZeros reproduces a dtoa quirk: 703255551729005.0 formats as 7.0325555172900E+14.
func keepsTrailingZeros(abs float64, ndigit int) bool {
	if ndigit != 14 || abs != math.Trunc(abs) || abs < 1e14 || abs >= 1e15 {
		return false
	}
	integer := uint64(abs)
	return integer%10 == 5 && (integer/10)%2 == 0
}

// Int converts v to an integer, taking a string's leading numeric prefix.
func Int(v any) int64 {
	switch v := v.(type) {
	case nil:
		return 0
	case bool:
		if v {
			return 1
		}
		return 0
	case int:
		return int64(v)
	case int64:
		return v
	case float64:
		return floatToInt(v)
	case string:
		return stringToInt(v)
	case []any:
		return boolInt(len(v) > 0)
	case *Array:
		return boolInt(v.Len() > 0)
	default:
		panic(fmt.Sprintf("wire: unsupported value type %T", v))
	}
}

func boolInt(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

// floatToInt truncates value; out-of-range floats wrap modulo 2^64.
func floatToInt(d float64) int64 {
	const twoPow63, twoPow64 = 9_223_372_036_854_775_808.0, 18_446_744_073_709_551_616.0
	if math.IsNaN(d) || math.IsInf(d, 0) {
		return 0
	}
	if d >= -twoPow63 && d < twoPow63 {
		return int64(d)
	}
	wrapped := math.Mod(d, twoPow64)
	if wrapped < 0 {
		wrapped += twoPow64
	}
	if wrapped >= twoPow63 {
		wrapped -= twoPow64
	}
	return int64(wrapped)
}

var (
	numericPrefix = regexp.MustCompile(`^[ \t\n\r\v\f]*([+-]?(?:[0-9]+(?:\.[0-9]*)?|\.[0-9]+)(?:[eE][+-]?[0-9]+)?)`)
	numericString = regexp.MustCompile(`^[ \t\n\r\v\f]*[+-]?(?:[0-9]+(?:\.[0-9]*)?|\.[0-9]+)(?:[eE][+-]?[0-9]+)?[ \t\n\r\v\f]*$`)
)

// stringToInt takes the leading numeric prefix and saturates on overflow.
func stringToInt(s string) int64 {
	m := numericPrefix.FindStringSubmatch(s)
	if m == nil {
		return 0
	}
	if n, err := strconv.ParseInt(m[1], 10, 64); err == nil {
		return n
	}
	f, _ := strconv.ParseFloat(m[1], 64)
	switch {
	case math.IsNaN(f):
		return 0
	case f >= math.MaxInt64:
		return math.MaxInt64
	case f <= math.MinInt64:
		return math.MinInt64
	}
	return int64(f)
}

// IsNumeric reports whether v is a number or a numeric string, with optional surrounding whitespace.
func IsNumeric(v any) bool {
	switch v := v.(type) {
	case int, int64, float64:
		return true
	case string:
		return numericString.MatchString(v)
	default:
		return false
	}
}
