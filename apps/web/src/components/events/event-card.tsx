import { Link } from "@tanstack/react-router"
import { ArrowRight, CalendarDays, MapPin, Sparkles } from "lucide-react"
import { useState } from "react"

import type { Event, EventCategory } from "@/lib/catalog-api"

const CATEGORY_META: Record<
  EventCategory,
  { label: string; badgeClass: string }
> = {
  concert: {
    label: "Music",
    badgeClass: "bg-sky-500/90 text-white",
  },
  conference: {
    label: "Tech & Conf",
    badgeClass: "bg-indigo-500/90 text-white",
  },
  workshop: {
    label: "Arts & Workshop",
    badgeClass: "bg-emerald-500/90 text-white",
  },
  sports: {
    label: "Sports",
    badgeClass: "bg-lime-500/90 text-zinc-950",
  },
  festival: {
    label: "Festivals",
    badgeClass: "bg-amber-400/95 text-zinc-950",
  },
  other: {
    label: "Other",
    badgeClass: "bg-zinc-600 text-white",
  },
}


function formatShortDate(iso: string): string {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return ""
  return d.toLocaleDateString("en-US", { month: "short", day: "numeric" })
}

export function EventCard({ event }: { event: Event }) {
  const [imgError, setImgError] = useState(false)
  const [now] = useState(() => Date.now())
  const meta = CATEGORY_META[event.category] ?? CATEGORY_META.other
  const hasImage = Boolean(event.cover_image_url) && !imgError
  const isExpired =
    Boolean(event.is_expired) ||
    (Boolean(event.end_at) && new Date(event.end_at).getTime() <= now)
  const isFeaturedActive =
    !isExpired &&
    Boolean(event.is_featured) &&
    (!event.featured_until || new Date(event.featured_until).getTime() > now)

  return (
    <Link
      to="/events/$eventId"
      params={{ eventId: event.id }}
      className="group block space-y-2.5 focus:outline-none"
    >
      <div className="relative aspect-[3/4] overflow-hidden rounded-2xl border border-border/60 bg-zinc-900 shadow-sm transition-shadow duration-300 group-hover:shadow-xl">
        {hasImage ? (
          <img
            src={event.cover_image_url}
            alt={event.title}
            loading="lazy"
            onError={() => setImgError(true)}
            className={`h-full w-full object-cover transition-transform duration-500 group-hover:scale-105 ${
              isExpired ? "grayscale opacity-75" : ""
            }`}
          />
        ) : (
          <div className="flex h-full w-full flex-col items-center justify-center bg-gradient-to-br from-zinc-800 via-zinc-900 to-black p-6 text-center">
            <Sparkles className="mb-3 h-10 w-10 text-primary/70" />
            <span className="font-display text-sm font-semibold text-white/80 line-clamp-2">
              {event.title}
            </span>
          </div>
        )}

        <div className="absolute inset-0 bg-gradient-to-t from-black/90 via-black/30 to-transparent" />

        <div className="absolute left-3 top-3 flex flex-wrap items-center gap-1.5">
          <span
            className={`rounded-full px-3 py-1 text-xs font-semibold shadow-sm backdrop-blur-sm ${meta.badgeClass}`}
          >
            {meta.label}
          </span>
          {isExpired ? (
            <span className="rounded-full bg-zinc-900/90 px-2.5 py-1 text-[11px] font-bold text-zinc-200 ring-1 ring-white/20 backdrop-blur-sm">
              Expired
            </span>
          ) : (
            <>
              {isFeaturedActive ? (
                <span className="rounded-full bg-amber-400/95 px-2.5 py-1 text-[11px] font-bold text-zinc-950 shadow-sm">
                  Featured
                </span>
              ) : null}
              {event.is_trending ? (
                <span className="rounded-full bg-rose-500/95 px-2.5 py-1 text-[11px] font-bold text-white shadow-sm">
                  Trending
                </span>
              ) : null}
            </>
          )}
          {event.min_age && event.min_age > 0 ? (
            <span className="rounded-full bg-black/75 px-2.5 py-1 text-[11px] font-bold text-white backdrop-blur-sm">
              {event.min_age}+
            </span>
          ) : null}
        </div>

        <div className="absolute inset-x-0 bottom-0 space-y-1.5 p-4">
          <h3 className="font-display text-base font-bold leading-snug text-white line-clamp-2">
            {event.title}
          </h3>
          <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-white/80">
            <span className="inline-flex items-center gap-1">
              <CalendarDays className="h-3.5 w-3.5 text-primary" />
              {formatShortDate(event.start_at)}
            </span>
            <span className="inline-flex items-center gap-1 truncate">
              <MapPin className="h-3.5 w-3.5 shrink-0 text-primary" />
              <span className="truncate">{event.venue}</span>
            </span>
          </div>
        </div>
      </div>

      <div className="flex items-center justify-between px-1 text-sm">
        <span
          className={`font-semibold ${
            isExpired ? "text-muted-foreground" : "text-primary"
          }`}
        >
          {isExpired ? "Event ended" : "Tickets available"}
        </span>
        <span className="inline-flex items-center gap-1 text-xs font-medium text-muted-foreground transition-colors group-hover:text-foreground">
          {isExpired ? "View recap" : "Get Tickets"}
          <ArrowRight className="h-3.5 w-3.5 transition-transform group-hover:translate-x-0.5" />
        </span>
      </div>
    </Link>
  )
}
