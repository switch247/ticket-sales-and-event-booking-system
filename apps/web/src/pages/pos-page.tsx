import { useTranslation } from "react-i18next"
import { Loader2, CreditCard } from "lucide-react"
import { useEffect, useState } from "react"

import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { toast } from "sonner"
import { catalogApi, type TicketType } from "@/lib/catalog-api"
import { salesApi, type CreatePOSSaleRequest } from "@/lib/sales-api"
import { useAuth } from "@/app/auth-context"

export function POSPage() {
  const { t } = useTranslation()
  const { user } = useAuth()
  const [events, setEvents] = useState<TicketTypeWithEvent[]>([])
  const [selectedEventId, setSelectedEventId] = useState("")
  const [ticketTypes, setTicketTypes] = useState<TicketType[]>([])
  const [selectedTicketTypeId, setSelectedTicketTypeId] = useState("")
  const [quantity, setQuantity] = useState(1)
  const [form, setForm] = useState({
    customer_name: "",
    customer_phone: "",
  })
  const [submitting, setSubmitting] = useState(false)

  const isStaff = user?.role === "pos" || user?.role === "scanner" || user?.role === "admin" || user?.role === "organizer"

  useEffect(() => {
    let active = true
    async function loadEvents() {
      try {
        // Load published events for POS to select from
        const result = await catalogApi.listPublished({ page: 1, limit: 100 })
        if (!active) return
        setEvents(
          (result.data ?? []).map((e) => ({
            id: e.id,
            title: e.title,
            start_at: e.start_at,
          })),
        )
      } catch (err) {
        if (!active) return
        toast.error(err instanceof Error ? err.message : t("common.error"))
      }
    }
    void loadEvents()
    return () => {
      active = false
    }
  }, [t])

  useEffect(() => {
    if (!selectedEventId) return
    let active = true
    async function loadTicketTypes() {
      try {
        const result = await catalogApi.listByEvent(selectedEventId)
        if (!active) return
        setTicketTypes(result)
      } catch (err) {
        if (!active) return
        toast.error(err instanceof Error ? err.message : t("common.error"))
      }
    }
    void loadTicketTypes()
    return () => {
      active = false
    }
  }, [selectedEventId, t])

  const selectedTicketType = ticketTypes.find((t) => t.id === selectedTicketTypeId)
  const lineTotal = selectedTicketType
    ? selectedTicketType.price_minor * quantity
    : 0

  async function handleSubmit() {
    if (!selectedTicketType) return
    setSubmitting(true)
    try {
      const input: CreatePOSSaleRequest = {
        event_id: selectedEventId,
        ticket_type_id: selectedTicketTypeId,
        quantity,
        ...(form.customer_name ? { customer_name: form.customer_name } : {}),
        ...(form.customer_phone ? { customer_phone: form.customer_phone } : {}),
      }
      await salesApi.createPOSSale(input)
      toast.success(t("pos.saleComplete"))
      setQuantity(1)
      setForm({ customer_name: "", customer_phone: "" })
      setSelectedTicketTypeId("")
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
        <p className="mt-2 text-muted-foreground">
          {t("pos.staffOnlyDesc")}
        </p>
      </div>
    )
  }

  return (
    <div className="container py-10">
      <div className="flex flex-col justify-between gap-4 md:flex-row md:items-center mb-6">
        <div>
          <h1 className="text-3xl font-bold tracking-tight">
            {t("pos.title")}
          </h1>
          <p className="mt-2 text-muted-foreground">
            {t("pos.subtitle")}
          </p>
        </div>
        <div className="flex items-center gap-2">
          <CreditCard className="h-5 w-5 text-primary" />
          <span className="font-medium text-muted-foreground">
            {t("pos.cashSale")}
          </span>
        </div>
      </div>

      <div className="grid gap-6 md:grid-cols-4">
        {/* Step 1: Select event */}
        <Card className="col-span-1 md:col-span-2">
          <CardHeader>
            <CardTitle>{t("pos.selectEvent")}</CardTitle>
          </CardHeader>
          <CardContent>
            {events.length === 0 ? (
              <p className="text-sm text-muted-foreground text-center py-4">
                {t("pos.noEvents")}
              </p>
            ) : (
              <div className="space-y-2">
                {events.map((event) => (
                  <Button
                    key={event.id}
                    onClick={() => setSelectedEventId(event.id)}
                    variant={selectedEventId === event.id ? "default" : "outline"}
                    className="w-full justify-start px-4"
                  >
                    {event.title} (
                    {new Date(event.start_at).toLocaleDateString()})
                  </Button>
                ))}
              </div>
            )}
          </CardContent>
        </Card>

        {/* Step 2: Select ticket type */}
        {selectedEventId && (
          <Card className="col-span-1 md:col-span-2">
            <CardHeader>
              <CardTitle>{t("pos.selectTicketType")}</CardTitle>
            </CardHeader>
            <CardContent>
              {ticketTypes.length === 0 ? (
                <p className="text-sm text-muted-foreground text-center py-4">
                  {t("pos.noTicketTypes")}
                </p>
              ) : (
                <div className="space-y-3">
                  {ticketTypes.map((tt) => (
                    <Button
                      key={tt.id}
                      onClick={() => setSelectedTicketTypeId(tt.id)}
                      variant={
                        selectedTicketTypeId === tt.id
                          ? "default"
                          : "outline"
                      }
                      className="w-full justify-start px-4"
                    >
                      {tt.name}
                      <span className="ml-auto text-muted-foreground">
                        {tt.price_minor / 100} ETB
                      </span>
                      <span className="ml-auto text-xs text-muted-foreground">
                        {tt.remaining} left
                      </span>
                    </Button>
                  ))}
                </div>
              )}
            </CardContent>
          </Card>
        )}

        {/* Step 3: Quantity + customer */}
        {selectedTicketType && (
          <Card className="col-span-1 md:col-span-2">
            <CardHeader>
              <CardTitle>{t("pos.saleDetails")}</CardTitle>
            </CardHeader>
            <CardContent className="space-y-5">
              <div className="space-y-2">
                <Label htmlFor="quantity">{t("pos.quantity")}</Label>
                <Input
                  id="quantity"
                  type="number"
                  min="1"
                  max={selectedTicketType.max_per_order}
                  value={quantity}
                  onChange={(e) =>
                    setQuantity(Math.max(1, Math.min(selectedTicketType.max_per_order, Number(e.target.value) || 1)))
                  }
                  className="w-24"
                />
              </div>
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
                <Label htmlFor="customer_phone">{t("pos.customerPhone")}</Label>
                <Input
                  id="customer_phone"
                  type="tel"
                  value={form.customer_phone}
                  onChange={(e) =>
                    setForm({ ...form, customer_phone: e.target.value })
                  }
                  placeholder={t("pos.customerPhonePlaceholder")}
                />
              </div>
              <div className="bg-primary/10 rounded-lg p-3">
                <div className="flex items-center justify-between mb-2">
                  <span className="text-sm text-muted-foreground">
                    {t("pos.lineTotal")}
                  </span>
                  <span className="font-bold">
                    {lineTotal / 100} ETB
                  </span>
                </div>
                <div className="flex items-center justify-between text-xs text-muted-foreground">
                  <span>{t("pos.channel")}</span>
                  <span className="font-medium">POS / Cash</span>
                </div>
              </div>
              <Button
                onClick={handleSubmit}
                disabled={submitting || quantity < 1}
                className="w-full"
              >
                {submitting ? (
                  <Loader2 className="h-4 w-4 animate-spin" />
                ) : null}
                <CreditCard className="h-4 w-4 mr-2" />
                {t("pos.completeSale")}
              </Button>
            </CardContent>
          </Card>
        )}
      </div>
    </div>
  )
}

type TicketTypeWithEvent = {
  id: string
  title: string
  start_at: string
}
