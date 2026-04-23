# Telchat

Telchat is a Go backend + React frontend application for Telegram-assisted expense tracking.

## What It Does

- Provides REST APIs for auth, expenses, categories, budgets, and bot diagnostics.
- Supports passwordless authentication with phone verification codes.
- Stores expense data in PostgreSQL through GORM models.
- Includes a React/Vite frontend in `fe/`.

## Repository Layout

```text
cmd/                 Application entrypoints
internal/app/        Runtime wiring and server startup
internal/httpapi/    HTTP controllers (Gin handlers)
internal/services/   Business logic layer
internal/dao/        Data access layer (DB queries)
internal/models/     Domain and persistence models
internal/auth/       JWT helpers
internal/bot/        Bot service integration
internal/config/     Environment/config loading
internal/db/         Database connection bootstrap
fe/                  React frontend
```

## Requirements

- Go 1.22+ (or compatible with `go.mod`)
- PostgreSQL
- Node.js 18+ (for frontend)

## Environment

Create a `.env` file with required values:

```env
DATABASE_URL=postgres://user:pass@localhost:5432/telchat?sslmode=disable
SECRET_KEY=replace-with-strong-secret
ALGORITHM=HS256
ACCESS_TOKEN_MINS=60
HOST=0.0.0.0
PORT=8000

# Optional bot/AI settings depending on deployment
TELEGRAM_API_ID=
TELEGRAM_API_HASH=
OPENAI_API_KEY=
OPENAI_BASE_URL=
OPENAI_MODEL=
```

## Run

Backend:

```bash
go run ./cmd/server
```

Frontend:

```bash
cd fe
npm install
npm run dev
```

## Verification Commands

Backend checks:

```bash
gofmt -w <changed-go-files>
go build ./...
# optional if installed
golangci-lint run ./...
```

Frontend checks:

```bash
cd fe
npm run lint
npm run build
```

## Notes

- Keep architecture layered: `controller -> service -> DAO`.
- Do not commit secrets from `.env`.
- See `AGENTS.md` for contributor and coding-agent rules.
