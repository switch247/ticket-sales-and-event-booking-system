# Web (React + Vite)

Frontend foundation for TicketFlow.

## Stack

- React 19 + TypeScript + Vite
- TanStack Router (code-based SPA routes) + TanStack Query
- Tailwind CSS + shadcn/ui components (`src/components/ui`)
- i18next with `en` and `am` locales
- Config-driven branding, API base URL, locale, currency, and timezone

## Commands

```bash
npm install
npm run dev     # http://localhost:5173, proxies /api to localhost:8080
npm run lint
npm run build
```

## Configuration

Branding and defaults live in `src/config/app.ts` and are overridable with:

```env
VITE_APP_NAME=TicketFlow
VITE_API_BASE_URL=/api/v1
VITE_DEFAULT_LOCALE=en
VITE_DEFAULT_THEME=system
```

`src/config/theme.ts` contains the theme presets. The header exposes locale and
light/dark controls.

## Current scope

This is the Phase 2 boilerplate only: public shell, event placeholder page, and
login UI. Auth wiring, API-generated types, guards, and role dashboards are later
phases.
