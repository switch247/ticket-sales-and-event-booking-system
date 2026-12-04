import { Link } from "@tanstack/react-router"
import { useTranslation } from "react-i18next"
import { CalendarDays, CreditCard, Ticket } from "lucide-react"
import { useEffect, useState } from "react"
import { toast } from "sonner"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { PublicLayout } from "@/components/layout/root-layout"
import { Skeleton } from "@/components/ui/skeleton"
import { formatCurrency, formatDateTime } from "@/lib/format"
import { salesApi, type Booking, type BookingStatus } from "@/lib/sales-api"

const statusVariant: Record<
  BookingStatus,
  "default" | "secondary" | "destructive" | "outline"
> = {
  pending: "secondary",
  paid: "default",
  cancelled: "destructive",
  expired: "outline",
  refunded: "outline",
}

export function BookingsPage() {
  const { t } = useTranslation()
  const [bookings, setBookings] = useState<Booking[]>([])
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    let active = true
    async function loadBookings() {
      try {
        setLoading(true)
        const result = await salesApi.listBookings()
        if (!active) return
        setBookings(result.items ?? [])
      } catch (err) {
        if (!active) return
        toast.error(err instanceof Error ? err.message : t("common.error"))
      } finally {
        if (active) setLoading(false)
      }
    }
    void loadBookings()
    return () => {
      active = false
    }
  }, [t])

  if (loading) {
    return (
      <div className="space-y-4">
        {[1, 2, 3].map((i) => (
          <Skeleton key={i} className="h-24 rounded-2xl" />
        ))}
      </div>
    )
  }

  return (
    <PublicLayout>
      <div className="space-y-6">
        <div className="flex flex-col justify-between gap-4 sm:flex-row sm:items-center">
        <div>
          <h1 className="font-display text-3xl font-bold tracking-tight">
            {t("bookings.title")}
          </h1>
          <p className="mt-1 text-sm text-muted-foreground">
            {t("bookings.subtitle")}
          </p>
        </div>
        <Button asChild variant="outline" className="w-fit rounded-full">
          <Link to="/events">{t("events.browse")}</Link>
        </Button>
      </div>

      {bookings.length === 0 ? (
        <div className="mt-10 space-y-3 rounded-xl border border-dashed p-10 text-center text-sm text-muted-foreground">
          <p>{t("bookings.empty")}</p>
          <Button asChild size="sm">
            <Link to="/events">{t("events.browse")}</Link>
          </Button>
        </div>
      ) : (
        <div className="space-y-4">
          {bookings.map((booking) => (
            <Card key={booking.id} className="overflow-hidden">
              <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-3">
                <CardTitle className="font-mono text-base font-semibold">
                  #{booking.reference}
                </CardTitle>
                <Badge variant={statusVariant[booking.status]} className="capitalize">
                  {booking.status}
                </Badge>
              </CardHeader>
              <CardContent className="pt-0">
                <div className="grid gap-3 text-sm text-muted-foreground sm:grid-cols-3">
                  <div className="flex items-center gap-2">
                    <CalendarDays className="h-4 w-4" />
                    <span>
                      {booking.created_at
                        ? formatDateTime(booking.created_at)
                        : "-"}
                    </span>
                  </div>
                  <div className="flex items-center gap-2">
                    <CreditCard className="h-4 w-4" />
                    <span className="font-semibold text-foreground">
                      {formatCurrency(booking.total_minor, booking.currency)}
                    </span>
                  </div>
                  <div className="flex items-center gap-2">
                    <Ticket className="h-4 w-4" />
                    <span className="capitalize">{booking.channel}</span>
                  </div>
                </div>
                <div className="mt-4 flex justify-end gap-2">
                  <Button
                    asChild
                    size="sm"
                    variant={booking.status === "pending" ? "default" : "outline"}
                  >
                    <Link to="/bookings/$bookingId" params={{ bookingId: booking.id }}>
                      {booking.status === "pending"
                        ? t("bookings.payOnline")
                        : t("bookings.viewDetails")}
                    </Link>
                  </Button>
                </div>
              </CardContent>
            </Card>
          ))}
        </div>
      )}
    </div>
  )
}