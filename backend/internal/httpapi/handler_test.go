package httpapi_test

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/BernardoGR/fullstack-calculator/backend/internal/calc"
	"github.com/BernardoGR/fullstack-calculator/backend/internal/httpapi"
)

func newHandler() http.Handler {
	return httpapi.NewHandler(calc.New(), slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func serve(t *testing.T, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	newHandler().ServeHTTP(rec, req)
	return rec
}

type errorBody struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// decodeStrict decodes a response body into v, failing on fields v lacks, so
// tests catch extra keys in a response.
func decodeStrict(t *testing.T, rec *httptest.ResponseRecorder, v any) {
	t.Helper()
	if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Errorf("Content-Type = %q, want application/json; charset=utf-8", ct)
	}
	dec := json.NewDecoder(rec.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		t.Fatalf("decoding response: %v", err)
	}
}

func TestCalculate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body string
		want string
	}{
		{"add is exact", `{"op":"add","operands":["0.1","0.2"]}`, "0.3"},
		{"sub", `{"op":"sub","operands":["5","7"]}`, "-2"},
		{"mul", `{"op":"mul","operands":["2.5","4"]}`, "10"},
		{"div rounds to 34 digits", `{"op":"div","operands":["1","3"]}`, "0.3333333333333333333333333333333333"},
		{"pow", `{"op":"pow","operands":["2","-2"]}`, "0.25"},
		{"percent", `{"op":"percent","operands":["200","10"]}`, "20"},
		{"sqrt", `{"op":"sqrt","operands":["2"]}`, "1.414213562373095048801688724209698"},
		{"scientific input", `{"op":"add","operands":["1e3","1"]}`, "1001"},
		{"whitespace around operands", `{"op":"mul","operands":[" 3 ","\t2"]}`, "6"},
		{"keys in any order", `{"operands":["1","2"],"op":"add"}`, "3"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rec := serve(t, http.MethodPost, "/api/v1/calculate", tt.body)
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200; body %s", rec.Code, rec.Body)
			}
			var got struct {
				Result string `json:"result"`
			}
			decodeStrict(t, rec, &got)
			if got.Result != tt.want {
				t.Errorf("result = %q, want %q", got.Result, tt.want)
			}
		})
	}
}

func TestCalculateErrors(t *testing.T) {
	t.Parallel()

	long := strings.Repeat("1", 101)
	tests := []struct {
		name       string
		body       string
		wantStatus int
		wantCode   string
	}{
		// The body is not one JSON value.
		{"empty body", ``, 400, "invalid_json"},
		{"syntax error", `{"op":`, 400, "invalid_json"},
		{"not json", `add 1 2`, 400, "invalid_json"},
		{"two objects", `{"op":"add","operands":["1","2"]}{}`, 400, "invalid_json"},
		{"trailing garbage", `{"op":"add","operands":["1","2"]} x`, 400, "invalid_json"},
		{"trailing object with a field", `{"op":"add","operands":["1","2"]}{"op":"x"}`, 400, "invalid_json"},
		{"trailing array", `{"op":"add","operands":["1","2"]}[1]`, 400, "invalid_json"},

		// Valid JSON that is not a valid request.
		{"array body", `[]`, 400, "invalid_request"},
		{"string body", `"add"`, 400, "invalid_request"},
		{"null body", `null`, 400, "invalid_request"},
		{"unknown field", `{"op":"add","operands":["1","2"],"precision":10}`, 400, "invalid_request"},
		{"missing op", `{"operands":["1","2"]}`, 400, "invalid_request"},
		{"empty op", `{"op":"","operands":["1","2"]}`, 400, "invalid_request"},
		{"missing operands", `{"op":"add"}`, 400, "invalid_request"},
		{"null operands", `{"op":"add","operands":null}`, 400, "invalid_request"},
		{"op is a number", `{"op":1,"operands":["1","2"]}`, 400, "invalid_request"},
		{"operands is a string", `{"op":"add","operands":"1"}`, 400, "invalid_request"},
		{"operands are JSON numbers", `{"op":"add","operands":[0.1,0.2]}`, 400, "invalid_request"},

		// Errors from calc that describe the request.
		{"unknown op", `{"op":"mod","operands":["1","2"]}`, 400, "unknown_operation"},
		{"op names are case-sensitive", `{"op":"ADD","operands":["1","2"]}`, 400, "unknown_operation"},
		{"too few operands", `{"op":"add","operands":["1"]}`, 400, "wrong_arity"},
		{"no operands", `{"op":"add","operands":[]}`, 400, "wrong_arity"},
		{"too many operands", `{"op":"sqrt","operands":["4","9"]}`, 400, "wrong_arity"},
		{"arity checked before operands", `{"op":"sqrt","operands":["x","y"]}`, 400, "wrong_arity"},
		{"not a number", `{"op":"add","operands":["1","abc"]}`, 400, "invalid_number"},
		{"empty operand", `{"op":"add","operands":["1",""]}`, 400, "invalid_number"},
		{"null operand", `{"op":"add","operands":["1",null]}`, 400, "invalid_number"},
		{"NaN", `{"op":"add","operands":["NaN","1"]}`, 400, "invalid_number"},
		{"Infinity", `{"op":"add","operands":["Infinity","1"]}`, 400, "invalid_number"},
		{"operand too long", `{"op":"add","operands":["` + long + `","1"]}`, 400, "invalid_number"},

		// Well-formed requests with no answer.
		{"division by zero", `{"op":"div","operands":["1","0"]}`, 422, "division_by_zero"},
		{"zero to a negative power", `{"op":"pow","operands":["0","-1"]}`, 422, "division_by_zero"},
		{"negative sqrt", `{"op":"sqrt","operands":["-4"]}`, 422, "negative_sqrt"},
		{"fractional exponent", `{"op":"pow","operands":["2","0.5"]}`, 422, "non_integer_exponent"},
		{"exponent too large", `{"op":"pow","operands":["2","1001"]}`, 422, "exponent_out_of_range"},
		{"result too large", `{"op":"mul","operands":["1e6000","1e6000"]}`, 422, "out_of_range"},
		{"input too large", `{"op":"add","operands":["1e9999","1"]}`, 422, "out_of_range"},
		{"input exponent beyond int32", `{"op":"add","operands":["1e2147483648","1"]}`, 422, "out_of_range"},
		{"power far out of range", `{"op":"pow","operands":["1e-101","1000"]}`, 422, "out_of_range"},

		// Oversized body.
		{"body too large", `{"op":"add","operands":["1","` + strings.Repeat(" ", 5000) + `"]}`, 413, "body_too_large"},
		{"trailing data too large", `{"op":"add","operands":["1","2"]}` + strings.Repeat(" ", 5000), 413, "body_too_large"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rec := serve(t, http.MethodPost, "/api/v1/calculate", tt.body)
			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d; body %s", rec.Code, tt.wantStatus, rec.Body)
			}
			var got errorBody
			decodeStrict(t, rec, &got)
			if got.Error.Code != tt.wantCode {
				t.Errorf("code = %q, want %q", got.Error.Code, tt.wantCode)
			}
			if got.Error.Message == "" {
				t.Error("message is empty")
			}
		})
	}
}

