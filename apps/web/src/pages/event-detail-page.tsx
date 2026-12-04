import { Link, useNavigate, useParams } from "@tanstack/react-router"
import { useTranslation } from "react-i18next"
import {
  ArrowLeft,
  CalendarDays,
  Clock,
  Loader2,
  MapPin,
  Minus,
  Plus,
  Share2,
  ShoppingBag,
  Ticket,
} from "lucide-react"
import { useEffect, useState } from "react"
import { toast } from "sonner"

import { useAuth } from "@/app/auth-context"
import { getCategoryLabel } from "@/components/events/event-card"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Skeleton } from "@/components/ui/skeleton"
import { catalogApi, type Event, type TicketType } from "@/lib/catalog-api"
import { formatCurrency, formatDateTime } from "@/lib/format"
import { salesApi } from "@/lib/sales-api"

export function EventDetailPage() {
  const { t } = useTranslation()
  const { user } = useAuth()
  const navigate = useNavigate()
  const params = useParams({ strict: false }) as { eventId?: string }
  const eventId = params.eventId ?? ""

  const [event, setEvent] = useState<Event | null>(null)
  const [ticketTypes, setTicketTypes] = useState<TicketType[]>([])
  const [loading, setLoading] = useState(true)
  const [selectedTierId, setSelectedTierId] = useState<string>("")
  const [quantities, setQuantities] = useState<Record<string, number>>({})
  const [bookingTicketTypeId, setBookingTicketTypeId] = useState<string | null>(
    null,
  )

  useEffect(() => {
    let active = true
    async function loadEvent() {
      if (!eventId) {
        setLoading(false)
        return
      }
      try {
        setLoading(true)
        const [eventResult, typesResult] = await Promise.all([
          catalogApi.get(eventId),
          catalogApi.listByEvent(eventId),
        ])
        if (!active) return
        const types = typesResult ?? []
        setEvent(eventResult)
        setTicketTypes(types)
        const firstAvailable =
          types.find((tt) => tt.remaining > 0) ?? types[0]
        if (firstAvailable) {
          setSelectedTierId(firstAvailable.id)
        }
      } catch (err) {
        if (!active) return
        toast.error(err instanceof Error ? err.message : t("common.error"))
      } finally {
        if (active) setLoading(false)
      }
    }
    void loadEvent()
    return () => {
      active = false
    }
  }, [eventId, t])

  const isOrganizer = user?.role === "organizer"
  const organizerCanEdit = isOrganizer && event?.status !== "cancelled"

  // Real-time ticket availability updates via Server-Sent Events (optional O1).
  useEffect(() => {
    if (!eventId) return
    let es: EventSource
    try {
      es = new EventSource(`/api/v1/events/${eventId}/availability/stream`)
    } catch {
      return
    }
    es.onmessage = (ev) => {
      try {
        const data = JSON.parse(ev.data) as Array<{
          id: string
          quantity_total: number
          quantity_sold: number
          remaining: number
        }>
        setTicketTypes((prev) =>
          prev.map((tt) => {
            const d = data.find((x) => x.id === tt.id)
            return d ? { ...tt, quantity_sold: d.quantity_sold, remaining: d.remaining } : tt
          }),
        )
      } catch {
        // ignore malformed frames
      }
    }
    es.onerror = () => {
      es.close()
    }
    return () => {
      es.close()
    }
  }, [eventId])

  async function handleShare() {
    try {
      await navigator.clipboard.writeText(window.location.href)
      toast.success("Event link copied to clipboard")
    } catch {
      toast.info(window.location.href)
    }
  }

  async function handleBook(tt: TicketType) {
    if (!event) return
    if (!user) {
      void navigate({ to: "/login" })
      return
    }
    const qty = quantities[tt.id] ?? 1
    setBookingTicketTypeId(tt.id)
    try {
      const booking = await salesApi.createBooking({
        event_id: event.id,
        ticket_type_id: tt.id,
        quantity: qty,
        idempotency_key: `bk-${event.id}-${tt.id}-${crypto.randomUUID()}`,
        customer_name: user.name,
      })
      toast.success(
        "Tickets reserved! Complete payment to receive your QR tickets.",
      )
      void navigate({
        to: "/bookings/$bookingId",
        params: { bookingId: booking.id },
      })
    } catch (err) {
      toast.error(err instanceof Error ? err.message : t("common.error"))
    } finally {
      setBookingTicketTypeId(null)
    }
  }

  if (loading) {
    return (
      <div className="container space-y-6 py-10">
        <Skeleton className="h-72 w-full rounded-3xl" />
        <div className="grid gap-8 lg:grid-cols-12">
          <Skeleton className="h-64 rounded-2xl lg:col-span-7" />
          <Skeleton className="h-64 rounded-2xl lg:col-span-5" />
        </div>
      </div>
    )
  }

  if (!event) {
    return (
      <div className="container space-y-4 py-16 text-center">
        <h1 className="font-display text-2xl font-bold">
          {t("events.notFound")}
        </h1>
        <Button asChild className="rounded-full">
          <Link to="/events">{t("events.browse")}</Link>
        </Button>
      </div>
    )
  }

  const selectedTier =
    ticketTypes.find((tt) => tt.id === selectedTierId) ?? ticketTypes[0]
  const selectedQty = selectedTier ? (quantities[selectedTier.id] ?? 1) : 1
  const selectedMax = selectedTier
    ? Math.max(1, Math.min(selectedTier.max_per_order, selectedTier.remaining))
    : 1
  const selectedSoldOut =
    !selectedTier ||
    selectedTier.remaining <= 0 ||
    event.status !== "published"

  return (
    <div className="pb-16">
      {/* Hero Banner */}
      <section className="relative overflow-hidden border-b border-white/10 bg-[#0D0F14] text-white">
        {event.cover_image_url ? (
          <img
            src={event.cover_image_url}
            alt=""
            aria-hidden="true"
            className="pointer-events-none absolute inset-0 h-full w-full scale-110 object-cover opacity-35 blur-xl"
          />
        ) : null}
        <div className="pointer-events-none absolute inset-0 bg-gradient-to-t from-[#09090B] via-[#09090B]/75 to-[#09090B]/50" />

        <div className="container relative py-10 md:py-14">
          <Link
            to="/events"
            className="mb-6 inline-flex items-center gap-1.5 text-xs font-medium text-zinc-300 transition-colors hover:text-white"
          >
            <ArrowLeft className="h-3.5 w-3.5" />
            {t("events.backToEvents")}
          </Link>

          <div className="grid items-end gap-8 md:grid-cols-12">
            {event.cover_image_url ? (
              <div className="md:col-span-4 lg:col-span-3">
                <div className="aspect-[3/4] overflow-hidden rounded-2xl border border-white/15 bg-zinc-900 shadow-2xl">
                  <img
                    src={event.cover_image_url}
                    alt={event.title}
                    className="h-full w-full object-cover"
                  />
                </div>
              </div>
            ) : null}

            <div
              className={
                event.cover_image_url
                  ? "space-y-4 md:col-span-8 lg:col-span-9"
                  : "space-y-4 md:col-span-12"
              }
            >
              <div className="flex flex-wrap items-center gap-2">
                <Badge className="rounded-full bg-primary text-primary-foreground">
                  {getCategoryLabel(event.category)}
                </Badge>
                <Badge
                  variant={
                    event.status === "published"
                      ? "secondary"
                      : event.status === "cancelled"
                        ? "destructive"
                        : "outline"
                  }
                  className="rounded-full capitalize"
                >
                  {event.status}
                </Badge>
              </div>

              <h1 className="font-display text-3xl font-bold uppercase tracking-tight text-white sm:text-5xl">
                {event.title}
              </h1>

              <div className="flex flex-wrap gap-3 text-xs text-zinc-200 sm:text-sm">
                <span className="inline-flex items-center gap-2 rounded-xl border border-white/10 bg-white/[0.07] px-3.5 py-2 backdrop-blur-md">
                  <CalendarDays className="h-4 w-4 text-primary" />
                  {formatDateTime(event.start_at)}
                </span>
                <span className="inline-flex items-center gap-2 rounded-xl border border-white/10 bg-white/[0.07] px-3.5 py-2 backdrop-blur-md">
                  <MapPin className="h-4 w-4 text-primary" />
                  {event.venue}
                </span>
              </div>

              <div className="flex flex-wrap gap-2.5 pt-2">
                {organizerCanEdit ? (
                  <Button asChild className="rounded-full">
                    <Link
                      to="/events/$eventId/ticket-types"
                      params={{ eventId: event.id }}
                    >
                      <Ticket className="h-4 w-4" />
                      {t("events.manageTicketTypes")}
                    </Link>
                  </Button>
                ) : null}
                <Button
                  variant="outline"
                  className="rounded-full border-white/20 bg-white/[0.06] text-white hover:bg-white/15 hover:text-white"
                  onClick={() => void handleShare()}
                >
                  <Share2 className="h-4 w-4" />
                  {t("events.share")}
                </Button>
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* Main 2-Column Content */}
      <div className="container mt-10 grid gap-8 lg:grid-cols-12">
        <div className="space-y-6 lg:col-span-7">
          <Card className="rounded-2xl">
            <CardHeader>
              <CardTitle className="font-display text-xl">
                About This Event
              </CardTitle>
            </CardHeader>
            <CardContent>
              <p className="whitespace-pre-line text-sm leading-relaxed text-muted-foreground sm:text-base">
                {event.description}
              </p>
            </CardContent>
          </Card>

          <Card className="rounded-2xl">
            <CardHeader>
              <CardTitle className="font-display text-xl">
                {t("events.details")}
              </CardTitle>
            </CardHeader>
            <CardContent className="grid gap-4 text-sm sm:grid-cols-2">
              <div className="flex items-start gap-3">
                <CalendarDays className="mt-0.5 h-4 w-4 text-primary" />
                <div>
                  <p className="font-medium">Starts</p>
                  <p className="text-muted-foreground">
                    {formatDateTime(event.start_at)}
                  </p>
                </div>
              </div>
              <div className="flex items-start gap-3">
                <Clock className="mt-0.5 h-4 w-4 text-primary" />
                <div>
                  <p className="font-medium">Ends</p>
                  <p className="text-muted-foreground">
                    {formatDateTime(event.end_at)}
                  </p>
                </div>
              </div>
              <div className="flex items-start gap-3">
                <MapPin className="mt-0.5 h-4 w-4 text-primary" />
                <div>
                  <p className="font-medium">Venue</p>
                  <p className="text-muted-foreground">{event.venue}</p>
                </div>
              </div>
            </CardContent>
          </Card>
        </div>

        {/* Sticky Ticket Selector */}
        <div className="lg:col-span-5">
          <Card className="sticky top-24 rounded-2xl border-border/80 shadow-lg">
            <CardHeader>
              <CardTitle className="font-display flex items-center gap-2 text-xl">
                <Ticket className="h-5 w-5 text-primary" />
                Select Tickets
              </CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              {ticketTypes.length === 0 ? (
                <p className="text-sm text-muted-foreground">
                  {event.status === "published"
                    ? t("events.noTicketTypes")
                    : t("events.noTicketTypesDraft")}
                </p>
              ) : (
                <>
                  <div className="space-y-3">
                    {ticketTypes.map((tt) => {
                      const active = selectedTier?.id === tt.id
                      const soldOut =
                        tt.remaining <= 0 || event.status !== "published"

                      return (
                        <button
                          key={tt.id}
                          type="button"
                          onClick={() => setSelectedTierId(tt.id)}
                          className={`w-full rounded-xl border p-4 text-left transition-all ${
                            active
                              ? "border-primary bg-primary/10 ring-1 ring-primary"
                              : "border-border hover:border-primary/50"
                          } ${soldOut ? "opacity-60" : ""}`}
                        >
                          <div className="flex items-start justify-between gap-3">
                            <div className="space-y-1">
                              <p className="font-semibold text-foreground">
                                {tt.name}
                              </p>
                              {tt.description ? (
                                <p className="text-xs text-muted-foreground">
                                  {tt.description}
                                </p>
                              ) : null}
                              <p className="text-xs text-muted-foreground">
                                {soldOut
                                  ? "Sold out"
                                  : `${tt.remaining} ${t("events.remaining")} · Max ${tt.max_per_order}`}
                              </p>
                            </div>
                            <p className="shrink-0 font-display text-base font-bold text-primary">
                              {formatCurrency(tt.price_minor, tt.currency)}
                            </p>
                          </div>
                        </button>
                      )
                    })}
                  </div>

                  {selectedTier && (!user || user.role === "attendee") ? (
                    <div className="space-y-4 border-t pt-4">
                      <div className="flex items-center justify-between">
                        <span className="text-sm font-medium">Quantity</span>
                        <div className="flex items-center gap-2">
                          <Button
                            type="button"
                            size="icon"
                            variant="outline"
                            className="h-8 w-8 rounded-full"
                            disabled={selectedQty <= 1 || selectedSoldOut}
                            onClick={() =>
                              setQuantities((prev) => ({
                                ...prev,
                                [selectedTier.id]: Math.max(1, selectedQty - 1),
                              }))
                            }
                            aria-label="Decrease quantity"
                          >
                            <Minus className="h-3.5 w-3.5" />
                          </Button>
                          <span className="w-8 text-center font-semibold">
                            {selectedQty}
                          </span>
                          <Button
                            type="button"
                            size="icon"
                            variant="outline"
                            className="h-8 w-8 rounded-full"
                            disabled={
                              selectedQty >= selectedMax || selectedSoldOut
                            }
                            onClick={() =>
                              setQuantities((prev) => ({
                                ...prev,
                                [selectedTier.id]: Math.min(
                                  selectedMax,
                                  selectedQty + 1,
                                ),
                              }))
                            }
                            aria-label="Increase quantity"
                          >
                            <Plus className="h-3.5 w-3.5" />
                          </Button>
                        </div>
                      </div>

                      <div className="flex items-center justify-between text-sm">
                        <span className="text-muted-foreground">Total</span>
                        <span className="font-display text-lg font-bold">
                          {formatCurrency(
                            selectedTier.price_minor * selectedQty,
                            selectedTier.currency,
                          )}
                        </span>
                      </div>

                      <Button
                        size="lg"
                        className="w-full rounded-full font-semibold"
                        disabled={
                          selectedSoldOut ||
                          bookingTicketTypeId === selectedTier.id
                        }
                        onClick={() => void handleBook(selectedTier)}
                      >
                        {bookingTicketTypeId === selectedTier.id ? (
                          <Loader2 className="h-4 w-4 animate-spin" />
                        ) : (
                          <ShoppingBag className="h-4 w-4" />
                        )}
                        {selectedSoldOut
                          ? "Unavailable"
                          : user
                            ? `Buy Ticket — ${formatCurrency(selectedTier.price_minor * selectedQty, selectedTier.currency)}`
                            : "Sign in to book"}
                      </Button>
                    </div>
                  ) : null}
                </>
              )}
            </CardContent>
          </Card>
        </div>
      </div>
    </div>
  )
}
