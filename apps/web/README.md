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

Phase 3 implemented: auth provider with token bootstrap, role-based guards,
login/register pages, dashboard, and the admin organizer approval queue.
Phase 4+ (events catalog, bookings, tickets) are upcoming.

### Routes

| Path | Access | Description |
|------|--------|-------------|
| `/` | Public | Home page |
| `/events` | Public | Event catalog placeholder |
| `/login` | Public | Sign in |
| `/register` | Public | Create attendee/organizer account |
| `/dashboard` | Authenticated | User account + organizer profile status |
| `/admin/organizers` | Admin only | Organizer approval queue (approve/reject) |

Admin-only routes are guarded by `RequireAuth role="admin"`. Authenticated routes use
`RequireAuth` (any role).
