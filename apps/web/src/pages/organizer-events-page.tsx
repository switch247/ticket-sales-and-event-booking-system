import { Link } from "@tanstack/react-router"
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query"
import { useState } from "react"
import { useTranslation } from "react-i18next"
import {
  AlertTriangle,
  MoreHorizontal,
  PlusCircle,
  RefreshCw,
  Ticket,
  XCircle,
} from "lucide-react"
import { toast } from "sonner"
import { Pagination } from "@/components/data/pagination"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Select } from "@/components/ui/select"
import {
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { catalogApi } from "@/lib/catalog-api"
import { formatDateTime } from "@/lib/format"
import { useAuth } from "@/app/auth-context"

const statusVariant: Record<
  string,
  "default" | "destructive" | "outline" | "secondary"
> = {
  draft: "secondary",
  published: "default",
  cancelled: "destructive",
}

export function OrganizerEventsPage() {
  const { t } = useTranslation()
  const { user, organizer } = useAuth()
  const isApprovedOrganizer =
    user?.role === "organizer" &&
    (!organizer || organizer.approval_status === "approved")
  const queryClient = useQueryClient()
  const [filter, setFilter] = useState({
    search: "",
    category: "",
    status: "",
    from: "",
    to: "",
    page: 1,
    limit: 12,
  })

  const eventsQuery = useQuery({
    queryKey: ["organizer-events", filter],
    queryFn: () =>
      catalogApi.listByOrganizer({
        search: filter.search || undefined,
        category: (filter.category || undefined) as
          | "concert"
          | "conference"
          | "workshop"
          | "sports"
          | "other"
          | undefined,
        from: filter.from || undefined,
        to: filter.to || undefined,
        page: filter.page,
        limit: filter.limit,
      }),
  })

  const publishMutation = useMutation({
    mutationFn: (id: string) => catalogApi.publish(id),
    onSuccess: () => {
      toast.success(t("events.publishEvent"))
      queryClient.invalidateQueries({ queryKey: ["organizer-events"] })
    },
    onError: (err) =>
      toast.error(err instanceof Error ? err.message : "Publish failed"),
  })

  const cancelMutation = useMutation({
    mutationFn: (id: string) => catalogApi.cancel(id),
    onSuccess: () => {
      toast.success(t("events.cancelEvent"))
      queryClient.invalidateQueries({ queryKey: ["organizer-events"] })
    },
    onError: (err) =>
      toast.error(err instanceof Error ? err.message : "Cancel failed"),
  })

  const events = eventsQuery.data?.data ?? []
  const total = eventsQuery.data?.meta?.total ?? 0

  const isOrganizer = user?.role === "organizer"
  const [confirmAction, setConfirmAction] = useState<{
    type: "publish" | "cancel"
    eventId: string
    title: string
  } | null>(null)

  function handleConfirmAction() {
    if (!confirmAction) return
    const { type, eventId } = confirmAction
    if (type === "publish") {
      publishMutation.mutate(eventId, {
        onSettled: () => setConfirmAction(null),
      })
    } else {
      cancelMutation.mutate(eventId, {
        onSettled: () => setConfirmAction(null),
      })
    }
  }

  if (eventsQuery.isLoading) {
    return (
      <div className="container py-10">
        <div className="flex flex-col items-center gap-3 text-muted-foreground">
          <RefreshCw className="h-6 w-6 animate-spin" />
          <p className="text-sm">{t("common.loading")}</p>
        </div>
      </div>
    )
  }

  if (eventsQuery.isError) {
    return (
      <div className="container py-10 text-center">
        <h1 className="text-2xl font-bold">{t("common.error")}</h1>
        <Button onClick={() => void queryClient.invalidateQueries({ queryKey: ["organizer-events"] })}>
          {t("common.retry")}
        </Button>
      </div>
    )
  }

  return (
    <div className="container space-y-6 py-10">
      <div className="flex flex-col justify-between gap-4 sm:flex-row sm:items-center">
        <div>
          <h1 className="text-3xl font-bold tracking-tight">
            {t("events.myEvents")}
          </h1>
          <p className="mt-1 text-muted-foreground">
            {t("events.myEventsDesc")}
          </p>
        </div>
        {isOrganizer && isApprovedOrganizer ? (
          <Button asChild>
            <Link to="/organizer/events/create">
              <PlusCircle className="mr-2 h-4 w-4" />
              {t("events.createEvent")}
            </Link>
          </Button>
        ) : null}
      </div>

      {isOrganizer && organizer && organizer.approval_status !== "approved" ? (
        <Card className="border-amber-500/40 bg-amber-500/10">
          <CardContent className="flex items-center gap-3 p-4 text-sm">
            <AlertTriangle className="h-4 w-4 shrink-0 text-amber-600 dark:text-amber-400" />
            <span>
              Your organizer account is currently{" "}
              <strong className="capitalize">{organizer.approval_status}</strong>
              . Event creation and publishing are disabled until an administrator
              approves your organization.
            </span>
          </CardContent>
        </Card>
      ) : null}

      {/* Filters */}
      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2 text-base">
            <Ticket className="h-4 w-4" />
            {t("events.filter")}
          </CardTitle>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="grid gap-4 sm:grid-cols-2 md:grid-cols-4 lg:grid-cols-6 xl:grid-cols-8">
            <div className="space-y-2">
              <Label htmlFor="event-search">{t("events.searchEvents")}</Label>
              <Input
                id="event-search"
                value={filter.search}
                onChange={(e) => {
                  setFilter({ ...filter, search: e.target.value, page: 1 })
                }}
                placeholder="Search events..."
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="event-category">{t("events.filterCategory")}</Label>
              <Select
                value={filter.category as string}
                onValueChange={(value: string) =>
                  setFilter({ ...filter, category: value, page: 1 })
                }
              >
                <SelectTrigger>
                  <SelectValue placeholder={t("events.filterCategory")} />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="">All categories</SelectItem>
                  {[
                    "concert",
                    "conference",
                    "workshop",
                    "sports",
                    "other",
                  ].map((cat) => (
                    <SelectItem key={cat} value={cat}>
                      {cat.charAt(0).toUpperCase() + cat.slice(1)}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
            <div className="space-y-2">
              <Label htmlFor="event-status">{t("events.filterStatus")}</Label>
              <Select
                value={filter.status as string}
                onValueChange={(value: string) =>
                  setFilter({ ...filter, status: value, page: 1 })
                }
              >
                <SelectTrigger>
                  <SelectValue placeholder={t("events.filterStatus")} />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="">All statuses</SelectItem>
                  <SelectItem value="draft">Draft</SelectItem>
                  <SelectItem value="published">Published</SelectItem>
                  <SelectItem value="cancelled">Cancelled</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <div className="space-y-2">
              <Label htmlFor="event-from">{t("events.filterDateFrom")}</Label>
              <Input
                id="event-from"
                type="date"
                value={filter.from}
                onChange={(e) =>
                  setFilter({ ...filter, from: e.target.value, page: 1 })
                }
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="event-to">{t("events.filterDateTo")}</Label>
              <Input
                id="event-to"
                type="date"
                value={filter.to}
                onChange={(e) =>
                  setFilter({ ...filter, to: e.target.value, page: 1 })
                }
              />
            </div>
          </div>
        </CardContent>
      </Card>

      {events.length > 0 ? (
        <div className="space-y-4">
          <Card>
            <CardContent className="p-0">
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead className="w-12 text-center">#</TableHead>
                    <TableHead className="w-48">{t("events.eventTitle")}</TableHead>
                    <TableHead className="w-32">{t("events.eventCategory")}</TableHead>
                    <TableHead className="w-40">{t("events.eventVenue")}</TableHead>
                    <TableHead className="w-32">{t("events.eventStarts")}</TableHead>
                    <TableHead className="w-32">{t("events.eventStatus")}</TableHead>
                    <TableHead className="w-32">{t("events.eventCurrency")}</TableHead>
                    {isOrganizer ? (
                      <TableHead className="w-36 text-right">{t("events.actions")}</TableHead>
                    ) : null}
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {events.map((ev, index) => (
                    <TableRow key={ev.id}>
                      <TableCell className="text-center font-mono text-xs text-muted-foreground">
                        {(filter.page - 1) * filter.limit + index + 1}
                      </TableCell>
                      <TableCell className="font-medium">
                        <Link to="/events/$eventId" params={{ eventId: ev.id }}>
                          {ev.title}
                        </Link>
                      </TableCell>
                      <TableCell className="text-muted-foreground text-sm capitalize">
                        {ev.category}
                      </TableCell>
                      <TableCell className="text-muted-foreground text-sm truncate max-w-xs">
                        {ev.venue}
                      </TableCell>
                      <TableCell className="font-mono text-xs text-muted-foreground">
                        {formatDateTime(ev.start_at)}
                      </TableCell>
                      <TableCell>
                        <Badge variant={statusVariant[ev.status] ?? "outline"}>
                          {ev.status}
                        </Badge>
                      </TableCell>
                      <TableCell className="font-mono text-xs text-muted-foreground">
                        {ev.currency}
                      </TableCell>
                      {isOrganizer ? (
                        <TableCell className="text-right">
                          <div className="flex items-center justify-end gap-2">
                            <Button asChild size="sm" variant="default">
                              <Link
                                to="/organizer/events/$eventId"
                                params={{ eventId: ev.id }}
                              >
                                {t("events.manage", { defaultValue: "Manage" })}
                              </Link>
                            </Button>
                            <DropdownMenu>
                              <DropdownMenuTrigger asChild>
                                <Button
                                  size="icon"
                                  variant="outline"
                                  className="h-8 w-8"
                                  aria-label={t("events.moreActions", {
                                    defaultValue: "More actions",
                                  })}
                                >
                                  <MoreHorizontal className="h-4 w-4" />
                                </Button>
                              </DropdownMenuTrigger>
                              <DropdownMenuContent align="end">
                                {ev.status !== "cancelled" ? (
                                  <DropdownMenuItem asChild>
                                    <Link
                                      to="/organizer/events/$eventId/edit"
                                      params={{ eventId: ev.id }}
                                    >
                                      {t("common.edit", { defaultValue: "Edit" })}
                                    </Link>
                                  </DropdownMenuItem>
                                ) : null}
                                <DropdownMenuItem asChild>
                                  <Link
                                    to="/organizer/events/$eventId/ticket-types"
                                    params={{ eventId: ev.id }}
                                  >
                                    {t("events.viewTicketTypes")}
                                  </Link>
                                </DropdownMenuItem>
                                {ev.status === "draft" ||
                                ev.status === "published" ? (
                                  <DropdownMenuSeparator />
                                ) : null}
                                {ev.status === "draft" ? (
                                  <DropdownMenuItem
                                    onClick={() =>
                                      setConfirmAction({
                                        type: "publish",
                                        eventId: ev.id,
                                        title: ev.title,
                                      })
                                    }
                                  >
                                    {t("events.publishEvent")}
                                  </DropdownMenuItem>
                                ) : null}
                                {ev.status === "published" ? (
                                  <DropdownMenuItem
                                    className="text-destructive focus:text-destructive"
                                    onClick={() =>
                                      setConfirmAction({
                                        type: "cancel",
                                        eventId: ev.id,
                                        title: ev.title,
                                      })
                                    }
                                  >
                                    {t("events.cancelEvent")}
                                  </DropdownMenuItem>
                                ) : null}
                              </DropdownMenuContent>
                            </DropdownMenu>
                          </div>
                        </TableCell>
                      ) : null}
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </CardContent>
          </Card>

          <Pagination
            page={filter.page}
            limit={filter.limit}
            total={total}
            onPageChange={(page) => setFilter((prev) => ({ ...prev, page }))}
            onLimitChange={(limit) =>
              setFilter((prev) => ({ ...prev, limit, page: 1 }))
            }
          />
        </div>
      ) : (
        <Card>
          <CardContent className="flex flex-col items-center justify-center py-16 text-muted-foreground">
            <XCircle className="h-10 w-10 opacity-50 mb-4" />
            <h3 className="font-semibold">{t("events.noEvents")}</h3>
            <p className="text-sm">
              {t("events.createFirstEvent")}
            </p>
            {isOrganizer && (
              <Link
                to="/organizer/events/create"
                className="mt-4 text-sm font-medium text-primary underline underline-offset-4"
              >
                {t("events.createEvent")}
              </Link>
            )}
          </CardContent>
        </Card>
      )}

      <Dialog
        open={Boolean(confirmAction)}
        onOpenChange={(open) => {
          if (!open) setConfirmAction(null)
        }}
      >
        <DialogContent>
          <DialogHeader>
            <DialogTitle>
              {confirmAction?.type === "publish"
                ? t("events.confirmPublishTitle", {
                    defaultValue: "Publish event?",
                  })
                : t("events.confirmCancelTitle", {
                    defaultValue: "Cancel event?",
                  })}
            </DialogTitle>
            <DialogDescription>
              {confirmAction?.type === "publish"
                ? t("events.confirmPublishDescription", {
                    title: confirmAction.title,
                    defaultValue: `Publishing "${confirmAction.title}" will make it visible to attendees for ticket bookings.`,
                  })
                : t("events.confirmCancelDescription", {
                    title: confirmAction?.title ?? "",
                    defaultValue: `Cancelling "${confirmAction?.title ?? ""}" will stop ticket sales and notify affected attendees. This cannot be undone.`,
                  })}
            </DialogDescription>
          </DialogHeader>
          <DialogFooter>
            <Button
              variant="outline"
              onClick={() => setConfirmAction(null)}
              disabled={publishMutation.isPending || cancelMutation.isPending}
            >
              {t("common.cancel", { defaultValue: "Cancel" })}
            </Button>
            <Button
              variant={
                confirmAction?.type === "cancel" ? "destructive" : "default"
              }
              onClick={handleConfirmAction}
              disabled={publishMutation.isPending || cancelMutation.isPending}
            >
              {publishMutation.isPending || cancelMutation.isPending ? (
                <RefreshCw className="mr-2 h-4 w-4 animate-spin" />
              ) : null}
              {confirmAction?.type === "publish"
                ? t("events.publishEvent")
                : t("events.cancelEvent")}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}
