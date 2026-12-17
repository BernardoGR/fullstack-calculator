# Prompts

The assignment asks to share the prompts used. This log records, chunk by chunk, what I asked an AI assistant (Claude Code) to do, my key prompts verbatim, and what I kept, changed or rejected from its output.

Entries are numbered in the order the work happened. That differs from the chunk numbers in [docs/PLAN.md](docs/PLAN.md), which the quoted prompts use ("Chunk 4: the frontend"), so each heading names its PLAN chunk.

## Entry format

```md
## <n>. <chunk title> (PLAN chunk <m>)

**Goal:** what this chunk set out to do.

**Key prompts (verbatim):**

> prompt text

**Outcome:**
- Accepted: ...
- Changed: ...
- Rejected: ...

**Commits:**
- `<hash>` <message>
```

---

<!-- Entries go below, newest last. -->

## 1. Repository scaffold (PLAN chunk 1)

**Goal:** set up the monorepo (Go module, Vite React TS app, test tooling, pinned toolchain), record the working rules and architecture in CLAUDE.md, and add README and PROMPTS.md skeletons. No calculator logic and no Docker yet.

**Key prompts (verbatim):**

> I'm building a take-home assignment for a Senior Software Engineer role at a fintech.
> Goal: a small, clean full-stack calculator that shows idiomatic Go, a well-tested
> React/TS frontend, and clear design reasoning. Correctness and clarity over features;
> budget is ~2–4 hours total.
>
> *(assignment text, saved as [docs/ASSIGNMENT.md](docs/ASSIGNMENT.md))*
>
> How we'll work:
> - Small, focused commits with conventional messages. Stop and show me the diff
>   before each commit; I approve it.
> - After each chunk, draft an entry for PROMPTS.md (goal, my key prompts verbatim,
>   what I accepted/changed/rejected, commit hash). I'll edit it.
>
> Architecture (my decisions):
> - Monorepo: /backend (Go, stdlib net/http with 1.22+ routing), /frontend (Vite + React + TS).
> - Backend is an API-only microservice: pure `calc` package (no HTTP), thin handlers,
>   sentinel errors mapped to 4xx, consistent JSON error envelope. Decimal arithmetic
>   (no float64 rounding issues); guard NaN/Inf. Binary ops + unary sqrt; percentage
>   semantics documented.
> - Frontend: calculator-style UI; chaining handled client-side by feeding the previous
>   result as the left operand (no expression parser — documented as an assumption).
>   API client isolated in its own module for mocking. Vitest + Testing Library.
> - Docker: docker-compose with two services: the Go API, and nginx serving the built
>   frontend and proxying /api to the API (same origin, no CORS). Each service has its
>   own multi-stage Dockerfile. In dev, Vite proxies /api to the backend.
>
> First task (plan mode first, then execute):
> 1. Scaffold the repo structure, .gitignore, Go module, Vite app.
> 2. Create CLAUDE.md with the rules and architecture above, so future sessions
>    start with this context.
> 3. Save the assignment text to docs/ASSIGNMENT.md.
> 4. README skeleton with the required sections (setup, run, API examples,
>    design decisions) as placeholders.
> 5. Empty PROMPTS.md with the entry format.
> Don't implement any calculator logic or Docker setup yet.

> Answers:
> - use asdf and a makefile to pin a newer version of of node and install whatever additional package you need
> - add Vitest and Testing Library now with empty test setup
> - the decimal library will be decided in the backend chunk
> - stub main.go is fine
> - keep initial commits local for review

> ok, go with those commits and push

**Outcome:**
- Accepted: the layout (`cmd/api`, `internal/calc`, `internal/httpapi`); the Vite dev proxy for `/api`; Vitest + Testing Library with jsdom and an empty setup; a Makefile covering setup, dev, test, coverage, lint and build; CLAUDE.md; the README skeleton.
- Changed: the AI's plan pinned Vite 6 to work around Node 20.11. I asked for asdf and a Makefile instead, which pinned Node 24 LTS and let the scaffold use current Vite. The AI also moved Go from 1.23 to 1.27 because 1.23 is past end of life.
- Rejected: naming a decimal library in CLAUDE.md now; it's deferred to the backend chunk.
- Caught before push: a stray 8 MB `go build` binary (`backend/api`) had slipped into the Go scaffold commit. It was removed from the local history before the first push.

