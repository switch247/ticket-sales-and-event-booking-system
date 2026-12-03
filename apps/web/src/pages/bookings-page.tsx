import { useTranslation } from "react-i18next"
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
  CalendarDays,
  Clock,
  MapPin,
  Ticket,
} from "lucide-react"
import { salesApi, type Booking, type BookingStatus } from "@/lib/sales-api"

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
        setBookings(result.data ?? [])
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
      <div className="container py-10">
        <div className="grid gap-4">
          {[1, 2, 3].map((i) => (
            <Skeleton key={i} className="h-20" />
          ))}
        </div>
      </div>
    )
  }

  return (
    <div className="container py-10">
      <div className="flex flex-col justify-between gap-4 md:flex-row md:items-center mb-6">
        <div>
          <h1 className="text-3xl font-bold tracking-tight">
            {t("bookings.title")}
          </h1>
          <p className="mt-2 text-muted-foreground">
            {t("bookings.subtitle")}
          </p>
        </div>
      </div>

      {bookings.length === 0 ? (
        <div className="mt-10 rounded-xl border border-dashed p-8 text-center text-sm text-muted-foreground">
          <p>{t("bookings.empty")}</p>
          <p className="mt-1">{t("common.comingSoon")}</p>
        </div>
      ) : (
        <div className="space-y-4">
          {bookings.map((booking) => (
            <Card key={booking.id} className="overflow-hidden">
              <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
                <CardTitle className="text-sm font-medium">
                  #{booking.reference}
                </CardTitle>
                <div className="flex items-center gap-2">
                  <BadgeStatus status={booking.status} />
                </div>
              </CardHeader>
              <CardContent className="pt-0">
                <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
                  <div className="col-span-2">
                    <div className="flex items-center gap-2 text-sm text-muted-foreground">
                      <CalendarDays className="h-3 w-3" />
                      <span>
                        {new Date(booking.created_at).toLocaleDateString(
                          undefined,
                          {
                            weekday: "short",
                            year: "numeric",
                            month: "numeric",
                            day: "numeric",
                          },
                        )}
                      </span>
                    </div>
                  </div>
                  <div className="col-span-2">
                    <div className="flex items-center gap-2 text-sm text-muted-foreground">
                      <MapPin className="h-3 w-3" />
                      <span className="font-medium">
                        Event #{booking.event_id}
                      </span>
                    </div>
                  </div>
                  <div className="col-span-2">
                    <div className="flex items-center gap-2 text-sm text-muted-foreground">
                      <Clock className="h-3 w-3" />
                      <span className="font-medium">
                        {booking.total_minor / 100} {booking.currency}
                      </span>
                    </div>
                  </div>
                  <div className="col-span-2">
                    <div className="flex items-center gap-2 text-sm text-muted-foreground">
                      <Ticket className="h-3 w-3" />
                      <span className="font-medium">
                        {booking.tickets.length} ticket(s)
                      </span>
                    </div>
                  </div>
                </div>
                <div className="mt-4 flex justify-end">
                  <Button
                    asChild
                    size="sm"
                    variant="outline"
                    disabled={booking.status !== "pending"}
                  >
                    <a
                      href={`/bookings/${booking.id}`}
                      onClick={(e) => {
                        e.preventDefault()
                        window.location.href = `/bookings/${booking.id}`
                      }}
                    >
                      {t("bookings.viewDetails")}
                    </a>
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

function BadgeStatus({ status }: { status: BookingStatus }) {
  const variants: Record<BookingStatus, string> = {
    pending: "secondary",
    paid: "default",
    cancelled: "destructive",
    expired: "outline",
    refunded: "outline",
  }
  const labels: Record<BookingStatus, string> = {
    pending: "Pending",
    paid: "Paid",
    cancelled: "Cancelled",
    expired: "Expired",
    refunded: "Refunded",
  }
  return (
    <span
      className={`inline-flex items-center rounded-full border px-2.5 py-0.5 text-xs font-semibold border-transparent ${
        variants[status]
      }`}
    >
      {labels[status]}
    </span>
  )
}
