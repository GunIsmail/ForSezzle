package calculator

import (
	"errors"
	"math"
)

// Names of the built-in operations.
const (
	Add        Op = "add"
	Subtract   Op = "subtract"
	Multiply   Op = "multiply"
	Divide     Op = "divide"
	SquareRoot Op = "root"
)

// ErrDivisionByZero is returned by Quotient when the divisor is zero.
var ErrDivisionByZero = errors.New("division by zero is undefined")

// ErrNegativeRoot is returned by Root for negative numbers.
var ErrNegativeRoot = errors.New("square root of a negative number is undefined")

// Sum returns a + b.
func Sum(a, b float64) (float64, error) {
	return a + b, nil
}

// Difference returns a - b.
func Difference(a, b float64) (float64, error) {
	return a - b, nil
}

// Product returns a * b.
func Product(a, b float64) (float64, error) {
	return a * b, nil
}

// Quotient returns a / b.
//
// Go does not crash on division by zero with floats, it returns Infinity (or
// NaN for 0/0). That is not a useful answer for a calculator and JSON cannot
// encode it, so the divisor is checked here.
func Quotient(a, b float64) (float64, error) {
	if b == 0 {
		return 0, ErrDivisionByZero
	}
	return a / b, nil
}

// Root returns the square root of a.
//
// A negative number has no real square root and math.Sqrt would return NaN,
// so it is rejected here with a clear error instead.
func Root(a float64) (float64, error) {
	if a < 0 {
		return 0, ErrNegativeRoot
	}
	return math.Sqrt(a), nil
}

// Builtins returns the operations the calculator supports.
//
// To add a new operation, write the function and add one item to this slice.
// The /operations endpoint and the frontend keypad both read the list from the
// registry, so nothing else has to change.
func Builtins() []Operation {
	return []Operation{
		{
			Name:    Add,
			Symbol:  "+",
			Arity:   2,
			Summary: "Adds the second operand to the first.",
			Apply: func(operands []float64) (float64, error) {
				return Sum(operands[0], operands[1])
			},
		},
		{
			Name:    Subtract,
			Symbol:  "−",
			Arity:   2,
			Summary: "Subtracts the second operand from the first.",
			Apply: func(operands []float64) (float64, error) {
				return Difference(operands[0], operands[1])
			},
		},
		{
			Name:    Multiply,
			Symbol:  "×",
			Arity:   2,
			Summary: "Multiplies the two operands.",
			Apply: func(operands []float64) (float64, error) {
				return Product(operands[0], operands[1])
			},
		},
		{
			Name:    Divide,
			Symbol:  "÷",
			Arity:   2,
			Summary: "Divides the first operand by the second.",
			Apply: func(operands []float64) (float64, error) {
				return Quotient(operands[0], operands[1])
			},
		},
		{
			Name:    SquareRoot,
			Symbol:  "√",
			Arity:   1,
			Summary: "Returns the square root of the operand.",
			Apply: func(operands []float64) (float64, error) {
				return Root(operands[0])
			},
		},
	}
}

// Default returns a registry that already contains the built-in operations.
// The server calls it at startup.
func Default() (*Registry, error) {
	registry := NewRegistry()
	operations := Builtins()

	for i := 0; i < len(operations); i++ {
		err := registry.Register(operations[i])
		if err != nil {
			return nil, err
		}
	}
	return registry, nil
}
