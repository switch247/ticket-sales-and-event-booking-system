import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { Link, useParams } from "@tanstack/react-router"
import { useTranslation } from "react-i18next"
import { Edit, Loader2, Plus, Ticket } from "lucide-react"
import { useState, type FormEvent } from "react"
import { toast } from "sonner"

import { useAuth } from "@/app/auth-context"
import { DateTimePicker } from "@/components/shared/date-time-picker"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Skeleton } from "@/components/ui/skeleton"
import { catalogApi, type TicketType } from "@/lib/catalog-api"
import { formatCurrency } from "@/lib/format"

function toLocalDateTimeValue(date: Date): string {
  const pad = (n: number) => String(n).padStart(2, "0")
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(date.getHours())}:${pad(date.getMinutes())}`
}

export function TicketTypesPage() {
  const { t } = useTranslation()
  const { user } = useAuth()
  const queryClient = useQueryClient()
  const params = useParams({ strict: false }) as { eventId?: string }
  const searchParams = new URLSearchParams(window.location.search)
  const eventId = params.eventId ?? searchParams.get("eventId") ?? ""

  const [form, setForm] = useState(() => ({
    name: "",
    description: "",
    price_etb: "500",
    quantity_total: "100",
    sale_start: toLocalDateTimeValue(new Date()),
    sale_end: "",
    max_per_order: "10",
  }))

  const [editingTT, setEditingTT] = useState<TicketType | null>(null)
  const [editName, setEditName] = useState("")
  const [editDesc, setEditDesc] = useState("")
  const [editPriceETB, setEditPriceETB] = useState("500")
  const [editQty, setEditQty] = useState("100")
  const [editMaxOrder, setEditMaxOrder] = useState("10")

  const isOrganizer = user?.role === "organizer"

  const eventQuery = useQuery({
    queryKey: ["organizer-event", eventId],
    queryFn: () => catalogApi.get(eventId),
    enabled: Boolean(eventId),
  })

  const effectiveSaleEnd =
    form.sale_end ||
    (eventQuery.data?.start_at
      ? toLocalDateTimeValue(new Date(eventQuery.data.start_at))
      : "")

  const ticketTypesQuery = useQuery({
    queryKey: ["event-ticket-types", eventId],
    queryFn: () => catalogApi.listByEvent(eventId),
    enabled: Boolean(eventId),
  })

  const createMutation = useMutation({
    mutationFn: () =>
      catalogApi.createTicketType(eventId, {
        name: form.name.trim(),
        description: form.description.trim() || undefined,
        price_minor: Math.round(Number(form.price_etb) * 100),
        quantity_total: Number(form.quantity_total),
        sale_start: new Date(form.sale_start).toISOString(),
        sale_end: new Date(effectiveSaleEnd).toISOString(),
        max_per_order: Number(form.max_per_order) || 10,
      }),
    onSuccess: async () => {
      toast.success(t("events.ticketTypeCreated"))
      setForm({
        name: "",
        description: "",
        price_etb: "500",
        quantity_total: "100",
        sale_start: toLocalDateTimeValue(new Date()),
        sale_end: "",
        max_per_order: "10",
      })
      await queryClient.invalidateQueries({
        queryKey: ["event-ticket-types", eventId],
      })
    },
    onError: (err) => {
      toast.error(err instanceof Error ? err.message : t("common.error"))
    },
  })

  const updateMutation = useMutation({
    mutationFn: () => {
      if (!editingTT) throw new Error("No ticket type selected")
      return catalogApi.updateTicketType(editingTT.id, {
        name: editName.trim(),
        description: editDesc.trim() || undefined,
        price_minor: Math.round(Number(editPriceETB) * 100),
        quantity_total: Number(editQty),
        max_per_order: Number(editMaxOrder) || 10,
      })
    },
    onSuccess: async () => {
      toast.success("Ticket type updated.")
      setEditingTT(null)
      await queryClient.invalidateQueries({
        queryKey: ["event-ticket-types", eventId],
      })
    },
    onError: (err) => {
      toast.error(err instanceof Error ? err.message : t("common.error"))
    },
  })

  function openEdit(tt: TicketType) {
    setEditingTT(tt)
    setEditName(tt.name)
    setEditDesc(tt.description ?? "")
    setEditPriceETB(String(tt.price_minor / 100))
    setEditQty(String(tt.quantity_total))
    setEditMaxOrder(String(tt.max_per_order))
  }

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    createMutation.mutate()
  }

  if (!isOrganizer) {
    return (
      <div className="py-10 text-center">
        <h1 className="text-2xl font-semibold">{t("events.organizerOnly")}</h1>
        <p className="mt-2 text-muted-foreground">
          {t("events.organizerOnlyDesc")}
        </p>
      </div>
    )
  }

  const ticketTypes = ticketTypesQuery.data ?? []

  return (
    <div className="space-y-6">
      <div className="flex flex-col justify-between gap-4 sm:flex-row sm:items-center">
        <div>
          <h1 className="font-display text-3xl font-bold tracking-tight">
            {t("events.manageTicketTypes")}
          </h1>
          <p className="mt-1 text-sm text-muted-foreground">
            {t("events.manageTicketTypesDesc")}
          </p>
        </div>
        <Button asChild variant="outline" className="w-fit rounded-full">
          <Link to="/organizer/events/$eventId" params={{ eventId }}>
            {t("events.backToEvent")}
          </Link>
        </Button>
      </div>

      <div className="grid gap-6 md:grid-cols-2">
        <Card className="rounded-2xl">
          <CardHeader>
            <CardTitle>{t("events.addTicketType")}</CardTitle>
          </CardHeader>
          <CardContent>
            <form className="space-y-4" onSubmit={handleSubmit}>
              <div className="space-y-2">
                <Label htmlFor="name">{t("events.name")}</Label>
                <Input
                  id="name"
                  value={form.name}
                  onChange={(e) => setForm({ ...form, name: e.target.value })}
                  placeholder="Regular / VIP"
                  required
                />
              </div>
              <div className="space-y-2">
                <Label htmlFor="description">{t("events.description")}</Label>
                <Input
                  id="description"
                  value={form.description}
                  onChange={(e) =>
                    setForm({ ...form, description: e.target.value })
                  }
                  placeholder="Includes standard entry"
                />
              </div>
              <div className="grid grid-cols-3 gap-3">
                <div className="space-y-2">
                  <Label htmlFor="price_etb">{t("events.price")}</Label>
                  <Input
                    id="price_etb"
                    type="number"
                    min={0}
                    step="0.01"
                    value={form.price_etb}
                    onChange={(e) =>
                      setForm({ ...form, price_etb: e.target.value })
                    }
                    required
                  />
                </div>
                <div className="space-y-2">
                  <Label htmlFor="quantity_total">{t("events.quantity")}</Label>
                  <Input
                    id="quantity_total"
                    type="number"
                    min={1}
                    value={form.quantity_total}
                    onChange={(e) =>
                      setForm({ ...form, quantity_total: e.target.value })
                    }
                    required
                  />
                </div>
                <div className="space-y-2">
                  <Label htmlFor="max_per_order">{t("events.maxPerOrder")}</Label>
                  <Input
                    id="max_per_order"
                    type="number"
                    min={1}
                    value={form.max_per_order}
                    onChange={(e) =>
                      setForm({ ...form, max_per_order: e.target.value })
                    }
                    required
                  />
                </div>
              </div>
              <div className="grid grid-cols-1 gap-3">
                <DateTimePicker
                  id="sale_start"
                  label={t("events.saleStartsAt")}
                  value={form.sale_start}
                  onChange={(val) => setForm({ ...form, sale_start: val })}
                  required
                />
                <DateTimePicker
                  id="sale_end"
                  label={t("events.saleEndsAt")}
                  value={effectiveSaleEnd}
                  onChange={(val) => setForm({ ...form, sale_end: val })}
                  required
                />
              </div>
              <Button
                type="submit"
                className="w-full rounded-full"
                disabled={createMutation.isPending}
              >
                {createMutation.isPending ? (
                  <Loader2 className="h-4 w-4 animate-spin" />
                ) : (
                  <Plus className="h-4 w-4" />
                )}
                {t("events.add")}
              </Button>
            </form>
          </CardContent>
        </Card>

        <Card className="rounded-2xl">
          <CardHeader>
            <CardTitle>{t("events.existingTicketTypes")}</CardTitle>
            <CardDescription>
              Edit pricing or capacity on existing tiers.
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-3">
            {ticketTypesQuery.isLoading ? (
              <div className="space-y-3">
                <Skeleton className="h-16 rounded-xl" />
                <Skeleton className="h-16 rounded-xl" />
              </div>
            ) : ticketTypes.length === 0 ? (
              <div className="py-8 text-center text-sm text-muted-foreground">
                <Ticket className="mx-auto mb-2 h-8 w-8 opacity-50" />
                {t("events.noTicketTypesYet")}
              </div>
            ) : (
              ticketTypes.map((tt) => (
                <div
                  key={tt.id}
                  className="flex items-center justify-between gap-3 rounded-xl border p-4"
                >
                  <div>
                    <div className="flex items-center gap-2">
                      <p className="font-semibold">{tt.name}</p>
                      <Badge variant="outline" className="rounded-full text-xs">
                        {tt.status}
                      </Badge>
                    </div>
                    <p className="text-xs text-muted-foreground">
                      {tt.quantity_sold} sold · {tt.remaining} {t("events.remaining")}
                    </p>
                  </div>
                  <div className="flex items-center gap-2">
                    <span className="font-display font-bold text-primary">
                      {formatCurrency(tt.price_minor, tt.currency)}
                    </span>
                    <Button
                      size="sm"
                      variant="outline"
                      className="rounded-full"
                      onClick={() => openEdit(tt)}
                    >
                      <Edit className="h-3.5 w-3.5" />
                    </Button>
                  </div>
                </div>
              ))
            )}
          </CardContent>
        </Card>
      </div>

      <Dialog
        open={Boolean(editingTT)}
        onOpenChange={(open) => {
          if (!open) setEditingTT(null)
        }}
      >
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Edit Ticket Type</DialogTitle>
          </DialogHeader>
          <form
            className="space-y-4"
            onSubmit={(e) => {
              e.preventDefault()
              updateMutation.mutate()
            }}
          >
            <div className="space-y-2">
              <Label htmlFor="edit-tt-name">{t("events.name")}</Label>
              <Input
                id="edit-tt-name"
                value={editName}
                onChange={(e) => setEditName(e.target.value)}
                required
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="edit-tt-desc">{t("events.description")}</Label>
              <Input
                id="edit-tt-desc"
                value={editDesc}
                onChange={(e) => setEditDesc(e.target.value)}
              />
            </div>
            <div className="grid grid-cols-3 gap-3">
              <div className="space-y-2">
                <Label htmlFor="edit-tt-price">{t("events.price")}</Label>
                <Input
                  id="edit-tt-price"
                  type="number"
                  min={0}
                  step="0.01"
                  value={editPriceETB}
                  onChange={(e) => setEditPriceETB(e.target.value)}
                  required
                />
              </div>
              <div className="space-y-2">
                <Label htmlFor="edit-tt-qty">{t("events.quantity")}</Label>
                <Input
                  id="edit-tt-qty"
                  type="number"
                  min={editingTT?.quantity_sold ?? 1}
                  value={editQty}
                  onChange={(e) => setEditQty(e.target.value)}
                  required
                />
              </div>
              <div className="space-y-2">
                <Label htmlFor="edit-tt-max">{t("events.maxPerOrder")}</Label>
                <Input
                  id="edit-tt-max"
                  type="number"
                  min={1}
                  value={editMaxOrder}
                  onChange={(e) => setEditMaxOrder(e.target.value)}
                  required
                />
              </div>
            </div>
            <DialogFooter>
              <Button
                type="button"
                variant="ghost"
                onClick={() => setEditingTT(null)}
              >
                {t("admin.cancel")}
              </Button>
              <Button type="submit" disabled={updateMutation.isPending}>
                {updateMutation.isPending ? (
                  <Loader2 className="h-4 w-4 animate-spin" />
                ) : null}
                Save Changes
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>
    </div>
  )
}
