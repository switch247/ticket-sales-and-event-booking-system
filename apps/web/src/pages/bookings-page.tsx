import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { Link } from "@tanstack/react-router"
import { useTranslation } from "react-i18next"
import {
  AlertTriangle,
  CalendarDays,
  CreditCard,
  Loader2,
  Ticket,
} from "lucide-react"
import { useState } from "react"
import { toast } from "sonner"

import { Pagination } from "@/components/data/pagination"
import { ReservationCountdown } from "@/components/shared/reservation-countdown"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Label } from "@/components/ui/label"
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog"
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
  const queryClient = useQueryClient()
  const [refundDialog, setRefundDialog] = useState(false)
  const [refundBookingId, setRefundBookingId] = useState<string | null>(null)
  const [refundReason, setRefundReason] = useState("")
  const [page, setPage] = useState(1)
  const [limit, setLimit] = useState(10)

  const bookingsQuery = useQuery({
    queryKey: ["my-bookings", page, limit],
    queryFn: () => salesApi.listBookings(page, limit),
  })
  const bookings: Booking[] = bookingsQuery.data?.items ?? []
  const total = bookingsQuery.data?.total ?? bookings.length

  const refundMutation = useMutation({
    mutationFn: (bookingId: string) => salesApi.requestRefund(bookingId),
    onSuccess: () => {
      toast.success(t("bookings.refundRequest"))
      setRefundDialog(false)
      setRefundBookingId(null)
      setRefundReason("")
      void queryClient.invalidateQueries({ queryKey: ["my-bookings"] })
    },
    onError: (err: unknown) => {
      toast.error(err instanceof Error ? err.message : t("common.error"))
    },
  })

  function handleRefundSubmit(e: React.FormEvent) {
    e.preventDefault()
    if (!refundBookingId) return
    refundMutation.mutate(refundBookingId)
  }

  if (bookingsQuery.isLoading) {
    return (
      <div className="space-y-4 py-8">
        {[1, 2, 3].map((i) => (
          <Skeleton key={i} className="h-24 rounded-2xl" />
        ))}
      </div>
    )
  }

  return (
    <div className="p-4 space-y-6">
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
                <div className="flex items-center gap-2">
                  {booking.status === "pending" && booking.expires_at ? (
                    <ReservationCountdown
                      expiresAt={booking.expires_at}
                      onExpired={() =>
                        void queryClient.invalidateQueries({
                          queryKey: ["my-bookings"],
                        })
                      }
                    />
                  ) : null}
                  <Badge variant={statusVariant[booking.status]} className="capitalize">
                    {booking.status}
                  </Badge>
                </div>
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
                  {booking.status === "paid" && booking.channel === "online" && (
                    <Button
                      size="sm"
                      variant="outline"
                      onClick={() => {
                        setRefundBookingId(booking.id)
                        setRefundDialog(true)
                      }}
                      disabled={refundMutation.isPending && refundBookingId === booking.id}
                    >
                      {refundMutation.isPending && refundBookingId === booking.id ? (
                        <Loader2 className="h-3 w-3 animate-spin" />
                      ) : (
                        <AlertTriangle className="h-3 w-3" />
                      )}
                      {t("bookings.refundRequest")}
                    </Button>
                  )}
                </div>
              </CardContent>
            </Card>
          ))}
          <Pagination
            page={page}
            limit={limit}
            total={total}
            onPageChange={setPage}
            onLimitChange={(nextLimit) => {
              setLimit(nextLimit)
              setPage(1)
            }}
          />
        </div>
      )}

      {/* Refund Request Dialog */}
      <Dialog open={refundDialog} onOpenChange={setRefundDialog}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Request Refund</DialogTitle>
            <DialogDescription>
              Request a refund for this booking. The platform fee will be retained.
            </DialogDescription>
          </DialogHeader>
          <form className="space-y-4" onSubmit={handleRefundSubmit}>
            <div className="space-y-4">
              <Label htmlFor="refund-reason">Reason (optional)</Label>
              <textarea
                id="refund-reason"
                rows={3}
                className="w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
                value={refundReason}
                onChange={(e) => setRefundReason(e.target.value)}
                placeholder="Why are you requesting a refund?"
              ></textarea>
            </div>
            <DialogFooter>
              <Button
                type="button"
                variant="outline"
                onClick={() => setRefundDialog(false)}
              >
                {t("common.cancel")}
              </Button>
              <Button type="submit" disabled={refundMutation.isPending}>
                {refundMutation.isPending ? (
                  <Loader2 className="h-4 w-4 animate-spin" />
                ) : null}
                {t("bookings.refundRequest")}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>
    </div>

  )
}