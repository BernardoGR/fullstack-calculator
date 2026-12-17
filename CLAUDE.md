# CLAUDE.md

Context for AI-assisted sessions on this repo. Read this first.

## What this is

A take-home assignment for a Senior Software Engineer role at a fintech: a small full-stack calculator with a Go REST API and a React + TypeScript frontend. The full brief is in `docs/ASSIGNMENT.md`; the chunk-by-chunk plan and its status are in `docs/PLAN.md`.

Priorities: correctness and clarity over features. Total budget is about 2–4 hours, so keep scope tight and don't add features that weren't asked for.

## Working rules

- Plan first for any non-trivial chunk; execute only after the plan is approved.
- Commits are complete and self-contained: one logical change with its tests and the docs it affects, using Conventional Commit messages (`feat:`, `fix:`, `test:`, `docs:`, `chore:`, `build:`, `refactor:`). Don't split one change into many tiny commits; the reviewer needs the whole change to judge it.
- Before every commit, show the user the diff and wait for approval. Never commit without it.
- Don't push to the remote unless asked. Before every push, run the review loop:
  1. Run the `code-reviewer` subagent (`.claude/agents/code-reviewer.md`). It reviews everything not on `origin/main`: unpushed commits plus uncommitted changes.
  2. Fix its findings, or tell the user why one is rejected. If anything changed, run the reviewer again.
  3. When it finds no blocker, it marks the reviewed tree (`.claude/hooks/review-marker.sh`). Commit exactly that content, with nothing extra and no untracked leftovers, so `HEAD^{tree}` matches the marker.
  4. Push as its own command, never chained after a commit, merge, rebase or anything else that moves HEAD.
- A hook enforces this: `.claude/hooks/push-gate.sh` blocks a `git push` of this repo unless `HEAD^{tree}` was marked by the reviewer. Pushes that touch only docs (`docs/`, or `*.md` outside `.claude/`) and dry runs are exempt. Never work around the gate; if it misfires, tell the user. The user can always push from their own terminal.
- Fixes to commits that are already reviewed or pushed go in new commits on top. Don't rewrite those hashes.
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
- One consistent JSON error envelope for every error response, 404 and 405 included: `{"error":{"code","message"}}`, where `code` is stable and `message` is for people. The codes and statuses are listed in the README.
- Decimal arithmetic, not `float64`, so results like `0.1 + 0.2` are exact. Library: `cockroachdb/apd/v3`, at 34 digits with round-half-even. The arithmetic rules are in the `calc` package docs and the README. Guard NaN and Inf at the boundaries.
- Operations: binary (add, subtract, multiply, divide, power, percentage) and unary (sqrt). Percentage semantics must be documented explicitly in the README.
- Tests: table-driven, `go test -race ./...`, with coverage via `make coverage-backend`.

### Frontend (`frontend/`)

- Calculator-style UI (keypad and display) with basic mobile support.
- Chaining is client-side: the previous result becomes the left operand of the next operation. There is no expression parser or operator precedence; this is a documented assumption.
- All HTTP goes through one isolated API client module, so components and tests can mock it.
- Input validation and error display on the client. The server is still the source of truth for validation.
- Styling: Tailwind v4 via `@tailwindcss/vite`.
- Tests: Vitest + Testing Library (jsdom). Setup lives in `src/test/setup.ts`. Test behaviour through the UI (roles and labels), not implementation details.

### Integration

- Dev: the Vite dev server proxies `/api` to `http://localhost:8080` (override with `API_URL`).
- Docker: `compose.yaml` with two services, `api` (the Go API on distroless) and `web` (nginx serving the built frontend and proxying `/api` to `api`). The browser sees one origin, so no CORS is configured anywhere. Each service has its own multi-stage Dockerfile; the nginx config is in `frontend/nginx/`. The host port is `WEB_PORT` (default 8000). The Dockerfiles' `GO_VERSION` and `NODE_VERSION` must match `.tool-versions`, and `make lint` checks them.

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
make coverage       # coverage for both layers (HTML in backend/coverage.html, frontend/coverage/)
make lint           # gofmt, go vet, oxlint, tsc, Dockerfile versions
docker compose up --build   # full stack on http://localhost:8000
make build          # API binary and frontend bundle
bash .claude/hooks/push-gate-test.sh   # tests for the pre-push review gate
```
