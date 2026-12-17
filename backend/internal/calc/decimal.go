package calc

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/cockroachdb/apd/v3"
)

// Numeric limits, matching IEEE 754 decimal128.
const (
	precision   = 34    // significant digits kept in results
	maxExponent = 6144  // largest adjusted exponent of a result
	minExponent = -6143 // smallest adjusted exponent of a result

	// maxInputLen bounds the text Parse accepts, so a request cannot make
	// the service do work proportional to an arbitrarily long number.
	maxInputLen = 100
)

// numberSyntax is the plain or scientific notation Parse accepts, with the
// coefficient captured. It is only consulted when apd rejects the text, to
// tell a malformed number from a well-formed one whose exponent does not
// fit apd's int32 exponent.
var numberSyntax = regexp.MustCompile(`^([+-]?(?:[0-9]+\.?[0-9]*|\.[0-9]+))(?:[eE][+-]?[0-9]+)?$`)

// Parse converts s, in plain or scientific notation, to a decimal.
// Surrounding whitespace is ignored. The value is kept exactly as written;
// rounding happens only in operations.
func Parse(s string) (*apd.Decimal, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, fmt.Errorf("%w: empty input", ErrInvalidNumber)
	}
	if len(s) > maxInputLen {
		return nil, fmt.Errorf("%w: longer than %d characters", ErrInvalidNumber, maxInputLen)
	}

	d, _, err := apd.NewFromString(s)
	if err != nil {
		m := numberSyntax.FindStringSubmatch(s)
		switch {
		case m == nil:
			return nil, fmt.Errorf("%w: %q", ErrInvalidNumber, s)
		case strings.Trim(m[1], "+-0.") == "":
			// Zero, whatever its exponent, as below.
			return new(apd.Decimal), nil
		default:
			// Well-formed, but the exponent is beyond int32, far outside
			// the range anyway.
			return nil, fmt.Errorf("%w: %q", ErrOutOfRange, s)
		}
	}
	if d.Form != apd.Finite {
		return nil, fmt.Errorf("%w: %q is not finite", ErrInvalidNumber, s)
	}
	if d.IsZero() {
		// Drop the sign and exponent of zero ("-0", "0e99"): they carry no
		// meaning for a calculator.
		return new(apd.Decimal), nil
	}
	if adj := adjustedExponent(d); adj > maxExponent || adj < minExponent {
		return nil, fmt.Errorf("%w: %q", ErrOutOfRange, s)
	}
	return d, nil
}

// Format renders a finite decimal for display: trailing zeros are removed,
// zero has no sign, and scientific notation is used only when the plain form
// would need leading zeros past the sixth decimal place or more integer
// digits than the precision.
func Format(d *apd.Decimal) string {
	var r apd.Decimal
	r.Reduce(d)
	if r.IsZero() {
		return "0"
	}
	if adj := adjustedExponent(&r); adj < -6 || adj >= precision {
		// 'E', not 'G': 'G' only goes scientific for a positive exponent,
		// so a long integer input (exponent 0) would print in full.
		return r.Text('E')
	}
	return r.Text('f')
}

// adjustedExponent is the exponent of d when written with one digit before
// the decimal point: 1234 → 3, 0.05 → -2.
func adjustedExponent(d *apd.Decimal) int64 {
	return int64(d.Exponent) + d.NumDigits() - 1
}