func TestCalculateErrorMessages(t *testing.T) {
	t.Parallel()

	tests := []struct {
		body string
		want string
	}{
		{`{"op":"add","operands":["1",2]}`, "operands[1] must be a string, not a number"},
		{`{"op":"add","operands":["1","2"],"x":1}`, `unknown field "x"`},
		{`{"op":"add","operands":["1","abc"]}`, `operands[1]: invalid number: "abc"`},
		{`{"op":"sqrt","operands":["1","2"]}`, "wrong number of operands: sqrt takes 1, got 2"},
		{`{"op":"div","operands":["1","0"]}`, "division by zero"},
	}
	for _, tt := range tests {
		rec := serve(t, http.MethodPost, "/api/v1/calculate", tt.body)
		var got errorBody
		decodeStrict(t, rec, &got)
		if got.Error.Message != tt.want {
			t.Errorf("%s: message = %q, want %q", tt.body, got.Error.Message, tt.want)
		}
	}
}

func TestOperations(t *testing.T) {
	t.Parallel()

	rec := serve(t, http.MethodGet, "/api/v1/operations", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	want := `{"operations":[` +
		`{"op":"add","arity":2},{"op":"sub","arity":2},{"op":"mul","arity":2},` +
		`{"op":"div","arity":2},{"op":"pow","arity":2},{"op":"percent","arity":2},` +
		`{"op":"sqrt","arity":1}]}` + "\n"
	if got := rec.Body.String(); got != want {
		t.Errorf("body = %s, want %s", got, want)
	}
}

func TestHealth(t *testing.T) {
	t.Parallel()

	for _, method := range []string{http.MethodGet, http.MethodHead} {
		rec := serve(t, method, "/healthz", "")
		if rec.Code != http.StatusOK {
			t.Errorf("%s /healthz: status = %d, want 200", method, rec.Code)
		}
	}
	rec := serve(t, http.MethodGet, "/healthz", "")
	var got map[string]string
	decodeStrict(t, rec, &got)
	if got["status"] != "ok" || len(got) != 1 {
		t.Errorf("body = %v, want {status: ok}", got)
	}
}

func TestRoutingErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		method, path string
		wantStatus   int
		wantCode     string
		wantAllow    string
	}{
		{http.MethodGet, "/api/v1/calculate", 405, "method_not_allowed", "POST"},
		{http.MethodPut, "/api/v1/calculate", 405, "method_not_allowed", "POST"},
		{http.MethodPost, "/api/v1/operations", 405, "method_not_allowed", "GET, HEAD"},
		{http.MethodDelete, "/healthz", 405, "method_not_allowed", "GET, HEAD"},
		{http.MethodGet, "/", 404, "not_found", ""},
		{http.MethodPost, "/api/v1/add", 404, "not_found", ""},
		{http.MethodPost, "/api/v1/calculate/", 404, "not_found", ""},
	}
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			t.Parallel()

			rec := serve(t, tt.method, tt.path, "")
			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if got := rec.Header().Get("Allow"); got != tt.wantAllow {
				t.Errorf("Allow = %q, want %q", got, tt.wantAllow)
			}
			var got errorBody
			decodeStrict(t, rec, &got)
			if got.Error.Code != tt.wantCode {
				t.Errorf("code = %q, want %q", got.Error.Code, tt.wantCode)
			}
		})
	}
}
