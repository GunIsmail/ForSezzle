package calculator

import (
	"errors"
	"math"
	"testing"
)

// constant builds an operation that always returns the same value. The registry
// tests need an operation whose result they control, which no real operation
// can provide.
func constant(name Op, arity int, result float64) Operation {
	return Operation{
		Name:    name,
		Symbol:  "?",
		Arity:   arity,
		Summary: "test operation",
		Apply: func(operands []float64) (float64, error) {
			return result, nil
		},
	}
}

func TestRegisterRejectsInvalidOperations(t *testing.T) {
	tests := []struct {
		name      string
		operation Operation
	}{
		{
			name:      "empty name",
			operation: Operation{Symbol: "?", Arity: 1, Apply: func([]float64) (float64, error) { return 0, nil }},
		},
		{
			name:      "no apply function",
			operation: Operation{Name: "broken", Symbol: "?", Arity: 1},
		},
		{
			name:      "zero arity",
			operation: constant("zero-arity", 0, 1),
		},
		{
			name:      "negative arity",
			operation: constant("negative-arity", -1, 1),
		},
	}

	for i := 0; i < len(tests); i++ {
		test := tests[i]
		t.Run(test.name, func(t *testing.T) {
			registry := NewRegistry()

			err := registry.Register(test.operation)
			if err == nil {
				t.Fatalf("Register(%+v) returned no error, want one", test.operation)
			}
			if len(registry.List()) != 0 {
				t.Errorf("registry contains %d operations after a failed Register, want 0", len(registry.List()))
			}
		})
	}
}

func TestRegisterRejectsDuplicateNames(t *testing.T) {
	registry := NewRegistry()

	err := registry.Register(constant("twice", 1, 1))
	if err != nil {
		t.Fatalf("first Register returned an error: %v", err)
	}

	err = registry.Register(constant("twice", 1, 2))
	if err == nil {
		t.Fatal("registering the same name twice returned no error, want one")
	}
	if len(registry.List()) != 1 {
		t.Errorf("registry contains %d operations, want 1", len(registry.List()))
	}
}

func TestListAndNamesKeepRegistrationOrder(t *testing.T) {
	registry := NewRegistry()
	wanted := []Op{"third", "first", "second"}

	for i := 0; i < len(wanted); i++ {
		err := registry.Register(constant(wanted[i], 1, 0))
		if err != nil {
			t.Fatalf("Register(%q) returned an error: %v", wanted[i], err)
		}
	}

	list := registry.List()
	names := registry.Names()
	if len(list) != len(wanted) || len(names) != len(wanted) {
		t.Fatalf("List() has %d and Names() has %d entries, want %d each", len(list), len(names), len(wanted))
	}

	for i := 0; i < len(wanted); i++ {
		if list[i].Name != wanted[i] {
			t.Errorf("List()[%d] = %q, want %q", i, list[i].Name, wanted[i])
		}
		if names[i] != string(wanted[i]) {
			t.Errorf("Names()[%d] = %q, want %q", i, names[i], wanted[i])
		}
	}
}

func TestLookupReportsMissingOperations(t *testing.T) {
	registry := NewRegistry()

	err := registry.Register(constant("known", 1, 0))
	if err != nil {
		t.Fatalf("Register returned an error: %v", err)
	}

	_, found := registry.Lookup("known")
	if !found {
		t.Error("Lookup(known) reported a registered operation as missing")
	}

	_, found = registry.Lookup("unknown")
	if found {
		t.Error("Lookup(unknown) reported an unregistered operation as found")
	}
}

func TestEvaluateRejectsUnknownOperations(t *testing.T) {
	registry := newTestRegistry(t)

	tests := []Op{"modulo", "ADD", "", " add"}

	for i := 0; i < len(tests); i++ {
		name := tests[i]
		t.Run(string(name), func(t *testing.T) {
			_, err := registry.Evaluate(name, 1, 2)
			if !errors.Is(err, ErrUnknownOperation) {
				t.Errorf("Evaluate(%q) error = %v, want ErrUnknownOperation", name, err)
			}
		})
	}
}

