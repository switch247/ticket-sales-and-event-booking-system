import { appConfig } from "@/config/app"

export function formatCount(value: number | null | undefined): number {
  if (typeof value !== "number" || !Number.isFinite(value)) return 0
  return value
}

export function formatCurrency(
  amountMinor: number | null | undefined,
  currency: string = appConfig.currency,
): string {
  const safeMinor =
    typeof amountMinor === "number" && Number.isFinite(amountMinor)
      ? amountMinor
      : 0
  const safeCurrency = currency || appConfig.currency
  return new Intl.NumberFormat(appConfig.defaultLocale === "am" ? "am-ET" : "en-ET", {
    style: "currency",
    currency: safeCurrency,
    minimumFractionDigits: 2,
  }).format(safeMinor / 100)
}

export function formatDateTime(value: string | Date): string {
  return new Intl.DateTimeFormat(
    appConfig.defaultLocale === "am" ? "am-ET" : "en-GB",
    {
      dateStyle: "medium",
      timeStyle: "short",
      timeZone: appConfig.timezone,
    },
  ).format(typeof value === "string" ? new Date(value) : value)
}
