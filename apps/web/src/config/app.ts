export type AppLocale = "en" | "am"
export type ThemeMode = "light" | "dark" | "system"

function envValue(value: string | undefined, fallback: string): string {
  return value && value.trim() !== "" ? value : fallback
}

/**
 * Single source of truth for product branding. Change these values (or the
 * matching VITE_* variables) without touching components.
 */
export const appConfig = {
  name: envValue(import.meta.env.VITE_APP_NAME, "TicketFlow"),
  shortName: envValue(import.meta.env.VITE_APP_NAME, "TicketFlow"),
  description: "Discover events and book tickets in Ethiopia.",
  apiBaseUrl: envValue(import.meta.env.VITE_API_BASE_URL, "http://localhost:8080/api/v1"),
  defaultLocale: envValue(import.meta.env.VITE_DEFAULT_LOCALE, "en") as AppLocale,
  defaultTheme: envValue(import.meta.env.VITE_DEFAULT_THEME, "system") as ThemeMode,
  localeStorageKey: "ticketflow.locale",
  themeStorageKey: "ticketflow.theme",
  currency: "ETB",
  timezone: "Africa/Addis_Ababa",
  supportEmail: "support@ticketflow.local",
  locales: [
    { code: "en" as const, label: "English", nativeLabel: "English" },
    { code: "am" as const, label: "Amharic", nativeLabel: "አማርኛ" },
  ],
} as const

export type AppConfig = typeof appConfig
