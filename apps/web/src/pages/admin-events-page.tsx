import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { Link } from "@tanstack/react-router"
import { ArrowRight, Star } from "lucide-react"
import { useState } from "react"
import { useTranslation } from "react-i18next"
import { toast } from "sonner"

import { DataTable, type DataColumn } from "@/components/data/data-table"
import { Pagination } from "@/components/data/pagination"
import { ConfirmDialog } from "@/components/shared/confirm-dialog"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { catalogApi, type Event } from "@/lib/catalog-api"
import { financeApi } from "@/lib/finance-api"
import { formatDateTime } from "@/lib/format"

export function AdminEventsPage() {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const [status, setStatus] = useState("")
  const [page, setPage] = useState(1)
  const [limit, setLimit] = useState(20)
  const [featureTarget, setFeatureTarget] = useState<{
    id: string
    title: string
    isFeatured: boolean
  } | null>(null)

  const eventsQuery = useQuery({
    queryKey: ["admin-events", status, page, limit],
    queryFn: () => financeApi.listAdminEvents(status || undefined, page, limit),
  })

  const featureMutation = useMutation({
    mutationFn: ({ id, isFeatured }: { id: string; isFeatured: boolean }) =>
      catalogApi.adminSetFeatured(id, isFeatured, 168),
    onSuccess: async (_, vars) => {
      toast.success(
        vars.isFeatured
          ? "Event featured for 7 days"
          : "Removed from featured events",
      )
      await queryClient.invalidateQueries({ queryKey: ["admin-events"] })
    },
    onError: (err) => {
      toast.error(
        err instanceof Error ? err.message : "Failed to update featured status",
      )
    },
  })

  const events = eventsQuery.data?.data ?? []
  const total = eventsQuery.data?.meta?.total ?? 0

  const columns: DataColumn<Event>[] = [
    {
      key: "title",
      header: "Event",
      render: (ev) => (
        <div>
          <p className="font-semibold">{ev.title}</p>
          <p className="text-xs text-muted-foreground">{ev.venue}</p>
        </div>
      ),
    },
    {
      key: "category",
      header: "Category",
      render: (ev) => (
        <Badge variant="outline" className="rounded-full capitalize">
          {ev.category}
        </Badge>
      ),
    },
    {
      key: "start",
      header: "Start Date",
      render: (ev) => (
        <span className="text-xs text-muted-foreground">
          {formatDateTime(ev.start_at)}
        </span>
      ),
    },
    {
      key: "status",
      header: "Status",
      render: (ev) => (
        <div className="flex flex-wrap items-center gap-1.5">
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
          {ev.is_featured ? (
            <Badge className="rounded-full bg-amber-400/90 text-zinc-950">
              Featured
            </Badge>
          ) : null}
          {ev.is_expired ? (
            <Badge variant="outline" className="rounded-full">
              Expired
            </Badge>
          ) : null}
        </div>
      ),
    },
    {
      key: "actions",
      header: "",
      className: "text-right",
      render: (ev) => (
        <div className="flex justify-end gap-1.5">
          {ev.status === "published" && !ev.is_expired ? (
            <Button
              size="sm"
              variant={ev.is_featured ? "default" : "outline"}
              className="rounded-full"
              disabled={featureMutation.isPending}
              onClick={() =>
                setFeatureTarget({
                  id: ev.id,
                  title: ev.title,
                  isFeatured: !ev.is_featured,
                })
              }
              title={
                ev.is_featured ? "Unfeature event" : "Feature event for 7 days"
              }
            >
              <Star className="h-3.5 w-3.5" />
              {ev.is_featured ? "Featured" : "Feature"}
            </Button>
          ) : null}
          <Button asChild size="sm" variant="outline" className="rounded-full">
            <Link to="/admin/events/$eventId" params={{ eventId: ev.id }}>
              Inspect
              <ArrowRight className="h-3.5 w-3.5" />
            </Link>
          </Button>
        </div>
      ),
    },
  ]

  return (
    <div className="space-y-6">
      <div>
        <h1 className="font-display text-3xl font-bold tracking-tight">
          {t("adminEvents.title", { defaultValue: "All Events" })}
        </h1>
        <p className="mt-1 text-sm text-muted-foreground">
          {t("adminEvents.subtitle", {
            defaultValue: "Browse and moderate every event across the platform.",
          })}
        </p>
      </div>

      <Card className="rounded-2xl">
        <CardHeader className="flex flex-col justify-between gap-3 sm:flex-row sm:items-center">
          <CardTitle className="font-display text-lg">
            {t("adminEvents.directory", { defaultValue: "Event Directory" })} ({total})
          </CardTitle>
          <div className="flex flex-wrap gap-1.5">
            {["", "published", "draft", "cancelled"].map((st) => (
              <Button
                key={st || "all"}
                size="sm"
                variant={status === st ? "default" : "outline"}
                className="rounded-full capitalize"
                onClick={() => {
                  setStatus(st)
                  setPage(1)
                }}
              >
                {st || "All"}
              </Button>
            ))}
          </div>
        </CardHeader>
        <CardContent>
          <DataTable
            columns={columns}
            rows={events}
            rowKey={(ev) => ev.id}
            loading={eventsQuery.isLoading}
            emptyTitle="No events found"
          />
          <Pagination
            page={page}
            limit={limit}
            total={total}
            onPageChange={setPage}
            onLimitChange={setLimit}
          />
        </CardContent>
      </Card>

      <ConfirmDialog
        open={Boolean(featureTarget)}
        onOpenChange={(open) => {
          if (!open) setFeatureTarget(null)
        }}
        title={
          featureTarget?.isFeatured
            ? "Feature event for 7 days?"
            : "Remove featured status?"
        }
        description={
          featureTarget
            ? featureTarget.isFeatured
              ? `Feature "${featureTarget.title}" in the homepage spotlight for 7 days?`
              : `Remove "${featureTarget.title}" from the featured spotlight?`
            : ""
        }
        confirmLabel={
          featureTarget?.isFeatured ? "Feature Event" : "Unfeature Event"
        }
        loading={featureMutation.isPending}
        onConfirm={async () => {
          if (!featureTarget) return
          await featureMutation.mutateAsync({
            id: featureTarget.id,
            isFeatured: featureTarget.isFeatured,
          })
          setFeatureTarget(null)
        }}
      />
    </div>
  )
}
