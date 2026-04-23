# AGENTS.md

## Scope

These instructions apply to all contributors and coding agents working in this repository.

## Development Rules

- Follow the backend architecture as layered MVC-style flow: **controller -> service -> DAO**.
- Keep HTTP handlers in `internal/httpapi/` thin; they should parse/validate request input, call services, and return HTTP responses.
- Keep business logic in `internal/services/`.
- Keep database access in `internal/dao/`; do not query `gorm.DB` directly from controllers.
- Reuse existing models in `internal/models/`; avoid duplicating domain structs unless a dedicated response DTO is needed.
- Do not introduce destructive git operations (`reset --hard`, force pushes, checkout discard) unless explicitly requested.
- Preserve existing behavior unless the task explicitly requests behavior changes.
- Make minimal, focused changes and keep file/function naming consistent with existing patterns.

## Code Style

### Go

- Always run `gofmt` on changed Go files.
- Prefer small functions with clear responsibility.
- Return early on errors; avoid deeply nested conditionals.
- Keep exported identifiers and package names idiomatic Go.
- Do not add comments for obvious code; add short comments only for non-obvious logic.
- Keep JSON and DB field tags aligned with existing naming conventions.

### Frontend (React/Vite in `fe/`)

- Follow existing component/file structure and naming.
- Keep API calls centralized under `fe/src/services/` when possible.
- Prefer clear state handling and avoid unnecessary abstractions.

## Lint and Verification

Run lint and formatting before finalizing changes.

### Backend

- Format: `gofmt -w <changed-go-files>`
- Build check: `go build ./...`
- If `golangci-lint` is installed in the environment, run: `golangci-lint run ./...`

### Frontend

From `fe/`:

- Lint: `npm run lint`
- Build: `npm run build`

## Run Commands

### Backend

- Start server: `go run ./cmd/server`

### Frontend

From `fe/`:

- Dev server: `npm run dev`
- Production build: `npm run build`
- Lint: `npm run lint`

## Architecture

- **Backend entry point**: `cmd/server/main.go`
- **App wiring**: `internal/app/run.go`
- **HTTP controllers**: `internal/httpapi/`
- **Business services**: `internal/services/`
- **Data access layer**: `internal/dao/`
- **Domain models**: `internal/models/models.go`

## Environment

Required environment variables are loaded by the backend config. Keep secrets out of source control (`.env` should not be committed).

## Notes

- Prefer validating inputs at controller boundaries.
- Keep service and DAO method signatures explicit and stable.
- When adding new features, maintain the same layering and dependency direction.