**Commits:**
- `4688a28` chore: pin toolchain with asdf and add gitignore
- `547e38f` chore: scaffold Go module with API stub
- `1542c11` chore: scaffold Vite React TS frontend with Vitest
- `645f147` build: add Makefile for setup, dev, test and lint tasks
- `66017b4` docs: add CLAUDE.md, assignment, README skeleton and PROMPTS.md

## 2. Backend core: `internal/calc` (PLAN chunk 2)

**Goal:** the pure arithmetic package: exact decimal maths, every operation, sentinel errors, and tests close to 100% coverage. No HTTP code.

**Key prompts (verbatim):**

Before this chunk began, I asked for the work to be broken into chunks in a project plan ([docs/PLAN.md](docs/PLAN.md)), which is where "chunk 2" comes from:

> what do you suggest we should work on next?

> how about making a overall plan document of how we are breaking the project tasks?

> create the docs/PLAN.md file, commit and push

Then the chunk itself:

> Plan: make the plan for chunk 2

> the rules are good, go ahead with the plan.

**Outcome:**
- Accepted: the AI's recommendations of `cockroachdb/apd/v3` over `shopspring/decimal` (square root and powers built in, explicit rounding settings, condition flags), 34 digits with round-half-even, percent as "b% of a", whole-number exponents capped at ±1000, and the plan's package design (`Calculator` methods, `Op` + `Eval`, `Parse`/`Format`, fuzz test, runnable examples).
- Changed: while building, the AI moved operand validation into one `checkOperands` helper so that `Div`, `Pow` and `Sqrt` validate operands before their own domain checks. A probe of apd found that `0^-n` returns Infinity without raising a flag and `0^0` returns NaN, so `Pow` handles zero bases explicitly.
- Caught by tests: four expected values in the AI's first test tables were wrong (rounding of 2^±1000 and two formatting cases), and one test case did not apply to the unary `Sqrt`. The library's answers were right; the tables were fixed.
- Rejected: nothing.

**Commits:**
- `720af98` docs: add project plan with chunk breakdown (the project plan, made before this chunk)
- `130e149` feat(calc): add decimal parsing and formatting
- `e8deba8` feat(calc): add basic arithmetic operations
- `4af0e59` feat(calc): add power, percent and square root
- `8a1db7c` feat(calc): add Op dispatcher
- `df917ca` docs: note calc decisions in README and PLAN, add PROMPTS entry

## 3. Review process: pre-push review gate (between PLAN chunks 2 and 3)

**Goal:** an AI code review before changes leave the machine. A reviewer subagent finds problems and the main session fixes them. Then run that loop over the chunk 2 commits.

**Key prompts (verbatim):**

> let's improve our review process: add a hook that triggers a sub-agent that review your changes before you commit, then, the sub-agent returns any findings and you work on any issues or improvements.
>
> You can use this prompt structure for the review: "…"

The review prompt is kept word for word in `.claude/agents/code-reviewer.md`, under "Review instructions".

> leave commits 1-5 as they are, make 6-9 into 2 commits: the fix and code-reviewer gate and docs. Document these commit adjustments.

