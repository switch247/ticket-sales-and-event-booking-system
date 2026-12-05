import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { Link, useParams } from "@tanstack/react-router"
import { useTranslation } from "react-i18next"
import {
  AlertCircle,
  CheckCircle2,
  Download,
  Loader2,
  Printer,
  ShieldCheck,
  Ticket as TicketIcon,
} from "lucide-react"
import { QRCodeSVG } from "qrcode.react"
import { useState } from "react"
import { toast } from "sonner"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { ReservationCountdown } from "@/components/shared/reservation-countdown"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Skeleton } from "@/components/ui/skeleton"
import { financeApi } from "@/lib/finance-api"
import { formatCurrency, formatDateTime } from "@/lib/format"
import {
  salesApi,
  type Booking,
  type PaymentProvider,
  type SimulatedPaymentOutcome,
  type Ticket,
} from "@/lib/sales-api"

const ONLINE_PROVIDERS: Array<{
  value: PaymentProvider
  label: string
  etbOnly?: boolean
}> = [
  { value: "telebirr", label: "Telebirr (Simulated)", etbOnly: true },
  { value: "cbebirr", label: "CBE Birr (Simulated)", etbOnly: true },
  { value: "chapa", label: "Chapa Multi-Currency (Simulated)" },
  { value: "amole", label: "Amole (Simulated)", etbOnly: true },
  { value: "mpesa", label: "M-Pesa (Simulated)", etbOnly: true },
  { value: "card", label: "International Card (Visa / Mastercard)" },
]

const SIMULATED_OUTCOMES: Array<{
  value: SimulatedPaymentOutcome
  label: string
}> = [
  { value: "succeed", label: "Approve payment (Success)" },
  { value: "insufficient_funds", label: "Simulate insufficient funds" },
  { value: "declined", label: "Simulate provider declined" },
  { value: "timeout", label: "Simulate gateway timeout" },
]

