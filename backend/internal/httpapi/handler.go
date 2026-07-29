// Package httpapi exposes the calculator over a small JSON REST API.
//
// This package owns everything that has to do with HTTP: routing, decoding,
// status codes and CORS. The maths is left to the calculator package.
package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"

	"github.com/GunIsmail/ForSezzle/backend/internal/calculator"
)

// Endpoint paths. They are constants because the router and the fallback
// handler both need them and they must not drift apart.
const (
	pathCalculate  = "/api/v1/calculate"
	pathOperations = "/api/v1/operations"
	pathHealth     = "/healthz"
)

// fallbackMaxRequestBytes is only used when Options leaves the limit unset.
// The real value comes from the config package; this exists so a zero value
// cannot turn into "reject every request".
const fallbackMaxRequestBytes = 4096

// Calculator is what the HTTP layer needs from the calculator package.
//
// The interface is declared here, next to the code that uses it, instead of in
// the calculator package. That is the Go convention and it inverts the
// dependency: this package depends on a description of what it needs, not on a
// concrete type, so a test can pass a stand in.
type Calculator interface {
	Evaluate(name calculator.Op, operands ...float64) (float64, error)
	List() []calculator.Operation
	Names() []string
}

// Options is everything NewRouter needs.
//
// A struct is used instead of a list of parameters so a new setting does not
// change the signature and so each value is named at the call site.
type Options struct {
	// Calculator performs the arithmetic.
	Calculator Calculator
	// Version is reported by the health endpoint.
	Version string
	// AllowedOrigins lists the browser origins allowed to call the API.
	AllowedOrigins []string
	// MaxRequestBytes is the largest request body that will be read.
	MaxRequestBytes int64
}

// Server holds what the handlers need.
type Server struct {
	calculator      Calculator
	version         string
	maxRequestBytes int64
}

// calculateRequest is the body of POST /api/v1/calculate.
//
// Operands are a list instead of two fields called "a" and "b", so the same
// request shape works for one operand operations like square root. The number
// of operands is checked by the registry.
type calculateRequest struct {
	Operation string    `json:"operation"`
	Operands  []float64 `json:"operands"`
}

// calculateResponse repeats the request next to the result, so a client that
// has several requests in flight can tell the answers apart.
type calculateResponse struct {
	Operation string    `json:"operation"`
	Operands  []float64 `json:"operands"`
	Result    float64   `json:"result"`
}

// operationResponse is one entry of GET /api/v1/operations.
type operationResponse struct {
	Operation string `json:"operation"`
	Symbol    string `json:"symbol"`
	Arity     int    `json:"arity"`
	Summary   string `json:"summary"`
}

type operationsResponse struct {
	Operations []operationResponse `json:"operations"`
}

// healthResponse is the body of GET /healthz.
type healthResponse struct {
	Status  string `json:"status"`
	Version string `json:"version"`
}

// NewRouter builds the HTTP handler with all middleware applied.
func NewRouter(options Options) http.Handler {
	maxRequestBytes := options.MaxRequestBytes
	if maxRequestBytes <= 0 {
		maxRequestBytes = fallbackMaxRequestBytes
	}

	server := &Server{
		calculator:      options.Calculator,
		version:         options.Version,
		maxRequestBytes: maxRequestBytes,
	}

	mux := http.NewServeMux()
	// Since Go 1.22 the method can be part of the pattern, so a GET request to
	// a POST only endpoint never reaches the handler.
	mux.HandleFunc("POST "+pathCalculate, server.handleCalculate)
	mux.HandleFunc("GET "+pathOperations, server.handleOperations)
	mux.HandleFunc("GET "+pathHealth, server.handleHealth)
	mux.HandleFunc("/", server.handleFallback)

	// The outermost wrapper runs first: recoverPanic has to be outside so it
	// also catches a panic raised inside the logging middleware.
	return recoverPanic(logRequests(allowCORS(mux, options.AllowedOrigins)))
}

// handleCalculate runs one operation and returns its result.
func (s *Server) handleCalculate(w http.ResponseWriter, r *http.Request) {
	var request calculateRequest

	status, apiErr, ok := decodeJSON(w, r, &request, s.maxRequestBytes)
	if !ok {
		writeError(w, status, apiErr)
		return
	}

	// Accept " Add " as "add". The calculator package stays strict, the tidying
	// up is done here where the raw client input arrives.
	name := calculator.Op(strings.ToLower(strings.TrimSpace(request.Operation)))

	result, err := s.calculator.Evaluate(name, request.Operands...)
	if err != nil {
		status, apiErr := s.translateError(err)
		if status >= http.StatusInternalServerError {
			log.Printf("calculate failed unexpectedly: %v", err)
		}
		writeError(w, status, apiErr)
		return
	}

	writeJSON(w, http.StatusOK, calculateResponse{
		Operation: string(name),
		Operands:  request.Operands,
		Result:    result,
	})
}

// handleOperations lists the supported operations. The frontend builds its
// keypad from this, so it can never offer a button the backend does not know.
func (s *Server) handleOperations(w http.ResponseWriter, r *http.Request) {
	operations := s.calculator.List()
	list := make([]operationResponse, 0, len(operations))

	for i := 0; i < len(operations); i++ {
		list = append(list, operationResponse{
			Operation: string(operations[i].Name),
			Symbol:    operations[i].Symbol,
			Arity:     operations[i].Arity,
			Summary:   operations[i].Summary,
		})
	}

	writeJSON(w, http.StatusOK, operationsResponse{Operations: list})
}

