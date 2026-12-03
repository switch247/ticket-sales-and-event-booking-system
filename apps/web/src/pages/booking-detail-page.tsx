import { Link } from "@tanstack/react-router"
import { useTranslation, type UseTranslationResponse } from "react-i18next"
import {
  Ticket as TicketIcon,
  CheckCircle2,
  Loader2,
} from "lucide-react"
import { useEffect, useState } from "react"

import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Skeleton } from "@/components/ui/skeleton"
import { toast } from "sonner"
import {
  salesApi,
  type Booking,
  type Ticket,
} from "@/lib/sales-api"

export function BookingDetailPage() {
  const { t } = useTranslation() as UseTranslationResponse<"translation", undefined>
  const searchParams = new URLSearchParams(window.location.search)
  const bookingId = searchParams.get("bookingId") ?? ""

  const [booking, setBooking] = useState<Booking | null>(null)
  const [loading, setLoading] = useState(true)
  const [paying, setPaying] = useState(false)

  useEffect(() => {
    let active = true
    async function loadBooking() {
      try {
        setLoading(true)
        const result = await salesApi.getBooking(bookingId)
        if (!active) return
        setBooking(result)
      } catch (err) {
        if (!active) return
        toast.error(err instanceof Error ? err.message : t("common.error"))
      } finally {
        if (active) setLoading(false)
      }
    }
    if (bookingId) {
      void loadBooking()
    }
    return () => {
      active = false
    }
  }, [bookingId, t])

  async function handlePay(method: "online" | "cash") {
    if (!booking) return
    setPaying(true)
    try {
      const result = await salesApi.payBooking(booking.id, {
        method,
        provider: method === "online" ? "simulated" : "cash",
      })
      setBooking(result)
      toast.success(t("bookings.paymentSuccess"))
    } catch (err) {
      toast.error(err instanceof Error ? err.message : t("common.error"))
    } finally {
      setPaying(false)
    }
  }

  if (loading) {
    return (
      <div className="container py-10">
        <div className="space-y-4">
          <Skeleton className="h-8 w-48" />
          <Skeleton className="h-4 w-full max-w-2xl" />
          <Skeleton className="h-40 w-full" />
          <Skeleton className="h-28 w-full" />
          {Array.from({ length: 3 }).map((_, i) => (
            <Skeleton key={i} className="h-28 w-full" />
          ))}
        </div>
      </div>
    )
  }

  if (!booking) {
    return (
      <div className="container py-10 text-center">
        <h1 className="text-2xl font-semibold">{t("bookings.notFound")}</h1>
        <Button asChild>
          <Link to="/events">{t("events.browse")}</Link>
        </Button>
      </div>
    )
  }

  const isPaid = booking.status === "paid"

  return (
    <div className="container py-10">
      <div className="flex flex-col justify-between gap-4 md:flex-row md:items-center mb-6">
        <div>
          <BadgeVariant status={booking.status} t={t} />
          <h1 className="text-3xl font-bold tracking-tight mt-2">
            #{booking.reference}
          </h1>
          <p className="mt-2 text-muted-foreground">
            {t("bookings.event")} #{booking.event_id}
          </p>
        </div>
        <div className="flex gap-2">
          {!isPaid && (
            <div className="flex gap-2">
              <Button
                onClick={() => handlePay("online")}
                disabled={paying}
                className="w-full md:w-auto"
              >
                {paying ? (
                  <Loader2 className="h-4 w-4 animate-spin" />
                ) : null}
                {t("bookings.payOnline")}
              </Button>
              <Button
                variant="outline"
                onClick={() => handlePay("cash")}
                disabled={paying}
                className="w-full md:w-auto"
              >
                {t("bookings.payCash")}
              </Button>
            </div>
          )}
          {isPaid && (
            <Button variant="outline" asChild size="sm">
              <Link to="/events">{t("bookings.backToEvents")}</Link>
            </Button>
          )}
        </div>
      </div>

      {/* Order summary */}
      <Card>
        <CardHeader>
          <CardTitle>{t("bookings.orderSummary")}</CardTitle>
        </CardHeader>
        <CardContent>
          <div className="space-y-4">
            {booking.items.map((item) => (
              <div
                key={item.ticket_type_id}
                className="flex items-center justify-between border-b pb-3 last:border-0"
              >
                <div className="flex flex-col gap-1">
                  <p className="font-medium">
                    Ticket Type #{item.ticket_type_id}
                  </p>
                  <p className="text-sm text-muted-foreground">
                    {item.quantity} x {item.unit_price_minor / 100} {booking.currency}
                  </p>
                </div>
                <p className="font-medium">
                  {item.line_total_minor / 100} {booking.currency}
                </p>
              </div>
            ))}
            <div className="flex items-center justify-between pt-4 border-t">
              <span className="font-semibold">{t("bookings.total")}</span>
              <span className="font-mono font-bold">
                {booking.total_minor / 100} {booking.currency}
              </span>
            </div>
          </div>
        </CardContent>
      </Card>

      {/* Tickets with QR codes */}
      {isPaid && booking.tickets.length > 0 && (
        <Card>
          <CardHeader>
            <CardTitle>
              <TicketIcon className="h-4 w-4 mr-2" />
              {t("bookings.tickets")}
            </CardTitle>
          </CardHeader>
          <CardContent>
            <p className="text-sm text-muted-foreground mb-4">
              {t("bookings.ticketInstructions")}
            </p>
            <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
              {booking.tickets.map((ticket) => (
                <TicketCard key={ticket.id} ticket={ticket} t={t} />
              ))}
            </div>
          </CardContent>
        </Card>
      )}

      {!isPaid && booking.expires_at && (
        <Card className="border-dashed bg-muted/50">
          <CardContent className="p-4 text-center">
            <p className="text-sm text-muted-foreground">
              {t("bookings.expiresAt")}
              <span className="font-mono">
                {new Date(booking.expires_at).toLocaleString()}
              </span>
            </p>
          </CardContent>
        </Card>
      )}
    </div>
  )
}

