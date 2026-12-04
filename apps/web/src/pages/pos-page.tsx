import { useTranslation } from "react-i18next"
import {
  CalendarDays,
  CreditCard,
  Loader2,
  Minus,
  Plus,
  Printer,
  Receipt,
  Search,
  Smartphone,
  Ticket,
} from "lucide-react"
import { QRCodeSVG } from "qrcode.react"
import { useCallback, useEffect, useRef, useState } from "react"
import { toast } from "sonner"

import { useAuth } from "@/app/auth-context"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Separator } from "@/components/ui/separator"
import { catalogApi, type TicketType } from "@/lib/catalog-api"
import { formatCurrency, formatDateTime } from "@/lib/format"
import {
  salesApi,
  type Booking,
  type CreatePOSSaleRequest,
} from "@/lib/sales-api"

type EventOption = {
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
}

export function POSPage() {
  const { t } = useTranslation()
  const { user } = useAuth()
  const [events, setEvents] = useState<EventOption[]>([])
  const [filteredEvents, setFilteredEvents] = useState<EventOption[]>([])
  const [selectedEvent, setSelectedEvent] = useState<EventOption | null>(null)
  const [eventSearch, setEventSearch] = useState("")
  const [eventDropdownOpen, setEventDropdownOpen] = useState(false)
  const eventDropdownRef = useRef<HTMLDivElement>(null)
  const [ticketTypes, setTicketTypes] = useState<TicketType[]>([])
  const [selectedTicketTypeId, setSelectedTicketTypeId] = useState("")
  const [quantity, setQuantity] = useState(1)
  const [form, setForm] = useState({ customer_name: "", customer_email: "" })
  const [submitting, setSubmitting] = useState(false)
  const [lastSale, setLastSale] = useState<Booking | null>(null)
  const [history, setHistory] = useState<Booking[]>([])
  const [loading, setLoading] = useState(false)

  const isStaff =
    user?.role === "pos" ||
    user?.role === "admin" ||
    user?.role === "organizer"

  const loadEvents = useCallback(async () => {
    setLoading(true)
    try {
      let all: EventOption[] = []
      if (user?.role === "pos") {
        // POS staff only see events they are assigned to.
        all = await catalogApi.listMyStaffEventDetails()
      } else {
        // Organizers and admins see all published events.
        const result = await catalogApi.listPublished({ page: 1, limit: 100 })
        all = (result.data ?? []).map((e) => ({
          id: e.id,
          title: e.title,
          slug: e.slug,
          description: e.description,
          category: e.category,
          venue: e.venue,
          start_at: e.start_at,
          end_at: e.end_at,
          cover_image_url: e.cover_image_url,
          currency: e.currency,
          status: e.status,
        }))
      }
      setEvents(all)
      setFilteredEvents(all)
    } catch (err) {
      toast.error(err instanceof Error ? err.message : t("common.error"))
    } finally {
      setLoading(false)
    }
  }, [user?.role, t])

  useEffect(() => {
    void loadEvents()
  }, [loadEvents])

  useEffect(() => {
    if (eventSearch.trim() === "") {
      setFilteredEvents(events)
    } else {
      const q = eventSearch.toLowerCase()
      setFilteredEvents(
        events.filter((e) => e.title.toLowerCase().includes(q)),
      )
    }
  }, [eventSearch, events])

  // Close dropdown when clicking outside
  useEffect(() => {
    function handleClickOutside(e: MouseEvent) {
      if (
        eventDropdownOpen &&
        eventDropdownRef.current &&
        !eventDropdownRef.current.contains(e.target as Node)
      ) {
        setEventDropdownOpen(false)
      }
    }
    document.addEventListener("mousedown", handleClickOutside)
    return () => document.removeEventListener("mousedown", handleClickOutside)
  }, [eventDropdownOpen])

  const loadHistory = useCallback(async () => {
    try {
      const res = await salesApi.listPOSSales(
        selectedEvent?.id || undefined,
        1,
        15,
      )
      if (selectedEvent?.id) setHistory(res.data ?? [])
    } catch {
      // ignore if user has no POS history yet
    }
  }, [selectedEvent])

  useEffect(() => {
    void loadHistory()
  }, [loadHistory])

  const loadTicketTypes = useCallback(async () => {
    if (!selectedEvent?.id) return
    try {
      const result = await catalogApi.listByEvent(selectedEvent.id)
      setTicketTypes(result ?? [])
      setSelectedTicketTypeId("")
    } catch (err) {
      toast.error(err instanceof Error ? err.message : t("common.error"))
    }
  }, [selectedEvent])

  useEffect(() => {
    void loadTicketTypes()
  }, [loadTicketTypes])

  const selectedTicketType = ticketTypes.find(
    (tt) => tt.id === selectedTicketTypeId,
  )
  const lineTotal = selectedTicketType
    ? selectedTicketType.price_minor * quantity
    : 0

  async function handleSelectEvent(event: EventOption) {
    setSelectedEvent(event)
    setEventSearch(event.title)
    setEventDropdownOpen(false)
    setTicketTypes([])
    setSelectedTicketTypeId("")
    setQuantity(1)
    void loadTicketTypes()
  }

  async function handleSubmit() {
    if (!selectedEvent || !selectedTicketType) return
    setSubmitting(true)
    try {
      const input: CreatePOSSaleRequest = {
        event_id: selectedEvent.id,
        ticket_type_id: selectedTicketTypeId,
        quantity,
        idempotency_key: `pos-${selectedEvent.id}-${selectedTicketTypeId}-${Date.now()}`,
        ...(form.customer_name.trim()
          ? { customer_name: form.customer_name.trim() }
          : {}),
        ...(form.customer_email.trim()
          ? { customer_phone: form.customer_email.trim() } // backend stores email in customer_phone field
          : {}),
      }
      const created = await salesApi.createPOSSale(input)
      setLastSale(created)
      toast.success(t("pos.saleComplete"))
      setQuantity(1)
      setForm({ customer_name: "", customer_email: "" })
      void loadHistory()
    } catch (err) {
      toast.error(err instanceof Error ? err.message : t("common.error"))
    } finally {
      setSubmitting(false)
    }
  }

  if (!isStaff) {
    return (
      <div className="container py-10 text-center">
        <h1 className="text-2xl font-semibold">{t("pos.staffOnly")}</h1>
        <p className="mt-2 text-muted-foreground">{t("pos.staffOnlyDesc")}</p>
      </div>
    )
  }

  return (
    <div className="container space-y-6 py-10">
      <div className="flex flex-col justify-between gap-4 md:flex-row md:items-center print:hidden">
        <div>
          <h1 className="text-3xl font-bold tracking-tight">{t("pos.title")}</h1>
          <p className="mt-2 text-muted-foreground">{t("pos.subtitle")}</p>
        </div>
        <Badge variant="outline" className="w-fit gap-2 px-3 py-1">
          <CreditCard className="h-4 w-4 text-primary" />
          {t("pos.cashSale")}
        </Badge>
      </div>

      {/* Main Sale Area - 2 Columns */}
      <div className="grid gap-6 lg:grid-cols-12 print:hidden">
        {/* Left Column: Event selection + Ticket selection + Sale form */}
        <div className="lg:col-span-7">
          {/* Event Selector - Cards View */}
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2">
                <Smartphone className="h-4 w-4" />
                {t("pos.selectEvent")}
              </CardTitle>
            </CardHeader>
            <CardContent className="p-0">
              {loading ? (
                <div className="p-6 flex flex-col items-center justify-center text-muted-foreground">
                  <Loader2 className="h-6 w-6 animate-spin mb-2" />
                  <p className="text-sm">{t("common.loading")}</p>
                </div>
              ) : filteredEvents.length === 0 ? (
                <div className="p-8 flex flex-col items-center justify-center text-muted-foreground">
                  <Search className="h-8 w-8 mb-2 opacity-40" />
                  <p className="text-sm">{t("pos.noEventsFound")}</p>
                </div>
              ) : (
                <div className="grid gap-3 p-3">
                  {filteredEvents.map((event) => {
                    const isSelected = selectedEvent?.id === event.id
                    const categoryMeta: Record<string, { label: string; badgeClass: string }> = {
                      concert: { label: "Music", badgeClass: "bg-sky-500/90 text-white" },
                      conference: { label: "Tech", badgeClass: "bg-indigo-500/90 text-white" },
                      workshop: { label: "Workshop", badgeClass: "bg-emerald-500/90 text-white" },
                      sports: { label: "Sports", badgeClass: "bg-lime-500/90 text-zinc-950" },
                      other: { label: "Other", badgeClass: "bg-amber-400/95 text-zinc-950" },
                    }
                    const meta = categoryMeta[event.category] || categoryMeta.other
                    return (
                      <button
                        key={event.id}
                        onClick={() => void handleSelectEvent(event)}
                        className={`group relative overflow-hidden rounded-xl border p-3 transition-all ${
                          isSelected
                            ? "border-primary bg-primary/5 shadow-sm"
                            : "border-border hover:border-primary/50 hover:shadow-sm"
                        }`}
                      >
                        <div className="absolute inset-0 bg-black/5 group-hover:bg-black/10 transition-colors" />
                        {event.cover_image_url ? (
                          <img
                            src={event.cover_image_url}
                            alt={event.title}
                            className="absolute inset-0 h-full w-full object-cover group-hover:scale-105 transition-transform duration-300"
                          />
                        ) : (
                          <div className="absolute inset-0 bg-gradient-to-br from-zinc-800 via-zinc-900 to-black flex items-center justify-center p-4">
                            <Ticket className="h-8 w-8 text-zinc-400" />
                          </div>
                        )}
                        <div className="relative z-10 flex flex-col p-3">
                          <div className="flex items-start justify-between">
                            <div>
                              <span className={meta.badgeClass}>
                                {meta.label}
                              </span>
                              <span className="ml-2 text-xs font-medium text-zinc-900/90 truncate">
                                {event.title}
                              </span>
                            </div>
                            {isSelected && (
                              <CheckCircleIcon className="h-5 w-5 text-primary" />
                            )}
                          </div>
                          <p className="text-xs text-zinc-500 mt-1 line-clamp-2">
                            {event.venue}
                          </p>
                          <div className="mt-2 flex items-center gap-1 text-xs text-zinc-500">
                            <CalendarDays className="h-3.5 w-3.5" />
                            <span>{formatDateTime(event.start_at)}</span>
                          </div>
                        </div>
                      </button>
                    )
                  })}
                </div>
              )}
            </CardContent>
          </Card>

          {/* Ticket Type Selector */}
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2">
                <Ticket className="h-4 w-4" />
                {t("pos.selectTicketType")}
              </CardTitle>
            </CardHeader>
            <CardContent className="space-y-3">
              {!selectedEvent ? (
                <div className="flex flex-col items-center justify-center py-10 text-muted-foreground">
                  <Smartphone className="h-8 w-8 mb-2 opacity-40" />
                  <p className="text-sm">{t("pos.selectEventFirst")}</p>
                </div>
              ) : ticketTypes.length === 0 ? (
                <div className="flex flex-col items-center justify-center py-10 text-muted-foreground">
                  <Ticket className="h-8 w-8 mb-2 opacity-40" />
                  <p className="text-sm">{t("pos.noTicketTypes")}</p>
                </div>
              ) : (
                <div className="space-y-2">
                  {ticketTypes.map((tt) => {
                    const remaining = tt.remaining
                    const lowStock = remaining <= 5 && remaining > 0
                    const outOfStock = remaining <= 0
                    return (
                      <button
                        key={tt.id}
                        onClick={() => setSelectedTicketTypeId(tt.id)}
                        disabled={outOfStock}
                        className={`flex items-center justify-between gap-3 rounded-xl border p-3 text-left transition-all ${
                          selectedTicketTypeId === tt.id
                            ? "border-primary bg-primary/5 shadow-sm"
                            : outOfStock
                              ? "border-border opacity-50 cursor-not-allowed"
                              : "border-border hover:border-primary/50 hover:bg-muted/50"
                        }`}
                      >
                        <div className="flex-1">
                          <div className="flex items-center gap-2">
                            <span className="font-medium truncate">{tt.name}</span>
                            {lowStock && (
                              <span className="text-xs font-medium text-amber-600 bg-amber-50 px-2 py-0.5 rounded">
                                {remaining} left
                              </span>
                            )}
                            {outOfStock && (
                              <span className="text-xs font-medium text-destructive bg-destructive/10 px-2 py-0.5 rounded">
                                Sold out
                              </span>
                            )}
                          </div>
                          <div className="mt-1 flex items-center gap-2 text-xs text-zinc-500">
                            <span>{formatCurrency(tt.price_minor, tt.currency)}</span>
                            <span className="font-normal">/ ticket</span>
                          </div>
                        </div>
                        <div className="flex items-center justify-end">
                          {selectedTicketTypeId === tt.id && (
                            <CheckCircleIcon className="h-4 w-4 text-primary" />
                          )}
                        </div>
                      </button>
                    )
                  })}
                </div>
              )}
            </CardContent>
          </Card>

          {/* Sale Form */}
          <Card>
            <CardHeader>
              <CardTitle>{t("pos.saleDetails")}</CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="space-y-2">
                <Label htmlFor="pos-quantity">{t("pos.quantity")}</Label>
                <div className="flex items-center gap-2">
                  <Button
                    type="button"
                    variant="outline"
                    size="icon"
                    className="h-9 w-9 rounded-full"
                    disabled={
                      !selectedTicketType ||
                      quantity <= 1 ||
                      submitting
                    }
                    onClick={() =>
                      setQuantity(Math.max(1, quantity - 1))
                    }
                  >
                    <Minus className="h-4 w-4" />
                  </Button>
                  <Input
                    id="pos-quantity"
                    type="number"
                    min={1}
                    max={
                      selectedTicketType?.max_per_order ??
                      selectedTicketType?.remaining ??
                      10
                    }
                    value={quantity}
                    onChange={(e) => {
                      const val = Math.max(
                        1,
                        Math.min(
                          selectedTicketType?.max_per_order ??
                            selectedTicketType?.remaining ??
                            10,
                          Number(e.target.value) || 1,
                        ),
                      )
                      setQuantity(val)
                    }}
                    disabled={!selectedTicketType || submitting}
                    className="w-16 text-center"
                  />
                  <Button
                    type="button"
                    variant="outline"
                    size="icon"
                    className="h-9 w-9 rounded-full"
                    disabled={
                      !selectedTicketType ||
                      quantity >=
                        (selectedTicketType?.max_per_order ??
                          selectedTicketType?.remaining ??
                          10) ||
                      submitting
                    }
                    onClick={() =>
                      setQuantity(
                        Math.min(
                          selectedTicketType?.max_per_order ??
                            selectedTicketType?.remaining ??
                            10,
                          quantity + 1,
                        ),
                      )
                    }
                  >
                    <Plus className="h-4 w-4" />
                  </Button>
                </div>
              </div>
              <Separator />
              <div className="space-y-2">
                <Label htmlFor="customer_name">{t("pos.customerName")}</Label>
                <Input
                  id="customer_name"
                  value={form.customer_name}
                  onChange={(e) =>
                    setForm({ ...form, customer_name: e.target.value })
                  }
                  placeholder={t("pos.customerNamePlaceholder")}
                />
              </div>
              <div className="space-y-2">
                <Label htmlFor="customer_email">{t("pos.customerEmail")}</Label>
                <Input
                  id="customer_email"
                  type="email"
                  value={form.customer_email}
                  onChange={(e) =>
                    setForm({ ...form, customer_email: e.target.value })
                  }
                  placeholder={t("pos.customerEmailPlaceholder")}
                />
              </div>
              <Separator />
              <div className="rounded-lg bg-primary/10 p-3 text-sm">
                <div className="flex justify-between font-semibold">
                  <span>{t("pos.lineTotal")}</span>
                  <span className="text-primary font-bold">
                    {formatCurrency(lineTotal)}
                  </span>
                </div>
                <div className="mt-1 flex justify-between text-xs text-muted-foreground">
                  <span>{t("pos.channel")}</span>
                  <span>POS / Cash</span>
                </div>
              </div>
              <Button
                onClick={() => void handleSubmit()}
                disabled={
                  !selectedTicketType ||
                  submitting ||
                  quantity < 1
                }
                className="w-full py-3"
              >
                {submitting ? (
                  <Loader2 className="h-4 w-4 animate-spin" />
                ) : (
                  <CreditCard className="h-4 w-4" />
                )}
                {t("pos.completeSale")}
              </Button>
            </CardContent>
          </Card>
        </div>

        {/* Right Column: Receipt + History */}
        <div className="lg:col-span-5">
          {/* Receipt Card */}
          {lastSale ? (
            <Card className="border-primary/40">
              <CardHeader className="flex flex-row items-center justify-between">
                <div>
                  <CardTitle className="flex items-center gap-2">
                    <Receipt className="h-5 w-5 text-primary" />
                    Issued POS Receipt #{lastSale.reference}
                  </CardTitle>
                  <p className="text-sm text-muted-foreground">
                    Total: {formatCurrency(
                      lastSale.total_minor,
                      lastSale.currency,
                    )}
                    · Cash
                  </p>
                </div>
                <Button
                  variant="outline"
                  size="sm"
                  className="print:hidden"
                  onClick={() => window.print()}
                >
                  <Printer className="h-4 w-4" />
                  Print Receipt
                </Button>
              </CardHeader>
              <CardContent className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                {(lastSale.tickets ?? []).map((tk) => (
                  <div
                    key={tk.id}
                    className="flex flex-col items-center gap-2 rounded-xl border p-4"
                  >
                    <p className="font-mono text-xs font-semibold">
                      {tk.ticket_number}
                    </p>
                    <div className="rounded-lg bg-white p-2">
                      <QRCodeSVG value={tk.qr_token} size={100} />
                    </div>
                    <p className="font-mono text-[11px] text-muted-foreground">
                      {tk.qr_token.slice(0, 14)}…
                    </p>
                  </div>
                ))}
              </CardContent>
            </Card>
          ) : (
            <Card>
              <CardHeader>
                <CardTitle className="text-base">
                  {t("pos.readyForSale")}
                </CardTitle>
              </CardHeader>
              <CardContent className="flex flex-col items-center justify-center py-10 text-muted-foreground">
                <CreditCard className="h-8 w-8 mb-2 opacity-40" />
                <p className="text-sm">
                  {t("pos.selectEventAndTicket")}
                </p>
              </CardContent>
            </Card>
          )}

          {/* Recent POS Cash Sales */}
          <Card>
            <CardHeader className="flex items-center justify-between">
              <CardTitle className="text-base">
                {t("pos.recentSales")}
              </CardTitle>
            </CardHeader>
            <CardContent>
              {history.length === 0 ? (
                <div className="flex flex-col items-center justify-center py-10 text-muted-foreground">
                  <CreditCard className="h-8 w-8 mb-2 opacity-40" />
                  <p className="text-sm">{t("pos.noSalesYet")}</p>
                </div>
              ) : (
                <div className="space-y-1 text-sm">
                  {history.map((sale) => (
                    <div
                      key={sale.id}
                      className="flex flex-wrap items-center justify-between gap-2 rounded-lg border p-3"
                    >
                      <div>
                        <span className="font-mono font-semibold">
                          #{sale.reference}
                        </span>
                        <span className="ml-2 text-muted-foreground">
                          {sale.customer_name ?? "Walk-in"}
                        </span>
                      </div>
                      <div className="flex items-center gap-3">
                        <span className="font-semibold tabular-nums">
                          {formatCurrency(
                            sale.total_minor,
                            sale.currency,
                          )}
                        </span>
                        <span className="text-xs text-muted-foreground">
                          {formatDateTime(sale.created_at)}
                        </span>
                      </div>
                    </div>
                  ))}
                </div>
              )}
            </CardContent>
          </Card>
        </div>
      </div>
    </div>
  )
}

function CheckCircleIcon({ className }: { className: string }) {
  return (
    <svg
      className={className}
      fill="none"
      viewBox="0 0 24 24"
      stroke="currentColor"
    >
      <path
        strokeLinecap="round"
        strokeLinejoin="round"
        strokeWidth="2"
        d="M5 13l4 4L19 7"
      />
    </svg>
  )
}