// handleHealth is used by Docker and by anyone checking if the service is up.
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, healthResponse{Status: "ok", Version: s.version})
}

// handleFallback answers everything the routes above did not match.
//
// Without it net/http would reply with plain text, and a client that always
// parses JSON would fail on the error itself.
func (s *Server) handleFallback(w http.ResponseWriter, r *http.Request) {
	allowedMethods := map[string]string{
		pathCalculate:  http.MethodPost,
		pathOperations: http.MethodGet,
		pathHealth:     http.MethodGet,
	}

	method, isKnownPath := allowedMethods[r.URL.Path]
	if isKnownPath {
		w.Header().Set("Allow", method)
		writeError(w, http.StatusMethodNotAllowed, apiError{
			Code:    codeMethodNotAllowed,
			Message: fmt.Sprintf("%s is not allowed on %s, use %s", r.Method, r.URL.Path, method),
		})
		return
	}

	writeError(w, http.StatusNotFound, apiError{
		Code:    codeNotFound,
		Message: fmt.Sprintf("no route matches %s %s", r.Method, r.URL.Path),
	})
}

// decodeJSON reads the request body into target.
//
// It returns the status and the error to send when the body is not usable, so
// each handler does not have to interpret decoder errors itself.
func decodeJSON(w http.ResponseWriter, r *http.Request, target any, maxBytes int64) (int, apiError, bool) {
	contentType := r.Header.Get("Content-Type")
	if contentType != "" {
		// The header may carry a charset, e.g. "application/json; charset=utf-8".
		mediaType, _, _ := strings.Cut(contentType, ";")
		if strings.TrimSpace(mediaType) != "application/json" {
			return http.StatusUnsupportedMediaType, apiError{
				Code:    codeInvalidRequest,
				Message: "Content-Type must be application/json",
			}, false
		}
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)

	decoder := json.NewDecoder(r.Body)
	// Reject fields that are not part of the request, so a typo like "operand"
	// is reported instead of being silently ignored.
	decoder.DisallowUnknownFields()

	err := decoder.Decode(target)
	if err != nil {
		return decodeErrorMessage(err, maxBytes)
	}

	// A body must hold exactly one JSON object, not two glued together.
	err = decoder.Decode(&struct{}{})
	if !errors.Is(err, io.EOF) {
		return http.StatusBadRequest, apiError{
			Code:    codeInvalidRequest,
			Message: "request body must contain exactly one JSON object",
		}, false
	}

	return http.StatusOK, apiError{}, true
}

// decodeErrorMessage turns a decoder error into something the client can act on.
func decodeErrorMessage(err error, maxBytes int64) (int, apiError, bool) {
	var syntaxErr *json.SyntaxError
	var typeErr *json.UnmarshalTypeError
	var tooLargeErr *http.MaxBytesError

	if errors.As(err, &tooLargeErr) {
		return http.StatusRequestEntityTooLarge, apiError{
			Code:    codeInvalidRequest,
			Message: fmt.Sprintf("request body must not be larger than %d bytes", maxBytes),
		}, false
	}
	if errors.As(err, &syntaxErr) {
		return http.StatusBadRequest, apiError{
			Code:    codeInvalidRequest,
			Message: fmt.Sprintf("malformed JSON at position %d", syntaxErr.Offset),
		}, false
	}
	if errors.As(err, &typeErr) {
		return http.StatusBadRequest, apiError{
			Code:    codeInvalidRequest,
			Message: fmt.Sprintf("field %q must be of type %s", typeErr.Field, typeErr.Type),
		}, false
	}
	if errors.Is(err, io.EOF) {
		return http.StatusBadRequest, apiError{
			Code:    codeInvalidRequest,
			Message: "request body must not be empty",
		}, false
	}
	// An unfinished body, such as {"operation":"add", , stops mid object. That
	// is not a SyntaxError, it is an unexpected end of input.
	if errors.Is(err, io.ErrUnexpectedEOF) {
		return http.StatusBadRequest, apiError{
			Code:    codeInvalidRequest,
			Message: "malformed JSON, the body ends before the object is closed",
		}, false
	}
	if strings.HasPrefix(err.Error(), "json: unknown field ") {
		field := strings.TrimPrefix(err.Error(), "json: unknown field ")
		return http.StatusBadRequest, apiError{
			Code:    codeInvalidRequest,
			Message: fmt.Sprintf("unknown field %s", field),
		}, false
	}

	return http.StatusBadRequest, apiError{
		Code:    codeInvalidRequest,
		Message: "request body could not be read as JSON",
	}, false
}

// writeJSON sends a successful response.
func writeJSON(w http.ResponseWriter, status int, payload any) {
	body, err := json.Marshal(payload)
	if err != nil {
		// Nothing has been written yet, so a 500 can still be sent.
		log.Printf("could not encode response: %v", err)
		http.Error(w, `{"error":{"code":"internal_error","message":"an unexpected error occurred"}}`,
			http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)

	_, err = w.Write(body)
	if err != nil {
		// The client closed the connection, there is nothing left to do.
		log.Printf("could not write response body: %v", err)
	}
}

// writeError sends a failed response in the same shape every time.
func writeError(w http.ResponseWriter, status int, apiErr apiError) {
	writeJSON(w, status, errorResponse{Error: apiErr})
}
