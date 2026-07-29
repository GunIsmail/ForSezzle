// Package calculator contains the arithmetic logic of the service.
//
// It does not know anything about HTTP or JSON, so it can be tested on its own
// without starting a server.
package calculator

import (
	"errors"
	"fmt"
	"math"
)

// Op is the name of an operation, for example "divide".
type Op string

// Errors that any operation can return.
var (
	ErrUnknownOperation = errors.New("unknown operation")
	ErrInvalidOperand   = errors.New("operands must be finite numbers")
	ErrUndefinedResult  = errors.New("result is undefined for the given operands")
	ErrOutOfRange       = errors.New("result is too large to be represented")
)

// ArityError is returned when the number of operands does not match the
// operation. It is a struct instead of a plain error so the API can tell the
// client how many operands were expected.
type ArityError struct {
	Op       Op
	Expected int
	Got      int
}

func (e *ArityError) Error() string {
	return fmt.Sprintf("operation %q expects %d operand(s), got %d", e.Op, e.Expected, e.Got)
}

// Operation describes a single arithmetic rule.
type Operation struct {
	Name    Op                                        // name used by the API, e.g. "add"
	Symbol  string                                    // character shown in the UI, e.g. "+"
	Arity   int                                       // how many operands Apply needs
	Summary string                                    // short description for the /operations endpoint
	Apply   func(operands []float64) (float64, error) // the calculation itself
}

// Registry holds the operations the calculator can perform.
//
// The HTTP layer receives a Registry instead of calling a global function, so
// a test can build a registry with only the operations it needs.
type Registry struct {
	operations map[Op]Operation
	order      []Op // registration order, so the API always lists them the same way
}

// NewRegistry returns an empty registry.
func NewRegistry() *Registry {
	return &Registry{operations: make(map[Op]Operation)}
}

// Register adds one operation to the registry.
func (r *Registry) Register(operation Operation) error {
	if operation.Name == "" {
		return errors.New("operation name must not be empty")
	}
	if operation.Apply == nil {
		return fmt.Errorf("operation %q has no Apply function", operation.Name)
	}
	if operation.Arity < 1 {
		return fmt.Errorf("operation %q has invalid arity %d", operation.Name, operation.Arity)
	}

	_, exists := r.operations[operation.Name]
	if exists {
		return fmt.Errorf("operation %q is already registered", operation.Name)
	}

	r.operations[operation.Name] = operation
	r.order = append(r.order, operation.Name)
	return nil
}

// Lookup finds an operation by name.
func (r *Registry) Lookup(name Op) (Operation, bool) {
	operation, found := r.operations[name]
	return operation, found
}

// List returns the registered operations in registration order.
func (r *Registry) List() []Operation {
	list := make([]Operation, 0, len(r.order))
	for i := 0; i < len(r.order); i++ {
		list = append(list, r.operations[r.order[i]])
	}
	return list
}

// Names returns the operation names. The API uses it to tell the client which
// operations it could have asked for.
func (r *Registry) Names() []string {
	names := make([]string, 0, len(r.order))
	for i := 0; i < len(r.order); i++ {
		names = append(names, string(r.order[i]))
	}
	return names
}

// Evaluate checks the request and runs the operation.
//
// All validation happens here instead of inside every Apply function, so each
// operation behaves the same way: it must exist, the operand count must match
// its arity, and every operand must be a finite number.
func (r *Registry) Evaluate(name Op, operands ...float64) (float64, error) {
	operation, found := r.operations[name]
	if !found {
		return 0, ErrUnknownOperation
	}
	if len(operands) != operation.Arity {
		return 0, &ArityError{Op: name, Expected: operation.Arity, Got: len(operands)}
	}
	for i := 0; i < len(operands); i++ {
		if math.IsNaN(operands[i]) || math.IsInf(operands[i], 0) {
			return 0, ErrInvalidOperand
		}
	}

	result, err := operation.Apply(operands)
	if err != nil {
		return 0, err
	}
	return checkResult(result)
}

// checkResult turns NaN and Infinity into normal errors, because JSON cannot
// represent those values.
func checkResult(result float64) (float64, error) {
	if math.IsNaN(result) {
		return 0, ErrUndefinedResult
	}
	if math.IsInf(result, 0) {
		return 0, ErrOutOfRange
	}
	if result == 0 {
		// Turn -0 into 0 so the response does not show "-0".
		return 0, nil
	}
	return result, nil
}
