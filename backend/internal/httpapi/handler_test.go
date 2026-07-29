package httpapi

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/GunIsmail/ForSezzle/backend/internal/calculator"
)

// TestMain runs once for the whole package. It hides the request log, which
// would otherwise be mixed into the test output.
func TestMain(m *testing.M) {
	log.SetOutput(io.Discard)
	os.Exit(m.Run())
}

const testOrigin = "http://localhost:5173"

// testMaxRequestBytes is the body limit the tests run with. It is passed in
// explicitly so the test does not depend on whatever the default happens to be.
const testMaxRequestBytes = 4096

// newTestHandler builds the API with the real operations.
func newTestHandler(t *testing.T) http.Handler {
	t.Helper()

	registry, err := calculator.Default()
	if err != nil {
		t.Fatalf("could not build the registry: %v", err)
	}
	return newHandlerFor(registry)
}

// newHandlerFor builds the API around any Calculator, which is the point of the
// interface: the tests below pass a reduced registry or a stand in.
func newHandlerFor(engine Calculator) http.Handler {
	return NewRouter(Options{
		Calculator:      engine,
		Version:         "test",
		AllowedOrigins:  []string{testOrigin},
		MaxRequestBytes: testMaxRequestBytes,
	})
}

// doRequest sends a JSON request to the handler and returns the response.
// httptest.NewRequest and httptest.NewRecorder work in memory, so no port is
// opened and the tests stay fast.
func doRequest(t *testing.T, handler http.Handler, method string, path string, body string) *httptest.ResponseRecorder {
	t.Helper()

	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}

	request := httptest.NewRequest(method, path, reader)
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

// decodeSuccess reads a successful calculate response.
func decodeSuccess(t *testing.T, recorder *httptest.ResponseRecorder) calculateResponse {
	t.Helper()

	var response calculateResponse
	err := json.Unmarshal(recorder.Body.Bytes(), &response)
	if err != nil {
		t.Fatalf("could not read the response %q: %v", recorder.Body.String(), err)
	}
	return response
}

// decodeFailure reads a failed response.
func decodeFailure(t *testing.T, recorder *httptest.ResponseRecorder) errorResponse {
	t.Helper()

	var response errorResponse
	err := json.Unmarshal(recorder.Body.Bytes(), &response)
	if err != nil {
		t.Fatalf("could not read the error response %q: %v", recorder.Body.String(), err)
	}
	return response
}

func TestCalculateReturnsTheResult(t *testing.T) {
	handler := newTestHandler(t)

	tests := []struct {
		name string
		body string
		want float64
	}{
		{"addition", `{"operation":"add","operands":[2,3]}`, 5},
		{"subtraction", `{"operation":"subtract","operands":[10,4]}`, 6},
		{"multiplication", `{"operation":"multiply","operands":[6,7]}`, 42},
		{"division", `{"operation":"divide","operands":[10,4]}`, 2.5},
		{"square root", `{"operation":"root","operands":[9]}`, 3},
		{"decimal operands", `{"operation":"add","operands":[1.5,2.25]}`, 3.75},
		{"negative operands", `{"operation":"multiply","operands":[-3,-4]}`, 12},
	}

	for i := 0; i < len(tests); i++ {
		test := tests[i]
		t.Run(test.name, func(t *testing.T) {
			recorder := doRequest(t, handler, http.MethodPost, pathCalculate, test.body)

			if recorder.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200. body: %s", recorder.Code, recorder.Body.String())
			}

			response := decodeSuccess(t, recorder)
			if response.Result != test.want {
				t.Errorf("result = %v, want %v", response.Result, test.want)
			}
		})
	}
}

func TestCalculateEchoesTheRequest(t *testing.T) {
	handler := newTestHandler(t)

	recorder := doRequest(t, handler, http.MethodPost, pathCalculate, `{"operation":"divide","operands":[10,4]}`)
	response := decodeSuccess(t, recorder)

	if response.Operation != "divide" {
		t.Errorf("operation = %q, want %q", response.Operation, "divide")
	}
	if len(response.Operands) != 2 || response.Operands[0] != 10 || response.Operands[1] != 4 {
		t.Errorf("operands = %v, want [10 4]", response.Operands)
	}
}

