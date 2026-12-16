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

TODO:

- Backend structure (pure `calc` package, thin handlers, sentinel errors)
- Decimal arithmetic and precision
- Percentage semantics
- Client-side chaining instead of an expression parser
- Same-origin deployment (Vite proxy in dev, nginx in Docker), so no CORS

## AI usage

Prompts and how AI output was used are recorded in [PROMPTS.md](PROMPTS.md).
