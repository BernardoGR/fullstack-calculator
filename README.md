# Full-Stack Calculator

A calculator with a Go REST API and a React + TypeScript frontend, built as a take-home assignment ([brief](docs/ASSIGNMENT.md)).

## Overview

A phone-style calculator: type a number, pick an operation, chain as many as you like. The browser never does arithmetic; every result comes from the Go API, which computes in exact decimals, so `0.1 + 0.2` is `0.3`. Operations: add, subtract, multiply, divide, power, percent and square root. It works with mouse, touch and keyboard.

![The calculator on a phone-sized screen: 0.1 + 0.2 before pressing =, and 0.3 after](docs/screenshot.png)

*`0.1 + 0.2` before `=` (left) and the exact `0.3` the API returns (right).*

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
| `GET /healthz` | Liveness check: `{"status":"ok"}` |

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

The choices a reader might not expect, in one place; the sections below give the reasons.

- **Chaining, no precedence.** Each operation runs as soon as the next operator is pressed, like a pocket calculator: `5 + 3 × 2 =` is `16`. There is no expression parser. ([Frontend](#frontend-frontend))
- **One endpoint, operation as data.** The brief asks for "endpoints"; there is one `POST /api/v1/calculate` that takes the operation name, not a route per operation. ([API](#api-backendinternalhttpapi))
- **Exact decimals, 34 significant digits, round half-even.** Only results that can't be exact (`1 ÷ 3`, `√2`) are rounded, once, to decimal128 precision. ([Arithmetic](#arithmetic-backendinternalcalc))
- **Range.** Inputs and results stay within decimal128's exponent range, about 10^±6144; inputs are at most 100 characters.
- **Percentage.** The API's `percent(a, b)` is "b percent of a". The `%` key builds the calculator meaning on top: `200 + 10 % =` is `220`, `200 × 10 % =` is `20`.
- **Powers** take whole-number exponents from -1000 to 1000; `0^0 = 1`.
- **No complex numbers:** the square root of a negative number is an error.
- **Numbers travel as JSON strings**, both ways; operands sent as JSON numbers are rejected.
- **JSON field names** follow Go's `encoding/json`: case-insensitive, and the last of duplicate keys wins.
- **The server does all the arithmetic and is the source of truth for validation.** The browser only checks that an operand is a well-formed number.
- **Stateless and same-origin.** No history, persistence or auth; no CORS, because dev and Docker both serve the app and the API on one origin.
- **Docker is for running the whole app locally**, not a production deployment: no TLS, registry or orchestration beyond compose.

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

- **One endpoint, operation as data.** The brief asks for "endpoints for calculator operations". I considered one route per operation (`POST /api/v1/add`, `/div`, ...) and chose a single `POST /api/v1/calculate` that takes the operation name instead:
  - On the server, adding an operation is a change to `calc` alone: no new route, handler or API-client code. The keypad only needs a key for it.
  - `GET /api/v1/operations` reads the same tables, so the server and the keypad can't disagree about what exists.
  - Validation, error mapping and the client are one path instead of seven near-copies.

  Trade-off: per-operation routes are more self-describing in logs and docs. If they were needed, they'd be thin aliases over the same `Eval` call.
- **Numbers as strings.** A JSON number is decoded as a binary float by most clients (JavaScript always), which would undo the decimal arithmetic before it starts. Operands sent as JSON numbers are rejected rather than converted.
- **400 or 422.** 400 means the request itself is wrong (bad JSON, unknown operation, a value that is not a number). 422 means the request is well-formed but the arithmetic has no answer (division by zero, square root of a negative). An operand outside the representable range (`1e9999`) is a 422 too, the same as a result outside it: every `out_of_range` has one status.
- **Thin handlers.** They decode, validate the shape, and call `calc`; `calc`'s sentinel errors are mapped to status and code in one table. Anything not in that table is a bug and becomes an opaque 500.
- **Standard library only.** `net/http` with Go 1.22 method patterns. The mux answers unmatched paths and methods in plain text, so a catch-all and a method-less pattern per path return them in the JSON envelope instead.
- **Versioned path.** `/api/v1` leaves room for a breaking change without breaking existing clients; `/healthz` is unversioned, as it is for infrastructure, not clients.

### Frontend (`frontend/`)

- **The server does all the arithmetic.** The client only edits the string being typed (digits, one decimal point, the sign) and sends operands as strings. Results are shown exactly as the API returns them, never rounded or reformatted.
- **Chaining, not expressions.** There is no expression parser and no operator precedence: each operation is sent as soon as the next operator is pressed, and its result becomes the left operand, like a pocket calculator. `5 + 3 × 2 =` is `(5 + 3) × 2 = 16`.
- **Key behaviour:**
  - Pressing another operator right after one replaces it: `5 + × 2 =` is `10`.
  - `=` with nothing typed reuses the shown value: `5 + =` is `10`. Pressing `=` again repeats the last operation: `2 + 3 = =` gives `5`, then `8`. The repeat also applies to a new number typed after `=`: `2 + 3 = 7 =` is `10`.
  - After `=`, an operator continues from the result; a digit replaces it with a new number.
  - `√` applies to the value on the display, typed or computed: `9 + 16 √ =` is `13`.
  - `±` flips the sign of the value on the display; right after an operator it starts a negative number instead: `5 + ± 3 =` is `2`.
  - `⌫` deletes the last character of a number being typed; it does nothing to a result or right after an operator. `AC` clears everything.
  - Typed numbers stop at 34 digits, the server's precision.
- **Percent key.** The API's `percent(a, b)` is "b% of a"; the key builds the calculator meaning on top of it. After `+` or `−` it is a percentage of the left operand: `200 + 10 %` turns `10` into `20` (`percent(200, 10)`), so `=` gives `220`. Otherwise it divides by 100: `200 × 10 %` turns `10` into `0.1` (`percent(1, 10)`), so `=` gives `20`; `50 %` alone is `0.5`.
- **Keypad from the server.** The layout (symbols, labels, positions) is fixed in the client. `GET /api/v1/operations` decides which operation keys are enabled: an operation the server does not list, or lists with a different arity, has its key disabled, not removed, so the grid never shifts. Until the list arrives, or if it cannot be loaded, every key stays enabled; if the server is down, the next calculation says so.
- **Errors.** Messages are chosen by the error `code`, never by the API's `message` text (for example `division_by_zero` shows "Can't divide by zero"). The client adds `network` (no response, or a proxy error page instead of the API's JSON) and `timeout` (10 seconds). A failed request changes nothing but the message: after a network error `=` retries, and after `5 ÷ 0 =` you can correct the `0`. The client checks each operand is a well-formed number before sending it; the server still validates everything.
- **While a request is in flight,** every key except `AC` is ignored, since typing ahead against a result you have not seen is ambiguous. A spinner appears only after 200 ms, so fast responses do not flicker. `AC` cancels the request, and a late response is ignored.
- **Long numbers** (up to 34 digits, or scientific notation such as `1.23E+42`) get a smaller font as they grow and wrap onto a second line instead of overflowing.
- **Accessibility.** Every key is a `<button>` with a spoken name ("divided by", "square root", "change sign"). Results and the pending operation are announced through a polite live region; errors use `role="alert"`. Focus rings are visible.
- **Structure.** `api/client.ts` is the only module that calls `fetch`. `calculator/state.ts` is a pure reducer: an action that needs a result puts a request into the state, and `useCalculator` sends it and feeds the answer back, matched by id. The reducer is tested with plain action sequences; the UI tests mock the client module and go through roles and labels.
- **Same origin in dev.** The Vite dev server proxies `/api` to the backend, so the browser sees one origin and no CORS is configured.

### Containers (`backend/Dockerfile`, `frontend/Dockerfile`, `compose.yaml`)

- **Multi-stage builds, small final images.** The API is a static binary (`CGO_ENABLED=0`, `-trimpath`) on `gcr.io/distroless/static-debian13:nonroot`: no shell, no package manager, about 9 MB in all. The frontend is built with Node, and only `dist/` is copied into `nginxinc/nginx-unprivileged` (alpine-slim, about 19 MB). Neither final image holds source code, `node_modules` or a compiler.
- **Non-root and read-only.** Both images run as unprivileged users (distroless `nonroot`, and nginx as uid 101 on port 8080). Compose also makes each root filesystem read-only (nginx gets a tmpfs `/tmp`), drops all Linux capabilities and sets `no-new-privileges`.
- **Reproducible builds.** The builder images use the exact Go and Node versions in `.tool-versions`, and `make lint` fails if a Dockerfile drifts from them. Dependencies come from `go.sum` and `package-lock.json` (`npm ci`), and `GOTOOLCHAIN=local` stops Go from fetching a different toolchain. Base images are pinned by tag, not digest. Digests would make builds byte-for-byte repeatable, but they also freeze OS security patches unless a bot such as Renovate bumps them; that's the next step once there is CI.
- **Cached layers.** Each Dockerfile copies the dependency manifests and installs from them before copying the source, so a code change reuses the installed dependencies. Build stages run on the host's platform (Go cross-compiles), so building for another architecture needs no emulation.
- **No tests in the image build.** Tests and lint belong in `make test lint` and, later, in CI. Running them in every image build would only slow it down. The frontend build still type-checks (`tsc -b`).
- **Healthchecks.** Distroless has no shell or `curl`, so the API binary checks itself (`api healthcheck`). Checks run every 5 seconds, and every second during startup on Docker Engine 25 or later.
- **nginx mirrors the dev proxy.** `/api` is proxied by prefix with the path unchanged, like the Vite proxy. Any other path that isn't a file gets `index.html`, like Vite's SPA fallback. nginx re-resolves the `api` name through Docker's DNS, so a restarted API container is picked up without restarting nginx. A stopped API fails within 2 seconds (`proxy_connect_timeout`) with a 504, which the UI shows as "Can't reach the server", instead of hanging past the client's 10-second timeout. nginx keeps its default 1 MB body cap as a backstop. The API's 4 KiB limit is far below it, so an oversized request gets the API's JSON 413; only a body over 1 MB gets nginx's own HTML 413.
- **Caching, compression and security headers.** Content-hashed files under `/assets/` are cached for a year, `index.html` is revalidated on every load, and text responses are gzipped (with `Vary: Accept-Encoding`, so shared caches keep the two versions apart). Every response carries `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer` and a strict Content-Security-Policy (`default-src 'self'`, no framing). The page loads nothing from other origins and has no inline scripts, so the policy needs no exceptions.

## Time spent

The brief suggests about 2–4 hours.

| Part | Time |
| --- | --- |
| 1. Repository scaffold | _h_ |
| 2. Arithmetic (`internal/calc`) and its decimal ADR | _h_ |
| Review process (code-review subagent and push gate) | _h_ |
| 3. HTTP API | _h_ |
| 4. Frontend | _h_ |
| 5. Docker | _h_ |
| 6. Finishing (README, consistency pass, final checks) | _h_ |
| **Total** | _h_ |

## AI usage

Prompts and how AI output was used are recorded in [PROMPTS.md](PROMPTS.md).
