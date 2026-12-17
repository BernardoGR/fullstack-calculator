package httpapi

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/BernardoGR/fullstack-calculator/backend/internal/calc"
)

func TestMapError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		err        error
		wantStatus int
		wantCode   string
		wantOK     bool
	}{
		{calc.ErrUnknownOp, 400, "unknown_operation", true},
		{calc.ErrArity, 400, "wrong_arity", true},
		{calc.ErrInvalidNumber, 400, "invalid_number", true},
		{calc.ErrDivisionByZero, 422, "division_by_zero", true},
		{calc.ErrNegativeSqrt, 422, "negative_sqrt", true},
		{calc.ErrNonIntegerExponent, 422, "non_integer_exponent", true},
		{calc.ErrExponentOutOfRange, 422, "exponent_out_of_range", true},
		{calc.ErrOutOfRange, 422, "out_of_range", true},
		{fmt.Errorf("operands[0]: %w", calc.ErrInvalidNumber), 400, "invalid_number", true},
		{errors.New("calc: unexpected invalid operation"), 500, "internal", false},
	}
	for _, tt := range tests {
		got, ok := mapError(tt.err)
		if got.Status != tt.wantStatus || got.Code != tt.wantCode || ok != tt.wantOK {
			t.Errorf("mapError(%v) = %d %q %v; want %d %q %v",
				tt.err, got.Status, got.Code, ok, tt.wantStatus, tt.wantCode, tt.wantOK)
		}
	}
}

// Every calc sentinel must have a mapping, or it would surface as a 500.
func TestMapErrorCoversAllSentinels(t *testing.T) {
	t.Parallel()

	sentinels := []error{
		calc.ErrInvalidNumber, calc.ErrOutOfRange, calc.ErrDivisionByZero,
		calc.ErrNegativeSqrt, calc.ErrNonIntegerExponent, calc.ErrExponentOutOfRange,
		calc.ErrUnknownOp, calc.ErrArity,
	}
	if len(sentinels) != len(calcErrors) {
		t.Errorf("calcErrors has %d entries, want %d", len(calcErrors), len(sentinels))
	}
	for _, err := range sentinels {
		if _, ok := mapError(err); !ok {
			t.Errorf("no mapping for %v", err)
		}
	}
}

func TestUnexpectedErrorIsLoggedNotSent(t *testing.T) {
	t.Parallel()

	var logs bytes.Buffer
	h := &handler{logger: slog.New(slog.NewTextHandler(&logs, nil))}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/calculate", nil)

	h.writeCalcError(rec, req, errors.New("secret internal detail"))

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
	if want := `{"error":{"code":"internal","message":"internal server error"}}` + "\n"; rec.Body.String() != want {
		t.Errorf("body = %s, want %s", rec.Body, want)
	}
	if !strings.Contains(logs.String(), "secret internal detail") {
		t.Errorf("log does not contain the error: %s", logs.String())
	}
}