func TestCalculateAcceptsUntidyOperationNames(t *testing.T) {
	handler := newTestHandler(t)

	tests := []string{"ADD", " add ", "Add"}

	for i := 0; i < len(tests); i++ {
		name := tests[i]
		t.Run(name, func(t *testing.T) {
			body := `{"operation":"` + name + `","operands":[2,3]}`
			recorder := doRequest(t, handler, http.MethodPost, pathCalculate, body)

			if recorder.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200. body: %s", recorder.Code, recorder.Body.String())
			}
			// The response reports the tidied up name, not what was sent.
			response := decodeSuccess(t, recorder)
			if response.Operation != "add" {
				t.Errorf("operation = %q, want %q", response.Operation, "add")
			}
		})
	}
}

func TestCalculateReturnsDomainErrors(t *testing.T) {
	handler := newTestHandler(t)

	tests := []struct {
		name       string
		body       string
		wantStatus int
		wantCode   string
	}{
		{
			name:       "division by zero",
			body:       `{"operation":"divide","operands":[5,0]}`,
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   codeDivisionByZero,
		},
		{
			name:       "square root of a negative number",
			body:       `{"operation":"root","operands":[-9]}`,
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   codeNegativeRoot,
		},
		{
			name:       "result too large",
			body:       `{"operation":"multiply","operands":[1e308,10]}`,
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   codeOutOfRange,
		},
		{
			name:       "unknown operation",
			body:       `{"operation":"modulo","operands":[5,2]}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   codeUnknownOperation,
		},
		{
			name:       "too few operands",
			body:       `{"operation":"add","operands":[1]}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   codeInvalidArity,
		},
		{
			name:       "too many operands for square root",
			body:       `{"operation":"root","operands":[9,4]}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   codeInvalidArity,
		},
		{
			name:       "no operands at all",
			body:       `{"operation":"add"}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   codeInvalidArity,
		},
	}

	for i := 0; i < len(tests); i++ {
		test := tests[i]
		t.Run(test.name, func(t *testing.T) {
			recorder := doRequest(t, handler, http.MethodPost, pathCalculate, test.body)

			if recorder.Code != test.wantStatus {
				t.Errorf("status = %d, want %d. body: %s", recorder.Code, test.wantStatus, recorder.Body.String())
			}

			response := decodeFailure(t, recorder)
			if response.Error.Code != test.wantCode {
				t.Errorf("code = %q, want %q", response.Error.Code, test.wantCode)
			}
			if response.Error.Message == "" {
				t.Error("message is empty, want something a person can read")
			}
		})
	}
}

func TestUnknownOperationErrorListsTheSupportedOnes(t *testing.T) {
	handler := newTestHandler(t)

	recorder := doRequest(t, handler, http.MethodPost, pathCalculate, `{"operation":"modulo","operands":[5,2]}`)
	response := decodeFailure(t, recorder)

	supported, found := response.Error.Details["supported"]
	if !found {
		t.Fatalf("details do not contain the supported operations: %v", response.Error.Details)
	}
	// JSON turns a list into []any, so the entries are checked one by one.
	list, ok := supported.([]any)
	if !ok || len(list) == 0 {
		t.Fatalf("supported = %v, want a non empty list", supported)
	}
}

func TestArityErrorReportsTheExpectedCount(t *testing.T) {
	handler := newTestHandler(t)

	recorder := doRequest(t, handler, http.MethodPost, pathCalculate, `{"operation":"root","operands":[9,4]}`)
	response := decodeFailure(t, recorder)

	// Numbers come back as float64 after decoding JSON into an any value.
	expected, ok := response.Error.Details["expected"].(float64)
	if !ok || expected != 1 {
		t.Errorf("details.expected = %v, want 1", response.Error.Details["expected"])
	}
	received, ok := response.Error.Details["received"].(float64)
	if !ok || received != 2 {
		t.Errorf("details.received = %v, want 2", response.Error.Details["received"])
	}
}

