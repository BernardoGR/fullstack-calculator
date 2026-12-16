package calc

import (
	"fmt"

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
	if err != nil {
		// With no traps set, apd only errors on a misconfigured context.
		return nil, fmt.Errorf("calc: %w", err)
	}
	if err := conditionError(cond); err != nil {
		return nil, err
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
