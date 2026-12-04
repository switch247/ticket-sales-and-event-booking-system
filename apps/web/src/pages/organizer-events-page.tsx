import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { Link, useNavigate } from "@tanstack/react-router"
import {
  AlertTriangle,
  CalendarDays,
  PlusCircle,
  Ticket,
  Trash2,
} from "lucide-react"
import { useState } from "react"
import { useTranslation } from "react-i18next"
import { toast } from "sonner"

import { useAuth } from "@/app/auth-context"
import { DataTable, type DataColumn } from "@/components/data/data-table"
import { Pagination } from "@/components/data/pagination"
import { ConfirmDialog } from "@/components/shared/confirm-dialog"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { catalogApi, type Event } from "@/lib/catalog-api"
import { formatDateTime } from "@/lib/format"

const statusVariant: Record<
  string,
  "default" | "secondary" | "destructive" | "outline"
> = {
  published: "default",
  draft: "secondary",
  cancelled: "destructive",
}

export function OrganizerEventsPage() {
  const { t } = useTranslation()
  const { user, organizer } = useAuth()
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const [deleteTarget, setDeleteTarget] = useState<Event | null>(null)

  const deleteMutation = useMutation({
    mutationFn: (id: string) => catalogApi.deleteDraft(id),
    onSuccess: async () => {
      toast.success(
        t("events.draftDeleted", { defaultValue: "Draft event deleted." }),
      )
      await queryClient.invalidateQueries({ queryKey: ["organizer-events"] })
      setDeleteTarget(null)
    },
    onError: (err) => {
      toast.error(err instanceof Error ? err.message : t("common.error"))
    },
  })

  const [filter, setFilter] = useState<{
    search: string
    status: string
    page: number
    limit: number
  }>({
    search: "",
    status: "",
    page: 1,
    limit: 12,
  })

  const isOrganizer = user?.role === "organizer"

  const eventsQuery = useQuery({
    queryKey: ["organizer-events", filter],
    queryFn: () =>
      catalogApi.listByOrganizer({
        search: filter.search || undefined,
        page: filter.page,
        limit: filter.limit,
      }),
    enabled: isOrganizer,
  })

  const rawEvents = eventsQuery.data?.data ?? []
  const events = filter.status
    ? rawEvents.filter((e) => e.status === filter.status)
    : rawEvents
  const total = eventsQuery.data?.meta?.total ?? events.length

  const columns: DataColumn<Event>[] = [
    {
      key: "index",
      header: "#",
      className: "w-12 text-center",
      render: (ev) => {
        const idx = events.findIndex((item) => item.id === ev.id)
        return (
          <span className="font-mono text-xs text-muted-foreground">
            {(filter.page - 1) * filter.limit + idx + 1}
          </span>
        )
      },
    },
    {
      key: "title",
      header: t("events.eventTitle", { defaultValue: "Event" }),
      render: (ev) => (
        <div className="flex items-center gap-3">
          <div className="h-10 w-10 shrink-0 overflow-hidden rounded-lg border bg-muted">
            {ev.cover_image_url ? (
              <img
                src={ev.cover_image_url}
                alt={ev.title}
                className="h-full w-full object-cover"
              />
            ) : (
              <div className="flex h-full w-full items-center justify-center text-muted-foreground">
                <Ticket className="h-4 w-4" />
              </div>
            )}
          </div>
          <div className="min-w-0">
            <p className="truncate font-semibold">{ev.title}</p>
            <p className="truncate text-xs text-muted-foreground">{ev.venue}</p>
          </div>
        </div>
      ),
    },
    {
      key: "category",
      header: t("events.eventCategory", { defaultValue: "Category" }),
      render: (ev) => (
        <span className="text-sm capitalize text-muted-foreground">
          {ev.category}
        </span>
      ),
    },
    {
      key: "starts",
      header: t("events.eventStarts", { defaultValue: "Starts" }),
      render: (ev) => (
        <span className="font-mono text-xs text-muted-foreground">
          {formatDateTime(ev.start_at)}
        </span>
      ),
    },
    {
      key: "status",
      header: t("events.eventStatus", { defaultValue: "Status" }),
      render: (ev) => (
        <Badge
          variant={statusVariant[ev.status] ?? "outline"}
          className="rounded-full capitalize"
        >
          {ev.status}
        </Badge>
      ),
    },
    {
      key: "currency",
      header: t("events.eventCurrency", { defaultValue: "Currency" }),
      render: (ev) => (
        <span className="font-mono text-xs text-muted-foreground">
          {ev.currency}
        </span>
      ),
    },
    {
      key: "actions",
      header: "",
      className: "w-12 text-right",
      render: (ev) =>
        ev.status === "draft" ? (
          <Button
            type="button"
            variant="ghost"
            size="icon"
            className="h-8 w-8 text-destructive hover:bg-destructive/10 hover:text-destructive"
            title={t("events.deleteDraft", { defaultValue: "Delete draft" })}
            onClick={(e) => {
              e.stopPropagation()
              setDeleteTarget(ev)
            }}
          >
            <Trash2 className="h-4 w-4" />
          </Button>
        ) : null,
    },
  ]

  return (
    <div className="container space-y-6 py-10">
      <div className="flex flex-col justify-between gap-4 sm:flex-row sm:items-center">
        <div>
          <h1 className="flex items-center gap-2 text-3xl font-bold tracking-tight">
            <CalendarDays className="h-7 w-7 text-primary" />
            {t("events.myEvents", { defaultValue: "My Events" })}
          </h1>
          <p className="mt-1 text-muted-foreground">
            {t("events.myEventsSubtitle", {
              defaultValue:
                "Click any event row to manage ticket types, staff, sales, and publishing.",
            })}
          </p>
        </div>

        {isOrganizer ? (
          <Button asChild>
            <Link to="/events/create">
              <PlusCircle className="mr-2 h-4 w-4" />
              {t("events.createEvent", { defaultValue: "Create Event" })}
            </Link>
          </Button>
        ) : null}
      </div>

      {isOrganizer && organizer && organizer.approval_status !== "approved" ? (
        <Card className="border-amber-500/40 bg-amber-500/10">
          <CardContent className="flex items-center gap-3 py-4 text-sm">
            <AlertTriangle className="h-5 w-5 shrink-0 text-amber-600" />
            <p>
              {t("events.pendingApprovalBanner", {
                defaultValue:
                  "Your organizer account is pending admin approval. You can prepare drafts, and publish once approved.",
              })}
            </p>
          </CardContent>
        </Card>
      ) : null}

      <Card>
        <CardHeader className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <CardTitle className="text-base">
              {t("events.eventsList", { defaultValue: "Your Events" })}
            </CardTitle>
            <CardDescription>
              {t("events.clickRowHint", {
                defaultValue: "Select any row to open the event management workspace.",
              })}
            </CardDescription>
          </div>
          <div className="flex flex-wrap items-center gap-2">
            <Input
              placeholder={t("events.searchPlaceholder", {
                defaultValue: "Search title or venue...",
              })}
              value={filter.search}
              onChange={(e) =>
                setFilter((prev) => ({
                  ...prev,
                  search: e.target.value,
                  page: 1,
                }))
              }
              className="w-56"
            />
            <Select
              value={filter.status || "all"}
              onValueChange={(val) =>
                setFilter((prev) => ({
                  ...prev,
                  status: val === "all" ? "" : val,
                  page: 1,
                }))
              }
            >
              <SelectTrigger className="w-36">
                <SelectValue placeholder="All Statuses" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="all">All Statuses</SelectItem>
                <SelectItem value="published">Published</SelectItem>
                <SelectItem value="draft">Draft</SelectItem>
                <SelectItem value="cancelled">Cancelled</SelectItem>
              </SelectContent>
            </Select>
          </div>
        </CardHeader>

        <CardContent className="space-y-4">
          <DataTable
            columns={columns}
            rows={events}
            rowKey={(ev) => ev.id}
            loading={eventsQuery.isLoading}
            emptyTitle={t("events.noEvents", {
              defaultValue: "No events found",
            })}
            emptyDescription={t("events.createFirstEvent", {
              defaultValue: "Create your first event to start selling tickets.",
            })}
            onRowClick={(ev) =>
              void navigate({
                to: "/organizer/events/$eventId",
                params: { eventId: ev.id },
              })
            }
          />
          <Pagination
            page={filter.page}
            limit={filter.limit}
            total={total}
            onPageChange={(page) => setFilter((prev) => ({ ...prev, page }))}
            onLimitChange={(limit) =>
              setFilter((prev) => ({ ...prev, limit, page: 1 }))
            }
          />
        </CardContent>
      </Card>

      <ConfirmDialog
        open={Boolean(deleteTarget)}
        onOpenChange={(open) => {
          if (!open) setDeleteTarget(null)
        }}
        title={t("events.deleteDraftTitle", {
          defaultValue: "Delete draft event?",
        })}
        description={
          deleteTarget
            ? t("events.deleteDraftDescription", {
                defaultValue: `Permanently delete "${deleteTarget.title}"? This draft and its ticket types will be removed and cannot be recovered.`,
              })
            : ""
        }
        confirmLabel={t("events.deleteDraft", { defaultValue: "Delete Draft" })}
        variant="destructive"
        loading={deleteMutation.isPending}
        onConfirm={async () => {
          if (!deleteTarget) return
          await deleteMutation.mutateAsync(deleteTarget.id)
        }}
      />
    </div>
  )
}
