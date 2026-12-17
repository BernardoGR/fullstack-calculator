# Full-Stack Calculator

A calculator with a Go REST API and a React + TypeScript frontend, built as a take-home assignment ([brief](docs/ASSIGNMENT.md)).

> 🚧 Work in progress: the sections marked TODO are filled in as each part is built.

## Overview

TODO: what it does and a screenshot.

## Repository layout

```
backend/    Go API (stdlib net/http)
frontend/   Vite + React + TypeScript
docs/       assignment and supporting docs
```

## Prerequisites

- [asdf](https://asdf-vm.com) for the pinned toolchain in `.tool-versions` (Node 24 LTS, Go 1.27)
- `make`
- Docker with Compose (optional, for the full-stack container setup)

## Setup

```sh
make setup   # installs Node + Go via asdf, then Go modules and npm packages
```

TODO: notes for running without asdf.

## Running locally

### Backend

```sh
make dev-backend   # http://localhost:8080
```

The port comes from `PORT` (default `8080`). On Ctrl-C or `SIGTERM` the server stops taking new connections and gives in-flight requests up to 10 seconds to finish.

### Frontend

```sh
make dev-frontend  # http://localhost:5173, proxies /api to :8080
```

## Running with Docker

TODO

## API

All bodies are JSON. Numbers travel as **strings**, in both directions, so no value ever passes through a JSON number (a binary float in most clients) and loses precision.

| Method and path | Purpose |
| --- | --- |
| `POST /api/v1/calculate` | Evaluate one operation |
| `GET /api/v1/operations` | List the supported operations and how many operands each takes |
| `GET /healthz` | Liveness check: `{"status":"ok"}` |

### `POST /api/v1/calculate`

Request: `{"op": "<name>", "operands": ["<number>", ...]}`. Operands are plain or scientific notation (`"-12.5"`, `"1e3"`), at most 100 characters each; unknown fields are rejected and the body is limited to 4 KiB.

Response: `200 {"result": "<number>"}`, formatted as described under [Arithmetic](#arithmetic-backendinternalcalc).

| `op` | Operands | Result |
| --- | --- | --- |
| `add` | `a`, `b` | a + b |
| `sub` | `a`, `b` | a − b |
| `mul` | `a`, `b` | a × b |
| `div` | `a`, `b` | a ÷ b |
| `pow` | `a`, `b` | a ^ b, with b a whole number in [-1000, 1000] |
| `percent` | `a`, `b` | b percent of a: a × b ÷ 100 |
| `sqrt` | `a` | √a |

### `GET /api/v1/operations`

Lists the operations above, built from the same tables the calculator uses, so a client can build its keypad from the server instead of hardcoding it:

```json
{"operations": [{"op": "add", "arity": 2}, {"op": "sub", "arity": 2}, ..., {"op": "sqrt", "arity": 1}]}
```

### Errors

Every error response, including 404 and 405, has the same shape. `code` is stable and meant for programs; `message` is for people and may change.

```json
{"error": {"code": "division_by_zero", "message": "division by zero"}}
```

| Status | `code` | When |
| --- | --- | --- |
| 400 | `invalid_json` | The body is not exactly one JSON value (empty, malformed, trailing data) |
| 400 | `invalid_request` | Valid JSON but not a valid request: not an object, unknown field, wrong type (including operands sent as JSON numbers), missing `op` or `operands` |
| 400 | `unknown_operation` | `op` is not one of the names above (they are case-sensitive) |
| 400 | `wrong_arity` | Wrong number of operands for `op` |
| 400 | `invalid_number` | An operand is not a finite number, is empty, or is over 100 characters |
| 422 | `division_by_zero` | Division by zero, or zero to a negative power |
| 422 | `negative_sqrt` | Square root of a negative number |
| 422 | `non_integer_exponent` | `pow` with a fractional exponent |
| 422 | `exponent_out_of_range` | `pow` with an exponent outside [-1000, 1000] |
| 422 | `out_of_range` | An operand or the result is outside the decimal128 range (about 10^±6144) |
| 413 | `body_too_large` | Body over 4 KiB |
| 404 | `not_found` | Unknown path |
| 405 | `method_not_allowed` | Known path, wrong method; the `Allow` header lists the right one |
| 500 | `internal` | Unexpected error; details are logged, never sent |

### Examples

```sh
curl -s localhost:8080/api/v1/calculate -d '{"op":"add","operands":["0.1","0.2"]}'
# 200 {"result":"0.3"}

curl -s localhost:8080/api/v1/calculate -d '{"op":"div","operands":["1","3"]}'
# 200 {"result":"0.3333333333333333333333333333333333"}

curl -s localhost:8080/api/v1/calculate -d '{"op":"sqrt","operands":["2"]}'
# 200 {"result":"1.414213562373095048801688724209698"}

curl -s localhost:8080/api/v1/calculate -d '{"op":"div","operands":["1","0"]}'
# 422 {"error":{"code":"division_by_zero","message":"division by zero"}}

curl -s localhost:8080/api/v1/calculate -d '{"op":"add","operands":[0.1,0.2]}'
# 400 {"error":{"code":"invalid_request","message":"operands[0] must be a string, not a number"}}

curl -s localhost:8080/api/v1/operations
# 200 {"operations":[{"op":"add","arity":2},...,{"op":"sqrt","arity":1}]}
```

## Testing and coverage

```sh
make test       # backend + frontend unit tests
make coverage   # coverage reports for both layers
```

TODO: coverage summary.

## Design decisions and assumptions

### Arithmetic (`backend/internal/calc`)

The arithmetic lives in a package with no HTTP code, so it can be tested on its own and the API handlers stay thin.

- **Decimals, not floats.** Every number is an arbitrary-precision decimal ([`cockroachdb/apd`](https://github.com/cockroachdb/apd)), so `0.1 + 0.2` is exactly `0.3`. I picked `apd` over `shopspring/decimal` because its precision counts significant digits rather than places after the point, its rounding mode and exponent range are explicit settings, and it reports overflow and invalid operations as flags that the package turns into errors.
- **Precision and rounding.** Results keep 34 significant digits and round half-to-even ("banker's rounding"), the same settings as IEEE 754 decimal128. A result is rounded only when it can't be exact: `1 ÷ 3` gives `0.3333333333333333333333333333333333`.
- **Range.** Inputs and results must fit the decimal128 exponent range (up to about 10^6144 in magnitude); anything outside it is an "out of range" error. Inputs are limited to 100 characters.
- **NaN and Infinity never appear.** Non-finite inputs are rejected, and every operation's status flags are checked so no non-finite result can leak out.
- **Percentage.** `percent(a, b) = a × b ÷ 100`, meaning "b percent of a": `percent(200, 10) = 20`. The calculator-key style where `200 + 10%` gives `220` is left to the frontend.
- **Powers.** The exponent must be a whole number from -1000 to 1000 (`2.0` counts). Fractional exponents are rejected because negative bases have no real answer, and the cap bounds the work per request. `0^0 = 1`; zero to a negative power is a division-by-zero error.
- **Square root** of a negative number is an error; there are no complex numbers.
- **Errors** are fixed sentinel values (`ErrDivisionByZero`, `ErrNegativeSqrt`, `ErrOutOfRange`, ...) matched with `errors.Is`, so the HTTP layer can map each one to a status code.
- **Output format.** Trailing zeros are removed (`1.50` becomes `1.5`), zero has no sign, and scientific notation is used only below `1E-6` or from `1E+34` up.

Why decimals, why `apd` and what the alternatives were: [ADR 0001](docs/adr/0001-decimal-arithmetic.md).

### API (`backend/internal/httpapi`)

- **One endpoint, operation as data.** `POST /api/v1/calculate` takes the operation name rather than having one route per operation. Adding an operation is then a change to `calc` alone, and `GET /api/v1/operations` reads the same tables, so the server and the keypad cannot disagree about what exists.
- **Numbers as strings.** A JSON number is decoded as a binary float by most clients (JavaScript always), which would undo the decimal arithmetic before it starts. Operands sent as JSON numbers are rejected rather than converted.
- **400 or 422.** 400 means the request itself is wrong (bad JSON, unknown operation, a value that is not a number). 422 means the request is well-formed but the arithmetic has no answer (division by zero, square root of a negative). An operand outside the representable range (`1e9999`) is a 422 too, the same as a result outside it: every `out_of_range` has one status.
- **Thin handlers.** They decode, validate the shape, and call `calc`; `calc`'s sentinel errors are mapped to status and code in one table. Anything not in that table is a bug and becomes an opaque 500.
- **Standard library only.** `net/http` with Go 1.22 method patterns. The mux answers unmatched paths and methods in plain text, so a catch-all and a method-less pattern per path return them in the JSON envelope instead.
- **Versioned path.** `/api/v1` leaves room for a breaking change without breaking existing clients; `/healthz` is unversioned, as it is for infrastructure, not clients.

### Still to be written

TODO:

- Client-side chaining instead of an expression parser
- Same-origin deployment (Vite proxy in dev, nginx in Docker), so no CORS

## AI usage

Prompts and how AI output was used are recorded in [PROMPTS.md](PROMPTS.md).
