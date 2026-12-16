package calc

import "errors"

// Sentinel errors returned by this package. Callers match them with
// errors.Is; returned errors may wrap them with extra detail.
var (
	// ErrInvalidNumber means an input is not a finite decimal number.
	ErrInvalidNumber = errors.New("invalid number")
	// ErrOutOfRange means an input or result is too large or too small in
	// magnitude to be represented.
	ErrOutOfRange = errors.New("number out of range")
	// ErrDivisionByZero means a divisor was zero.
	ErrDivisionByZero = errors.New("division by zero")
	// ErrNegativeSqrt means a square root of a negative number was requested.
	ErrNegativeSqrt = errors.New("square root of a negative number")
	// ErrNonIntegerExponent means a power's exponent has a fractional part.
	ErrNonIntegerExponent = errors.New("exponent must be a whole number")
	// ErrExponentOutOfRange means a power's exponent is outside
	// [-1000, 1000].
	ErrExponentOutOfRange = errors.New("exponent out of range")
	// ErrUnknownOp means an operation name is not one of the Op constants.
	ErrUnknownOp = errors.New("unknown operation")
	// ErrArity means an operation got the wrong number of operands.
	ErrArity = errors.New("wrong number of operands")
)