func TestCalculateRejectsUnusableBodies(t *testing.T) {
	handler := newTestHandler(t)

	tests := []struct {
		name string
		body string
	}{
		{"empty body", ``},
		{"not JSON at all", `hello`},
		{"unfinished object", `{"operation":"add",`},
		{"unknown field", `{"operation":"add","operand":[1,2]}`},
		{"operand is a string", `{"operation":"add","operands":["five",2]}`},
		{"operation is a number", `{"operation":5,"operands":[1,2]}`},
		{"two objects in one body", `{"operation":"add","operands":[1,2]}{"operation":"add","operands":[1,2]}`},
	}

	for i := 0; i < len(tests); i++ {
		test := tests[i]
		t.Run(test.name, func(t *testing.T) {
			recorder := doRequest(t, handler, http.MethodPost, pathCalculate, test.body)

			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400. body: %s", recorder.Code, recorder.Body.String())
			}

			response := decodeFailure(t, recorder)
			if response.Error.Code != codeInvalidRequest {
				t.Errorf("code = %q, want %q", response.Error.Code, codeInvalidRequest)
			}
		})
	}
}

func TestCalculateRejectsABodyThatIsTooLarge(t *testing.T) {
	handler := newTestHandler(t)

	// Far more operands than the 4 KB limit allows.
	body := `{"operation":"add","operands":[1,` + strings.Repeat("2,", 3000) + `3]}`

	recorder := doRequest(t, handler, http.MethodPost, pathCalculate, body)
	if recorder.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want 413. body: %s", recorder.Code, recorder.Body.String())
	}
}

func TestCalculateRejectsTheWrongContentType(t *testing.T) {
	handler := newTestHandler(t)

	request := httptest.NewRequest(http.MethodPost, pathCalculate,
		strings.NewReader(`{"operation":"add","operands":[1,2]}`))
	request.Header.Set("Content-Type", "text/plain")

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("status = %d, want 415. body: %s", recorder.Code, recorder.Body.String())
	}
}

func TestCalculateAcceptsAContentTypeWithACharset(t *testing.T) {
	handler := newTestHandler(t)

	request := httptest.NewRequest(http.MethodPost, pathCalculate,
		strings.NewReader(`{"operation":"add","operands":[1,2]}`))
	request.Header.Set("Content-Type", "application/json; charset=utf-8")

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200. body: %s", recorder.Code, recorder.Body.String())
	}
}

func TestOperationsListsEveryOperation(t *testing.T) {
	handler := newTestHandler(t)

	recorder := doRequest(t, handler, http.MethodGet, pathOperations, "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", recorder.Code)
	}

	var response operationsResponse
	err := json.Unmarshal(recorder.Body.Bytes(), &response)
	if err != nil {
		t.Fatalf("could not read the response: %v", err)
	}

	if len(response.Operations) != len(calculator.Builtins()) {
		t.Fatalf("got %d operations, want %d", len(response.Operations), len(calculator.Builtins()))
	}

	for i := 0; i < len(response.Operations); i++ {
		operation := response.Operations[i]
		if operation.Operation == "" || operation.Symbol == "" || operation.Arity < 1 {
			t.Errorf("operation %d is incomplete: %+v", i, operation)
		}
	}
}

