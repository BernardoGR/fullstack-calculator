package calc

import (
	"errors"
	"slices"
	"testing"

	"github.com/cockroachdb/apd/v3"
)

func TestParseOp(t *testing.T) {
	t.Parallel()

	for _, op := range []Op{OpAdd, OpSub, OpMul, OpDiv, OpPow, OpPercent, OpSqrt} {
		got, err := ParseOp(string(op))
		if err != nil || got != op {
			t.Errorf("ParseOp(%q) = %q, %v; want %q, nil", op, got, err, op)
		}
	}

	for _, s := range []string{"", "ADD", "Add", " add", "mod", "subtract"} {
		if got, err := ParseOp(s); !errors.Is(err, ErrUnknownOp) || got != "" {
			t.Errorf("ParseOp(%q) = %q, %v; want \"\", %v", s, got, err, ErrUnknownOp)
		}
	}
}

func TestArity(t *testing.T) {
	t.Parallel()

	tests := map[Op]int{
		OpAdd: 2, OpSub: 2, OpMul: 2, OpDiv: 2, OpPow: 2, OpPercent: 2,
		OpSqrt:     1,
		Op("nope"): 0,
	}
	for op, want := range tests {
		if got := op.Arity(); got != want {
			t.Errorf("%q.Arity() = %d, want %d", op, got, want)
		}
	}
}

func TestEval(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		op       Op
		operands []string
		want     string
		wantErr  error
	}{
		{name: "add", op: OpAdd, operands: []string{"0.1", "0.2"}, want: "0.3"},
		{name: "sub", op: OpSub, operands: []string{"5", "7"}, want: "-2"},
		{name: "mul", op: OpMul, operands: []string{"2.5", "4"}, want: "10"},
		{name: "div", op: OpDiv, operands: []string{"1", "8"}, want: "0.125"},
		{name: "pow", op: OpPow, operands: []string{"2", "10"}, want: "1024"},
		{name: "percent", op: OpPercent, operands: []string{"200", "10"}, want: "20"},
		{name: "sqrt", op: OpSqrt, operands: []string{"9"}, want: "3"},
		{name: "operation errors pass through", op: OpDiv, operands: []string{"1", "0"}, wantErr: ErrDivisionByZero},
		{name: "unknown op", op: Op("mod"), operands: []string{"1", "2"}, wantErr: ErrUnknownOp},
		{name: "empty op", op: "", operands: nil, wantErr: ErrUnknownOp},
		{name: "binary with one operand", op: OpAdd, operands: []string{"1"}, wantErr: ErrArity},
		{name: "binary with none", op: OpMul, operands: nil, wantErr: ErrArity},
		{name: "binary with three", op: OpAdd, operands: []string{"1", "2", "3"}, wantErr: ErrArity},
		{name: "unary with two", op: OpSqrt, operands: []string{"4", "9"}, wantErr: ErrArity},
	}

	c := New()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			operands := make([]*apd.Decimal, len(tt.operands))
			for i, s := range tt.operands {
				operands[i] = mustParse(t, s)
			}
			got, err := c.Eval(tt.op, operands...)
			assertResult(t, got, err, tt.want, tt.wantErr)
		})
	}
}

func TestOperations(t *testing.T) {
	t.Parallel()

	want := []OpInfo{
		{OpAdd, 2}, {OpSub, 2}, {OpMul, 2}, {OpDiv, 2}, {OpPow, 2}, {OpPercent, 2},
		{OpSqrt, 1},
	}
	if got := Operations(); !slices.Equal(got, want) {
		t.Errorf("Operations() = %v, want %v", got, want)
	}
}

// TestOpOrderMatchesTables guards against adding an operation to a table
// but not to opOrder, or listing one twice.
func TestOpOrderMatchesTables(t *testing.T) {
	t.Parallel()

	seen := make(map[Op]bool)
	for _, op := range opOrder {
		if seen[op] {
			t.Errorf("opOrder lists %q twice", op)
		}
		seen[op] = true
		if op.Arity() == 0 {
			t.Errorf("opOrder lists %q, which is in no table", op)
		}
	}
	for op := range binaryOps {
		if !seen[op] {
			t.Errorf("binary op %q missing from opOrder", op)
		}
	}
	for op := range unaryOps {
		if !seen[op] {
			t.Errorf("unary op %q missing from opOrder", op)
		}
	}
}