> note, see how i built it in ../[another project's path], see if that helps or not

> yes, rebuild it as a push gate. Update the documentation for it (in the existing commits if possible)

> you are overengineering, the thing does what it should. let's leave it there.

**How it works:**
- **Reviewer:** the `code-reviewer` subagent reviews everything not on `origin/main`. If nothing is blocking, it marks the reviewed git tree with `.claude/hooks/review-marker.sh`.
- **Gate:** `.claude/hooks/push-gate.sh`, a PreToolUse hook, blocks Claude's `git push` unless `HEAD^{tree}` was marked. The design is adapted from a gate I built for another project.
- **Limits:** it's a best-effort check that reads the command text, not a hard guarantee; unusual command shapes can slip past it. Pushes from my own terminal are the escape hatch. The tests are in `.claude/hooks/push-gate-test.sh`.

**Outcome:**
- **Review of the chunk 2 commits:** two findings, both fixed in `77c28ce`. `Percent` gave "out of range" when the intermediate `a × b` overflowed even though the result fit. `Format` printed numbers longer than 34 digits in full instead of in scientific notation.
- **Changed: commit size.** Planned commits 6–9 became two, and CLAUDE.md now asks for complete, self-contained commits.
- **Changed: gate design.**
  - **First version:** a pre-commit gate, which its own review showed was easy to bypass (`git add && git commit`). The AI had also claimed a fix that was never applied; the review caught it.
  - **Second version:** rebuilt as a push gate.
  - **Stopped there:** its review still lists ways around it (dry-run chaining, other refspecs, `git -P`). I chose to stop at "good enough" rather than switch to a native git `pre-push` hook.
- **Rejected:** the AI's proposal of a native git `pre-push` hook, as overengineering for this project.

**Commits:**
- `77c28ce` fix(calc): address code review findings for Percent and Format
- `1481bfd` chore: add code-review subagent and pre-push review gate

## 4. Decimal arithmetic ADR (follow-up to PLAN chunk 2)

**Goal:** record the core technical choice, decimal arithmetic with `cockroachdb/apd/v3`, as an architecture decision record, and settle where design rationale lives.

**Key prompts (verbatim):**

> Let's document the decimal arithmetic decision as an ADR, since it's the core
> technical choice of this project.
>
> *(…sections, context points and a draft comparison table…)*
>
> IMPORTANT: this table is from memory. Before writing, verify every cell
> against each library's current docs or source (pkg.go.dev or the module
> cache) and tell me what you corrected. Don't state anything you couldn't
> verify.
>
> *(…)*
>
> Plan first, show me the verification results, then write. Show me the diff
> before committing; one docs commit.

> yes, start with that

**Outcome:**
- Accepted: the ADR at [docs/adr/0001-decimal-arithmetic.md](docs/adr/0001-decimal-arithmetic.md) and the rule that design rationale lives in at most 2–3 ADRs under `docs/adr/` rather than an `ARCHITECTURE.md`.
- Changed: checking the table against the sources (Go 1.27.5 `math/big`, `apd/v3` v3.2.3, `shopspring/decimal` v1.6.0) corrected my draft. `shopspring/decimal` has both `Sqrt` and `Pow`, not just `Pow`. Its precision can be set per call, not only through the global `DivisionPrecision`; the real difference is that it counts places after the point and rounds half away from zero. It is still rejected, but for those reasons. Smaller corrections: `big.Float` precision is in bits, `big.Rat` rounds only in `FloatString`, and decimal128's exponent range is -6143 to 6144, not ±6144.
- Changed: the README gave "square root and powers built in" as the reason for picking `apd` over `shopspring/decimal`. That came from the AI's chunk 2 recommendation and isn't true of the current `shopspring` release, so the README reason was reworded. Entry 2 is left as it was, as a record of what was said then.
- Confirmed by a probe: apd gives `0^0` as NaN with an invalid-operation flag and `0^-n` as Infinity with no flag, which is why `Pow` handles a zero base itself.
- Rejected: nothing.

**Commits:**
- `9eaa398` docs: add ADR for decimal arithmetic

## 5. Backend HTTP API (PLAN chunk 3)

**Goal:** expose `calc` over HTTP with the standard library: one calculate endpoint, an operations listing, a health check, a single JSON error envelope, request limits and graceful shutdown.

**Key prompts (verbatim):**

> Plan: make the plan for Chunk 3 of the PLAN.md.
>
> Decisions: single POST /api/v1/calculate with {op, operands[]} as strings; result as string; error envelope {error:{code,message}}; 400 for malformed/invalid input, 422 for domain errors, 413 for oversized body, 500 opaque.
>
> add a GET /api/v1/operations. It lists what the calculator supports, so the frontend can build its keypad from the server instead of hardcoding it: 200 {"operations": [{"op": "add", "arity": 2}, ..., {"op": "sqrt", "arity": 1}]} The list comes from calc's operation tables
>
> Plan first.

> go ahead with the plan with the following clarifications:
> - use 422 for ErrOutOfRange
> - skip that content type
> - skip ADR for this, README is enough

> commit, review, fix (if applies), push

