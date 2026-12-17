package calc

import (
	"fmt"

	"github.com/cockroachdb/apd/v3"
)

// Op names an operation. The names are the ones API clients use.
type Op string

// The supported operations.
const (
	OpAdd     Op = "add"
	OpSub     Op = "sub"
	OpMul     Op = "mul"
	OpDiv     Op = "div"
	OpPow     Op = "pow"
	OpPercent Op = "percent"
	OpSqrt    Op = "sqrt"
)

// The operation tables are the single source of truth for which operations
// exist and how many operands each takes.
var (
	binaryOps = map[Op]func(c *Calculator, a, b *apd.Decimal) (*apd.Decimal, error){
		OpAdd:     (*Calculator).Add,
		OpSub:     (*Calculator).Sub,
		OpMul:     (*Calculator).Mul,
		OpDiv:     (*Calculator).Div,
		OpPow:     (*Calculator).Pow,
		OpPercent: (*Calculator).Percent,
	}
	unaryOps = map[Op]func(c *Calculator, a *apd.Decimal) (*apd.Decimal, error){
		OpSqrt: (*Calculator).Sqrt,
	}
)

// opOrder lists every operation once, in the order [Operations] reports
// them. A test checks that it matches the tables.
var opOrder = []Op{OpAdd, OpSub, OpMul, OpDiv, OpPow, OpPercent, OpSqrt}

// OpInfo describes one supported operation.
type OpInfo struct {
	Op    Op
	Arity int
}

// Operations returns every supported operation with its arity, in a fixed
// order. The caller owns the returned slice.
func Operations() []OpInfo {
	ops := make([]OpInfo, len(opOrder))
	for i, op := range opOrder {
		ops[i] = OpInfo{Op: op, Arity: op.Arity()}
	}
	return ops
}

// ParseOp returns the Op named s, or ErrUnknownOp. Names are case-sensitive.
func ParseOp(s string) (Op, error) {
	op := Op(s)
	if op.Arity() == 0 {
		return "", fmt.Errorf("%w: %q", ErrUnknownOp, s)
	}
	return op, nil
}

// Arity returns how many operands op takes, or 0 if op is unknown.
func (op Op) Arity() int {
	if _, ok := binaryOps[op]; ok {
		return 2
	}
	if _, ok := unaryOps[op]; ok {
		return 1
	}
	return 0
}

// Eval applies op to the operands. It returns ErrUnknownOp for an unknown op
// and ErrArity if the number of operands does not match op.Arity; otherwise it
// behaves exactly like the corresponding method.
func (c *Calculator) Eval(op Op, operands ...*apd.Decimal) (*apd.Decimal, error) {
	arity := op.Arity()
	if arity == 0 {
		return nil, fmt.Errorf("%w: %q", ErrUnknownOp, op)
	}
	if len(operands) != arity {
		return nil, fmt.Errorf("%w: %s takes %d, got %d", ErrArity, op, arity, len(operands))
	}

	if f, ok := unaryOps[op]; ok {
		return f(c, operands[0])
	}
	return binaryOps[op](c, operands[0], operands[1])
}
