package calc

import (
	"errors"
	"strings"
	"testing"

	"github.com/cockroachdb/apd/v3"
)

// binaryOp is a Calculator method taking two operands, as a method expression
// such as (*Calculator).Add.
type binaryOp = func(c *Calculator, a, b *apd.Decimal) (*apd.Decimal, error)

type binaryCase struct {
	name    string
	a, b    string
	want    string // Format of the result, when no error
	wantErr error
}

// runBinary runs each case against op on a shared Calculator.
func runBinary(t *testing.T, op binaryOp, tests []binaryCase) {
	t.Helper()
	c := New()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := op(c, mustParse(t, tt.a), mustParse(t, tt.b))
			assertResult(t, got, err, tt.want, tt.wantErr)
		})
	}
}

// assertResult checks a Calculator result against either an expected
// formatted value or an expected sentinel error.
func assertResult(t *testing.T, got *apd.Decimal, err error, want string, wantErr error) {
	t.Helper()

	if wantErr != nil {
		if !errors.Is(err, wantErr) {
			t.Fatalf("error = %v, want %v", err, wantErr)
		}
		if got != nil {
			t.Errorf("result = %s alongside error, want nil", got)
		}
		return
	}
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s := Format(got); s != want {
		t.Errorf("result = %q, want %q", s, want)
	}
}

func TestAdd(t *testing.T) {
	t.Parallel()
	runBinary(t, (*Calculator).Add, []binaryCase{
		{name: "integers", a: "1", b: "2", want: "3"},
		{name: "decimals are exact", a: "0.1", b: "0.2", want: "0.3"},
		{name: "negative result", a: "-5", b: "3", want: "-2"},
		{name: "cancels to zero", a: "1.5", b: "-1.5", want: "0"},
		{name: "small addend lost to precision", a: "1e40", b: "1", want: "1E+40"},
		{name: "tie rounds to even (down)", a: "1e34", b: "5", want: "1E+34"},
		{name: "tie rounds to even (up)", a: "1e34", b: "15", want: "1.000000000000000000000000000000002E+34"},
		{name: "overflow", a: "9e6144", b: "9e6144", wantErr: ErrOutOfRange},
	})
}

func TestSub(t *testing.T) {
	t.Parallel()
	runBinary(t, (*Calculator).Sub, []binaryCase{
		{name: "integers", a: "5", b: "3", want: "2"},
		{name: "decimals are exact", a: "0.3", b: "0.1", want: "0.2"},
		{name: "negative result", a: "1", b: "1.0001", want: "-0.0001"},
		{name: "equal operands give unsigned zero", a: "-2.5", b: "-2.5", want: "0"},
		{name: "overflow", a: "-9e6144", b: "9e6144", wantErr: ErrOutOfRange},
	})
}

func TestMul(t *testing.T) {
	t.Parallel()
	runBinary(t, (*Calculator).Mul, []binaryCase{
		{name: "integers", a: "6", b: "7", want: "42"},
		{name: "decimals are exact", a: "1.1", b: "1.1", want: "1.21"},
		{name: "signs", a: "-2", b: "3", want: "-6"},
		{name: "zero has no sign", a: "0", b: "-5", want: "0"},
		{name: "34-digit result is exact", a: "99999999999999999", b: "99999999999999999", want: "9999999999999999800000000000000001"},
		{name: "35-digit result is rounded", a: "999999999999999999", b: "99999999999999999", want: "9.99999999999999989E+34"},
		{name: "overflow", a: "1e6000", b: "1e6000", wantErr: ErrOutOfRange},
		{name: "underflow", a: "1e-6000", b: "1e-6000", wantErr: ErrOutOfRange},
	})
}

