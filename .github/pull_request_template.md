## Summary

Describe what changed and why.

## Type of Change

- [ ] Feature
- [ ] Bug fix
- [ ] Refactor / Performance
- [ ] Documentation / Tooling

## Database & Financial / RBAC Safety

- [ ] No breaking migration or schema drift (`apps/api/migrations/` matches GORM models)
- [ ] Financial math uses integer minor units (`BIGINT`) and balanced double-entry ledger entries
- [ ] Ownership, RBAC, and idempotency checks are enforced server-side

## Verification

- [ ] `cd apps/api && go build ./... && go vet ./... && go test -count=1 ./tests/unit/...`
- [ ] `cd apps/api && go test -count=1 ./tests/integration/...` (PostgreSQL)
- [ ] `cd apps/web && npm run lint && npm run build && npm test`
