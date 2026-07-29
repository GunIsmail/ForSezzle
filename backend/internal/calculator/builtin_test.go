package calculator

import (
	"errors"
	"math"
	"testing"
)

// newTestRegistry returns the default registry, failing the test if it cannot
// be built. Every test below needs one, so the check lives in one place.
func newTestRegistry(t *testing.T) *Registry {
	t.Helper()

	registry, err := Default()
	if err != nil {
		t.Fatalf("Default() returned an error: %v", err)
	}
	return registry
}

func TestOperationsReturnCorrectResults(t *testing.T) {
	registry := newTestRegistry(t)

	tests := []struct {
		name     string
		op       Op
		operands []float64
		want     float64
	}{
		{"addition", Add, []float64{2, 3}, 5},
		{"addition with a negative number", Add, []float64{-7, 2.5}, -4.5},
		{"subtraction", Subtract, []float64{10, 4}, 6},
		{"subtraction below zero", Subtract, []float64{4, 10}, -6},
		{"multiplication", Multiply, []float64{6, 7}, 42},
		{"multiplication by zero", Multiply, []float64{123, 0}, 0},
		{"division", Divide, []float64{10, 4}, 2.5},
		{"division of zero", Divide, []float64{0, 5}, 0},
		{"division by a negative number", Divide, []float64{9, -3}, -3},
		{"square root", SquareRoot, []float64{9}, 3},
		{"square root of zero", SquareRoot, []float64{0}, 0},
		{"square root of a decimal", SquareRoot, []float64{2.25}, 1.5},
	}

	for i := 0; i < len(tests); i++ {
		test := tests[i]
		t.Run(test.name, func(t *testing.T) {
			got, err := registry.Evaluate(test.op, test.operands...)
			if err != nil {
				t.Fatalf("Evaluate(%q, %v) returned an error: %v", test.op, test.operands, err)
			}
			if got != test.want {
				t.Errorf("Evaluate(%q, %v) = %v, want %v", test.op, test.operands, got, test.want)
			}
		})
	}
}

func TestDivisionByZeroIsRejected(t *testing.T) {
	registry := newTestRegistry(t)

	tests := []struct {
		name     string
		operands []float64
	}{
		{"positive divided by zero", []float64{1, 0}},
		{"negative divided by zero", []float64{-1, 0}},
		{"zero divided by zero", []float64{0, 0}},
	}

	for i := 0; i < len(tests); i++ {
		test := tests[i]
		t.Run(test.name, func(t *testing.T) {
			got, err := registry.Evaluate(Divide, test.operands...)
			if !errors.Is(err, ErrDivisionByZero) {
				t.Fatalf("Evaluate(divide, %v) error = %v, want ErrDivisionByZero", test.operands, err)
			}
			if got != 0 {
				t.Errorf("Evaluate(divide, %v) = %v, want 0 when an error is returned", test.operands, got)
			}
		})
	}
}

func TestSquareRootOfNegativeNumberIsRejected(t *testing.T) {
	registry := newTestRegistry(t)

	_, err := registry.Evaluate(SquareRoot, -4)
	if !errors.Is(err, ErrNegativeRoot) {
		t.Fatalf("Evaluate(root, -4) error = %v, want ErrNegativeRoot", err)
	}
}

func TestAdditionUsesFloatingPointArithmetic(t *testing.T) {
	registry := newTestRegistry(t)

	// 0.1 + 0.2 is not exactly 0.3 in binary floating point. The service does
	// not round results, so this test records that decision on purpose instead
	// of leaving it to be discovered later.
	got, err := registry.Evaluate(Add, 0.1, 0.2)
	if err != nil {
		t.Fatalf("Evaluate(add, 0.1, 0.2) returned an error: %v", err)
	}
	if math.Abs(got-0.3) > 1e-12 {
		t.Errorf("Evaluate(add, 0.1, 0.2) = %v, want a value close to 0.3", got)
	}
}

func TestDefaultRegistryContainsEveryBuiltin(t *testing.T) {
	registry := newTestRegistry(t)

	builtins := Builtins()
	if len(registry.List()) != len(builtins) {
		t.Fatalf("registry has %d operations, want %d", len(registry.List()), len(builtins))
	}

	for i := 0; i < len(builtins); i++ {
		operation, found := registry.Lookup(builtins[i].Name)
		if !found {
			t.Errorf("operation %q is missing from the default registry", builtins[i].Name)
			continue
		}
		if operation.Symbol == "" || operation.Summary == "" {
			t.Errorf("operation %q is missing display information: %+v", operation.Name, operation)
		}
	}
}