export function BookingDetailPage() {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const params = useParams({ strict: false }) as { bookingId?: string }
  const bookingId = params.bookingId ?? ""

  const [provider, setProvider] = useState<PaymentProvider>("telebirr")
  const [payerPhone, setPayerPhone] = useState("")
  const [simulateOutcome, setSimulateOutcome] =
    useState<SimulatedPaymentOutcome>("succeed")
  const [lastPaymentError, setLastPaymentError] = useState<string | null>(null)
  const [reservationExpired, setReservationExpired] = useState(false)

  const returnedFromGateway =
    typeof window !== "undefined" &&
    new URLSearchParams(window.location.search).get("payment") === "returned"

  const bookingQuery = useQuery({
    queryKey: ["booking", bookingId],
    queryFn: () => salesApi.getBooking(bookingId),
    enabled: Boolean(bookingId),
    refetchInterval: (q) =>
      returnedFromGateway && q.state.data?.status === "pending" ? 1500 : false,
  })

  const activeCurrency = bookingQuery.data?.currency ?? "ETB"
  const availableProviders = ONLINE_PROVIDERS.filter(
    (p) => activeCurrency === "ETB" || !p.etbOnly,
  )
  const selectedProvider = availableProviders.some((p) => p.value === provider)
    ? provider
    : (availableProviders[0]?.value ?? "card")

  const publicSettingsQuery = useQuery({
    queryKey: ["public-settings"],
    queryFn: () => financeApi.getPublicSettings(),
    staleTime: 60_000,
  })

  const payMutation = useMutation({
    mutationFn: (id: string) =>
      salesApi.payBooking(id, {
        method: "online",
        provider: selectedProvider,
        payer_phone: payerPhone.trim() || undefined,
        simulate_outcome:
          simulateOutcome === "succeed" ? undefined : simulateOutcome,
        idempotency_key: `pay-${id}-${Date.now()}`,
      }),
    onSuccess: async (result) => {
      setLastPaymentError(null)
      if (result.checkout_url) {
        window.location.assign(result.checkout_url)
        return
      }
      queryClient.setQueryData(["booking", bookingId], result)
      await queryClient.invalidateQueries({ queryKey: ["my-bookings"] })
      toast.success(t("bookings.paymentSuccess"))
    },
    onError: async (err) => {
      const msg = err instanceof Error ? err.message : t("common.error")
      setLastPaymentError(msg)
      toast.error(msg)
      await queryClient.invalidateQueries({ queryKey: ["booking", bookingId] })
    },
  })

  const booking: Booking | null = bookingQuery.data ?? null
  const loading = bookingQuery.isLoading
  const paying = payMutation.isPending

  function handlePay() {
    if (!booking) return
    setLastPaymentError(null)
    payMutation.mutate(booking.id)
  }

  function downloadQR(ticket: Ticket) {
    const svg = document.getElementById(`qr-svg-${ticket.id}`)
    if (!svg) return
    const serializer = new XMLSerializer()
    const source = serializer.serializeToString(svg)
    const blob = new Blob([source], { type: "image/svg+xml;charset=utf-8" })
    const url = URL.createObjectURL(blob)
    const a = document.createElement("a")
    a.href = url
    a.download = `${ticket.ticket_number}.svg`
    a.click()
    URL.revokeObjectURL(url)
  }

  if (loading) {
    return (
      <div className="container space-y-4 py-10">
        <Skeleton className="h-8 w-48" />
        <Skeleton className="h-40 w-full" />
        <Skeleton className="h-40 w-full" />
      </div>
    )
  }

  if (!booking) {
    return (
      <div className="container space-y-4 py-10 text-center">
        <h1 className="text-2xl font-semibold">{t("bookings.notFound")}</h1>
        <Button asChild>
          <Link to="/events">{t("events.browse")}</Link>
        </Button>
      </div>
    )
  }

  const isPaid = booking.status === "paid"
  const items = booking.items ?? []
  const tickets = booking.tickets ?? []
  const payments = booking.payments ?? []

  return (
    <div className="container space-y-6 py-10">
      <div className="flex flex-col justify-between gap-4 md:flex-row md:items-center print:hidden">
        <div>
          <Badge
            variant={isPaid ? "default" : "secondary"}
            className="capitalize"
          >
            {booking.status}
          </Badge>
          <h1 className="mt-2 font-mono text-3xl font-bold tracking-tight">
            #{booking.reference}
          </h1>
          <p className="mt-1 text-sm text-muted-foreground">
            {t("bookings.event")} · {booking.event_id}
          </p>
        </div>
        <div className="flex flex-wrap gap-2">
          {isPaid ? (
            <Button variant="outline" onClick={() => window.print()}>
              <Printer className="h-4 w-4" />
              Print tickets
            </Button>
          ) : null}
          <Button variant="outline" asChild>
            <Link to="/bookings">{t("nav.myBookings")}</Link>
          </Button>
        </div>
      </div>

      <div className="grid gap-6 lg:grid-cols-5">
        <Card className="lg:col-span-3">
          <CardHeader>
            <CardTitle>{t("bookings.orderSummary")}</CardTitle>
          </CardHeader>
          <CardContent className="space-y-4">
            {items.map((item) => (
              <div
                key={item.ticket_type_id}
                className="flex items-center justify-between border-b pb-3 last:border-0"
              >
                <div>
                  <p className="font-medium">
                    Ticket Type · {item.ticket_type_id.slice(0, 8)}
                  </p>
                  <p className="text-sm text-muted-foreground">
                    {item.quantity} ×{" "}
                    {formatCurrency(item.unit_price_minor, booking.currency)}
                  </p>
                </div>
                <p className="font-semibold">
                  {formatCurrency(item.line_total_minor, booking.currency)}
                </p>
              </div>
            ))}
            <div className="space-y-1 border-t pt-4 text-sm">
              <div className="flex justify-between text-muted-foreground">
                <span>Subtotal</span>
                <span>
                  {formatCurrency(booking.subtotal_minor, booking.currency)}
                </span>
              </div>
              <div className="flex justify-between text-muted-foreground">
                <span>Platform fee (included in organizer settlement)</span>
                <span>
                  {formatCurrency(booking.platform_fee_minor, booking.currency)}
                </span>
              </div>
              <div className="flex items-center justify-between pt-2 text-base font-bold">
                <span>{t("bookings.total")}</span>
                <span className="font-mono">
                  {formatCurrency(booking.total_minor, booking.currency)}
                </span>
              </div>
              {(() => {
                const defaultCur =
                  publicSettingsQuery.data?.default_currency ?? "ETB"
                const rates = publicSettingsQuery.data?.exchange_rates
                const rate = rates?.[booking.currency]
                const baseRate = rates?.[defaultCur] ?? 1
                if (
                  booking.currency !== defaultCur &&
                  rate &&
                  rate > 0 &&
                  baseRate > 0
                ) {
                  const approxMinor = Math.round(
                    booking.total_minor * (rate / baseRate),
                  )
                  return (
                    <p className="text-right text-xs text-muted-foreground">
                      ≈ {formatCurrency(approxMinor, defaultCur)} at platform
                      rate (1 {booking.currency} ={" "}
                      {(rate / baseRate).toFixed(2)} {defaultCur})
                    </p>
                  )
                }
                return null
              })()}
            </div>
          </CardContent>
        </Card>

        {!isPaid && booking.status === "pending" ? (
          <Card className="lg:col-span-2 print:hidden">
            <CardHeader>
              <CardTitle className="flex items-center gap-2">
                <ShieldCheck className="h-5 w-5 text-primary" />
                Simulated Payment Checkout
              </CardTitle>
              <CardDescription>
                Choose a simulated Ethiopian payment provider and test outcome.
              </CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="space-y-2">
                <Label htmlFor="provider">Payment Provider</Label>
                <select
                  id="provider"
                  aria-label="Payment Provider"
                  value={selectedProvider}
                  onChange={(e) =>
                    setProvider(e.target.value as PaymentProvider)
                  }
                  className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
                >
                  {availableProviders.map((p) => (
                    <option key={p.value} value={p.value}>
                      {p.label}
                    </option>
                  ))}
                </select>
                {booking.currency !== "ETB" ? (
                  <p className="text-xs text-muted-foreground">
                    {booking.currency} checkout: ETB-only mobile wallets (Telebirr, CBE Birr, Amole, M-Pesa) are hidden.
                  </p>
                ) : null}
              </div>

              <div className="space-y-2">
                <Label htmlFor="payerPhone">Payer Phone (optional)</Label>
                <Input
                  id="payerPhone"
                  type="tel"
                  placeholder="+251911234567"
                  value={payerPhone}
                  onChange={(e) => setPayerPhone(e.target.value)}
                />
              </div>

              <div className="space-y-2">
                <Label htmlFor="simulateOutcome">Sandbox Outcome</Label>
                <select
                  id="simulateOutcome"
                  aria-label="Sandbox Outcome"
                  value={simulateOutcome}
                  onChange={(e) =>
                    setSimulateOutcome(
                      e.target.value as SimulatedPaymentOutcome,
                    )
                  }
                  className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
                >
                  {SIMULATED_OUTCOMES.map((o) => (
                    <option key={o.value} value={o.value}>
                      {o.label}
                    </option>
                  ))}
                </select>
              </div>

              {lastPaymentError ? (
                <div
                  role="alert"
                  className="flex items-start gap-2 rounded-lg border border-destructive/40 bg-destructive/10 p-3 text-sm text-destructive"
                >
                  <AlertCircle className="mt-0.5 h-4 w-4 shrink-0" />
                  <span>{lastPaymentError}</span>
                </div>
              ) : null}

              <Button
                onClick={() => void handlePay()}
                disabled={paying || reservationExpired}
                className="w-full"
              >
                {paying ? <Loader2 className="h-4 w-4 animate-spin" /> : null}
                {reservationExpired
                  ? "Reservation Expired"
                  : `Pay ${formatCurrency(booking.total_minor, booking.currency)}`}
              </Button>

              {booking.expires_at ? (
                <div className="flex flex-col items-center gap-1.5 text-center text-xs text-muted-foreground">
                  <ReservationCountdown
                    expiresAt={booking.expires_at}
                    onExpired={() => {
                      setReservationExpired(true)
                      void queryClient.invalidateQueries({
                        queryKey: ["booking", bookingId],
                      })
                    }}
                  />
                  <span>
                    {t("bookings.expiresAt")} {formatDateTime(booking.expires_at)}
                  </span>
                </div>
              ) : null}
            </CardContent>
          </Card>
        ) : null}
      </div>

      {payments.length > 0 ? (
        <Card className="print:hidden">
          <CardHeader>
            <CardTitle className="text-base">Payment Attempts</CardTitle>
          </CardHeader>
          <CardContent className="space-y-2 text-sm">
            {payments.map((p) => (
              <div
                key={p.id}
                className="flex flex-wrap items-center justify-between gap-2 rounded-lg border p-3"
              >
                <div className="flex items-center gap-2">
                  <Badge
                    variant={
                      p.status === "succeeded" ? "default" : "destructive"
                    }
                  >
                    {p.status}
                  </Badge>
                  <span className="font-medium uppercase">{p.provider}</span>
                  <span className="text-muted-foreground">
                    ({p.method}) · {formatCurrency(p.amount_minor, p.currency)}
                  </span>
                </div>
                <span className="text-xs text-muted-foreground">
                  {p.failure_reason ?? formatDateTime(p.created_at)}
                </span>
              </div>
            ))}
          </CardContent>
        </Card>
      ) : null}

      {isPaid && tickets.length > 0 ? (
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <TicketIcon className="h-5 w-5" />
              {t("bookings.tickets")} ({tickets.length})
            </CardTitle>
            <CardDescription>{t("bookings.ticketInstructions")}</CardDescription>
          </CardHeader>
          <CardContent>
            <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
              {tickets.map((ticket) => (
                <Card
                  key={ticket.id}
                  className="overflow-hidden border-2 print:break-inside-avoid"
                >
                  <CardContent className="space-y-4 p-5">
                    <div className="flex items-center justify-between">
                      <div>
                        <p className="font-mono text-xs font-semibold text-muted-foreground">
                          {ticket.ticket_number}
                        </p>
                        <p className="font-mono text-xs text-muted-foreground">
                          {ticket.qr_token.slice(0, 14)}…
                        </p>
                      </div>
                      <Badge
                        variant={
                          ticket.status === "valid" ? "default" : "secondary"
                        }
                      >
                        {ticket.status}
                      </Badge>
                    </div>

                    <div className="flex justify-center rounded-xl bg-white p-4">
                      <QRCodeSVG
                        id={`qr-svg-${ticket.id}`}
                        value={ticket.qr_token}
                        size={168}
                        level="M"
                      />
                    </div>

                    <div className="flex items-center justify-between text-xs text-muted-foreground">
                      <span>
                        {t("bookings.issued")}:{" "}
                        {formatDateTime(ticket.issued_at)}
                      </span>
                      {ticket.used_at ? (
                        <span className="inline-flex items-center gap-1 text-primary">
                          <CheckCircle2 className="h-3 w-3" />
                          {t("bookings.checkedIn")}
                        </span>
                      ) : null}
                    </div>

                    <Button
                      variant="outline"
                      size="sm"
                      className="w-full print:hidden"
                      onClick={() => downloadQR(ticket)}
                    >
                      <Download className="h-4 w-4" />
                      Download QR
                    </Button>
                  </CardContent>
                </Card>
              ))}
            </div>
          </CardContent>
        </Card>
      ) : null}
    </div>
  )
}
