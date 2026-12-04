import { useSearch } from "@tanstack/react-router"
import { useTranslation } from "react-i18next"
import { ChevronLeft, ChevronRight, Search, SlidersHorizontal, X } from "lucide-react"
import { useEffect, useState } from "react"
import { toast } from "sonner"

import { EventCard } from "@/components/events/event-card"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Skeleton } from "@/components/ui/skeleton"
import {
  catalogApi,
  type Event,
  type EventCategory,
  type EventFilterRequest,
} from "@/lib/catalog-api"

const CATEGORY_FILTERS: Array<{ label: string; value?: EventCategory }> = [
  { label: "All Events", value: undefined },
  { label: "Music", value: "concert" },
  { label: "Festivals", value: "other" },
  { label: "Arts & Workshops", value: "workshop" },
  { label: "Tech & Conf", value: "conference" },
  { label: "Sports", value: "sports" },
]

export function EventsPage() {
  const { t } = useTranslation()
  const searchParams = useSearch({ strict: false }) as {
    category?: EventCategory
  }

  const [events, setEvents] = useState<Event[]>([])
  const [total, setTotal] = useState(0)
  const [loading, setLoading] = useState(true)
  const [filter, setFilter] = useState<EventFilterRequest>({
    search: "",
    category: searchParams.category,
    page: 1,
    limit: 12,
  })

  useEffect(() => {
    setFilter((prev) => ({
      ...prev,
      category: searchParams.category,
      page: 1,
    }))
  }, [searchParams.category])

  useEffect(() => {
    let active = true
    async function loadEvents() {
      try {
        setLoading(true)
        const result = await catalogApi.listPublished(filter)
        if (!active) return
        setEvents(result.data ?? [])
        setTotal(result.meta?.total ?? 0)
      } catch (err) {
        if (!active) return
        toast.error(err instanceof Error ? err.message : t("common.error"))
      } finally {
        if (active) setLoading(false)
      }
    }
    void loadEvents()
    return () => {
      active = false
    }
  }, [filter, t])

  return (
    <div className="container py-10">
      <div className="flex flex-col justify-between gap-5 md:flex-row md:items-end">
        <div>
          <p className="text-xs font-bold uppercase tracking-widest text-primary">
            Explore
          </p>
          <h1 className="font-display mt-1 text-3xl font-bold tracking-tight sm:text-4xl">
            {t("events.title")}
          </h1>
          <p className="mt-1.5 text-sm text-muted-foreground sm:text-base">
            Discover concerts, festivals, conferences, and experiences near you.
          </p>
        </div>

        <div className="relative w-full md:w-80">
          <Search className="absolute left-3.5 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
          <Input
            className="h-11 rounded-full pl-10 pr-9"
            placeholder={t("events.searchPlaceholder")}
            value={filter.search ?? ""}
            onChange={(e) =>
              setFilter((prev) => ({
                ...prev,
                search: e.currentTarget.value,
                page: 1,
              }))
            }
          />
          {filter.search ? (
            <button
              type="button"
              aria-label="Clear search"
              onClick={() =>
                setFilter((prev) => ({ ...prev, search: "", page: 1 }))
              }
              className="absolute right-3 top-1/2 -translate-y-1/2 text-muted-foreground hover:text-foreground"
            >
              <X className="h-4 w-4" />
            </button>
          ) : null}
        </div>
      </div>

      {/* Category Pills */}
      <div className="mt-6 flex flex-wrap items-center gap-2">
        <span className="mr-1 inline-flex items-center gap-1.5 text-xs font-medium text-muted-foreground">
          <SlidersHorizontal className="h-3.5 w-3.5" />
          Category:
        </span>
        {CATEGORY_FILTERS.map((item) => {
          const active = filter.category === item.value
          return (
            <Button
              key={item.label}
              type="button"
              size="sm"
              variant={active ? "default" : "outline"}
              className="rounded-full"
              onClick={() =>
                setFilter((prev) => ({
                  ...prev,
                  category: item.value,
                  page: 1,
                }))
              }
            >
              {item.label}
            </Button>
          )
        })}
      </div>

      {loading ? (
        <div className="mt-8 grid gap-6 sm:grid-cols-2 lg:grid-cols-4">
          {[1, 2, 3, 4, 5, 6, 7, 8].map((i) => (
            <Skeleton key={i} className="aspect-[3/4] rounded-2xl" />
          ))}
        </div>
      ) : events.length === 0 ? (
        <div className="mt-12 rounded-2xl border border-dashed p-12 text-center">
          <p className="font-display text-lg font-semibold">
            {t("events.empty")}
          </p>
          <p className="mt-1 text-sm text-muted-foreground">
            Try clearing your search or choosing another category.
          </p>
          {(filter.search || filter.category) && (
            <Button
              variant="outline"
              className="mt-4 rounded-full"
              onClick={() =>
                setFilter({ search: "", category: undefined, page: 1, limit: 24 })
              }
            >
              Reset filters
            </Button>
          )}
        </div>
      ) : (
        <div className="mt-8 grid gap-6 sm:grid-cols-2 lg:grid-cols-4">
          {events.map((event) => (
            <EventCard key={event.id} event={event} />
          ))}
        </div>
      )}

      {total > 0 ? (
        <div className="mt-10 flex flex-col items-center justify-between gap-4 border-t pt-6 sm:flex-row">
          <p className="text-sm text-muted-foreground">
            Showing{" "}
            <span className="font-medium text-foreground">
              {((filter.page ?? 1) - 1) * (filter.limit ?? 12) + 1}
            </span>
            –
            <span className="font-medium text-foreground">
              {Math.min((filter.page ?? 1) * (filter.limit ?? 12), total)}
            </span>{" "}
            of <span className="font-medium text-foreground">{total}</span>{" "}
            events
          </p>

          {Math.ceil(total / (filter.limit ?? 12)) > 1 ? (
            <div className="flex items-center gap-1.5">
              <Button
                type="button"
                variant="outline"
                size="sm"
                className="rounded-full"
                disabled={(filter.page ?? 1) <= 1}
                onClick={() =>
                  setFilter((prev) => ({
                    ...prev,
                    page: Math.max(1, (prev.page ?? 1) - 1),
                  }))
                }
              >
                <ChevronLeft className="h-4 w-4" />
                Previous
              </Button>

              {Array.from(
                { length: Math.ceil(total / (filter.limit ?? 12)) },
                (_, i) => i + 1,
              ).map((p) => (
                <Button
                  key={p}
                  type="button"
                  size="sm"
                  variant={(filter.page ?? 1) === p ? "default" : "outline"}
                  className="h-8 w-8 rounded-full p-0"
                  onClick={() => setFilter((prev) => ({ ...prev, page: p }))}
                >
                  {p}
                </Button>
              ))}

              <Button
                type="button"
                variant="outline"
                size="sm"
                className="rounded-full"
                disabled={
                  (filter.page ?? 1) >= Math.ceil(total / (filter.limit ?? 12))
                }
                onClick={() =>
                  setFilter((prev) => ({
                    ...prev,
                    page: Math.min(
                      Math.ceil(total / (prev.limit ?? 12)),
                      (prev.page ?? 1) + 1,
                    ),
                  }))
                }
              >
                Next
                <ChevronRight className="h-4 w-4" />
              </Button>
            </div>
          ) : null}
        </div>
      ) : null}
    </div>
  )
}