**Outcome:**
- Accepted: the plan as drafted. `calc.Operations()` lists the operations in a fixed order (the tables are maps, so iterating them would shuffle the keypad), with a test that the order list and the tables hold the same operations. A method-less pattern per path and a catch-all make 405 and 404 use the JSON envelope too; the mux would otherwise answer them in plain text.
- Changed: three open questions from the plan were settled. Every `out_of_range` is a 422, even for an input like `1e9999`; there is no `Content-Type` check (415); no ADR, the README holds the API rationale.
- Review before push, three findings, all fixed in a follow-up commit:
  - **Blocker:** some `pow` inputs (`1e-101 ^ 1000`, `1e200 ^ -1000`) returned an opaque 500 instead of 422 `out_of_range`. apd returns an error, even with no traps, when an internal exponent overflows, and `calc` checked that error before the condition flags. The bug was in chunk 2's `calc` code; the HTTP layer made it reachable. The flags are now checked first.
  - Trailing data after the object could be reported as `invalid_request` depending on what it was; it is now always `invalid_json`.
  - A second Ctrl-C during the 10-second drain was ignored; it now kills the process.
- Rejected: nothing.

**Commits:**
- `b07a4b4` feat(api): add calculate, operations and health endpoints
- `322d951` fix: address code review findings for the HTTP API

## 6. Frontend (PLAN chunk 4)

**Goal:** build the calculator UI in React and TypeScript: a phone-style keypad and display that chains operations like a pocket calculator, does no arithmetic in the browser, explains errors in plain words, and works with touch, mouse, keyboard and screen readers. Styling with Tailwind v4.

**Key prompts (verbatim):**

> Chunk 4: the frontend. The backend API is done and documented in the README
> (POST /api/v1/calculate, GET /api/v1/operations, error envelope with stable codes).
>
> Product: a calculator that feels like a real one: something you'd use on your
> phone, not a form with two inputs and a select. Clean, modern look; works well on
> mobile and desktop. Styling with Tailwind v4.
>
> What matters most, in this order:
> 1. Correct behaviour. Chaining works like a pocket calculator: the previous result
>    becomes the left operand of the next operation (no expression parser, no
>    precedence; already a documented assumption). Unary ops (sqrt) apply to the
>    current value. The server does all arithmetic; the client never computes.
> 2. Clear errors. Validate what the client can (e.g. malformed input) before calling
>    the API, and turn API errors into friendly messages using the error codes, not
>    the message text. Network failures shouldn't leave the UI in a broken state.
> 3. Testable structure. Calculator state logic separated from rendering so it can
>    be tested on its own; the API client stays isolated and mockable. UI tests go
>    through roles and labels, per CLAUDE.md.
> 4. Accessible and keyboard-friendly: real buttons, sensible labels for symbols,
>    results and errors announced to screen readers, and the keyboard works for
>    digits, operators, Enter, Backspace and Escape.
>
> Things I want the plan to decide and justify (keep the answers simple):
> - The state model and how chaining, "=", repeated operators, clear and backspace behave.
> - How the keypad uses GET /api/v1/operations (and what happens if that call fails).
> - How the percent key behaves; the README leaves calculator-style "200 + 10%"
>   semantics to the frontend.
> - How long results (up to 34 digits, or scientific notation) display without
>   breaking the layout.
> - Loading state while a request is in flight, and whether input is blocked meanwhile.
>
> Out of scope: history, themes beyond what's cheap, persistence, extra operations.
> This is the largest chunk, but keep it lean: build the core calculator well, and
> if something isn't asked for above, ask me first.
>
> Plan first. Then build in a few self-contained commits, update the README's
> frontend sections, and draft the PROMPTS.md entry.

> about your questions:
> 1) yes, add +- key
> 2) elaborate, why two? why not a single 2 by 1 "=" sign?

> yes, keep repeat, go ahead with the plan

> anything pending for plan item 4?

> add the Tailwind line, add the explicit 90% coverage threshold, add the prompts.md entry, then commit (with prompt entry as part of this commit, without the hash)

> review, fix (if applies) then push

