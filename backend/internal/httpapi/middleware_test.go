package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/GunIsmail/ForSezzle/backend/internal/calculator"
)

func TestCORSHeadersAreSentForAnAllowedOrigin(t *testing.T) {
	handler := newTestHandler(t)

	request := httptest.NewRequest(http.MethodGet, pathHealth, nil)
	request.Header.Set("Origin", testOrigin)

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Header().Get("Access-Control-Allow-Origin") != testOrigin {
		t.Errorf("Access-Control-Allow-Origin = %q, want %q",
			recorder.Header().Get("Access-Control-Allow-Origin"), testOrigin)
	}
	// Without Vary a cache could serve one origin's response to another.
	if recorder.Header().Get("Vary") != "Origin" {
		t.Errorf("Vary = %q, want Origin", recorder.Header().Get("Vary"))
	}
}

func TestCORSHeadersAreNotSentForOtherOrigins(t *testing.T) {
	handler := newTestHandler(t)

	request := httptest.NewRequest(http.MethodGet, pathHealth, nil)
	request.Header.Set("Origin", "http://not-allowed.example")

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Errorf("Access-Control-Allow-Origin = %q, want it to be missing",
			recorder.Header().Get("Access-Control-Allow-Origin"))
	}
	// The request itself is still answered, only the browser will block it.
	if recorder.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", recorder.Code)
	}
}

func TestCORSStarAllowsAnyOrigin(t *testing.T) {
	registry, err := calculator.Default()
	if err != nil {
		t.Fatalf("could not build the registry: %v", err)
	}
	handler := NewRouter(Options{
		Calculator:      registry,
		Version:         "test",
		AllowedOrigins:  []string{"*"},
		MaxRequestBytes: testMaxRequestBytes,
	})

	request := httptest.NewRequest(http.MethodGet, pathHealth, nil)
	request.Header.Set("Origin", "http://anywhere.example")

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Header().Get("Access-Control-Allow-Origin") != "http://anywhere.example" {
		t.Errorf("Access-Control-Allow-Origin = %q, want the request origin",
			recorder.Header().Get("Access-Control-Allow-Origin"))
	}
}

func TestPreflightRequestIsAnsweredWithoutAHandler(t *testing.T) {
	handler := newTestHandler(t)

	request := httptest.NewRequest(http.MethodOptions, pathCalculate, nil)
	request.Header.Set("Origin", testOrigin)
	request.Header.Set("Access-Control-Request-Method", http.MethodPost)

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", recorder.Code)
	}
	if recorder.Header().Get("Access-Control-Allow-Methods") == "" {
		t.Error("Access-Control-Allow-Methods header is missing")
	}
}

// TestAPanicIsTurnedIntoAnErrorResponse registers an operation that panics, so
// the recovery middleware is tested through a real request rather than by
// calling it directly.
func TestAPanicIsTurnedIntoAnErrorResponse(t *testing.T) {
	registry := calculator.NewRegistry()
	err := registry.Register(calculator.Operation{
		Name:    "boom",
		Symbol:  "!",
		Arity:   1,
		Summary: "panics on purpose",
		Apply: func(operands []float64) (float64, error) {
			panic("something went very wrong")
		},
	})
	if err != nil {
		t.Fatalf("Register returned an error: %v", err)
	}

	handler := newHandlerFor(registry)

	recorder := doRequest(t, handler, http.MethodPost, pathCalculate, `{"operation":"boom","operands":[1]}`)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", recorder.Code)
	}

	response := decodeFailure(t, recorder)
	if response.Error.Code != codeInternalError {
		t.Errorf("code = %q, want %q", response.Error.Code, codeInternalError)
	}
	// The panic text must not reach the client.
	if response.Error.Message != "an unexpected error occurred" {
		t.Errorf("message = %q, want the generic message", response.Error.Message)
	}
}
