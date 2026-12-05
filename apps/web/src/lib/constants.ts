import { useQuery } from "@tanstack/react-query"

import type { EventCategory } from "@/lib/catalog-api"
import { financeApi } from "@/lib/finance-api"

export const EVENT_CATEGORIES: Array<{
  value: EventCategory
  label: string
  badgeClass: string
}> = [
  { value: "concert", label: "Music & Concerts", badgeClass: "bg-sky-500/90 text-white" },
  { value: "conference", label: "Tech & Conferences", badgeClass: "bg-indigo-500/90 text-white" },
  { value: "workshop", label: "Arts & Workshops", badgeClass: "bg-emerald-100 text-emerald-800 dark:bg-emerald-500/90 dark:text-white" },
  { value: "sports", label: "Sports", badgeClass: "bg-lime-500/90 text-zinc-950" },
  { value: "festival", label: "Festivals & Nightlife", badgeClass: "bg-amber-400/95 text-zinc-950" },
  { value: "other", label: "Other", badgeClass: "bg-zinc-600 text-white" },
]

export function useEventCategories() {
  const query = useQuery({
    queryKey: ["public-settings"],
    queryFn: financeApi.getPublicSettings,
    staleTime: 60_000,
  })
  const remote = query.data?.categories
  if (!remote || remote.length === 0) return EVENT_CATEGORIES
  return remote.map((cat) => {
    const local = EVENT_CATEGORIES.find((c) => c.value === cat.value)
    return {
      value: cat.value as EventCategory,
      label: cat.label || local?.label || cat.value,
      badgeClass: local?.badgeClass ?? "bg-zinc-600 text-white",
    }
  })
}

export function getCategoryLabel(category: EventCategory): string {
  return EVENT_CATEGORIES.find((c) => c.value === category)?.label ?? category
}

export const CURRENCY_OPTIONS: Array<{ value: string; label: string }> = [
  { value: "ETB", label: "ETB — Ethiopian Birr" },
  { value: "USD", label: "USD — US Dollar" },
  { value: "EUR", label: "EUR — Euro" },
]

export const TIMEZONE_OPTIONS: Array<{ value: string; label: string }> = [
  { value: "Africa/Addis_Ababa", label: "Africa/Addis_Ababa (EAT, UTC+3)" },
  { value: "Africa/Nairobi", label: "Africa/Nairobi (EAT, UTC+3)" },
  { value: "Africa/Cairo", label: "Africa/Cairo (EET, UTC+2)" },
  { value: "Africa/Johannesburg", label: "Africa/Johannesburg (SAST, UTC+2)" },
  { value: "Europe/London", label: "Europe/London (GMT/BST)" },
  { value: "Europe/Paris", label: "Europe/Paris (CET/CEST)" },
  { value: "Asia/Dubai", label: "Asia/Dubai (GST, UTC+4)" },
  { value: "America/New_York", label: "America/New_York (EST/EDT)" },
  { value: "UTC", label: "UTC (Coordinated Universal Time)" },
]

export const EVENT_STEPS: Array<{
  step: number
  label: string
  description: string
}> = [
  {
    step: 1,
    label: "Event Basics",
    description: "Title, slug, description, and category",
  },
  {
    step: 2,
    label: "Venue & Schedule",
    description: "Location, timezone, currency, and dates",
  },
  {
    step: 3,
    label: "Cover & Publish",
    description: "Event cover image and publish options",
  },
]

export const MAX_DESCRIPTION_LENGTH = 1000
export const MIN_DESCRIPTION_LENGTH = 10
export const SLUG_MAX_LENGTH = 220
export const TITLE_MAX_LENGTH = 200
