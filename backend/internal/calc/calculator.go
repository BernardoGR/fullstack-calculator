package calc

import (
	"fmt"
	"math"

	"github.com/cockroachdb/apd/v3"
)

// Calculator performs decimal arithmetic with a fixed precision and rounding
// mode. Its configuration never changes after New, so one Calculator can be
// shared by concurrent callers.
//
// Every method requires finite, non-nil operands (as produced by [Parse]) and
// returns either a finite result or an error matching one of the package's
// sentinel errors; NaN and Infinity never escape.
type Calculator struct {
	ctx apd.Context
}

// New returns a Calculator that rounds results to 34 significant digits using
// round-half-even.
func New() *Calculator {
	return &Calculator{
		ctx: apd.Context{
			Precision:   precision,
			MaxExponent: maxExponent,
			MinExponent: minExponent,
			Rounding:    apd.RoundHalfEven,
			// No traps: compute inspects the condition flags of every
			// operation itself, so it can map them to sentinel errors.
			Traps: 0,
		},
	}
}

// Add returns a + b.
func (c *Calculator) Add(a, b *apd.Decimal) (*apd.Decimal, error) {
	return c.compute(func(res *apd.Decimal) (apd.Condition, error) {
		return c.ctx.Add(res, a, b)
	}, a, b)
}

// Sub returns a - b.
func (c *Calculator) Sub(a, b *apd.Decimal) (*apd.Decimal, error) {
	return c.compute(func(res *apd.Decimal) (apd.Condition, error) {
		return c.ctx.Sub(res, a, b)
	}, a, b)
}

// Mul returns a × b.
func (c *Calculator) Mul(a, b *apd.Decimal) (*apd.Decimal, error) {
	return c.compute(func(res *apd.Decimal) (apd.Condition, error) {
		return c.ctx.Mul(res, a, b)
	}, a, b)
}

// Div returns a ÷ b, or ErrDivisionByZero if b is zero (including 0 ÷ 0).
func (c *Calculator) Div(a, b *apd.Decimal) (*apd.Decimal, error) {
	if err := checkOperands(a, b); err != nil {
		return nil, err
	}
	if b.IsZero() {
		return nil, ErrDivisionByZero
	}
	return c.compute(func(res *apd.Decimal) (apd.Condition, error) {
		return c.ctx.Quo(res, a, b)
	}, a, b)
}

// maxPowExponent bounds |n| in Pow, keeping results meaningful and the
// work per request small.
const maxPowExponent = 1000

var maxPowExpValue = apd.New(maxPowExponent, 0)

// Pow returns a raised to the power n. The exponent must be a whole number
// (2.0 counts as one) between -1000 and 1000. 0^0 is 1, and 0 raised to a
// negative power is ErrDivisionByZero.
func (c *Calculator) Pow(a, n *apd.Decimal) (*apd.Decimal, error) {
	if err := checkOperands(a, n); err != nil {
		return nil, err
	}
	if err := checkExponent(n); err != nil {
		return nil, err
	}
	if a.IsZero() {
		// apd follows the decimal spec, where 0^0 is undefined and 0^-n is
		// Infinity without a flag; a calculator needs defined answers.
		switch n.Sign() {
		case 0:
			return apd.New(1, 0), nil
		case -1:
			return nil, ErrDivisionByZero
		}
	}
	return c.compute(func(res *apd.Decimal) (apd.Condition, error) {
		return c.ctx.Pow(res, a, n)
	}, a, n)
}

// checkExponent enforces Pow's rules for the exponent n.
func checkExponent(n *apd.Decimal) error {
	var reduced apd.Decimal
	reduced.Reduce(n)
	if reduced.Exponent < 0 {
		return ErrNonIntegerExponent
	}
	var abs apd.Decimal
	abs.Abs(&reduced)
	if abs.Cmp(maxPowExpValue) > 0 {
		return fmt.Errorf("%w: |%s| > %d", ErrExponentOutOfRange, Format(n), maxPowExponent)
	}
	return nil
}

// Percent returns b percent of a, that is a × b ÷ 100: Percent(200, 10) is
// 20.
func (c *Calculator) Percent(a, b *apd.Decimal) (*apd.Decimal, error) {
	if err := checkOperands(a, b); err != nil {
		return nil, err
	}
	// Dividing by 100 is exact as an exponent shift, so apply it to b and
	// multiply once: the result is rounded once, and only the final value
	// (not an intermediate a × b) has to fit the exponent range.
	if b.Exponent < math.MinInt32+2 {
		// Only reachable with a hand-built decimal; Parse bounds exponents.
		return nil, fmt.Errorf("%w: operand exponent too small", ErrOutOfRange)
	}
	var hundredth apd.Decimal
	hundredth.Set(b)
	hundredth.Exponent -= 2
	return c.compute(func(res *apd.Decimal) (apd.Condition, error) {
		return c.ctx.Mul(res, a, &hundredth)
	}, a, &hundredth)
}

// Sqrt returns the square root of a, or ErrNegativeSqrt if a is negative.
func (c *Calculator) Sqrt(a *apd.Decimal) (*apd.Decimal, error) {
	if err := checkOperands(a); err != nil {
		return nil, err
	}
	if a.Sign() < 0 {
		return nil, ErrNegativeSqrt
	}
	return c.compute(func(res *apd.Decimal) (apd.Condition, error) {
		return c.ctx.Sqrt(res, a)
	}, a)
}

// checkOperands reports ErrInvalidNumber unless every operand is a finite,
// non-nil decimal.
func checkOperands(operands ...*apd.Decimal) error {
	for _, x := range operands {
		if x == nil || x.Form != apd.Finite {
			return fmt.Errorf("%w: operand must be a finite number", ErrInvalidNumber)
		}
	}
	return nil
}

// compute validates the operands, runs op into a fresh result and turns the
// operation's condition flags into errors.
func (c *Calculator) compute(op func(res *apd.Decimal) (apd.Condition, error), operands ...*apd.Decimal) (*apd.Decimal, error) {
	if err := checkOperands(operands...); err != nil {
		return nil, err
	}

	res := new(apd.Decimal)
	cond, err := op(res)
	// Flags first: apd also returns an error, even with no traps, when an
	// intermediate exponent overflows (SystemOverflow, SystemUnderflow),
	// which is an out-of-range result, not a bug.
	if cerr := conditionError(cond); cerr != nil {
		return nil, cerr
	}
	if err != nil {
		return nil, fmt.Errorf("calc: %w", err)
	}
	if res.Form != apd.Finite {
		// Every path to a non-finite result should have raised a flag;
		// reaching this is a bug, not a user error.
		return nil, fmt.Errorf("calc: unexpected non-finite result %s", res)
	}
	return res, nil
}

// conditionError maps apd condition flags to the package's errors. Inexact
// and Rounded are expected (1/3, √2) and are not errors.
func conditionError(cond apd.Condition) error {
	switch {
	case cond.DivisionByZero(), cond.DivisionUndefined():
		return ErrDivisionByZero
	case cond.Overflow(), cond.SystemOverflow():
		return fmt.Errorf("%w: result too large", ErrOutOfRange)
	case cond.Underflow(), cond.Subnormal(), cond.SystemUnderflow():
		return fmt.Errorf("%w: result too small", ErrOutOfRange)
	case cond.InvalidOperation(), cond.DivisionImpossible():
		// Operations guard their own domains, so this is a bug.
		return fmt.Errorf("calc: unexpected invalid operation (%s)", cond)
	}
	return nil
}
