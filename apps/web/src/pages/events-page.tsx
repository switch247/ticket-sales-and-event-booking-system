import { useQuery } from "@tanstack/react-query"
import { useSearch } from "@tanstack/react-router"
import { RotateCcw, Search, SlidersHorizontal, X } from "lucide-react"
import { useState } from "react"
import { useTranslation } from "react-i18next"

import { Pagination } from "@/components/data/pagination"
import { EventCard } from "@/components/events/event-card"
import { DatePickerField } from "@/components/shared/date-picker-field"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Checkbox } from "@/components/ui/checkbox"
import { Input } from "@/components/ui/input"
import { Skeleton } from "@/components/ui/skeleton"
import {
  catalogApi,
  type EventCategory,
  type EventFilterRequest,
} from "@/lib/catalog-api"
import { useEventCategories } from "@/lib/constants"

export function EventsPage() {
  const { t } = useTranslation()
  const categories = useEventCategories()
  const searchParams = useSearch({ strict: false }) as {
    category?: EventCategory
    sort?: "date" | "trending" | "featured"
  }

  const [filter, setFilter] = useState<EventFilterRequest>({
    search: "",
    from: undefined,
    to: undefined,
    sort: searchParams.sort ?? "date",
    include_expired: false,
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

  const hasActiveFilters = Boolean(
    filter.search ||
      effectiveCategory ||
      filter.from ||
      filter.to ||
      filter.include_expired ||
      (filter.sort && filter.sort !== "date"),
  )

  function resetFilters() {
    setCategoryOverride({
      forParam: searchParams.category,
      value: undefined,
    })
    setFilter({
      search: "",
      from: undefined,
      to: undefined,
      sort: "date",
      include_expired: false,
      page: 1,
      limit: filter.limit ?? 12,
    })
  }

  return (
    <div className="container py-10">
      <div className="flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
        <div>
          <p className="text-xs font-bold uppercase tracking-widest text-primary">
            {t("footer.explore", { defaultValue: "Explore" })}
          </p>
          <div className="mt-1 flex flex-wrap items-center gap-3">
            <h1 className="font-display text-3xl font-bold tracking-tight sm:text-4xl">
              {t("events.title")}
            </h1>
            {!eventsQuery.isLoading ? (
              <Badge variant="secondary" className="rounded-full px-3 py-1 text-xs">
                {total} {t("events.title")}
              </Badge>
            ) : null}
          </div>
          <p className="mt-1.5 text-sm text-muted-foreground sm:text-base">
            {t("home.subtitle")}
          </p>
        </div>

        {hasActiveFilters ? (
          <Button
            type="button"
            variant="ghost"
            size="sm"
            className="w-fit rounded-full text-muted-foreground hover:text-foreground"
            onClick={resetFilters}
          >
            <RotateCcw className="h-3.5 w-3.5" />
            {t("events.clearFilters", { defaultValue: "Clear filters" })}
          </Button>
        ) : null}
      </div>

      {/* Unified Filter & Category Toolbar */}
      <div className="mt-6 space-y-4 rounded-2xl border bg-card/80 p-4 shadow-sm backdrop-blur">
        <div className="grid gap-3 md:grid-cols-12">
          <div className="relative md:col-span-5">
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
                aria-label={t("events.clearSearch", { defaultValue: "Clear search" })}
                onClick={() =>
                  setFilter((prev) => ({ ...prev, search: "", page: 1 }))
                }
                className="absolute right-3 top-1/2 -translate-y-1/2 text-muted-foreground hover:text-foreground"
              >
                <X className="h-4 w-4" />
              </button>
            ) : null}
          </div>

          <div className="flex flex-wrap items-center gap-2 md:col-span-7 md:justify-end">
            <DatePickerField
              value={filter.from ? filter.from.slice(0, 10) : undefined}
              placeholder={t("events.fromDate", { defaultValue: "From date" })}
              ariaLabel={t("events.fromDate", { defaultValue: "From date" })}
              onChange={(dateStr) =>
                setFilter((prev) => ({
                  ...prev,
                  from: dateStr ? `${dateStr}T00:00:00Z` : undefined,
                  page: 1,
                }))
              }
            />
            <span className="text-xs text-muted-foreground">–</span>
            <DatePickerField
              value={filter.to ? filter.to.slice(0, 10) : undefined}
              placeholder={t("events.toDate", { defaultValue: "To date" })}
              ariaLabel={t("events.toDate", { defaultValue: "To date" })}
              onChange={(dateStr) =>
                setFilter((prev) => ({
                  ...prev,
                  to: dateStr ? `${dateStr}T23:59:59Z` : undefined,
                  page: 1,
                }))
              }
            />

            <label className="inline-flex h-10 cursor-pointer items-center gap-2 rounded-full border border-input bg-background px-3.5 text-xs font-medium">
              <Checkbox
                checked={Boolean(filter.include_expired)}
                onCheckedChange={(checked) =>
                  setFilter((prev) => ({
                    ...prev,
                    include_expired: checked === true,
                    page: 1,
                  }))
                }
              />
              <span>
                {t("events.includePast", { defaultValue: "Include past" })}
              </span>
            </label>

            <select
              aria-label={t("events.sortBy", { defaultValue: "Sort events" })}
              className="h-10 rounded-full border border-input bg-background px-3.5 text-xs font-medium"
              value={filter.sort ?? "date"}
              onChange={(e) =>
                setFilter((prev) => ({
                  ...prev,
                  sort: e.target.value as "date" | "trending" | "featured",
                  page: 1,
                }))
              }
            >
              <option value="date">
                {t("events.sortDate", { defaultValue: "Upcoming Date" })}
              </option>
              <option value="trending">
                {t("events.sortTrending", { defaultValue: "Trending" })}
              </option>
              <option value="featured">
                {t("events.sortFeatured", { defaultValue: "Featured First" })}
              </option>
            </select>
          </div>
        </div>

        {/* Reusable Category Pills */}
        <div className="flex flex-wrap items-center gap-2 border-t pt-3">
          <span className="mr-1 inline-flex items-center gap-1.5 text-xs font-medium text-muted-foreground">
            <SlidersHorizontal className="h-3.5 w-3.5" />
            {t("events.category")}:
          </span>
          <Button
            type="button"
            size="sm"
            variant={!effectiveCategory ? "default" : "outline"}
            className="h-8 rounded-full text-xs"
            onClick={() => {
              setCategoryOverride({
                forParam: searchParams.category,
                value: undefined,
              })
              setFilter((prev) => ({ ...prev, page: 1 }))
            }}
          >
            {t("events.allEvents", { defaultValue: "All Events" })}
          </Button>
          {categories.map((item) => {
            const active = effectiveCategory === item.value
            return (
              <Button
                key={item.value}
                type="button"
                size="sm"
                variant={active ? "default" : "outline"}
                className="h-8 rounded-full text-xs"
                onClick={() => {
                  setCategoryOverride({
                    forParam: searchParams.category,
                    value: item.value,
                  })
                  setFilter((prev) => ({ ...prev, page: 1 }))
                }}
              >
                {item.label}
              </Button>
            )
          })}
        </div>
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
          {hasActiveFilters ? (
            <Button
              variant="outline"
              className="mt-4 rounded-full"
              onClick={resetFilters}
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
        onLimitChange={(nextLimit) =>
          setFilter((prev) => ({ ...prev, limit: nextLimit, page: 1 }))
        }
        pageSizeOptions={[12, 24, 48, 96]}
      />
    </div>
  )
}