func TestDiv(t *testing.T) {
	t.Parallel()
	runBinary(t, (*Calculator).Div, []binaryCase{
		{name: "exact", a: "10", b: "4", want: "2.5"},
		{name: "signs", a: "-9", b: "3", want: "-3"},
		{name: "zero dividend", a: "0", b: "5", want: "0"},
		{name: "one third rounds down", a: "1", b: "3", want: "0." + strings.Repeat("3", 34)},
		{name: "two thirds rounds up", a: "2", b: "3", want: "0." + strings.Repeat("6", 33) + "7"},
		{name: "by zero", a: "1", b: "0", wantErr: ErrDivisionByZero},
		{name: "zero by zero", a: "0", b: "0", wantErr: ErrDivisionByZero},
		{name: "overflow", a: "1e6000", b: "1e-6000", wantErr: ErrOutOfRange},
	})
}

func TestOperandsMustBeFinite(t *testing.T) {
	t.Parallel()

	c := New()
	one := apd.New(1, 0)
	inf := &apd.Decimal{Form: apd.Infinite}
	nan := &apd.Decimal{Form: apd.NaN}

	ops := map[string]binaryOp{
		"Add": (*Calculator).Add,
		"Sub": (*Calculator).Sub,
		"Mul": (*Calculator).Mul,
		"Div": (*Calculator).Div,
	}
	operands := map[string][2]*apd.Decimal{
		"nil left":       {nil, one},
		"nil right":      {one, nil},
		"infinite left":  {inf, one},
		"infinite right": {one, inf},
		"nan right":      {one, nan},
	}

	for opName, op := range ops {
		for name, args := range operands {
			t.Run(opName+"/"+name, func(t *testing.T) {
				t.Parallel()

				got, err := op(c, args[0], args[1])
				assertResult(t, got, err, "", ErrInvalidNumber)
			})
		}
	}
}

func TestComputeReportsContextErrors(t *testing.T) {
	t.Parallel()

	// A zero-precision context makes apd refuse to divide; compute must
	// surface that as an error rather than a result.
	c := &Calculator{}
	got, err := c.Div(apd.New(1, 0), apd.New(3, 0))
	if err == nil {
		t.Fatalf("Div with zero precision = %s, want an error", got)
	}
}

func TestComputeRejectsNonFiniteResult(t *testing.T) {
	t.Parallel()

	got, err := New().compute(func(res *apd.Decimal) (apd.Condition, error) {
		res.Form = apd.Infinite // a result with no condition flag set
		return 0, nil
	})
	if err == nil {
		t.Fatalf("compute = %s, want an error for a non-finite result", got)
	}
	for _, sentinel := range []error{ErrInvalidNumber, ErrOutOfRange, ErrDivisionByZero} {
		if errors.Is(err, sentinel) {
			t.Errorf("error %v matches %v; a bug must not look like a user error", err, sentinel)
		}
	}
}

func TestConditionError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		cond    apd.Condition
		wantErr error // nil with wantBug false means no error
		wantBug bool  // an error that matches no sentinel
	}{
		{name: "none", cond: 0},
		{name: "inexact and rounded are fine", cond: apd.Inexact | apd.Rounded},
		{name: "division by zero", cond: apd.DivisionByZero, wantErr: ErrDivisionByZero},
		{name: "division undefined", cond: apd.DivisionUndefined, wantErr: ErrDivisionByZero},
		{name: "overflow", cond: apd.Overflow | apd.Inexact, wantErr: ErrOutOfRange},
		{name: "system overflow", cond: apd.SystemOverflow, wantErr: ErrOutOfRange},
		{name: "underflow", cond: apd.Underflow, wantErr: ErrOutOfRange},
		{name: "subnormal", cond: apd.Subnormal, wantErr: ErrOutOfRange},
		{name: "system underflow", cond: apd.SystemUnderflow, wantErr: ErrOutOfRange},
		{name: "invalid operation", cond: apd.InvalidOperation, wantBug: true},
		{name: "division impossible", cond: apd.DivisionImpossible, wantBug: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := conditionError(tt.cond)
			switch {
			case tt.wantBug:
				if err == nil || errors.Is(err, ErrDivisionByZero) || errors.Is(err, ErrOutOfRange) {
					t.Errorf("conditionError(%s) = %v, want an unclassified error", tt.cond, err)
				}
			case !errors.Is(err, tt.wantErr):
				t.Errorf("conditionError(%s) = %v, want %v", tt.cond, err, tt.wantErr)
			}
		})
	}
}
