import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { Link, useParams } from "@tanstack/react-router"
import {
  ArrowLeft,
  CalendarDays,
  ExternalLink,
  ImageOff,
  Loader2,
  MapPin,
  Star,
  Ticket,
} from "lucide-react"
import { useState } from "react"
import { useTranslation } from "react-i18next"
import { toast } from "sonner"

import { DataTable, type DataColumn } from "@/components/data/data-table"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Skeleton } from "@/components/ui/skeleton"
import { catalogApi } from "@/lib/catalog-api"
import { formatCurrency, formatDateTime } from "@/lib/format"

export function AdminEventDetailPage() {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const params = useParams({ strict: false }) as { eventId?: string }
  const eventId = params.eventId ?? ""
  const [featureHours, setFeatureHours] = useState(168)

  const eventQuery = useQuery({
    queryKey: ["admin-event", eventId],
    queryFn: () => catalogApi.get(eventId),
    enabled: Boolean(eventId),
  })

  const ticketTypesQuery = useQuery({
    queryKey: ["event-ticket-types", eventId],
    queryFn: () => catalogApi.listByEvent(eventId),
    enabled: Boolean(eventId),
  })

  const cancelMutation = useMutation({
    mutationFn: () => catalogApi.adminCancelEvent(eventId),
    onSuccess: async () => {
      toast.success("Event cancelled by administrator.")
      await queryClient.invalidateQueries({ queryKey: ["admin-event", eventId] })
      await queryClient.invalidateQueries({ queryKey: ["admin-events"] })
    },
    onError: (err) => {
      toast.error(err instanceof Error ? err.message : "Failed to cancel event")
    },
  })

  const featureMutation = useMutation({
    mutationFn: (isFeatured: boolean) =>
      catalogApi.adminSetFeatured(eventId, isFeatured, featureHours),
    onSuccess: async (_, isFeatured) => {
      toast.success(
        isFeatured
          ? "Event featured for selected duration."
          : "Event removed from featured.",
      )
      await queryClient.invalidateQueries({ queryKey: ["admin-event", eventId] })
      await queryClient.invalidateQueries({ queryKey: ["admin-events"] })
    },
    onError: (err) => {
      toast.error(
        err instanceof Error ? err.message : "Failed to update featured status",
      )
    },
  })

  if (eventQuery.isLoading) {
    return <Skeleton className="h-64 w-full rounded-2xl" />
  }

  const ev = eventQuery.data
  if (!ev) {
    return (
      <div className="py-12 text-center">
        <p className="font-display text-xl font-semibold">Event not found</p>
        <Button asChild className="mt-4 rounded-full">
          <Link to="/admin/events">Back to Events</Link>
        </Button>
      </div>
    )
  }

  const ticketTypes = ticketTypesQuery.data ?? []

  const ttColumns: DataColumn<(typeof ticketTypes)[number]>[] = [
    {
      key: "name",
      header: "Ticket Type",
      render: (tt) => <span className="font-medium">{tt.name}</span>,
    },
    {
      key: "price",
      header: "Price",
      render: (tt) => (
        <span className="font-semibold text-primary">
          {formatCurrency(tt.price_minor, tt.currency)}
        </span>
      ),
    },
    {
      key: "sold",
      header: "Sold / Total",
      render: (tt) => (
        <span className="text-xs text-muted-foreground">
          {tt.quantity_sold} / {tt.quantity_total} ({tt.remaining} left)
        </span>
      ),
    },
    {
      key: "status",
      header: "Status",
      render: (tt) => (
        <Badge variant="outline" className="rounded-full capitalize">
          {tt.status}
        </Badge>
      ),
    },
  ]

  return (
    <div className="space-y-6">
      <Link
        to="/admin/events"
        className="inline-flex items-center gap-1.5 text-xs font-medium text-muted-foreground hover:text-foreground"
      >
        <ArrowLeft className="h-3.5 w-3.5" />
        {t("adminEvents.backToAll", { defaultValue: "Back to All Events" })}
      </Link>

      <Card className="rounded-2xl">
        <CardContent className="flex flex-col justify-between gap-4 p-6 md:flex-row md:items-center">
          <div className="space-y-2">
            <div className="flex flex-wrap items-center gap-2">
              <Badge
                variant={
                  ev.status === "published"
                    ? "default"
                    : ev.status === "cancelled"
                      ? "destructive"
                      : "secondary"
                }
                className="rounded-full capitalize"
              >
                {ev.status}
              </Badge>
              <Badge variant="outline" className="rounded-full capitalize">
                {ev.category}
              </Badge>
            </div>
            <h1 className="font-display text-2xl font-bold sm:text-3xl">
              {ev.title}
            </h1>
            <div className="flex flex-wrap gap-4 text-xs text-muted-foreground">
              <span className="inline-flex items-center gap-1">
                <CalendarDays className="h-3.5 w-3.5" />
                {formatDateTime(ev.start_at)}
              </span>
              <span className="inline-flex items-center gap-1">
                <MapPin className="h-3.5 w-3.5" />
                {ev.venue}
              </span>
            </div>
          </div>

          <div className="flex flex-wrap items-center gap-2">
            {ev.status === "published" && !ev.is_expired ? (
              <div className="flex items-center gap-1.5 rounded-full border bg-muted/40 p-1 pl-3">
                <select
                  aria-label="Feature duration"
                  className="bg-transparent text-xs outline-none"
                  value={featureHours}
                  onChange={(e) => setFeatureHours(Number(e.target.value))}
                >
                  <option value={24}>24 hours</option>
                  <option value={72}>3 days</option>
                  <option value={168}>7 days</option>
                  <option value={336}>14 days</option>
                  <option value={720}>30 days</option>
                </select>
                <Button
                  size="sm"
                  variant={ev.is_featured ? "default" : "secondary"}
                  className="h-7 rounded-full px-3 text-xs"
                  disabled={featureMutation.isPending}
                  onClick={() => featureMutation.mutate(!ev.is_featured)}
                >
                  <Star className="h-3.5 w-3.5" />
                  {ev.is_featured ? "Unfeature" : "Feature"}
                </Button>
              </div>
            ) : null}
            <Button asChild variant="outline" size="sm" className="rounded-full">
              <Link to="/events/$eventId" params={{ eventId: ev.id }}>
                <ExternalLink className="h-3.5 w-3.5" />
                Public Preview
              </Link>
            </Button>
            <Button asChild variant="outline" size="sm" className="rounded-full">
              <Link
                to="/admin/organizers/$organizerId"
                params={{ organizerId: ev.organizer_id }}
              >
                View Organizer
              </Link>
            </Button>
            {ev.status !== "cancelled" ? (
              <Button
                variant="destructive"
                size="sm"
                className="rounded-full"
                disabled={cancelMutation.isPending}
                onClick={() => {
                  if (
                    window.confirm(
                      "Cancel this event? Ticket sales will stop immediately.",
                    )
                  ) {
                    cancelMutation.mutate()
                  }
                }}
              >
                {cancelMutation.isPending ? (
                  <Loader2 className="h-4 w-4 animate-spin" />
                ) : null}
                Cancel Event
              </Button>
            ) : null}
          </div>
        </CardContent>
      </Card>

      <Card className="overflow-hidden rounded-2xl">
        <CardHeader>
          <CardTitle className="font-display text-lg">
            Event Preview &amp; Content Review
          </CardTitle>
        </CardHeader>
        <CardContent className="grid gap-6 md:grid-cols-12">
          <div className="md:col-span-5">
            {ev.cover_image_url ? (
              <img
                src={ev.cover_image_url}
                alt={ev.title}
                className="aspect-video w-full rounded-xl border object-cover"
              />
            ) : (
              <div className="flex aspect-video w-full flex-col items-center justify-center rounded-xl border bg-muted text-xs text-muted-foreground">
                <ImageOff className="mb-1.5 h-6 w-6 opacity-50" />
                No cover image uploaded
              </div>
            )}
            <div className="mt-3 space-y-1 text-xs text-muted-foreground">
              <p>
                <span className="font-medium text-foreground">Slug:</span>{" "}
                <span className="font-mono">/events/{ev.slug}</span>
              </p>
              <p>
                <span className="font-medium text-foreground">Schedule:</span>{" "}
                {formatDateTime(ev.start_at)} – {formatDateTime(ev.end_at)} (
                {ev.timezone})
              </p>
            </div>
          </div>
          <div className="space-y-2 md:col-span-7">
            <p className="text-xs font-bold uppercase tracking-wider text-primary">
              Full Event Description
            </p>
            <p className="whitespace-pre-line text-sm leading-relaxed text-muted-foreground">
              {ev.description || "No description provided."}
            </p>
          </div>
        </CardContent>
      </Card>

      <Card className="rounded-2xl">
        <CardHeader>
          <CardTitle className="font-display flex items-center gap-2 text-lg">
            <Ticket className="h-4 w-4 text-primary" />
            Ticket Types ({ticketTypes.length})
          </CardTitle>
        </CardHeader>
        <CardContent>
          <DataTable
            columns={ttColumns}
            rows={ticketTypes}
            rowKey={(tt) => tt.id}
            loading={ticketTypesQuery.isLoading}
            emptyTitle="No ticket types configured"
          />
        </CardContent>
      </Card>
    </div>
  )
}
