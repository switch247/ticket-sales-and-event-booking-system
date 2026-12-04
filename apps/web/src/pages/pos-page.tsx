import { useQuery, useQueryClient } from "@tanstack/react-query"
import { CreditCard, History, ShoppingBag } from "lucide-react"
import { useState } from "react"
import { useTranslation } from "react-i18next"
import { toast } from "sonner"

import { useAuth } from "@/app/auth-context"
import type { POSEventOption } from "@/components/pos/pos-event-selector"
import { PosHistoryTab } from "@/components/pos/pos-history-tab"
import { PosSellTab } from "@/components/pos/pos-sell-tab"
import { Badge } from "@/components/ui/badge"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { catalogApi, type Event, type TicketType } from "@/lib/catalog-api"
import {
  salesApi,
  type Booking,
  type CreatePOSSaleRequest,
} from "@/lib/sales-api"

function toPOSEventOption(e: Event): POSEventOption {
  return {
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
  }
}

export function POSPage() {
  const { t } = useTranslation()
  const { user } = useAuth()
  const queryClient = useQueryClient()

  const [activeTab, setActiveTab] = useState("sell")
  const [selectedEvent, setSelectedEvent] = useState<POSEventOption | null>(null)
  const [selectedTicketTypeId, setSelectedTicketTypeId] = useState("")
  const [quantity, setQuantity] = useState(1)
  const [form, setForm] = useState({ customer_name: "", customer_email: "" })
  const [submitting, setSubmitting] = useState(false)
  const [lastSale, setLastSale] = useState<Booking | null>(null)
  const [historyPage, setHistoryPage] = useState(1)
  const [historyLimit, setHistoryLimit] = useState(15)

  const isStaff =
    user?.role === "pos" ||
    user?.role === "admin" ||
    user?.role === "organizer"

  const eventsQuery = useQuery({
    queryKey: ["pos-events", user?.role],
    queryFn: async (): Promise<POSEventOption[]> => {
      if (user?.role === "pos") {
        const assigned = await catalogApi.listMyStaffEventDetails()
        return (assigned ?? []).filter((e) => e.status === "published")
      }
      if (user?.role === "organizer") {
        const result = await catalogApi.listByOrganizer({ page: 1, limit: 100 })
        return (result.data ?? [])
          .filter((e) => e.status === "published")
          .map(toPOSEventOption)
      }
      const result = await catalogApi.listPublished({ page: 1, limit: 100 })
      return (result.data ?? []).map(toPOSEventOption)
    },
    enabled: isStaff,
  })

  const events: POSEventOption[] = eventsQuery.data ?? []

  const historyQuery = useQuery({
    queryKey: ["pos-history", selectedEvent?.id, historyPage, historyLimit],
    queryFn: () =>
      salesApi.listPOSSales(
        selectedEvent?.id || undefined,
        historyPage,
        historyLimit,
      ),
    enabled: isStaff,
    retry: false,
  })
  const history: Booking[] = historyQuery.data?.data ?? []
  const historyTotal: number =
    historyQuery.data?.meta?.total ?? history.length

  const ticketTypesQuery = useQuery({
    queryKey: ["pos-ticket-types", selectedEvent?.id],
    queryFn: () => catalogApi.listByEvent(selectedEvent!.id),
    enabled: Boolean(selectedEvent?.id),
  })
  const ticketTypes: TicketType[] = ticketTypesQuery.data ?? []

  function handleSelectEvent(event: POSEventOption) {
    setSelectedEvent(event)
    setSelectedTicketTypeId("")
    setQuantity(1)
    setHistoryPage(1)
  }

  function handleClearSale() {
    setSelectedTicketTypeId("")
    setQuantity(1)
    setForm({ customer_name: "", customer_email: "" })
    setLastSale(null)
  }

  async function handleSubmit() {
    if (!selectedEvent || !selectedTicketTypeId) return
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
          ? { customer_phone: form.customer_email.trim() }
          : {}),
      }
      const created = await salesApi.createPOSSale(input)
      setLastSale(created)
      toast.success(t("pos.saleComplete"))
      setQuantity(1)
      setForm({ customer_name: "", customer_email: "" })
      void queryClient.invalidateQueries({
        queryKey: ["pos-history", selectedEvent.id],
      })
      void queryClient.invalidateQueries({
        queryKey: ["pos-ticket-types", selectedEvent.id],
      })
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
          <h1 className="text-3xl font-bold tracking-tight">
            {t("pos.title")}
          </h1>
          <p className="mt-1 text-muted-foreground">{t("pos.subtitle")}</p>
        </div>
        <Badge variant="outline" className="w-fit gap-2 px-3 py-1">
          <CreditCard className="h-4 w-4 text-primary" />
          {t("pos.cashSale")}
        </Badge>
      </div>

      <Tabs
        value={activeTab}
        onValueChange={setActiveTab}
        className="space-y-4"
      >
        <TabsList className="print:hidden">
          <TabsTrigger value="sell" className="gap-1.5">
            <ShoppingBag className="h-4 w-4" />
            {t("pos.tabSell", { defaultValue: "Sell Tickets" })}
          </TabsTrigger>
          <TabsTrigger value="history" className="gap-1.5">
            <History className="h-4 w-4" />
            {t("pos.tabHistory", {
              defaultValue: `Recent Sales (${historyTotal})`,
            })}
          </TabsTrigger>
        </TabsList>

        <TabsContent value="sell">
          <PosSellTab
            events={events}
            eventsLoading={eventsQuery.isLoading}
            selectedEvent={selectedEvent}
            onSelectEvent={handleSelectEvent}
            ticketTypes={ticketTypes}
            selectedTicketTypeId={selectedTicketTypeId}
            onSelectTicketType={setSelectedTicketTypeId}
            quantity={quantity}
            onChangeQuantity={setQuantity}
            customerName={form.customer_name}
            customerEmail={form.customer_email}
            onChangeCustomerName={(customer_name) =>
              setForm((prev) => ({ ...prev, customer_name }))
            }
            onChangeCustomerEmail={(customer_email) =>
              setForm((prev) => ({ ...prev, customer_email }))
            }
            submitting={submitting}
            onSubmit={() => void handleSubmit()}
            onClear={handleClearSale}
            lastSale={lastSale}
          />
        </TabsContent>

        <TabsContent value="history">
          <PosHistoryTab
            eventTitle={selectedEvent?.title}
            sales={history}
            total={historyTotal}
            page={historyPage}
            limit={historyLimit}
            onPageChange={setHistoryPage}
            onLimitChange={(nextLimit) => {
              setHistoryLimit(nextLimit)
              setHistoryPage(1)
            }}
          />
        </TabsContent>
      </Tabs>
    </div>
  )
}