**Outcome:**
- **Accepted:** the plan as drafted.
  - Calculator state is a pure reducer: an action that needs a result puts a request into the state, and a hook sends it and feeds the answer back, matched by id.
  - Input is ignored while a request is in flight, except AC, which cancels it.
  - A failed request changes nothing but the message, so `=` retries after a network error and the `0` of `5 ÷ 0` can be corrected.
  - The keypad layout is fixed on the client; `GET /api/v1/operations` only enables or disables keys, and every key stays enabled if that call fails.
  - `%` means "of the left operand" after `+`/`−` and "÷100" otherwise, built on the API's `percent`.
  - Long results step down in font size and wrap; they are never rounded on the client.
- **Changed: two additions I approved.**
  - **± key.** Without it a negative operand could not be typed. It flips the sign of the string, so the client still does no arithmetic.
  - **Repeating `=`.** `2 + 3 = =` gives 8, as on a pocket calculator. My question about "two `=` keys" came from the AI's ASCII sketch, which drew one two-row key as two cells; there is one key.
- **Changed: after asking what was still pending for the chunk.** I added a 90% coverage threshold, so `npm run coverage` now fails below it (checked by forcing 99%), and a Tailwind line in CLAUDE.md.
- **Changed: implementation differs from the plan in two places.**
  - The expression line (`200 +`) ellipsizes the left operand and always shows the operator, instead of shrinking like the value.
  - The 10-second timeout uses an `AbortController` with `setTimeout` instead of `AbortSignal.timeout`, so it does not depend on browser support and can be tested with fake timers.
- **Found in the browser check against the real API:** on a 375×667 phone the layout overflowed by about 25px. The display's minimum height is now smaller on phones only. The same check confirmed `0.1 + 0.2 = 0.3`, a 34-digit `1 ÷ 3` wrapping onto two lines, the ÷0 message, and a network failure with the API stopped, followed by a working retry after restarting it.
- **Review before push:** no code findings; the reviewer checked the client against the backend's handlers and `calc.Format` output. Four README sentences did not match the code, all fixed in a follow-up docs commit: ± right after an operator starts a negative number rather than flipping the shown value; the repeating `=` also applies to a new number typed after `=`; ⌫ does nothing right after an operator either; the spinner appears after 200 ms rather than fading in.
- **Rejected:** nothing.

**Commits:**
- `1321f61` feat(frontend): add API client and calculator state
- `f191fac` feat(frontend): add calculator UI with keyboard support
- `4e057ac` docs: match the README to the calculator's key behaviour

## 7. Docker (PLAN chunk 5)

**Goal:** make `docker compose up` serve the working app on one origin, with the Go API on a minimal image and nginx serving the built frontend and proxying `/api`. The images had to be small, non-root and reproducible, with healthchecks and startup ordering, and the README had to cover them.

**Key prompts (verbatim):**

> Chunk 5: Docker. Goal: `docker compose up` serves the working app on one origin,
> as already described in CLAUDE.md (Go API + nginx serving the built frontend and
> proxying /api; no CORS).
>
> What matters:
> - Small, secure images: multi-stage builds, minimal runtime image for the API,
>   non-root where it's cheap, no dev dependencies or source in the final images.
> - Reproducible builds: toolchain versions match .tool-versions; dependency
>   layers cached so code changes don't reinstall everything.
> - It works out of the box: healthchecks, the frontend waits for the API, and
>   the SPA routes and /api proxy behave the same as in dev.
> - README: how to run it and what each service does.
>
> Let the plan decide and justify: base images, how nginx is configured, ports
> and env vars, and whether tests or lint run inside the build.
>
> Out of scope: CI, registries, orchestration beyond compose. If something isn't
> asked for above, ask me first.
>
> Plan first. Then build in self-contained commits and draft the PROMPTS.md entry.

> yes, commit it and show me the next diff

> review, fix (if applies) then push

**Outcome:**
- **Accepted:** the plan as drafted.
  - The API image is distroless `static-debian13:nonroot`. The web image is `nginx-unprivileged` alpine-slim, which runs as uid 101 on 8080.
  - Builder images use the exact versions in `.tool-versions`, and a new `make lint` check fails if a Dockerfile drifts. Base images are pinned by tag, not digest, because digests freeze security patches unless a bot bumps them.
  - Tests and lint don't run in the image build; the frontend build still type-checks.
  - Distroless has no shell, so the API binary gets an `api healthcheck` subcommand.
  - The API isn't published to the host. The web port is `WEB_PORT`, default 8000, so it doesn't clash with `make dev-backend`.
  - nginx proxies `/api` by prefix with the path unchanged and falls back to `index.html`, mirroring the Vite dev server. It re-resolves the `api` name, so a restarted API container is picked up.
