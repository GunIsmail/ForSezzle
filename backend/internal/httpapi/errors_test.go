package httpapi

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/GunIsmail/ForSezzle/backend/internal/calculator"
)

// newTestServer builds a Server directly, so translateError can be checked on
// its own. Some of its branches cannot be reached through a real request: JSON
// has no way to send NaN, for example, so ErrInvalidOperand never arrives over
// HTTP even though the calculator can return it.
func newTestServer(t *testing.T) *Server {
	t.Helper()

	registry, err := calculator.Default()
	if err != nil {
		t.Fatalf("could not build the registry: %v", err)
	}
	return &Server{calculator: registry, version: "test", maxRequestBytes: testMaxRequestBytes}
}

func TestTranslateErrorCoversEveryCalculatorError(t *testing.T) {
	server := newTestServer(t)

	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{"unknown operation", calculator.ErrUnknownOperation, http.StatusBadRequest, codeUnknownOperation},
		{"invalid operand", calculator.ErrInvalidOperand, http.StatusBadRequest, codeInvalidOperand},
		{"division by zero", calculator.ErrDivisionByZero, http.StatusUnprocessableEntity, codeDivisionByZero},
		{"negative square root", calculator.ErrNegativeRoot, http.StatusUnprocessableEntity, codeNegativeRoot},
		{"undefined result", calculator.ErrUndefinedResult, http.StatusUnprocessableEntity, codeUndefinedResult},
		{"result out of range", calculator.ErrOutOfRange, http.StatusUnprocessableEntity, codeOutOfRange},
		{"wrong operand count", &calculator.ArityError{Op: "add", Expected: 2, Got: 1}, http.StatusBadRequest, codeInvalidArity},
	}

	for i := 0; i < len(tests); i++ {
		test := tests[i]
		t.Run(test.name, func(t *testing.T) {
			status, apiErr := server.translateError(test.err)

			if status != test.wantStatus {
				t.Errorf("status = %d, want %d", status, test.wantStatus)
			}
			if apiErr.Code != test.wantCode {
				t.Errorf("code = %q, want %q", apiErr.Code, test.wantCode)
			}
			if apiErr.Message == "" {
				t.Error("message is empty, want something a person can read")
			}
		})
	}
}

func TestTranslateErrorHidesUnexpectedErrors(t *testing.T) {
	server := newTestServer(t)

	status, apiErr := server.translateError(errors.New("database on fire"))

	if status != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", status)
	}
	if apiErr.Code != codeInternalError {
		t.Errorf("code = %q, want %q", apiErr.Code, codeInternalError)
	}
	// The original text could give away how the service works, so it stays in
	// the log and never reaches the client.
	if apiErr.Message != "an unexpected error occurred" {
		t.Errorf("message = %q, want the generic message", apiErr.Message)
	}
}

// TestCalculateHidesAnUnexpectedOperationError goes through the handler with an
// operation whose error is not one the API knows about.
func TestCalculateHidesAnUnexpectedOperationError(t *testing.T) {
	registry := calculator.NewRegistry()
	err := registry.Register(calculator.Operation{
		Name:    "broken",
		Symbol:  "?",
		Arity:   1,
		Summary: "fails with an error the API does not know",
		Apply: func(operands []float64) (float64, error) {
			return 0, errors.New("internal failure with sensitive details")
		},
	})
	if err != nil {
		t.Fatalf("Register returned an error: %v", err)
	}

	handler := newHandlerFor(registry)

	recorder := doRequest(t, handler, http.MethodPost, pathCalculate, `{"operation":"broken","operands":[1]}`)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", recorder.Code)
	}

	response := decodeFailure(t, recorder)
	if response.Error.Code != codeInternalError {
		t.Errorf("code = %q, want %q", response.Error.Code, codeInternalError)
	}
	if response.Error.Message != "an unexpected error occurred" {
		t.Errorf("message = %q, want the generic message", response.Error.Message)
	}
}

// TestWriteJSONFailsSafelyOnAValueItCannotEncode covers the branch that runs
// when json.Marshal fails. A channel is used because it has no JSON form.
func TestWriteJSONFailsSafelyOnAValueItCannotEncode(t *testing.T) {
	recorder := httptest.NewRecorder()

	writeJSON(recorder, http.StatusOK, make(chan int))

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", recorder.Code)
	}
	if recorder.Body.Len() == 0 {
		t.Error("body is empty, want an error message")
	}
}
