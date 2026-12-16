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
)