function BadgeVariant({
  status,
  t,
}: {
  status: string
  t: UseTranslationResponse<"translation", undefined>["t"]
}) {
  const variants: Record<string, string> = {
    pending: "secondary",
    paid: "default",
    cancelled: "destructive",
    expired: "outline",
    refunded: "outline",
  }
  const labels: Record<string, string> = {
    pending: t("bookings.statusPending") ?? "Pending",
    paid: t("bookings.statusPaid") ?? "Paid",
    cancelled: t("bookings.statusCancelled") ?? "Cancelled",
    expired: t("bookings.statusExpired") ?? "Expired",
    refunded: t("bookings.statusRefunded") ?? "Refunded",
  }
  return (
    <span
      className={`inline-flex items-center rounded-full border px-2.5 py-0.5 text-xs font-semibold border-transparent ${
        variants[status] ?? "secondary"
      }`}
    >
      {labels[status] ?? status}
    </span>
  )
}

function TicketCard({
  ticket,
  t,
}: {
  ticket: Ticket
  t: UseTranslationResponse<"translation", undefined>["t"]
}) {
  const isUsed = ticket.status === "used"
  return (
    <Card
      key={ticket.id}
      className="border-lg rounded-2xl overflow-hidden relative group"
    >
      <div className="absolute inset-0 bg-gradient-to-t from-black/40 via-black/10 to-transparent pointer-events-none" />
      <div className="relative p-6">
        <div className="flex items-center justify-between mb-4">
          <div>
            <p className="text-xs font-semibold text-muted-foreground uppercase tracking-wider">
              {ticket.ticket_number}
            </p>
            <p className="font-bold text-xl">
              {ticket.qr_token.substring(0, 8)}…
            </p>
          </div>
          <BadgeVariant status={ticket.status} t={t} />
        </div>

        {/* QR Code placeholder - rendered as a visual block */}
        <div className="flex items-center justify-center h-48 w-full rounded-xl border-2 border-dashed border-primary/30 bg-muted/50 mb-4 relative overflow-hidden">
          <div className="absolute inset-0 flex items-center justify-center">
            <div className="relative">
              {[0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10].map((row) => (
                <div key={row} className="flex gap-0.5">
                  {[0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10].map((col) => (
                    <div
                      key={col}
                      className={`h-3 w-3 ${
                        (row + col) % 3 === 0
                          ? "bg-primary"
                          : "bg-muted"
                      } rounded`}
                    />
                  ))}
                </div>
              ))}
            </div>
            <div className="absolute inset-0 flex flex-col items-center justify-center">
              <TicketIcon className="h-6 w-6 text-primary/60" />
              <p className="mt-2 text-xs font-medium text-primary/60">
                {t("bookings.qrCode")}
              </p>
            </div>
          </div>
        </div>

        <div className="grid grid-cols-2 gap-2 text-sm">
          <div className="flex flex-col gap-1">
            <span className="text-muted-foreground">
              {t("bookings.status")}
            </span>
            <span className={`font-medium ${isUsed ? "text-destructive" : ""}`}>
              {ticket.status}
            </span>
          </div>
          <div className="flex flex-col gap-1 text-right">
            <span className="text-muted-foreground">
              {t("bookings.issued")}
            </span>
            <span className="font-medium">
              {new Date(ticket.issued_at).toLocaleDateString()}
            </span>
          </div>
        </div>

        {ticket.used_at && (
          <div className="mt-3 pt-3 border-t border-border/50 flex items-center gap-2 text-xs text-muted-foreground">
            <CheckCircle2 className="h-3 w-3 text-primary" />
            <span>{t("bookings.checkedIn")}</span>
          </div>
        )}
      </div>
    </Card>
  )
}