- **Changed: extras the AI asked about first, all approved.** Cache headers (hashed assets immutable, `index.html` no-cache), gzip, security headers with a strict CSP, and compose hardening (read-only root filesystem, all capabilities dropped, `no-new-privileges`).
- **Changed: found while verifying.**
  - The Docker engine here (24.0.7) ignores `--start-interval`, which needs Engine 25+, so `web` waited a full 10 s healthcheck interval. The interval is now 5 s.
  - With the API stopped, nginx waited up to its 60 s default to connect, so the UI showed the client's 10 s timeout message instead of "Can't reach the server". `proxy_connect_timeout 2s` makes it fail fast.
- **Verified:**
  - Image sizes: API 9.3 MB, web 19.3 MB.
  - Both containers healthy, `web` started after `api`, both root filesystems read-only.
  - JSON 404, 422 and 413 come back through the proxy.
  - The SPA fallback, cache headers, gzip and the security headers on assets.
  - nginx followed the API to a new IP without a restart.
  - The dependency layers stayed cached after a code change.
  - In the browser: `0.1 + 0.2 = 0.3`, the ÷0 message, no CSP violations, "Can't reach the server" with the API stopped, and a retry with `=` after restarting it.
- **Review before push:** no blockers. Two findings, both fixed in a follow-up commit:
  - The README and an nginx comment said the body-size limit was left entirely to the API. nginx's default 1 MB cap still answers bodies over 1 MB with its own HTML 413. The cap stays as a backstop, and the wording now says so.
  - `gzip_vary on` was missing, so gzipped assets marked `public, immutable` had no `Vary: Accept-Encoding` for shared caches.
- **Rejected:** nothing.

**Commits:**
- `57ce037` feat(api): add a healthcheck subcommand for container probes
- `4906fee` build: add Dockerfiles and compose for a one-origin deployment
- `b4ae7a2` fix: address code review findings for the Docker setup

## 8. Finishing (PLAN chunk 6)

**Goal:** make the repo ready for a reviewer who has never seen it. That meant a complete README, a coverage deliverable the reviewer can see without running anything, docs that match the code, a check from a clean clone, and a review of the whole project rather than the last diff.

**Key prompts (verbatim):**

> Chunk 6: finishing. Goal: the repo is ready for a reviewer who has never seen it.
>
> - README: complete every TODO and remove the work-in-progress banner. Add a short
>   overview with a screenshot, a simple request-flow diagram, a coverage summary
>   for both layers, and the assumptions in one place. Add a "Time spent" section
>   with placeholders; I'll fill in the numbers.
> - README, API decisions: expand the "One endpoint, operation as data" bullet so it
>   names the alternative and the trade-off, and list it in the assumptions too.
>   Use this text, adjusting only to match the code:
>
>   - **One endpoint, operation as data.** The brief asks for "endpoints for calculator
>     operations". I considered one route per operation (`POST /api/v1/add`, `/div`, ...)
>     and chose a single `POST /api/v1/calculate` that takes the operation name instead:
>     - Adding an operation is a change to `calc` alone; no new route, handler or client code.
>     - `GET /api/v1/operations` reads the same tables, so the server and the keypad
>       can't disagree about what exists.
>     - Validation, error mapping and the client are one path instead of seven near-copies.
>     Trade-off: per-operation routes are more self-describing in logs and docs. If
>     they were needed, they'd be thin aliases over the same `Eval` call.
>
> - Coverage report: make sure the deliverable is clear (how to generate it, and a
>   summary or committed report the reviewer can see without running anything).
> - PROMPTS.md: replace every "(this commit)" with the real hash, make entries
>   consistent, keep my prompts verbatim.
> - Consistency pass: README, CLAUDE.md, PLAN.md and the ADRs match the code as it
>   is now (statuses, commands, endpoints, versions). Point out anything that
>   contradicts; don't rewrite history in older PROMPTS entries.
> - Final check from a clean clone: setup, lint, tests and `docker compose up` all
>   work by following only the README. No stray files, secrets, local paths or
>   personal info in the repo.
> - Run the code-reviewer over the whole project, not just the last diff, and
>   bring me its findings before fixing anything.
>
> If something isn't asked for above (CI, new ADRs, refactors), ask me first.
> Plan first, then self-contained commits and the last PROMPTS.md entry.

