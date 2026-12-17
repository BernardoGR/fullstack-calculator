// Package httpapi exposes the calculator over HTTP. Handlers only decode and
// validate requests, call package calc and encode the response; every error
// response uses the same JSON envelope (see [errorBody]).
package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/cockroachdb/apd/v3"

	"github.com/BernardoGR/fullstack-calculator/backend/internal/calc"
)

// maxBodyBytes bounds a request body. A valid request is far smaller:
// operands are at most 100 characters each.
const maxBodyBytes = 4 << 10

type handler struct {
	calc   *calc.Calculator
	logger *slog.Logger
	ops    operationsResponse
}

// NewHandler returns the API's routes:
//
//	POST /api/v1/calculate   evaluate one operation
//	GET  /api/v1/operations  list the supported operations and their arity
//	GET  /healthz            liveness check
//
// Unknown paths get a JSON 404 and known paths with the wrong method a JSON
// 405, so clients only ever see one error format.
func NewHandler(c *calc.Calculator, logger *slog.Logger) http.Handler {
	h := &handler{calc: c, logger: logger, ops: newOperationsResponse()}

	mux := http.NewServeMux()
	route(mux, http.MethodPost, "/api/v1/calculate", h.calculate)
	route(mux, http.MethodGet, "/api/v1/operations", h.operations)
	route(mux, http.MethodGet, "/healthz", h.health)
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusNotFound, "not_found", "no such endpoint")
	})
	return mux
}

// route registers fn for method and path, plus a method-less pattern on the
// same path that answers 405. The mux prefers the more specific
// method-qualified pattern, so the second one only sees other methods.
func route(mux *http.ServeMux, method, path string, fn http.HandlerFunc) {
	allow := method
	if method == http.MethodGet {
		allow = "GET, HEAD" // the mux routes HEAD to GET patterns
	}
	mux.HandleFunc(method+" "+path, fn)
	mux.HandleFunc(path, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Allow", allow)
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed; use "+allow)
	})
}

type calculateRequest struct {
	Op       string   `json:"op"`
	Operands []string `json:"operands"`
}

type calculateResponse struct {
	Result string `json:"result"`
}

func (h *handler) calculate(w http.ResponseWriter, r *http.Request) {
	var req calculateRequest
	if apiErr := decode(w, r, &req); apiErr != nil {
		writeAPIError(w, apiErr)
		return
	}
	if req.Op == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", `"op" is required`)
		return
	}
	if req.Operands == nil {
		writeError(w, http.StatusBadRequest, "invalid_request", `"operands" is required`)
		return
	}

	op, err := calc.ParseOp(req.Op)
	if err != nil {
		h.writeCalcError(w, r, err)
		return
	}
	// Checked before parsing, so a call with the wrong count reports that
	// rather than a problem with one of its operands.
	if arity := op.Arity(); len(req.Operands) != arity {
		h.writeCalcError(w, r, fmt.Errorf("%w: %s takes %d, got %d", calc.ErrArity, op, arity, len(req.Operands)))
		return
	}

	operands := make([]*apd.Decimal, len(req.Operands))
	for i, s := range req.Operands {
		d, err := calc.Parse(s)
		if err != nil {
			h.writeCalcError(w, r, fmt.Errorf("operands[%d]: %w", i, err))
			return
		}
		operands[i] = d
	}

	res, err := h.calc.Eval(op, operands...)
	if err != nil {
		h.writeCalcError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, calculateResponse{Result: calc.Format(res)})
}

type operationInfo struct {
	Op    string `json:"op"`
	Arity int    `json:"arity"`
}

type operationsResponse struct {
	Operations []operationInfo `json:"operations"`
}

// newOperationsResponse builds the operations listing once, from calc's
// operation tables.
func newOperationsResponse() operationsResponse {
	ops := calc.Operations()
	resp := operationsResponse{Operations: make([]operationInfo, len(ops))}
	for i, o := range ops {
		resp.Operations[i] = operationInfo{Op: string(o.Op), Arity: o.Arity}
	}
	return resp
}

func (h *handler) operations(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, h.ops)
}

func (h *handler) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// decode reads exactly one JSON object from the body into dst. Unknown
// fields, wrong types, trailing data and bodies over maxBodyBytes are
// rejected.
func decode(w http.ResponseWriter, r *http.Request, dst any) *apiError {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()

	err := dec.Decode(dst)
	if err == nil {
		// Anything after the object, even a second object, is an error.
		// Reading one token, not a value, keeps what follows from
		// deciding the error code.
		if _, err = dec.Token(); errors.Is(err, io.EOF) {
			return nil
		}
		var maxBytes *http.MaxBytesError
		if !errors.As(err, &maxBytes) {
			err = errors.New("trailing data")
		}
	}

	var (
		maxBytes  *http.MaxBytesError
		typeError *json.UnmarshalTypeError
	)
	switch {
	case errors.As(err, &maxBytes):
		return &apiError{http.StatusRequestEntityTooLarge, "body_too_large",
			fmt.Sprintf("request body must not exceed %d bytes", maxBytes.Limit)}
	case errors.As(err, &typeError):
		if typeError.Field == "" {
			return &apiError{http.StatusBadRequest, "invalid_request", "request body must be a JSON object"}
		}
		return &apiError{http.StatusBadRequest, "invalid_request", typeErrorMessage(typeError)}
	case strings.HasPrefix(err.Error(), "json: unknown field "):
		// encoding/json has no typed error for this case.
		return &apiError{http.StatusBadRequest, "invalid_request",
			"unknown field " + strings.TrimPrefix(err.Error(), "json: unknown field ")}
	default:
		return &apiError{http.StatusBadRequest, "invalid_json", "request body must be a single valid JSON object"}
	}
}

// typeErrorMessage explains a JSON value of the wrong type in a
// calculateRequest field: "operands[0] must be a string, not a number".
func typeErrorMessage(e *json.UnmarshalTypeError) string {
	field, want := e.Field, "of a different type"
	switch {
	case field == "op":
		want = "a string"
	case field == "operands":
		want = "an array of strings"
	case strings.HasPrefix(field, "operands."):
		field = "operands[" + strings.TrimPrefix(field, "operands.") + "]"
		want = "a string"
	}
	return fmt.Sprintf("%s must be %s, not a %s", field, want, e.Value)
}
