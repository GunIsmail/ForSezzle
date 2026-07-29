package httpapi

import (
	"net/http"
	"strings"
	"testing"

	"github.com/GunIsmail/ForSezzle/backend/internal/calculator"
)

// stubCalculator implements Calculator without doing any arithmetic.
//
// This is what the interface buys: the HTTP layer can be tested against a
// calculator that returns whatever the test needs, and the test can check what
// the handler passed down.
type stubCalculator struct {
	result float64
	err    error

	// Recorded so the test can assert on what the handler asked for.
	calledName     calculator.Op
	calledOperands []float64
}

func (s *stubCalculator) Evaluate(name calculator.Op, operands ...float64) (float64, error) {
	s.calledName = name
	s.calledOperands = operands
	return s.result, s.err
}

func (s *stubCalculator) List() []calculator.Operation {
	return []calculator.Operation{
		{Name: "double", Symbol: "d", Arity: 1, Summary: "Doubles the operand."},
	}
}

func (s *stubCalculator) Names() []string {
	return []string{"double"}
}

func TestHandlerPassesTheRequestToTheCalculator(t *testing.T) {
	stub := &stubCalculator{result: 12}
	handler := newHandlerFor(stub)

	recorder := doRequest(t, handler, http.MethodPost, pathCalculate, `{"operation":"double","operands":[6]}`)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200. body: %s", recorder.Code, recorder.Body.String())
	}
	if decodeSuccess(t, recorder).Result != 12 {
		t.Errorf("result = %v, want 12", decodeSuccess(t, recorder).Result)
	}

	// The handler is only a translator: it forwards the tidied up name and the
	// operands, and does no arithmetic of its own.
	if stub.calledName != "double" {
		t.Errorf("calculator was called with %q, want %q", stub.calledName, "double")
	}
	if len(stub.calledOperands) != 1 || stub.calledOperands[0] != 6 {
		t.Errorf("calculator was called with operands %v, want [6]", stub.calledOperands)
	}
}

func TestHandlerReportsWhateverTheCalculatorRefuses(t *testing.T) {
	stub := &stubCalculator{err: calculator.ErrDivisionByZero}
	handler := newHandlerFor(stub)

	recorder := doRequest(t, handler, http.MethodPost, pathCalculate, `{"operation":"double","operands":[6]}`)

	if recorder.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422", recorder.Code)
	}
	if decodeFailure(t, recorder).Error.Code != codeDivisionByZero {
		t.Errorf("code = %q, want %q", decodeFailure(t, recorder).Error.Code, codeDivisionByZero)
	}
}

func TestOperationsEndpointReportsWhateverTheCalculatorLists(t *testing.T) {
	handler := newHandlerFor(&stubCalculator{})

	recorder := doRequest(t, handler, http.MethodGet, pathOperations, "")

	if !strings.Contains(recorder.Body.String(), `"operation":"double"`) {
		t.Errorf("body = %s, want the operation the calculator listed", recorder.Body.String())
	}
}

func TestUnknownOperationErrorUsesTheCalculatorNames(t *testing.T) {
	stub := &stubCalculator{err: calculator.ErrUnknownOperation}
	handler := newHandlerFor(stub)

	recorder := doRequest(t, handler, http.MethodPost, pathCalculate, `{"operation":"triple","operands":[6]}`)

	details := decodeFailure(t, recorder).Error.Details
	supported, ok := details["supported"].([]any)
	if !ok || len(supported) != 1 || supported[0] != "double" {
		t.Errorf("details.supported = %v, want [double]", details["supported"])
	}
}

func TestBodyLimitComesFromTheOptions(t *testing.T) {
	// A limit small enough that a normal request is already over it, which shows
	// the handler uses the configured value rather than a hardcoded one.
	handler := NewRouter(Options{
		Calculator:      &stubCalculator{result: 1},
		Version:         "test",
		AllowedOrigins:  []string{testOrigin},
		MaxRequestBytes: 10,
	})

	recorder := doRequest(t, handler, http.MethodPost, pathCalculate, `{"operation":"double","operands":[6]}`)

	if recorder.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want 413. body: %s", recorder.Code, recorder.Body.String())
	}
	// The message repeats the configured limit, not the fallback.
	if !strings.Contains(recorder.Body.String(), "10 bytes") {
		t.Errorf("body = %s, want it to mention the 10 byte limit", recorder.Body.String())
	}
}

func TestAMissingBodyLimitFallsBackInsteadOfRejectingEverything(t *testing.T) {
	// A zero value must not turn into "no bytes allowed", which would make the
	// API reject every request.
	handler := NewRouter(Options{
		Calculator:     &stubCalculator{result: 1},
		Version:        "test",
		AllowedOrigins: []string{testOrigin},
	})

	recorder := doRequest(t, handler, http.MethodPost, pathCalculate, `{"operation":"double","operands":[6]}`)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200. body: %s", recorder.Code, recorder.Body.String())
	}
}

func TestVersionComesFromTheOptions(t *testing.T) {
	handler := NewRouter(Options{
		Calculator:      &stubCalculator{},
		Version:         "9.9.9",
		AllowedOrigins:  []string{testOrigin},
		MaxRequestBytes: testMaxRequestBytes,
	})

	recorder := doRequest(t, handler, http.MethodGet, pathHealth, "")

	if !strings.Contains(recorder.Body.String(), `"version":"9.9.9"`) {
		t.Errorf("body = %s, want the configured version", recorder.Body.String())
	}
}

// Compile time proof that the real registry satisfies the interface the HTTP
// layer asks for. If Calculator ever grows a method, this fails to build here
// rather than somewhere further away.
var _ Calculator = (*calculator.Registry)(nil)
