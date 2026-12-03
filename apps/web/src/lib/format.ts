import { appConfig } from "@/config/app"

export function formatCurrency(
  amountMinor: number,
  currency: string = appConfig.currency,
): string {
  return new Intl.NumberFormat(appConfig.defaultLocale === "am" ? "am-ET" : "en-ET", {
    style: "currency",
    currency,
    minimumFractionDigits: 2,
  }).format(amountMinor / 100)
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
