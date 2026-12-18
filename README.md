# Full-Stack Calculator

A calculator with a Go REST API and a React + TypeScript frontend, built as a take-home assignment ([brief](docs/ASSIGNMENT.md)).

## Overview

A phone-style calculator: type a number, pick an operation, chain as many as you like. The browser never does arithmetic; every result comes from the Go API, which computes in exact decimals, so `0.1 + 0.2` is `0.3`. Operations: add, subtract, multiply, divide, power, percent and square root. It works with mouse, touch and keyboard.

![The calculator on a phone-sized screen: 0.1 + 0.2 before pressing =, and 0.3 after](docs/screenshot.png)

*Left: `0.1 + 0.2` typed, before pressing **=**.*\
*Right: the result from the API, exactly `0.3` (floating-point maths would give `0.30000000000000004`).*

## Key decisions

- **Exact decimal arithmetic:** `cockroachdb/apd` instead of `float64`, and numbers travel as JSON strings so no float touches them on the way. ([ADR 0001](docs/adr/0001-decimal-arithmetic.md), [Arithmetic](#arithmetic-backendinternalcalc))
- **One endpoint, operation as data:** `POST /api/v1/calculate` takes the operation name instead of a route per operation. ([API](#api-backendinternalhttpapi))
- **Chaining on the client, no expression parser:** the keypad chains operations like a pocket calculator, and the server does all the arithmetic. ([Frontend](#frontend-frontend))
- **Errors as data too:** every error, 404 and 405 included, uses one JSON envelope with a stable `code`, and the UI picks its message by that code. ([Errors](#errors))

## Repository layout

```
backend/              Go API (stdlib net/http)
  cmd/api/              main: config, server, graceful shutdown, healthcheck subcommand
  internal/calc/        decimal arithmetic, no HTTP
  internal/httpapi/     handlers, routing, JSON error envelope
frontend/             Vite + React + TypeScript
  src/api/              the only module that calls fetch
  src/calculator/       keypad definition, state reducer, hook
  src/components/       display and keypad
  nginx/                nginx config for the Docker image
docs/                 assignment, project plan, ADRs, screenshot
compose.yaml          two-service stack: api + web
Makefile              setup, dev, test, coverage, lint, build (`make help` lists them)
PROMPTS.md            AI prompts and how their output was used
.claude/              AI assistant config: code-review subagent and pre-push review gate
```

## How a request flows

One calculation, from key press to display. In dev the proxy is the Vite dev server; in Docker it is nginx. Either way the browser sees one origin.

```mermaid
sequenceDiagram
    participant UI as Browser (React)
    participant P as Vite dev server or nginx
    participant H as httpapi handler
    participant C as calc
    UI->>P: POST /api/v1/calculate {"op":"add","operands":["0.1","0.2"]}
    P->>H: same request (/api proxied, path unchanged)
    H->>H: decode JSON, check op and operand count, calc.Parse each operand
    H->>C: Eval(add, 0.1, 0.2)
    C-->>H: 0.3, or a sentinel error (ErrDivisionByZero, ...)
    H-->>P: 200 {"result":"0.3"}, or 4xx {"error":{"code","message"}}
    P-->>UI: same response
    UI->>UI: show the result, or a message chosen by the error code
```

## Prerequisites

- [asdf](https://asdf-vm.com) for the pinned toolchain in `.tool-versions` (Node 24 LTS, Go 1.27)
- `make`
- Docker with Compose v2 (optional, for the full-stack container setup). Docker Engine 25 or later polls healthchecks every second during startup; older engines work but wait for the 5-second interval

## Setup

```sh
make setup   # installs Node + Go via asdf, then Go modules and npm packages
```

Without asdf: install Go 1.27.5 or newer (`backend/go.mod` requires it) and Node 24 any other way, put them on your `PATH`, then run `make deps` instead of `make setup`. Every other target works the same.

## Running locally

### Backend

```sh
make dev-backend   # http://localhost:8080
```

The port comes from `PORT` (default `8080`). On Ctrl-C or `SIGTERM` the server stops taking new connections and gives in-flight requests up to 10 seconds to finish.

`api healthcheck` (for example `cd backend && go run ./cmd/api healthcheck`) checks a running server instead of starting one: it requests `/healthz` on `127.0.0.1:$PORT` and exits `0` on a 200 and `1` otherwise. The Docker image uses it as its healthcheck, since the image has no shell or `curl`.

### Frontend

```sh
make dev-frontend  # http://localhost:5173, proxies /api to :8080
```

Start the backend first; set `API_URL` to proxy somewhere other than `http://localhost:8080`.

Keyboard: digits, `.` (or `,`), `+ - * / ^ %`, `Enter` or `=` for equals, `Backspace`, and `Escape` to clear. √ and ± are on the keypad only.

## Running with Docker

```sh
docker compose up --build   # http://localhost:8000
docker compose down
```

The whole app is served on one origin. The default host port is 8000 so it doesn't clash with `make dev-backend` on 8080; set `WEB_PORT` to pick another (`WEB_PORT=9000 docker compose up --build`).

| Service | Built from | What it does |
| --- | --- | --- |
| `api` | `backend/Dockerfile`: the Go binary on distroless | Serves the API on port 8080 inside the compose network. It isn't published to the host |
| `web` | `frontend/Dockerfile`: the built frontend on nginx | Serves the frontend and proxies `/api` to `api`, so the browser sees one origin, as with the Vite dev server |

- `web` starts only once `api` reports healthy. The API image checks itself with `/api healthcheck`; the nginx image fetches `/`. `docker compose ps` shows both.
- The [curl examples](#examples) work through nginx with `localhost:8000` in place of `localhost:8080`.
- Building the images doesn't run tests or lint; `make test lint` does.

## API

All bodies are JSON. Numbers travel as **strings**, in both directions, so no value ever passes through a JSON number (a binary float in most clients) and loses precision.

| Method and path | Purpose |
| --- | --- |
| `POST /api/v1/calculate` | Evaluate one operation |
| `GET /api/v1/operations` | List the supported operations and how many operands each takes |
| `GET /healthz` | Liveness check: `{"status":"ok"}`. Served by the API only (`:8080`), not proxied by nginx. |

### `POST /api/v1/calculate`

Request: `{"op": "<name>", "operands": ["<number>", ...]}`. Operands are plain or scientific notation (`"-12.5"`, `"1e3"`), at most 100 characters each; unknown fields are rejected and the body is limited to 4 KiB. Field names follow Go's `encoding/json`: they match regardless of case (`"OP"` is read as `op`), and if a key appears twice the last one wins.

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

Lists the operations above, built from the same tables the calculator uses (the `binaryOps` and `unaryOps` maps in `backend/internal/calc/op.go`), so a client can build its keypad from the server instead of hardcoding it:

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
make lint       # gofmt, go vet, oxlint, tsc, and Dockerfile versions against .tool-versions
```

The frontend coverage run fails if statements, branches, functions or lines drop below 90%. `go test` also runs `FuzzParse`'s seed corpus; to fuzz for real, `cd backend && go test -run='^$' -fuzz=FuzzParse ./internal/calc`.

### Coverage

`make coverage` prints a summary for each layer and writes HTML reports to `backend/coverage.html` and `frontend/coverage/index.html` (both gitignored). Measured at `94423fe`; the commits after it change only docs and the Makefile.

Backend, statement coverage (`go test -cover`):

| Package | Coverage |
| --- | --- |
| `internal/calc` | 100% |
| `internal/httpapi` | 100% |
| `cmd/api` | 52.9% |
| Total | 90.6% |

`cmd/api` is process wiring. `run` (start, serve, graceful shutdown) and the `healthcheck` subcommand are tested, at 80% and 90%. `main`, which calls `os.Exit`, and the `PORT` lookup are not.

Frontend, 105 tests (Vitest with v8 coverage):

| Statements | Branches | Functions | Lines |
| --- | --- | --- | --- |
| 96.4% | 95.6% | 100% | 99.4% |

## Design decisions and assumptions

### Assumptions

Other assumptions and limits, beyond the [key decisions](#key-decisions) above; the sections below give the reasons.

- **Precision.** 34 significant digits, round half-even. Only results that can't be exact (`1 ÷ 3`, `√2`) are rounded, once, to decimal128 precision. ([Arithmetic](#arithmetic-backendinternalcalc))
- **Range.** Inputs and results stay within decimal128's exponent range, about 10^±6144; inputs are at most 100 characters.
- **Percentage.** The `%` key follows the pocket-calculator convention (`200 + 10 % =` is `220`).
- **Powers** take whole-number exponents from -1000 to 1000; `0^0 = 1`.
- **No complex numbers:** the square root of a negative number is an error.
- **JSON numbers are rejected** as operands, not converted: operands must be strings.
- **JSON field names** follow Go's `encoding/json`: case-insensitive, and the last of duplicate keys wins.
- **Validation.** The server is the source of truth; the browser only checks that an operand is a well-formed number.
- **Stateless and same-origin.** No history, persistence or auth; no CORS, because dev and Docker both serve the app and the API on one origin.
- **Docker is for running the whole app locally**, not a production deployment: no TLS, registry or orchestration beyond compose.

### Arithmetic (`backend/internal/calc`)

The arithmetic lives in a package with no HTTP code, so it can be tested on its own and the API handlers stay thin.

- **Decimals, not floats.** Every number is an arbitrary-precision decimal ([`cockroachdb/apd`](https://github.com/cockroachdb/apd)), so `0.1 + 0.2` is exactly `0.3`. I picked `apd` over `shopspring/decimal` because its precision counts significant digits rather than places after the point, its rounding mode and exponent range are explicit settings, and it reports overflow and invalid operations as flags that the package turns into errors.
- **Precision and rounding.** Results keep 34 significant digits and round half-to-even ("banker's rounding"), the same settings as IEEE 754 decimal128. A result is rounded only when it can't be exact: `1 ÷ 3` gives `0.3333333333333333333333333333333333`.
- **Range.** Inputs and results must fit the decimal128 exponent range (up to about 10^6144 in magnitude); anything outside it is an "out of range" error. Inputs are limited to 100 characters.
- **NaN and Infinity never appear.** Non-finite inputs are rejected, and every operation's status flags are checked so no non-finite result can leak out.
- **Percentage.** `percent(a, b) = a × b ÷ 100`, meaning "b percent of a": `percent(200, 10) = 20`. The `%` key builds the calculator meaning on top of it; see the Frontend "Percent key" bullet.
- **Powers.** The exponent must be a whole number from -1000 to 1000 (`2.0` counts). Fractional exponents are rejected because negative bases have no real answer, and the cap bounds the work per request. `0^0 = 1`; zero to a negative power is a division-by-zero error.
- **Square root** of a negative number is an error; there are no complex numbers.
- **Errors** are fixed sentinel values (`ErrDivisionByZero`, `ErrNegativeSqrt`, `ErrOutOfRange`, ...) matched with `errors.Is`, so the HTTP layer can map each one to a status code.
- **Output format.** Trailing zeros are removed (`1.50` becomes `1.5`), zero has no sign, and scientific notation is used only below `1E-6` or from `1E+34` up.

Why decimals, why `apd` and what the alternatives were: [ADR 0001](docs/adr/0001-decimal-arithmetic.md).

### API (`backend/internal/httpapi`)

- **One endpoint, operation as data.** The brief asks for "endpoints for calculator operations". I considered one route per operation (`POST /api/v1/add`, `/div`, ...) and chose a single `POST /api/v1/calculate` that takes the operation name instead:
  - On the server, adding an operation is a change to `calc` alone: no new route, handler or API-client code. The keypad only needs a key for it.
  - `GET /api/v1/operations` reads the same operation tables (`calc/op.go`), so the server and the keypad can't disagree about what exists.
  - Validation, error mapping and the client are one path instead of seven near-copies.

  Trade-off: per-operation routes are more self-describing in logs and docs. They can be added on top of this design without replacing it; see [With more time](#with-more-time).
- **Numbers as strings.** A JSON number is decoded as a binary float by most clients (JavaScript always), which would undo the decimal arithmetic before it starts. Operands sent as JSON numbers are rejected rather than converted.
- **400 or 422.** 400 means the request itself is wrong (bad JSON, unknown operation, a value that is not a number). 422 means the request is well-formed but the arithmetic has no answer (division by zero, square root of a negative). An operand outside the representable range (`1e9999`) is a 422 too, the same as a result outside it: every `out_of_range` has one status.
- **Thin handlers.** They decode, validate the shape, and call `calc`; `calc`'s sentinel errors are mapped to status and code in one table. Anything not in that table is a bug and becomes an opaque 500.
- **Standard library only.** `net/http` with Go 1.22 method patterns. The mux answers unmatched paths and methods in plain text, so a catch-all and a method-less pattern per path return them in the JSON envelope instead.
- **Versioned path.** `/api/v1` leaves room for a breaking change without breaking existing clients; `/healthz` is unversioned, as it is for infrastructure, not clients.

### Frontend (`frontend/`)

- **The client never computes.** It only edits the number being typed and shows results exactly as the API returns them; long ones shrink and wrap instead of overflowing.
- **Pocket-calculator keys.** Chaining without precedence (`5 + 3 × 2 =` is `16`), a second operator replaces the first, `=` repeats the last operation, and `√` and `%` act on the value on the display. The full rules are a table of key sequences in `calculator/state.test.ts`, e.g. `['2 + 3 = = =', '11']`.
- **Percent key.** `b` is the number on the display; `a` is the left operand after `+` or `−`, otherwise `1`: `200 + 10 % =` is `220`, and `50 %` alone is `0.5`.
- **Keypad from the server.** The layout is fixed in the client; `GET /api/v1/operations` decides which keys are enabled. A key is disabled, never removed, so the grid doesn't shift; if the list can't load, every key stays enabled.
- **Errors by code.** Messages are chosen by the API's error `code`, not its text, plus client-side `network` and `timeout`. A failed request changes only the message, so `=` retries.
- **In-flight requests.** Every key but `AC` is ignored until the answer arrives; `AC` cancels it. A spinner appears only after 200 ms, so fast answers don't flicker.
- **Accessibility.** Real buttons with spoken names ("divided by", "square root"), a polite live region for results, `role="alert"` for errors, visible focus.
- **Structure.** `api/client.ts` is the only module that calls `fetch`; `calculator/state.ts` is a pure reducer tested with key sequences; UI tests mock the client and go through roles and labels.

### Containers (`backend/Dockerfile`, `frontend/Dockerfile`, `compose.yaml`)

- **Small, locked-down images.** Multi-stage builds: the API is a static binary on distroless (~9 MB), the frontend is `dist/` on unprivileged nginx (~19 MB); no source, `node_modules` or compiler in either. Both run as non-root with a read-only filesystem, no Linux capabilities and `no-new-privileges`.
- **Reproducible.** Builder images use the versions in `.tool-versions` (`make lint` checks they match), dependencies come from the lockfiles, and dependency layers are cached apart from the source.
- **nginx mirrors the dev proxy.** `/api` is proxied unchanged and other paths fall back to `index.html`, as with Vite. A stopped API fails fast with a 504, which the UI shows as "Can't reach the server".
- **Production-style headers.** Hashed assets are cached for a year, `index.html` is revalidated, text is gzipped, and every response carries `nosniff`, `Referrer-Policy` and a strict CSP.

Details such as timeouts, body limits and healthchecks are in the Dockerfiles and `frontend/nginx/`, with comments.

## AI usage

Claude Code wrote the implementation; I set the design, scope and decisions. Each part went through the same loop:

1. **Plan first.** The agent proposed a plan; I corrected it and settled the open questions before any code was written.
2. **Build** in self-contained commits, each with its tests.
3. **Review before push.** A separate code-review agent ([`.claude/agents/code-reviewer.md`](.claude/agents/code-reviewer.md)) reviewed all unpushed commits. Its findings were fixed in follow-up commits (`77c28ce`, `322d951`, `b4ae7a2`), and a hook stops the agent from pushing code the reviewer hasn't passed.
4. **Manual check** of the app in the browser.

My prompts, and what I accepted, changed or rejected from the AI's output, are in [PROMPTS.md](PROMPTS.md).

## Time spent

About six hours over two sessions. I kept the scope to what was asked and spent the extra on numeric correctness (`calc` and its [ADR](docs/adr/0001-decimal-arithmetic.md)) and on verification (see [AI usage](#ai-usage)).

## With more time

- **Per-operation routes.** `POST /api/v1/operations/{op}` as an extension of the [single endpoint](#api-backendinternalhttpapi): one handler using Go 1.22's `{op}` wildcard and the same `Eval` path, under the collection `GET /api/v1/operations` already lists. Gain: each operation gets its own path in logs, metrics and docs; cost: a second way to make the same request.
- **History.** I'd start on the client: keep past calculations in `localStorage`, so the history survives a reload and the API stays stateless. Server-side history would follow a user across devices, but it needs storage and some notion of identity, which makes it a separate service concern. Either way, `calc` and `/calculate` stay stateless: history records results, it doesn't take part in computing them.
