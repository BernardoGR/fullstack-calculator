# CLAUDE.md

Context for AI-assisted sessions on this repo. Read this first.

## What this is

A take-home assignment for a Senior Software Engineer role at a fintech: a small full-stack calculator with a Go REST API and a React + TypeScript frontend. The full brief is in `docs/ASSIGNMENT.md`; the chunk-by-chunk plan and its status are in `docs/PLAN.md`.

Priorities: correctness and clarity over features. Total budget is about 2–4 hours, so keep scope tight and don't add features that weren't asked for.

## Working rules

- Plan first for any non-trivial chunk; execute only after the plan is approved.
- Small, focused commits with Conventional Commit messages (`feat:`, `fix:`, `test:`, `docs:`, `chore:`, `build:`, `refactor:`).
- Before every commit, show the diff and wait for approval. Never commit or push without it.
- Don't push to the remote unless asked.
- After each chunk, draft an entry in `PROMPTS.md` (format is at the top of that file): goal, key prompts verbatim, what was accepted / changed / rejected, commit hash(es). The user edits it.
- Keep the README in step with the code: setup, run commands, API examples and design decisions.

## Toolchain

- Versions are pinned in `.tool-versions` (asdf): Node 24 LTS, Go 1.27.
- `make setup` installs the toolchain and dependencies; `make help` lists every target.
- Package manager is npm (`package-lock.json` is committed; use `npm ci`).

## Architecture

Monorepo:

```
backend/    Go API (API-only microservice)
frontend/   Vite + React + TypeScript
docs/       assignment and supporting docs
```

### Backend (`backend/`)

- Stdlib only for HTTP: `net/http` with Go 1.22+ method and path routing (`mux.HandleFunc("POST /api/...", ...)`). No web framework.
- Layout:
  - `cmd/api`: `main`, wiring and config (env vars such as `PORT`)
  - `internal/calc`: pure arithmetic with no HTTP imports, fully unit-tested
  - `internal/httpapi`: thin handlers that decode, validate, call `calc` and encode
- Errors: `calc` returns sentinel errors (`ErrDivisionByZero`, ...). Handlers map them to 4xx with `errors.Is`. Unexpected errors become 500 without leaking internals.
- One consistent JSON error envelope for every error response. Its exact shape is decided in the backend chunk and documented in the README.
- Decimal arithmetic, not `float64`, so results like `0.1 + 0.2` are exact. Library: `cockroachdb/apd/v3`, at 34 digits with round-half-even. The arithmetic rules are in the `calc` package docs and the README. Guard NaN and Inf at the boundaries.
- Operations: binary (add, subtract, multiply, divide, power, percentage) and unary (sqrt). Percentage semantics must be documented explicitly in the README.
- Tests: table-driven, `go test -race ./...`, with coverage via `make coverage-backend`.

### Frontend (`frontend/`)

- Calculator-style UI (keypad and display) with basic mobile support.
- Chaining is client-side: the previous result becomes the left operand of the next operation. There is no expression parser or operator precedence; this is a documented assumption.
- All HTTP goes through one isolated API client module, so components and tests can mock it.
- Input validation and error display on the client. The server is still the source of truth for validation.
- Tests: Vitest + Testing Library (jsdom). Setup lives in `src/test/setup.ts`. Test behaviour through the UI (roles and labels), not implementation details.

### Integration

- Dev: the Vite dev server proxies `/api` to `http://localhost:8080` (override with `API_URL`).
- Docker (later chunk): docker-compose with two services, the Go API and nginx serving the built frontend and proxying `/api` to the API. The browser sees one origin, so no CORS is configured anywhere. Each service has its own multi-stage Dockerfile.

## Non-goals

- No expression parsing or operator precedence.
- No CORS middleware (same origin in dev and in Docker).
- No persistence, auth or history storage.

## Commands

```
make setup          # asdf toolchain + go mod download + npm ci
make dev-backend    # API on :8080
make dev-frontend   # Vite on :5173
make test           # all unit tests
make coverage       # coverage for both layers
make lint           # gofmt, go vet, oxlint, tsc
make build          # API binary and frontend bundle
```
