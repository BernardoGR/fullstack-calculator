// Package calc implements the calculator's arithmetic on arbitrary-precision
// decimals. It has no knowledge of HTTP or JSON.
//
// # Numeric model
//
// Numbers are [apd.Decimal] values, never float64, so decimal inputs are
// represented exactly: 0.1 + 0.2 is 0.3. Results are rounded only when they
// cannot be represented exactly (1/3, √2), to 34 significant digits using
// round-half-even ("banker's rounding"), the same parameters as IEEE 754
// decimal128. Results whose magnitude falls outside the decimal128 exponent
// range are reported as [ErrOutOfRange]; NaN and Infinity are never returned.
//
// # Input and output
//
// [Parse] is the only way text becomes a number. It accepts plain and
// scientific notation ("-12.5", "1e3") and rejects anything that is empty,
// longer than 100 characters, not a number, or not finite. [Format] renders a
// result without trailing zeros, switching to scientific notation only for
// very large or very small magnitudes.
//
// # Operations
//
// Each operation is a [Calculator] method and also has an [Op] name, so
// callers that receive the operation as data can use [Calculator.Eval];
// [Operations] lists them all with their arity:
//
//	add      a + b
//	sub      a - b
//	mul      a × b
//	div      a ÷ b; a zero divisor is ErrDivisionByZero
//	pow      a ^ b; b must be a whole number in [-1000, 1000]; 0^0 = 1
//	percent  b percent of a, i.e. a × b ÷ 100: percent(200, 10) = 20
//	sqrt     √a; a negative a is ErrNegativeSqrt
package calc
