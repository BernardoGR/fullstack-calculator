# Project plan: how the calculator is broken into chunks

Each chunk: plan, then build, then the diff is reviewed before each commit, then a PROMPTS.md entry. This file's status is updated as chunks finish.

## 1. Repository scaffold (done)
- Toolchain pinned with asdf, Makefile, Go module, Vite + Vitest, CLAUDE.md, README and PROMPTS skeletons

## 2. Backend core: `internal/calc` (done)
- Decided: `cockroachdb/apd/v3`; 34 digits with round-half-even; percent means "b% of a"; whole-number exponents in [-1000, 1000]
- Add, subtract, multiply, divide, power, percent and square root, using sentinel errors for divide by zero, negative square root, an exponent that is out of range, and overflow
- Done when: table-driven tests pass and coverage is close to 100%

## 3. Backend HTTP: `internal/httpapi` + `cmd/api` (done)
- Decided: one `POST /api/v1/calculate` with `{op, operands[]}`; numbers as strings both ways; envelope `{"error":{"code","message"}}`; 400 for malformed or invalid input, 422 for arithmetic with no answer (including every out-of-range), 413 over 4 KiB, opaque 500; no Content-Type check; no ADR (the README covers it)
- Added: `GET /api/v1/operations`, built from `calc`'s operation tables, so the frontend can build its keypad from the server
- Routing with Go 1.22+, request size limit, reject unknown fields, JSON error format (404 and 405 included), mapping errors to 4xx/500, `GET /healthz`, graceful shutdown
- Done when: handler tests with `httptest` pass and the README has the API section with curl examples

## 4. Frontend (done)
- Decided: a pure reducer with server-side arithmetic only, pocket-calculator chaining with a repeating `=`, a ± key, a calculator-style `%` built on the API's `percent`, a fixed keypad whose keys are enabled from `GET /api/v1/operations` (all enabled if that call fails), input blocked while a request is in flight, messages chosen by error code, failures that keep the state, Tailwind v4
- API client module, calculator state handling (chaining, input validation), keypad and display components, works on mobile
- Done when: tests through the UI pass with the API client mocked, and coverage passes

## 5. Docker (done)
- Decided: distroless `static-debian13:nonroot` for the API with an `api healthcheck` subcommand; `nginx-unprivileged` alpine-slim for the web; builder versions pinned to `.tool-versions` (checked by `make lint`), tags rather than digests; no tests in the image build; host port `WEB_PORT` (default 8000), API not published; read-only, no capabilities, `no-new-privileges`; nginx cache headers, gzip and a strict CSP
- Multi-stage Dockerfile for the API (distroless) and for nginx serving the frontend and proxying `/api`; docker-compose
- Done when: `docker compose up` serves the working app on one origin

## 6. Finishing (done)
- Decided: a whole-project code review before the docs; its findings fixed (exponents beyond int32 are `out_of_range`, not `invalid_number`) or documented (Go's case-insensitive, last-duplicate-wins JSON field names); a README coverage summary plus HTML reports from `make coverage`, nothing generated committed; one ADR is enough
- README: screenshot, request-flow diagram, coverage summary, assumptions in one place, time spent; CLAUDE.md and this plan checked against the code
- Resolved: no `docs/ARCHITECTURE.md`. Design rationale lives in ADRs under `docs/adr/`, at most 2–3, one per decision that took real thought (only one was needed: [0001, decimal arithmetic](adr/0001-decimal-arithmetic.md))
- Last end-to-end check from a clean clone (setup, lint, tests, `docker compose up`), PROMPTS.md tidied up

## Notes
- Chunks 2 and 3 are the ones reviewers look at hardest; if time runs short, cut from 5 and 6 first
- Optional stretch, only if time is left: GitHub Actions CI running `make lint test` (not done)
