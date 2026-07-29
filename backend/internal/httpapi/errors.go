package httpapi

import (
	"errors"
	"net/http"

	"github.com/GunIsmail/ForSezzle/backend/internal/calculator"
)

// Error codes returned to the client. The client can branch on the code, while
// the message is only meant to be read by a person.
const (
	codeInvalidRequest   = "invalid_request"
	codeUnknownOperation = "unknown_operation"
	codeInvalidArity     = "invalid_arity"
	codeInvalidOperand   = "invalid_operand"
	codeDivisionByZero   = "division_by_zero"
	codeNegativeRoot     = "negative_square_root"
	codeUndefinedResult  = "undefined_result"
	codeOutOfRange       = "result_out_of_range"
	codeNotFound         = "not_found"
	codeMethodNotAllowed = "method_not_allowed"
	codeInternalError    = "internal_error"
)

// apiError is the body of every failed response.
type apiError struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Details map[string]any `json:"details,omitempty"`
}

// errorResponse wraps the error under an "error" key, so a client can tell a
// success from a failure by looking at the body alone.
type errorResponse struct {
	Error apiError `json:"error"`
}

// translateError converts a calculator error into a status code and a body.
//
// Bad input is 400. A request that was understood but has no mathematical
// answer, such as 1/0, is 422: the client sent a valid request, the maths just
// does not work out.
func (s *Server) translateError(err error) (int, apiError) {
	// errors.As checks whether err is an *ArityError and copies it into
	// arityErr, so its fields can be used in the response.
	var arityErr *calculator.ArityError
	if errors.As(err, &arityErr) {
		return http.StatusBadRequest, apiError{
			Code:    codeInvalidArity,
			Message: arityErr.Error(),
			Details: map[string]any{
				"operation": string(arityErr.Op),
				"expected":  arityErr.Expected,
				"received":  arityErr.Got,
			},
		}
	}

	if errors.Is(err, calculator.ErrUnknownOperation) {
		return http.StatusBadRequest, apiError{
			Code:    codeUnknownOperation,
			Message: err.Error(),
			Details: map[string]any{"supported": s.calculator.Names()},
		}
	}
	if errors.Is(err, calculator.ErrInvalidOperand) {
		return http.StatusBadRequest, apiError{Code: codeInvalidOperand, Message: err.Error()}
	}
	if errors.Is(err, calculator.ErrDivisionByZero) {
		return http.StatusUnprocessableEntity, apiError{Code: codeDivisionByZero, Message: err.Error()}
	}
	if errors.Is(err, calculator.ErrNegativeRoot) {
		return http.StatusUnprocessableEntity, apiError{Code: codeNegativeRoot, Message: err.Error()}
	}
	if errors.Is(err, calculator.ErrUndefinedResult) {
		return http.StatusUnprocessableEntity, apiError{Code: codeUndefinedResult, Message: err.Error()}
	}
	if errors.Is(err, calculator.ErrOutOfRange) {
		return http.StatusUnprocessableEntity, apiError{Code: codeOutOfRange, Message: err.Error()}
	}

	// An error that is not in the list above means this function is out of date,
	// which is a bug on the server. Do not show its text to the client.
	return http.StatusInternalServerError, apiError{
		Code:    codeInternalError,
		Message: "an unexpected error occurred",
	}
}
