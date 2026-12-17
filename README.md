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

TODO: configuration (env vars).

### Frontend

```sh
make dev-frontend  # http://localhost:5173, proxies /api to :8080
```

## Running with Docker

TODO

## API

TODO: endpoints, request and response shapes, error envelope, status codes.

### Examples

TODO: curl examples.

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

### Still to be written

TODO:

- API format and how errors map to status codes
- Client-side chaining instead of an expression parser
- Same-origin deployment (Vite proxy in dev, nginx in Docker), so no CORS

## AI usage

Prompts and how AI output was used are recorded in [PROMPTS.md](PROMPTS.md).
