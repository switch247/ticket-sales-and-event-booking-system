import { useTranslation } from "react-i18next"
import { CalendarDays, MapPin, Search } from "lucide-react"
import { useEffect, useState } from "react"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Skeleton } from "@/components/ui/skeleton"
import { toast } from "sonner"
import { catalogApi, type Event, type EventFilterRequest } from "@/lib/catalog-api"

export function EventsPage() {
  const { t } = useTranslation()
  const [events, setEvents] = useState<Event[]>([])
  const [total, setTotal] = useState(0)
  const [loading, setLoading] = useState(true)
  const [filter, setFilter] = useState<EventFilterRequest>({
    search: "",
    page: 1,
    limit: 20,
  })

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

  const handleSearch = (event: React.FormEvent<HTMLInputElement>) => {
    setFilter({ ...filter, search: event.currentTarget.value, page: 1 })
  }

  return (
    <div className="container py-10">
      <div className="flex flex-col justify-between gap-4 md:flex-row md:items-end">
        <div>
          <h1 className="text-3xl font-bold tracking-tight">
            {t("events.title")}
          </h1>
          <p className="mt-2 text-muted-foreground">
            {t("events.subtitle")}
          </p>
        </div>
        <div className="flex w-full gap-2 md:w-auto">
          <div className="relative flex-1 md:w-72">
            <Search className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
            <Input
              className="pl-9"
              placeholder={t("events.searchPlaceholder")}
              value={filter.search ?? ""}
              onChange={handleSearch}
            />
          </div>
          <Button variant="outline" onClick={() => {}}>
            {t("events.filter")}
          </Button>
        </div>
      </div>

      {loading ? (
        <div className="mt-8 grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
          {[1, 2, 3, 4, 5, 6].map((i) => (
            <Skeleton key={i} className="h-80" />
          ))}
        </div>
      ) : events.length === 0 ? (
        <div className="mt-10 rounded-xl border border-dashed p-8 text-center text-sm text-muted-foreground">
          <p>{t("events.empty")}</p>
          <p className="mt-1">{t("common.comingSoon")}</p>
        </div>
      ) : (
        <div className="mt-8 grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
          {events.map((event) => (
            <Card key={event.id} className="overflow-hidden">
              <div className="flex h-36 items-center justify-center bg-gradient-to-br from-primary/20 via-primary/5 to-background">
                <CalendarDays className="h-10 w-10 text-primary/70" />
              </div>
              <CardHeader>
                <Badge variant="outline" className="w-fit">
                  {event.category}
                </Badge>
                <CardTitle className="text-lg">{event.title}</CardTitle>
                <CardDescription className="flex items-center gap-1.5">
                  <MapPin className="h-3.5 w-3.5" />
                  {event.venue}
                </CardDescription>
              </CardHeader>
              <CardContent>
                <p className="text-sm text-muted-foreground">
                  {new Date(event.start_at).toLocaleDateString()}
                </p>
              </CardContent>
            </Card>
          ))}
        </div>
      )}

      {total > 0 && (
        <p className="mt-4 text-sm text-muted-foreground text-right">
          {t("events.showing", { count: total })}
        </p>
      )}
    </div>
  )
}
