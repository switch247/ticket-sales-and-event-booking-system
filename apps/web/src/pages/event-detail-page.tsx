import { Link } from "@tanstack/react-router"
import { useTranslation } from "react-i18next"
import {
  CalendarDays,
  MapPin,
  Share2,
  Ticket,
  Clock,
} from "lucide-react"
import { useEffect, useState } from "react"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Skeleton } from "@/components/ui/skeleton"
import { toast } from "sonner"
import { catalogApi, type Event, type TicketType } from "@/lib/catalog-api"
import { useAuth } from "@/app/auth-context"

export function EventDetailPage() {
  const { t } = useTranslation()
  const { user } = useAuth()
  const [event, setEvent] = useState<Event | null>(null)
  const [ticketTypes, setTicketTypes] = useState<TicketType[]>([])
  const [loading, setLoading] = useState(true)
  const searchParams = new URLSearchParams(window.location.search)
  const eventId = searchParams.get("eventId") ?? ""

  useEffect(() => {
    let active = true
    async function loadEvent() {
      try {
        setLoading(true)
        const [eventResult, typesResult] = await Promise.all([
          catalogApi.get(eventId),
          catalogApi.listByEvent(eventId),
        ])
        if (!active) return
        setEvent(eventResult)
        setTicketTypes(typesResult)
      } catch (err) {
        if (!active) return
        toast.error(err instanceof Error ? err.message : t("common.error"))
      } finally {
        if (active) setLoading(false)
      }
    }
    if (eventId) {
      void loadEvent()
    }
    return () => {
      active = false
    }
  }, [eventId, t])

  const isOrganizer = user?.role === "organizer"
  const organizerCanEdit = isOrganizer && event?.status !== "cancelled"

  if (loading) {
    return (
      <div className="container py-10">
        <div className="space-y-4">
          <Skeleton className="h-8 w-48" />
          <Skeleton className="h-4 w-full max-w-2xl" />
          <Skeleton className="h-40 w-full" />
          <Skeleton className="h-28 w-full" />
          <Skeleton className="h-28 w-full" />
          <Skeleton className="h-28 w-full" />
        </div>
      </div>
    )
  }

  if (!event) {
    return (
      <div className="container py-10 text-center">
        <h1 className="text-2xl font-semibold">{t("events.notFound")}</h1>
        <Button asChild>
          <Link to="/events">{t("events.browse")}</Link>
        </Button>
      </div>
    )
  }

  return (
    <div className="container py-10">
      <div className="flex flex-col justify-between gap-4 md:flex-row md:items-center mb-6">
        <div>
          <Badge variant="outline">{event.category}</Badge>
          <h1 className="text-3xl font-bold tracking-tight mt-2">
            {event.title}
          </h1>
          <p className="mt-2 text-muted-foreground">{event.description}</p>
        </div>
        <div className="flex gap-2">
          {organizerCanEdit ? (
            <Button asChild>
              <Link to={`/events/create`}>
                <Ticket className="h-4 w-4 mr-2" />
                {t("events.edit")}
              </Link>
            </Button>
          ) : null}
          <Button variant="outline" asChild>
            <Share2 className="h-4 w-4 mr-2" />
            {t("events.share")}
          </Button>
        </div>
      </div>

      <div className="grid gap-4 md:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle>{t("events.details")}</CardTitle>
          </CardHeader>
          <CardContent className="space-y-3">
            <p className="flex items-center gap-2">
              <CalendarDays className="h-4 w-4 text-muted-foreground" />
              <span className="font-medium">
                {new Date(event.start_at).toLocaleDateString(undefined, {
                  weekday: "long",
                  year: "numeric",
                  month: "long",
                  day: "numeric",
                })}
              </span>
            </p>
            <p className="flex items-center gap-2">
              <Clock className="h-4 w-4 text-muted-foreground" />
              {new Date(event.start_at).toLocaleTimeString(undefined, {
                hour: "2-digit",
                minute: "2-digit",
              })} -
              {new Date(event.end_at).toLocaleTimeString(undefined, {
                hour: "2-digit",
                minute: "2-digit",
              })}
            </p>
            <p className="flex items-center gap-2">
              <MapPin className="h-4 w-4 text-muted-foreground" />
              {event.venue}
            </p>
            <p className="flex items-center gap-2">
              <span className="font-medium">{t("events.status")}:</span>
              <Badge
                variant={
                  event.status === "published"
                    ? "default"
                    : event.status === "cancelled"
                    ? "destructive"
                    : "secondary"
                }
              >
                {event.status}
              </Badge>
            </p>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>{t("events.ticketTypes")}</CardTitle>
          </CardHeader>
          <CardContent>
            {ticketTypes.length === 0 ? (
              <p className="text-sm text-muted-foreground">
                {event.status === "published"
                  ? t("events.noTicketTypes")
                  : t("events.noTicketTypesDraft")}
              </p>
            ) : (
              <div className="space-y-3">
                {ticketTypes.map((tt) => (
                  <Card key={tt.id} className="border-none bg-transparent p-3">
                    <div className="flex items-center justify-between">
                      <div>
                        <p className="font-medium">{tt.name}</p>
                        {tt.description && (
                          <p className="text-xs text-muted-foreground">
                            {tt.description}
                          </p>
                        )}
                      </div>
                      <div className="text-right">
                        <p className="font-semibold">
                          {tt.price_minor / 100} {tt.currency}
                        </p>
                        <p className="text-xs text-muted-foreground">
                          {tt.remaining} {t("events.remaining")}
                        </p>
                      </div>
                    </div>
                  </Card>
                ))}
              </div>
            )}
          </CardContent>
        </Card>
      </div>
    </div>
  )
}
