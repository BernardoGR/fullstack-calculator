package calc_test

import (
	"errors"
	"fmt"

	"github.com/BernardoGR/sezzle-tech-assessment/backend/internal/calc"
)

func Example() {
	c := calc.New()

	a, _ := calc.Parse("0.1")
	b, _ := calc.Parse("0.2")
	sum, _ := c.Add(a, b)
	fmt.Println(calc.Format(sum))

	// Output: 0.3
}

func ExampleCalculator_Div() {
	c := calc.New()

	one, _ := calc.Parse("1")
	three, _ := calc.Parse("3")
	q, _ := c.Div(one, three)
	fmt.Println(calc.Format(q))

	zero, _ := calc.Parse("0")
	_, err := c.Div(one, zero)
	fmt.Println(errors.Is(err, calc.ErrDivisionByZero))

	// Output:
	// 0.3333333333333333333333333333333333
	// true
}

func ExampleCalculator_Percent() {
	c := calc.New()

	price, _ := calc.Parse("200")
	rate, _ := calc.Parse("10")
	p, _ := c.Percent(price, rate)
	fmt.Println(calc.Format(p))

	// Output: 20
}

func ExampleCalculator_Eval() {
	c := calc.New()

	op, err := calc.ParseOp("pow")
	if err != nil {
		fmt.Println(err)
		return
	}
	base, _ := calc.Parse("2")
	exp, _ := calc.Parse("10")
	r, _ := c.Eval(op, base, exp)
	fmt.Println(calc.Format(r))

	// Output: 1024
}

func ExampleParse() {
	for _, s := range []string{"12.50", "1e3", "NaN", "12,5"} {
		d, err := calc.Parse(s)
		if err != nil {
			fmt.Println(err)
			continue
		}
		fmt.Println(calc.Format(d))
	}

	// Output:
	// 12.5
	// 1000
	// invalid number: "NaN" is not finite
	// invalid number: "12,5"
}
