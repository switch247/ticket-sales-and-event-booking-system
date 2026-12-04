import { useQuery } from "@tanstack/react-query"
import { useSearch } from "@tanstack/react-router"
import { useTranslation } from "react-i18next"
import { Search, SlidersHorizontal, X } from "lucide-react"
import { useState } from "react"

import { Pagination } from "@/components/data/pagination"
import { EventCard } from "@/components/events/event-card"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Skeleton } from "@/components/ui/skeleton"
import {
  catalogApi,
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

  const [filter, setFilter] = useState<EventFilterRequest>({
    search: "",
    from: undefined,
    to: undefined,
    page: 1,
    limit: 12,
  })
  const [categoryOverride, setCategoryOverride] = useState<{
    forParam: EventCategory | undefined
    value: EventCategory | undefined
  } | null>(null)

  const effectiveCategory =
    categoryOverride && categoryOverride.forParam === searchParams.category
      ? categoryOverride.value
      : searchParams.category

  const effectiveFilter: EventFilterRequest = {
    ...filter,
    category: effectiveCategory,
  }

  const eventsQuery = useQuery({
    queryKey: ["events", effectiveFilter],
    queryFn: () => catalogApi.listPublished(effectiveFilter),
  })

  const events = eventsQuery.data?.data ?? []
  const total = eventsQuery.data?.meta?.total ?? 0

  return (
    <div className="container py-10">
      <div className="flex flex-col justify-between gap-5 md:flex-row md:items-end">
        <div>
          <p className="text-xs font-bold uppercase tracking-widest text-primary">
            {t("footer.explore", { defaultValue: "Explore" })}
          </p>
          <h1 className="font-display mt-1 text-3xl font-bold tracking-tight sm:text-4xl">
            {t("events.title")}
          </h1>
          <p className="mt-1.5 text-sm text-muted-foreground sm:text-base">
            {t("home.subtitle")}
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <div className="relative w-full sm:w-64">
            <Search className="absolute left-3.5 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
            <Input
              className="h-10 rounded-full pl-10 pr-9"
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

          <Input
            type="date"
            aria-label="From date"
            className="h-10 w-36 rounded-full"
            value={filter.from ? filter.from.slice(0, 10) : ""}
            onChange={(e) =>
              setFilter((prev) => ({
                ...prev,
                from: e.target.value
                  ? `${e.target.value}T00:00:00Z`
                  : undefined,
                page: 1,
              }))
            }
          />
          <Input
            type="date"
            aria-label="To date"
            className="h-10 w-36 rounded-full"
            value={filter.to ? filter.to.slice(0, 10) : ""}
            onChange={(e) =>
              setFilter((prev) => ({
                ...prev,
                to: e.target.value ? `${e.target.value}T23:59:59Z` : undefined,
                page: 1,
              }))
            }
          />
        </div>
      </div>

      {/* Category Pills */}
      <div className="mt-6 flex flex-wrap items-center gap-2">
        <span className="mr-1 inline-flex items-center gap-1.5 text-xs font-medium text-muted-foreground">
          <SlidersHorizontal className="h-3.5 w-3.5" />
          {t("events.category")}:
        </span>
        {CATEGORY_FILTERS.map((item) => {
          const active = effectiveCategory === item.value
          return (
            <Button
              key={item.label}
              type="button"
              size="sm"
              variant={active ? "default" : "outline"}
              className="rounded-full"
              onClick={() => {
                setCategoryOverride({
                  forParam: searchParams.category,
                  value: item.value,
                })
                setFilter((prev) => ({
                  ...prev,
                  page: 1,
                }))
              }}
            >
              {item.label}
            </Button>
          )
        })}
      </div>

      {eventsQuery.isLoading ? (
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
          {(filter.search || filter.category || filter.from || filter.to) ? (
            <Button
              variant="outline"
              className="mt-4 rounded-full"
              onClick={() =>
                setFilter({
                  search: "",
                  category: undefined,
                  from: undefined,
                  to: undefined,
                  page: 1,
                  limit: 12,
                })
              }
            >
              {t("scan.reset")}
            </Button>
          ) : null}
        </div>
      ) : (
        <div className="mt-8 grid gap-6 sm:grid-cols-2 lg:grid-cols-4">
          {events.map((event) => (
            <EventCard key={event.id} event={event} />
          ))}
        </div>
      )}

      <Pagination
        page={filter.page ?? 1}
        limit={filter.limit ?? 12}
        total={total}
        onPageChange={(nextPage) =>
          setFilter((prev) => ({ ...prev, page: nextPage }))
        }
      />
    </div>
  )
}
