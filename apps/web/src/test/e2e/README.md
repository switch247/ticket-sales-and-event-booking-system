# End-to-End Tests (Playwright)

This directory is reserved for browser E2E tests and is excluded from Vitest (`npm test`).

## Setup (when running Playwright locally or in CI)

```bash
npm install -D @playwright/test
npx playwright install chromium
npx playwright test src/test/e2e
```
