package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/BernardoGR/fullstack-calculator/backend/internal/calc"
)

// errorBody is the envelope of every error response:
//
//	{"error": {"code": "division_by_zero", "message": "division by zero"}}
//
// code is stable and meant for programs; message is for people and may
// change.
type errorBody struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// apiError is an error response that has not been written yet.
type apiError struct {
	Status  int
	Code    string
	Message string
}

// calcErrors maps calc's sentinel errors to responses. Problems with the
// request itself are 400; well-formed requests that have no answer are 422.
var calcErrors = []struct {
	err    error
	status int
	code   string
}{
	{calc.ErrUnknownOp, http.StatusBadRequest, "unknown_operation"},
	{calc.ErrArity, http.StatusBadRequest, "wrong_arity"},
	{calc.ErrInvalidNumber, http.StatusBadRequest, "invalid_number"},
	{calc.ErrDivisionByZero, http.StatusUnprocessableEntity, "division_by_zero"},
	{calc.ErrNegativeSqrt, http.StatusUnprocessableEntity, "negative_sqrt"},
	{calc.ErrNonIntegerExponent, http.StatusUnprocessableEntity, "non_integer_exponent"},
	{calc.ErrExponentOutOfRange, http.StatusUnprocessableEntity, "exponent_out_of_range"},
	{calc.ErrOutOfRange, http.StatusUnprocessableEntity, "out_of_range"},
}

// mapError turns an error from calc into a response. Any error that is not
// one of calc's sentinels is unexpected: it becomes an opaque 500, and ok is
// false so the caller logs it.
func mapError(err error) (resp *apiError, ok bool) {
	for _, e := range calcErrors {
		if errors.Is(err, e.err) {
			// Sentinel messages only describe the input, so they are safe
			// to send.
			return &apiError{e.status, e.code, err.Error()}, true
		}
	}
	return &apiError{http.StatusInternalServerError, "internal", "internal server error"}, false
}

// writeCalcError writes the response for an error from calc, logging the
// details of an unexpected one instead of sending them.
func (h *handler) writeCalcError(w http.ResponseWriter, r *http.Request, err error) {
	resp, ok := mapError(err)
	if !ok {
		h.logger.Error("unexpected error", "method", r.Method, "path", r.URL.Path, "err", err)
	}
	writeAPIError(w, resp)
}

func writeAPIError(w http.ResponseWriter, e *apiError) {
	writeError(w, e.Status, e.Code, e.Message)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorBody{errorDetail{Code: code, Message: message}})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	// The response types always encode; a failure here means the client
	// went away, and the status is already sent.
	_ = json.NewEncoder(w).Encode(v)
}