// TestOperationsFollowsTheInjectedRegistry is the reason the registry is passed
// into NewRouter instead of being a global: the API reports exactly what it was
// given, so a smaller registry produces a smaller API.
func TestOperationsFollowsTheInjectedRegistry(t *testing.T) {
	registry := calculator.NewRegistry()
	err := registry.Register(calculator.Builtins()[3]) // divide
	if err != nil {
		t.Fatalf("Register returned an error: %v", err)
	}

	handler := newHandlerFor(registry)

	recorder := doRequest(t, handler, http.MethodGet, pathOperations, "")
	var response operationsResponse
	err = json.Unmarshal(recorder.Body.Bytes(), &response)
	if err != nil {
		t.Fatalf("could not read the response: %v", err)
	}

	if len(response.Operations) != 1 || response.Operations[0].Operation != "divide" {
		t.Fatalf("operations = %+v, want only divide", response.Operations)
	}

	// Addition is not registered, so the API must not accept it either.
	recorder = doRequest(t, handler, http.MethodPost, pathCalculate, `{"operation":"add","operands":[1,2]}`)
	if recorder.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400 for an operation that is not registered", recorder.Code)
	}
}

func TestHealthReportsTheVersion(t *testing.T) {
	handler := newTestHandler(t)

	recorder := doRequest(t, handler, http.MethodGet, pathHealth, "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", recorder.Code)
	}

	var response healthResponse
	err := json.Unmarshal(recorder.Body.Bytes(), &response)
	if err != nil {
		t.Fatalf("could not read the response: %v", err)
	}
	if response.Status != "ok" || response.Version != "test" {
		t.Errorf("health = %+v, want status ok and version test", response)
	}
}

func TestUnknownRouteReturnsJSON(t *testing.T) {
	handler := newTestHandler(t)

	recorder := doRequest(t, handler, http.MethodGet, "/api/v1/nope", "")
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", recorder.Code)
	}

	response := decodeFailure(t, recorder)
	if response.Error.Code != codeNotFound {
		t.Errorf("code = %q, want %q", response.Error.Code, codeNotFound)
	}
}

func TestWrongMethodReturnsTheAllowedOne(t *testing.T) {
	handler := newTestHandler(t)

	tests := []struct {
		name      string
		method    string
		path      string
		wantAllow string
	}{
		{"GET on calculate", http.MethodGet, pathCalculate, http.MethodPost},
		{"POST on operations", http.MethodPost, pathOperations, http.MethodGet},
		{"DELETE on health", http.MethodDelete, pathHealth, http.MethodGet},
	}

	for i := 0; i < len(tests); i++ {
		test := tests[i]
		t.Run(test.name, func(t *testing.T) {
			recorder := doRequest(t, handler, test.method, test.path, "")

			if recorder.Code != http.StatusMethodNotAllowed {
				t.Fatalf("status = %d, want 405", recorder.Code)
			}
			if recorder.Header().Get("Allow") != test.wantAllow {
				t.Errorf("Allow = %q, want %q", recorder.Header().Get("Allow"), test.wantAllow)
			}

			response := decodeFailure(t, recorder)
			if response.Error.Code != codeMethodNotAllowed {
				t.Errorf("code = %q, want %q", response.Error.Code, codeMethodNotAllowed)
			}
		})
	}
}

func TestEveryResponseIsJSON(t *testing.T) {
	handler := newTestHandler(t)

	tests := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{"success", http.MethodPost, pathCalculate, `{"operation":"add","operands":[1,2]}`},
		{"domain error", http.MethodPost, pathCalculate, `{"operation":"divide","operands":[1,0]}`},
		{"bad body", http.MethodPost, pathCalculate, `nope`},
		{"operations", http.MethodGet, pathOperations, ""},
		{"health", http.MethodGet, pathHealth, ""},
		{"not found", http.MethodGet, "/nope", ""},
		{"method not allowed", http.MethodGet, pathCalculate, ""},
	}

	for i := 0; i < len(tests); i++ {
		test := tests[i]
		t.Run(test.name, func(t *testing.T) {
			recorder := doRequest(t, handler, test.method, test.path, test.body)

			contentType := recorder.Header().Get("Content-Type")
			if !strings.HasPrefix(contentType, "application/json") {
				t.Errorf("Content-Type = %q, want application/json", contentType)
			}
			if recorder.Header().Get("X-Content-Type-Options") != "nosniff" {
				t.Error("X-Content-Type-Options header is missing")
			}
		})
	}
}