> yes to all four, go ahead with the plan

> go ahead with the recommendations above, all the implementation docs etc for 6. Finishing

> yes, continue

**Outcome:**
- **Accepted:** the plan as drafted.
  - The whole-project review ran first, and its findings came to me before any fix.
  - The screenshot was taken with headless Chrome from a throwaway script outside the repo.
  - The coverage deliverable is a README summary plus HTML reports from `make coverage`. No generated report is committed, because it would go stale.
  - PROMPTS headings now name their PLAN chunk; the text of older entries is unchanged.
- **Changed: my one-endpoint text.** "No new route, handler or client code" isn't quite true: the keypad (`frontend/src/calculator/keys.ts`) needs a key for a new operation. The README now says "no new route, handler or API-client code. The keypad only needs a key for it."
- **Changed: the screenshot.** After `=` the display shows only `0.3`, which says little on its own, so the image shows the frames before and after `=` side by side. The first attempt to put them side by side, inside the app's own page, came out blank. The app's Content-Security-Policy blocked the inlined images, which confirms the CSP works.
- **Review of the whole project:** no blockers and no correctness or security bugs in the code. Seven findings:
  - **Fixed in code:** `"1e2147483648"` gave 400 `invalid_number` while `"1e9999"` gave 422 `out_of_range`, because apd can't parse an exponent beyond int32. The README describes `invalid_number` as "not a finite number", so this contradicted it. Well-formed numbers like that are now `out_of_range`.
  - **Documented instead of changed:** Go's `encoding/json` matches field names regardless of case and keeps the last of duplicate keys, so `{"op":"add","op":"sub",...}` evaluates `sub`.
  - **Fixed in docs and the Makefile:** `make help` hid seven sub-targets, though CLAUDE.md says it lists every target. The README's `go run ./cmd/api healthcheck` only worked from `backend/`. The rest (README TODOs, PLAN statuses, PROMPTS numbering and hashes) were already in the plan.
  - **About the review run itself:** the reviewer broke its own "never in the repo" rule by briefly writing a throwaway test file into `internal/calc`; it deleted the file in the same command, and nothing tracked changed. Auto mode also blocked its `review-marker.sh tree` step. That didn't matter for this review, which isn't the pre-push one and isn't meant to mark the tree.
- **Consistency pass:** CLAUDE.md still said the error envelope's shape was undecided, PLAN.md still said "distroless or scratch", and one PROMPTS heading repeated "5". The ADR matched the code. The README gained a request-flow diagram, the assumptions in one list, setup without asdf, and a note that the 1-second startup healthcheck polling needs Docker Engine 25 or later.
- **Verified from a clean clone, following the README:**
  - `make setup`, `lint`, `test`, `coverage` and `build` all passed, and the clone had no untracked files afterwards.
  - `docker compose up --build`: both containers healthy. Every curl example in the README gave the same output through nginx. The SPA fallback and the JSON 404 worked, and the UI showed `0.1 + 0.2 = 0.3` in headless Chrome.
  - Dev mode: `make dev-backend` and `make dev-frontend` worked, including a calculation through the Vite proxy and `api healthcheck` run from `backend/`.
  - The only noise was an npm notice about the optional macOS `fsevents` package's install script.
- **Not done:** tests for `cmd/api`'s `main` (the package is at 52.9%; the README says why), and CI. The git history records my personal email as the author; changing it would mean rewriting pushed history, so it stays.
- **Rejected:** rejecting duplicate or case-mismatched JSON keys in code. It needs a token pass before decoding, for requests the UI never sends, so the behaviour is documented instead.

**Commits:**
- `94423fe` fix(calc): report exponents beyond int32 as out of range
- `5d16a23` chore: bring CLAUDE.md, PLAN.md and the Makefile in line with the docs
- `01165e5` docs: complete the README for reviewers
- The commit that adds this entry isn't listed, since a commit can't contain its own hash.
