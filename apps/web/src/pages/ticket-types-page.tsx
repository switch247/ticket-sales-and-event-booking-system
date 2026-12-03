import { Link } from "@tanstack/react-router"
import { useTranslation } from "react-i18next"
import { Loader2, Ticket, Plus } from "lucide-react"
import { useEffect, useState, type FormEvent } from "react"

import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Skeleton } from "@/components/ui/skeleton"
import { toast } from "sonner"
import { catalogApi, type TicketType } from "@/lib/catalog-api"
import { useAuth } from "@/app/auth-context"

export function TicketTypesPage() {
  const { t } = useTranslation()
  const { user } = useAuth()
  const searchParams = new URLSearchParams(window.location.search)
  const eventId = searchParams.get("eventId") ?? ""
  const [ticketTypes, setTicketTypes] = useState<TicketType[]>([])
  const [loading, setLoading] = useState(true)
  const [form, setForm] = useState({
    name: "",
    description: "",
    price_minor: 0,
    quantity_total: 0,
    sale_start: "",
    sale_end: "",
    max_per_order: 10,
  })
  const [submitting, setSubmitting] = useState(false)

  const isOrganizer = user?.role === "organizer"

  useEffect(() => {
    let active = true
    async function loadTicketTypes() {
      try {
        setLoading(true)
        const result = await catalogApi.listByEvent(eventId)
        if (!active) return
        setTicketTypes(result ?? [])
      } catch (err) {
        if (!active) return
        toast.error(err instanceof Error ? err.message : t("common.error"))
      } finally {
        if (active) setLoading(false)
      }
    }
    if (eventId) {
      void loadTicketTypes()
    }
    return () => {
      active = false
    }
  }, [eventId, t])

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setSubmitting(true)
    try {
      await catalogApi.createTicketType(eventId, {
        name: form.name,
        description: form.description || undefined,
        price_minor: form.price_minor,
        quantity_total: form.quantity_total,
        sale_start: form.sale_start,
        sale_end: form.sale_end,
        max_per_order: form.max_per_order,
      })
      toast.success(t("events.ticketTypeCreated"))
      setForm({
        name: "",
        description: "",
        price_minor: 0,
        quantity_total: 0,
        sale_start: "",
        sale_end: "",
        max_per_order: 10,
      })
      void window.location.reload()
    } catch (err) {
      toast.error(err instanceof Error ? err.message : t("common.error"))
    } finally {
      setSubmitting(false)
    }
  }

  if (!isOrganizer) {
    return (
      <div className="container py-10 text-center">
        <h1 className="text-2xl font-semibold">{t("events.organizerOnly")}</h1>
      </div>
    )
  }

  return (
    <div className="container py-10">
      <div className="flex flex-col justify-between gap-4 md:flex-row md:items-center mb-6">
        <div>
          <h1 className="text-3xl font-bold tracking-tight">
            {t("events.manageTicketTypes")}
          </h1>
          <p className="mt-2 text-muted-foreground">
            {t("events.manageTicketTypesDesc")}
          </p>
        </div>
        <Button asChild>
          <Link
            to={(`/events/${eventId}`) as any} // eslint-disable-line @typescript-eslint/no-explicit-any
          >
            <Ticket className="h-4 w-4 mr-2" />
            {t("events.backToEvent")}
          </Link>
        </Button>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>{t("events.addTicketType")}</CardTitle>
        </CardHeader>
        <CardContent className="space-y-5">
          <form className="space-y-5" onSubmit={handleSubmit}>
            <div className="grid gap-4 md:grid-cols-2">
              <div className="space-y-2">
                <Label htmlFor="name">{t("events.name")}</Label>
                <Input
                  id="name"
                  value={form.name}
                  onChange={(e) => setForm({ ...form, name: e.target.value })}
                  required
                />
              </div>
              <div className="space-y-2">
                <Label htmlFor="price_minor">{t("events.price")}</Label>
                <Input
                  id="price_minor"
                  type="number"
                  value={form.price_minor}
                  onChange={(e) =>
                    setForm({ ...form, price_minor: Number(e.target.value) })
                  }
                  required
                  placeholder="0"
                />
              </div>
              <div className="space-y-2">
                <Label htmlFor="quantity_total">{t("events.quantity")}</Label>
                <Input
                  id="quantity_total"
                  type="number"
                  value={form.quantity_total}
                  onChange={(e) =>
                    setForm({
                      ...form,
                      quantity_total: Number(e.target.value),
                    })
                  }
                  required
                />
              </div>
              <div className="space-y-2">
                <Label htmlFor="max_per_order">{t("events.maxPerOrder")}</Label>
                <Input
                  id="max_per_order"
                  type="number"
                  value={form.max_per_order}
                  onChange={(e) =>
                    setForm({ ...form, max_per_order: Number(e.target.value) })
                  }
                />
              </div>
            </div>
            <div className="space-y-2">
              <Label htmlFor="description">{t("events.description")}</Label>
              <Input
                id="description"
                value={form.description}
                onChange={(e) =>
                  setForm({ ...form, description: e.target.value })
                }
              />
            </div>
            <div className="grid gap-4 md:grid-cols-2">
              <div className="space-y-2">
                <Label htmlFor="sale_start">{t("events.saleStartsAt")}</Label>
                <Input
                  id="sale_start"
                  type="datetime-local"
                  value={form.sale_start}
                  onChange={(e) =>
                    setForm({ ...form, sale_start: e.target.value })
                  }
                  required
                />
              </div>
              <div className="space-y-2">
                <Label htmlFor="sale_end">{t("events.saleEndsAt")}</Label>
                <Input
                  id="sale_end"
                  type="datetime-local"
                  value={form.sale_end}
                  onChange={(e) => setForm({ ...form, sale_end: e.target.value })}
                  required
                />
              </div>
            </div>
            <Button type="submit" className="w-full" disabled={submitting}>
              {submitting ? (
                <Loader2 className="h-4 w-4 animate-spin" />
              ) : null}
              <Plus className="h-4 w-4 mr-2" />
              {t("events.add")}
            </Button>
          </form>
        </CardContent>
      </Card>

      <div className="mt-8">
        <h2 className="text-xl font-semibold mb-4">
          {t("events.existingTicketTypes")}
        </h2>
        {loading ? (
          <div className="space-y-3">
            {[1, 2, 3].map((i) => (
              <Skeleton key={i} className="h-20" />
            ))}
          </div>
        ) : ticketTypes.length === 0 ? (
          <p className="text-sm text-muted-foreground">
            {t("events.noTicketTypesYet")}
          </p>
        ) : (
          <div className="space-y-3">
            {ticketTypes.map((tt) => (
              <Card key={tt.id}>
                <CardContent className="p-4">
                  <div className="flex items-center justify-between">
                    <div>
                      <p className="font-medium">{tt.name}</p>
                      <p className="text-sm text-muted-foreground">
                        {tt.price_minor / 100} {tt.currency}
                      </p>
                    </div>
                    <div className="flex gap-2">
                      <span className="text-xs px-2 py-1 rounded bg-muted text-muted-foreground">
                        {tt.remaining} {t("events.remaining")}
                      </span>
                    </div>
                  </div>
                </CardContent>
              </Card>
            ))}
          </div>
        )}
      </div>
    </div>
  )
}
