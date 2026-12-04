# TicketFlow — Testing & CI/CD

## Backend Verification (`apps/api`)
```powershell
cd apps/api
go build ./...
go vet ./...
go test -count=1 ./tests/unit/...
# PostgreSQL integration & concurrency tests (requires running Postgres):
go test -count=1 ./tests/integration/...
```

## Frontend Verification (`apps/web`)
```powershell
cd apps/web
npm test          # Vitest (React Testing Library + jsdom)
npm run build     # tsc -b && vite build
npm run lint      # eslint . --max-warnings=0
```

## CI/CD Pipelines
- **GitHub Actions (`.github/workflows/ci.yml`) & GitLab CI (`.gitlab-ci.yml`):**
  - Go build, `go vet`, unit & integration tests.
  - Frontend `npm ci`, `npm run lint`, `npm test`, `npm run build`.
  - Secret scanning via `gitleaks` (`.gitleaks.toml`).
