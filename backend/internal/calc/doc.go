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
package calc
