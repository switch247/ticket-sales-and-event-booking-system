import { Link } from "@tanstack/react-router"
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query"
import { useState } from "react"
import { useTranslation } from "react-i18next"
import {
  AlertTriangle,
  ArrowLeft,
  ArrowRight,
  PlusCircle,
  RefreshCw,
  Ticket,
  XCircle,
} from "lucide-react"
import { toast } from "sonner"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardFooter,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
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
  const totalPages = Math.ceil(total / filter.limit)
  const fromIndex = events.length > 0 ? (filter.page - 1) * filter.limit + 1 : 0
  const toIndex = Math.min(filter.page * filter.limit, total)

  const isOrganizer = user?.role === "organizer"

  async function handlePublish(id: string) {
    publishMutation.mutate(id)
  }

  async function handleCancel(id: string) {
    if (!window.confirm(t("events.cancelConfirm"))) return
    cancelMutation.mutate(id)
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
        <div>
          <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 mb-2">
            <p className="text-sm text-muted-foreground">
              {t("events.showingRange", {
                from: fromIndex,
                to: toIndex,
                total,
              })}
            </p>
            <div className="flex gap-2">
              <Button
                variant="outline"
                size="sm"
                disabled={filter.page === 1}
                onClick={() => setFilter({ ...filter, page: filter.page - 1 })}
              >
                <ArrowLeft className="h-4 w-4" />
                {t("common.prev")}
              </Button>
              <Button
                variant="outline"
                size="sm"
                disabled={filter.page >= totalPages || totalPages === 0}
                onClick={() => setFilter({ ...filter, page: filter.page + 1 })}
              >
                {t("common.next")}
                <ArrowRight className="h-4 w-4" />
              </Button>
            </div>
          </div>

          <Card>
            <CardContent className="p-0">
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead className="w-48">{t("events.eventTitle")}</TableHead>
                    <TableHead className="w-32">{t("events.eventCategory")}</TableHead>
                    <TableHead className="w-40">{t("events.eventVenue")}</TableHead>
                    <TableHead className="w-32">{t("events.eventStarts")}</TableHead>
                    <TableHead className="w-32">{t("events.eventStatus")}</TableHead>
                    <TableHead className="w-32">{t("events.eventCurrency")}</TableHead>
                    {isOrganizer ? (
                      <TableHead className="w-44">{t("events.actions")}</TableHead>
                    ) : null}
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {events.map((ev) => (
                    <TableRow key={ev.id}>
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
                        <TableCell>
                          <div className="flex flex-wrap gap-2">
                            <Button asChild size="sm" variant="default">
                              <Link
                                to="/organizer/events/$eventId"
                                params={{ eventId: ev.id }}
                              >
                                Manage
                              </Link>
                            </Button>
                            {ev.status !== "cancelled" ? (
                              <Button asChild size="sm" variant="outline">
                                <Link
                                  to="/organizer/events/$eventId/edit"
                                  params={{ eventId: ev.id }}
                                >
                                  Edit
                                </Link>
                              </Button>
                            ) : null}
                            <Button
                              asChild
                              size="sm"
                              variant="outline"
                            >
                              <Link to="/organizer/events/$eventId/ticket-types" params={{ eventId: ev.id }}>
                                {t("events.viewTicketTypes")}
                              </Link>
                            </Button>
                            {ev.status === "draft" ? (
                              <Button
                                size="sm"
                                onClick={() => void handlePublish(ev.id)}
                                disabled={publishMutation.isPending}
                              >
                                {publishMutation.isPending ? (
                                  <RefreshCw className="h-3.5 w-3.5 animate-spin" />
                                ) : null}
                                {t("events.publishEvent")}
                              </Button>
                            ) : ev.status === "published" ? (
                              <Button
                                size="sm"
                                variant="destructive"
                                onClick={() => void handleCancel(ev.id)}
                                disabled={cancelMutation.isPending}
                              >
                                {cancelMutation.isPending ? (
                                  <RefreshCw className="h-3.5 w-3.5 animate-spin" />
                                ) : null}
                                {t("events.cancelEvent")}
                              </Button>
                            ) : null}
                          </div>
                        </TableCell>
                      ) : null}
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </CardContent>
            <CardFooter className="flex items-center justify-between">
              <p className="text-xs text-muted-foreground">
                {total} {t("events.noEvents").toLowerCase()}
              </p>
              <div className="flex gap-2">
                <Button
                  variant="outline"
                  size="sm"
                  disabled={filter.page === 1}
                  onClick={() => setFilter({ ...filter, page: filter.page - 1 })}
                >
                  <ArrowLeft className="h-4 w-4" />
                  {t("common.prev")}
                </Button>
                <Button
                  variant="outline"
                  size="sm"
                  disabled={filter.page >= totalPages || totalPages === 0}
                  onClick={() => setFilter({ ...filter, page: filter.page + 1 })}
                >
                  {t("common.next")}
                  <ArrowRight className="h-4 w-4" />
                </Button>
              </div>
            </CardFooter>
          </Card>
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
    </div>
  )
}
