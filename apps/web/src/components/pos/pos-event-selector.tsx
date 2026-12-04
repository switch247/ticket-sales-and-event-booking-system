import {
  ArrowLeftRight,
  CalendarDays,
  ChevronDown,
  Loader2,
  MapPin,
  Search,
  Ticket,
} from "lucide-react"
import { useMemo, useState } from "react"
import { useTranslation } from "react-i18next"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { formatDateTime } from "@/lib/format"

export type POSEventOption = {
  id: string
  title: string
  slug: string
  description: string
  category: string
  venue: string
  start_at: string
  end_at: string
  cover_image_url?: string
  currency: string
  status: string
  is_expired?: boolean
}

type PosEventSelectorProps = {
  events: POSEventOption[]
  selectedEvent: POSEventOption | null
  loading: boolean
  onSelect: (event: POSEventOption) => void
}

export function PosEventSelector({
  events,
  selectedEvent,
  loading,
  onSelect,
}: PosEventSelectorProps) {
  const { t } = useTranslation()
  const [search, setSearch] = useState("")
  const [picking, setPicking] = useState(false)
  const [nowMs] = useState(() => Date.now())

  const sortedEvents = useMemo(() => {
    const isExpired = (ev: POSEventOption) =>
      Boolean(ev.is_expired) ||
      new Date(ev.end_at).getTime() + 86_400_000 < nowMs

    return [...events].sort((a, b) => {
      const expA = isExpired(a)
      const expB = isExpired(b)
      if (expA !== expB) return expA ? 1 : -1
      return new Date(b.start_at).getTime() - new Date(a.start_at).getTime()
    })
  }, [events, nowMs])

  const filtered = useMemo(() => {
    const q = search.trim().toLowerCase()
    if (!q) return sortedEvents
    return sortedEvents.filter(
      (ev) =>
        ev.title.toLowerCase().includes(q) ||
        ev.venue.toLowerCase().includes(q),
    )
  }, [sortedEvents, search])

  const showPicker = !selectedEvent || picking

  return (
    <Card>
      <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-3">
        <CardTitle className="text-base">{t("pos.selectEvent")}</CardTitle>
        {selectedEvent && !picking ? (
          <Button
            type="button"
            variant="outline"
            size="sm"
            onClick={() => setPicking(true)}
          >
            <ArrowLeftRight className="mr-1.5 h-3.5 w-3.5" />
            {t("pos.switchEvent", { defaultValue: "Switch Event" })}
          </Button>
        ) : selectedEvent && picking ? (
          <Button
            type="button"
            variant="ghost"
            size="sm"
            onClick={() => setPicking(false)}
          >
            {t("common.cancel", { defaultValue: "Cancel" })}
          </Button>
        ) : null}
      </CardHeader>

      <CardContent className="space-y-3">
        {loading ? (
          <div className="flex items-center justify-center gap-2 py-6 text-sm text-muted-foreground">
            <Loader2 className="h-4 w-4 animate-spin" />
            <span>{t("common.loading")}</span>
          </div>
        ) : showPicker ? (
          <div className="space-y-2">
            <div className="flex items-center gap-2">
              <div className="relative flex-1">
                <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
                <Input
                  value={search}
                  onChange={(e) => setSearch(e.target.value)}
                  placeholder={t("pos.searchAssignedEvents", {
                    defaultValue: "Search events by title or venue...",
                  })}
                  className="pl-9"
                />
              </div>
              <Badge variant="secondary" className="shrink-0 gap-1">
                <ChevronDown className="h-3 w-3" />
                {filtered.length}
              </Badge>
            </div>

            {filtered.length === 0 ? (
              <div className="py-6 text-center text-sm text-muted-foreground">
                {t("pos.noEventsFound")}
              </div>
            ) : (
              <div className="max-h-48 space-y-1 overflow-y-auto rounded-lg border p-1.5">
                {filtered.map((event) => {
                  const expired =
                    Boolean(event.is_expired) ||
                    new Date(event.end_at).getTime() + 86_400_000 < nowMs
                  const isSelected = selectedEvent?.id === event.id
                  return (
                    <button
                      key={event.id}
                      type="button"
                      disabled={expired}
                      onClick={() => {
                        if (expired) return
                        onSelect(event)
                        setPicking(false)
                      }}
                      className={`flex w-full items-center justify-between gap-3 rounded-md px-3 py-2 text-left text-sm transition-colors ${
                        expired
                          ? "cursor-not-allowed bg-muted/40 text-muted-foreground opacity-55"
                          : isSelected
                            ? "bg-primary/10 font-medium text-foreground"
                            : "hover:bg-muted/70"
                      }`}
                    >
                      <div className="min-w-0 flex-1">
                        <p className="truncate font-medium">{event.title}</p>
                        <p className="truncate text-xs text-muted-foreground">
                          {event.venue} · {formatDateTime(event.start_at)}
                        </p>
                      </div>
                      <div className="flex shrink-0 items-center gap-1.5">
                        {expired ? (
                          <Badge variant="outline" className="text-[10px]">
                            Expired
                          </Badge>
                        ) : null}
                        <Badge variant="outline" className="text-xs">
                          {event.currency}
                        </Badge>
                      </div>
                    </button>
                  )
                })}
              </div>
            )}
          </div>
        ) : (
          <div className="flex flex-col gap-3 rounded-xl border bg-muted/20 p-3 sm:flex-row sm:items-center">
            <div className="h-24 w-full shrink-0 overflow-hidden rounded-lg border bg-muted sm:w-32">
              {selectedEvent.cover_image_url ? (
                <img
                  src={selectedEvent.cover_image_url}
                  alt={selectedEvent.title}
                  className="h-full w-full object-cover"
                />
              ) : (
                <div className="flex h-full w-full items-center justify-center bg-zinc-900 text-zinc-400">
                  <Ticket className="h-6 w-6" />
                </div>
              )}
            </div>
            <div className="min-w-0 flex-1 space-y-1">
              <div className="flex items-center gap-2">
                <h3 className="truncate font-semibold">
                  {selectedEvent.title}
                </h3>
                <Badge variant="secondary" className="capitalize">
                  {selectedEvent.category}
                </Badge>
              </div>
              <p className="flex items-center gap-1.5 text-xs text-muted-foreground">
                <MapPin className="h-3.5 w-3.5 shrink-0" />
                <span className="truncate">{selectedEvent.venue}</span>
              </p>
              <p className="flex items-center gap-1.5 text-xs text-muted-foreground">
                <CalendarDays className="h-3.5 w-3.5 shrink-0" />
                <span>{formatDateTime(selectedEvent.start_at)}</span>
              </p>
            </div>
          </div>
        )}
      </CardContent>
    </Card>
  )
}