func TestEvaluateRejectsWrongOperandCount(t *testing.T) {
	registry := newTestRegistry(t)

	tests := []struct {
		name         string
		op           Op
		operands     []float64
		wantExpected int
	}{
		{"two operand operation with one operand", Add, []float64{1}, 2},
		{"two operand operation with three operands", Multiply, []float64{1, 2, 3}, 2},
		{"two operand operation with no operands", Divide, nil, 2},
		{"one operand operation with two operands", SquareRoot, []float64{9, 4}, 1},
	}

	for i := 0; i < len(tests); i++ {
		test := tests[i]
		t.Run(test.name, func(t *testing.T) {
			_, err := registry.Evaluate(test.op, test.operands...)

			// errors.As checks whether err is an *ArityError and, if so, copies
			// it into arityErr so the fields can be inspected.
			var arityErr *ArityError
			if !errors.As(err, &arityErr) {
				t.Fatalf("Evaluate(%q, %v) error = %v, want an *ArityError", test.op, test.operands, err)
			}
			if arityErr.Expected != test.wantExpected {
				t.Errorf("ArityError.Expected = %d, want %d", arityErr.Expected, test.wantExpected)
			}
			if arityErr.Got != len(test.operands) {
				t.Errorf("ArityError.Got = %d, want %d", arityErr.Got, len(test.operands))
			}
			if arityErr.Error() == "" {
				t.Error("ArityError.Error() is empty, want a readable message")
			}
		})
	}
}

func TestEvaluateRejectsNonFiniteOperands(t *testing.T) {
	registry := newTestRegistry(t)

	tests := []struct {
		name     string
		operands []float64
	}{
		{"not a number", []float64{math.NaN(), 1}},
		{"positive infinity", []float64{math.Inf(1), 1}},
		{"negative infinity in second position", []float64{1, math.Inf(-1)}},
	}

	for i := 0; i < len(tests); i++ {
		test := tests[i]
		t.Run(test.name, func(t *testing.T) {
			_, err := registry.Evaluate(Add, test.operands...)
			if !errors.Is(err, ErrInvalidOperand) {
				t.Errorf("Evaluate(add, %v) error = %v, want ErrInvalidOperand", test.operands, err)
			}
		})
	}
}

func TestEvaluateRejectsResultsThatOverflow(t *testing.T) {
	registry := newTestRegistry(t)

	// Both operands are valid, but the result does not fit in a float64.
	_, err := registry.Evaluate(Multiply, math.MaxFloat64, 10)
	if !errors.Is(err, ErrOutOfRange) {
		t.Errorf("Evaluate(multiply, MaxFloat64, 10) error = %v, want ErrOutOfRange", err)
	}
}

func TestEvaluateRejectsResultsThatAreNotANumber(t *testing.T) {
	registry := NewRegistry()

	err := registry.Register(constant("nan", 1, math.NaN()))
	if err != nil {
		t.Fatalf("Register returned an error: %v", err)
	}

	_, err = registry.Evaluate("nan", 1)
	if !errors.Is(err, ErrUndefinedResult) {
		t.Errorf("Evaluate(nan, 1) error = %v, want ErrUndefinedResult", err)
	}
}

func TestEvaluateTurnsNegativeZeroIntoZero(t *testing.T) {
	registry := newTestRegistry(t)

	got, err := registry.Evaluate(Multiply, 0, -5)
	if err != nil {
		t.Fatalf("Evaluate(multiply, 0, -5) returned an error: %v", err)
	}
	// math.Signbit is the only way to tell -0 from 0, because -0 == 0 is true.
	if math.Signbit(got) {
		t.Errorf("Evaluate(multiply, 0, -5) returned -0, want 0")
	}
}
