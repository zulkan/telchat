# CLAUDE.md

Reference notes for coding assistants operating in this repository.

## Project Type

Go backend + React/Vite frontend.

## Key Commands

Backend:

- Run: `go run ./cmd/server`
- Format: `gofmt -w <changed-go-files>`
- Build: `go build ./...`
- Lint (if installed): `golangci-lint run ./...`

Frontend (`fe/`):

- Install: `npm install`
- Dev: `npm run dev`
- Lint: `npm run lint`
- Build: `npm run build`

## Architecture

Use layered MVC-style flow:

1. Controller (`internal/httpapi/`)
2. Service (`internal/services/`)
3. DAO (`internal/dao/`)

Additional packages:

- `internal/models/` domain/persistence models
- `internal/auth/` JWT helpers
- `internal/bot/` bot integration service
- `internal/config/` configuration loading
- `internal/db/` DB connection bootstrap
- `internal/app/` runtime wiring/startup

## Working Rules

- Keep handlers thin; parse/validate and delegate to services.
- Keep business logic in services.
- Keep DB queries in DAO; avoid direct `gorm.DB` usage in controllers.
- Preserve existing behavior unless explicitly requested to change it.
- Keep changes minimal and consistent with existing naming patterns.
