import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { Link, useNavigate, useParams } from "@tanstack/react-router"
import {
  ArrowLeft,
  CalendarDays,
  CheckCircle2,
  Edit,
  Loader2,
  MapPin,
  Plus,
  Ticket,
  Trash2,
  Users,
} from "lucide-react"
import { useState, type FormEvent } from "react"
import { useTranslation } from "react-i18next"
import { toast } from "sonner"

import { DataTable, type DataColumn } from "@/components/data/data-table"
import { Pagination } from "@/components/data/pagination"
import { StatCard } from "@/components/data/stat-card"
import { ConfirmDialog } from "@/components/shared/confirm-dialog"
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
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Skeleton } from "@/components/ui/skeleton"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { catalogApi, type TicketType } from "@/lib/catalog-api"
import { financeApi } from "@/lib/finance-api"
import { formatCurrency, formatDateTime } from "@/lib/format"
import {
  salesApi,
  type AttendanceRecord,
  type Booking,
} from "@/lib/sales-api"

export function OrganizerEventDetailPage() {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const navigate = useNavigate()
  const params = useParams({ strict: false }) as { eventId?: string }
  const eventId = params.eventId ?? ""

  const [salesChannel, setSalesChannel] = useState<string>("")
  const [salesPage, setSalesPage] = useState(1)
  const [attPage, setAttPage] = useState(1)
  const [assignStaffId, setAssignStaffId] = useState("")
  const [unassignTarget, setUnassignTarget] = useState<{
    userId: string
    label: string
  } | null>(null)
  const [confirmAction, setConfirmAction] = useState<
    "publish" | "cancel" | "delete" | null
  >(null)

  // Ticket type create/edit dialog
  const [ttDialogOpen, setTtDialogOpen] = useState(false)
  const [editingTT, setEditingTT] = useState<TicketType | null>(null)
  const [ttName, setTtName] = useState("")
  const [ttDesc, setTtDesc] = useState("")
  const [ttPriceETB, setTtPriceETB] = useState("500")
  const [ttQty, setTtQty] = useState("100")
  const [ttMaxOrder, setTtMaxOrder] = useState("10")
  const [ttSaleStart, setTtSaleStart] = useState("")
  const [ttSaleEnd, setTtSaleEnd] = useState("")

  const eventQuery = useQuery({
    queryKey: ["organizer-event", eventId],
    queryFn: () => catalogApi.get(eventId),
    enabled: Boolean(eventId),
  })

  const ticketTypesQuery = useQuery({
    queryKey: ["event-ticket-types", eventId],
    queryFn: () => catalogApi.listByEvent(eventId),
    enabled: Boolean(eventId),
  })

  const eventStaffQuery = useQuery({
    queryKey: ["event-staff", eventId],
    queryFn: () => catalogApi.listEventStaff(eventId),
    enabled: Boolean(eventId),
  })

  const allStaffQuery = useQuery({
    queryKey: ["organizer-staff"],
    queryFn: () => catalogApi.listStaff(),
  })

  const salesQuery = useQuery({
    queryKey: ["organizer-event-sales", eventId, salesChannel, salesPage],
    queryFn: () =>
      financeApi.listOrganizerEventSales(eventId, {
        channel: salesChannel || undefined,
        page: salesPage,
        limit: 15,
      }),
    enabled: Boolean(eventId),
  })

  const attendanceQuery = useQuery({
    queryKey: ["event-attendance", eventId, attPage],
    queryFn: () => salesApi.listEventAttendance(eventId, attPage, 15),
    enabled: Boolean(eventId),
  })

  const conflictsQuery = useQuery({
    queryKey: ["event-checkin-conflicts", eventId],
    queryFn: () => salesApi.listEventCheckInConflicts(eventId, 1, 25),
    enabled: Boolean(eventId),
  })

  const publishMutation = useMutation({
    mutationFn: () => catalogApi.publish(eventId),
    onSuccess: async () => {
      toast.success("Event published!")
      await queryClient.invalidateQueries({
        queryKey: ["organizer-event", eventId],
      })
      await queryClient.invalidateQueries({ queryKey: ["organizer-events"] })
    },
    onError: (err) => {
      toast.error(err instanceof Error ? err.message : t("common.error"))
    },
  })

  const cancelMutation = useMutation({
    mutationFn: () => catalogApi.cancel(eventId),
    onSuccess: async () => {
      toast.success("Event cancelled.")
      await queryClient.invalidateQueries({
        queryKey: ["organizer-event", eventId],
      })
      await queryClient.invalidateQueries({ queryKey: ["organizer-events"] })
    },
    onError: (err) => {
      toast.error(err instanceof Error ? err.message : t("common.error"))
    },
  })

  const deleteDraftMutation = useMutation({
    mutationFn: () => catalogApi.deleteDraft(eventId),
    onSuccess: async () => {
      toast.success("Draft event deleted.")
      await queryClient.invalidateQueries({ queryKey: ["organizer-events"] })
      void navigate({ to: "/organizer/events" })
    },
    onError: (err) => {
      toast.error(err instanceof Error ? err.message : t("common.error"))
    },
  })

  const saveTTMutation = useMutation({
    mutationFn: async () => {
      const priceMinor = Math.round(Number(ttPriceETB) * 100)
      const qtyTotal = Number(ttQty)
      const maxPerOrder = Number(ttMaxOrder) || 10
      if (editingTT) {
        return catalogApi.updateTicketType(editingTT.id, {
          name: ttName.trim(),
          description: ttDesc.trim() || undefined,
          price_minor: priceMinor,
          quantity_total: qtyTotal,
          max_per_order: maxPerOrder,
          ...(ttSaleStart
            ? { sale_start: new Date(ttSaleStart).toISOString() }
            : {}),
          ...(ttSaleEnd ? { sale_end: new Date(ttSaleEnd).toISOString() } : {}),
        })
      }
      return catalogApi.createTicketType(eventId, {
        name: ttName.trim(),
        description: ttDesc.trim() || undefined,
        price_minor: priceMinor,
        quantity_total: qtyTotal,
        max_per_order: maxPerOrder,
        sale_start: new Date(ttSaleStart).toISOString(),
        sale_end: new Date(ttSaleEnd).toISOString(),
      })
    },
    onSuccess: async () => {
      toast.success(editingTT ? "Ticket type updated." : "Ticket type created.")
      setTtDialogOpen(false)
      await queryClient.invalidateQueries({
        queryKey: ["event-ticket-types", eventId],
      })
    },
    onError: (err) => {
      toast.error(err instanceof Error ? err.message : t("common.error"))
    },
  })

  const assignMutation = useMutation({
    mutationFn: (staffId: string) =>
      catalogApi.assignStaffToEvent(eventId, { staff_user_id: staffId }),
    onSuccess: async () => {
      toast.success("Staff assigned to event.")
      setAssignStaffId("")
      await queryClient.invalidateQueries({ queryKey: ["event-staff", eventId] })
    },
    onError: (err) => {
      toast.error(err instanceof Error ? err.message : t("common.error"))
    },
  })

  const unassignMutation = useMutation({
    mutationFn: (staffUserId: string) =>
      catalogApi.unassignStaffFromEvent(eventId, staffUserId),
    onSuccess: async () => {
      toast.success("Staff unassigned.")
      await queryClient.invalidateQueries({ queryKey: ["event-staff", eventId] })
    },
    onError: (err) => {
      toast.error(err instanceof Error ? err.message : t("common.error"))
    },
  })

  function openCreateTT() {
    setEditingTT(null)
    setTtName("")
    setTtDesc("")
    setTtPriceETB("500")
    setTtQty("100")
    setTtMaxOrder("10")
    const now = new Date()
    const pad = (n: number) => String(n).padStart(2, "0")
    const toLocal = (d: Date) =>
      `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`
    const defaultEnd = event?.start_at
      ? toLocal(new Date(event.start_at))
      : toLocal(new Date(now.getTime() + 30 * 24 * 3600 * 1000))
    setTtSaleStart(toLocal(now))
    setTtSaleEnd(defaultEnd)
    setTtDialogOpen(true)
  }

  function openEditTT(tt: TicketType) {
    setEditingTT(tt)
    setTtName(tt.name)
    setTtDesc(tt.description ?? "")
    setTtPriceETB(String(tt.price_minor / 100))
    setTtQty(String(tt.quantity_total))
    setTtMaxOrder(String(tt.max_per_order))
    setTtSaleStart(tt.sale_start ? tt.sale_start.slice(0, 16) : "")
    setTtSaleEnd(tt.sale_end ? tt.sale_end.slice(0, 16) : "")
    setTtDialogOpen(true)
  }

  if (eventQuery.isLoading) {
    return (
      <div className="space-y-4">
        <Skeleton className="h-28 w-full rounded-2xl" />
        <Skeleton className="h-64 w-full rounded-2xl" />
      </div>
    )
  }

  const event = eventQuery.data
  if (!event) {
    return (
      <div className="py-12 text-center">
        <p className="font-display text-xl font-semibold">
          {t("events.notFound")}
        </p>
        <Button asChild className="mt-4 rounded-full">
          <Link to="/organizer/events">Back to My Events</Link>
        </Button>
      </div>
    )
  }

  const ticketTypes = ticketTypesQuery.data ?? []
  const assignments = eventStaffQuery.data ?? []
  const allStaff = allStaffQuery.data ?? []
  const assignedIds = new Set(assignments.map((a) => a.user_id))
  const availableStaff = allStaff.filter((s) => !assignedIds.has(s.id))

  const totalSold = ticketTypes.reduce((acc, tt) => acc + tt.quantity_sold, 0)
  const totalCapacity = ticketTypes.reduce(
    (acc, tt) => acc + tt.quantity_total,
    0,
  )

  const salesColumns: DataColumn<Booking>[] = [
    {
      key: "reference",
      header: "Reference",
      render: (b) => <span className="font-mono text-xs">#{b.reference}</span>,
    },
    {
      key: "channel",
      header: "Channel",
      render: (b) => (
        <Badge variant="outline" className="rounded-full capitalize">
          {b.channel}
        </Badge>
      ),
    },
    {
      key: "status",
      header: "Status",
      render: (b) => (
        <Badge
          variant={b.status === "paid" ? "default" : "secondary"}
          className="rounded-full capitalize"
        >
          {b.status}
        </Badge>
      ),
    },
    {
      key: "total",
      header: "Amount",
      render: (b) => (
        <span className="font-semibold">
          {formatCurrency(b.total_minor, b.currency)}
        </span>
      ),
    },
    {
      key: "date",
      header: "Date",
      render: (b) => (
        <span className="text-xs text-muted-foreground">
          {formatDateTime(b.created_at)}
        </span>
      ),
    },
  ]

  const attendanceColumns: DataColumn<AttendanceRecord>[] = [
    {
      key: "ticket",
      header: "Ticket #",
      render: (a) => (
        <span className="font-mono text-xs">{a.ticket_number}</span>
      ),
    },
    {
      key: "booking",
      header: "Booking Ref",
      render: (a) => (
        <span className="font-mono text-xs">#{a.booking_ref}</span>
      ),
    },
    {
      key: "method",
      header: "Method",
      render: (a) => (
        <Badge variant="outline" className="rounded-full uppercase">
          {a.method}
        </Badge>
      ),
    },
    {
      key: "attendee",
      header: "Customer",
      render: (a) => <span>{a.customer_name ?? "Guest"}</span>,
    },
    {
      key: "scanner",
      header: "Scanned By",
      render: (a) => (
        <span className="text-xs text-muted-foreground">
          {a.scanner_email ?? a.scanner_name ?? a.scanner_id.slice(0, 8)}
        </span>
      ),
    },
    {
      key: "checked_in_at",
      header: "Checked In",
      render: (a) => (
        <span className="text-xs text-muted-foreground">
          {formatDateTime(a.checked_in_at)}
        </span>
      ),
    },
  ]

  return (
    <div className="space-y-6">
      <Link
        to="/organizer/events"
        className="inline-flex items-center gap-1.5 text-xs font-medium text-muted-foreground hover:text-foreground"
      >
        <ArrowLeft className="h-3.5 w-3.5" />
        Back to My Events
      </Link>

      {/* Header */}
      <Card className="rounded-2xl">
        <CardContent className="flex flex-col justify-between gap-4 p-6 md:flex-row md:items-center">
          <div className="flex items-start gap-4">
            {event.cover_image_url ? (
              <img
                src={event.cover_image_url}
                alt={event.title}
                className="h-20 w-16 shrink-0 rounded-xl object-cover"
              />
            ) : null}
            <div className="space-y-1.5">
              <div className="flex flex-wrap items-center gap-2">
                <Badge
                  variant={
                    event.status === "published"
                      ? "default"
                      : event.status === "cancelled"
                        ? "destructive"
                        : "secondary"
                  }
                  className="rounded-full capitalize"
                >
                  {event.status}
                </Badge>
                <Badge variant="outline" className="rounded-full capitalize">
                  {event.category}
                </Badge>
              </div>
              <h1 className="font-display text-2xl font-bold tracking-tight sm:text-3xl">
                {event.title}
              </h1>
              <div className="flex flex-wrap gap-3 text-xs text-muted-foreground">
                <span className="inline-flex items-center gap-1">
                  <CalendarDays className="h-3.5 w-3.5" />
                  {formatDateTime(event.start_at)}
                </span>
                <span className="inline-flex items-center gap-1">
                  <MapPin className="h-3.5 w-3.5" />
                  {event.venue}
                </span>
              </div>
            </div>
          </div>

          <div className="flex flex-wrap gap-2">
            {event.status !== "cancelled" ? (
              <Button asChild variant="outline" size="sm" className="rounded-full">
                <Link
                  to="/organizer/events/$eventId/edit"
                  params={{ eventId: event.id }}
                >
                  <Edit className="h-3.5 w-3.5" />
                  Edit Event
                </Link>
              </Button>
            ) : null}
            {event.status === "draft" ? (
              <Button
                size="sm"
                className="rounded-full"
                disabled={publishMutation.isPending}
                onClick={() => setConfirmAction("publish")}
              >
                <CheckCircle2 className="h-3.5 w-3.5" />
                Publish
              </Button>
            ) : null}
            {event.status === "draft" ? (
              <Button
                size="sm"
                variant="outline"
                className="rounded-full border-destructive/40 text-destructive hover:bg-destructive/10 hover:text-destructive"
                disabled={deleteDraftMutation.isPending}
                onClick={() => setConfirmAction("delete")}
              >
                <Trash2 className="h-3.5 w-3.5" />
                Delete Draft
              </Button>
            ) : null}
            {event.status !== "cancelled" ? (
              <Button
                size="sm"
                variant="destructive"
                className="rounded-full"
                disabled={cancelMutation.isPending}
                onClick={() => setConfirmAction("cancel")}
              >
                Cancel Event
              </Button>
            ) : null}
          </div>
        </CardContent>
      </Card>

      <div className="grid gap-4 sm:grid-cols-3">
        <StatCard
          label="Tickets Sold"
          value={`${totalSold} / ${totalCapacity}`}
          icon={Ticket}
        />
        <StatCard
          label="Assigned Staff"
          value={assignments.length}
          icon={Users}
        />
        <StatCard
          label="Checked In"
          value={attendanceQuery.data?.meta?.total ?? 0}
          icon={CheckCircle2}
        />
      </div>

      <Tabs defaultValue="tickets" className="space-y-4">
        <TabsList>
          <TabsTrigger value="tickets">
            Ticket Types ({ticketTypes.length})
          </TabsTrigger>
          <TabsTrigger value="staff">
            Staff ({assignments.length})
          </TabsTrigger>
          <TabsTrigger value="sales">
            Sales ({salesQuery.data?.meta?.total ?? 0})
          </TabsTrigger>
          <TabsTrigger value="attendance">
            Attendance ({attendanceQuery.data?.meta?.total ?? 0})
          </TabsTrigger>
        </TabsList>

        <TabsContent value="tickets">
          <Card className="rounded-2xl">
            <CardHeader className="flex flex-row items-center justify-between">
              <div>
                <CardTitle className="font-display text-lg">
                  Ticket Types
                </CardTitle>
                <CardDescription>
                  Create or adjust prices, capacities, and sale windows.
                </CardDescription>
              </div>
              {event.status !== "cancelled" ? (
                <Button size="sm" className="rounded-full" onClick={openCreateTT}>
                  <Plus className="h-4 w-4" />
                  Add Ticket Type
                </Button>
              ) : null}
            </CardHeader>
            <CardContent className="space-y-3">
              {ticketTypes.length === 0 ? (
                <p className="py-6 text-center text-sm text-muted-foreground">
                  No ticket types yet. Add at least one tier before publishing.
                </p>
              ) : (
                ticketTypes.map((tt) => (
                  <div
                    key={tt.id}
                    className="flex flex-wrap items-center justify-between gap-3 rounded-xl border p-4"
                  >
                    <div className="space-y-1">
                      <div className="flex items-center gap-2">
                        <p className="font-semibold">{tt.name}</p>
                        <Badge variant="outline" className="rounded-full text-xs">
                          {tt.status}
                        </Badge>
                      </div>
                      <p className="text-xs text-muted-foreground">
                        {tt.quantity_sold} sold · {tt.remaining} remaining (of{" "}
                        {tt.quantity_total}) · Max {tt.max_per_order}/order
                      </p>
                    </div>
                    <div className="flex items-center gap-3">
                      <span className="font-display font-bold text-primary">
                        {formatCurrency(tt.price_minor, tt.currency)}
                      </span>
                      {event.status !== "cancelled" ? (
                        <Button
                          size="sm"
                          variant="outline"
                          className="rounded-full"
                          onClick={() => openEditTT(tt)}
                        >
                          <Edit className="h-3.5 w-3.5" />
                          Edit
                        </Button>
                      ) : null}
                    </div>
                  </div>
                ))
              )}
            </CardContent>
          </Card>
        </TabsContent>

        <TabsContent value="staff">
          <Card className="rounded-2xl">
            <CardHeader>
              <CardTitle className="font-display text-lg">
                Assigned POS &amp; Scanner Staff
              </CardTitle>
              <CardDescription>
                Only assigned staff can sell POS tickets or scan QR passes for this event.
              </CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
              {availableStaff.length > 0 ? (
                <div className="flex flex-wrap gap-2">
                  <select
                    className="h-9 rounded-md border border-input bg-background px-3 text-sm"
                    value={assignStaffId}
                    onChange={(e) => setAssignStaffId(e.target.value)}
                  >
                    <option value="">Select staff to assign...</option>
                    {availableStaff.map((s) => (
                      <option key={s.id} value={s.id}>
                        {s.name} ({s.role.toUpperCase()})
                      </option>
                    ))}
                  </select>
                  <Button
                    size="sm"
                    className="rounded-full"
                    disabled={!assignStaffId || assignMutation.isPending}
                    onClick={() => assignMutation.mutate(assignStaffId)}
                  >
                    Assign
                  </Button>
                </div>
              ) : null}

              {assignments.length === 0 ? (
                <p className="py-4 text-sm text-muted-foreground">
                  No staff assigned to this event yet.
                </p>
              ) : (
                <div className="space-y-2">
                  {assignments.map((a) => {
                    const member = allStaff.find((s) => s.id === a.user_id)
                    return (
                      <div
                        key={a.id}
                        className="flex items-center justify-between rounded-xl border p-3 text-sm"
                      >
                        <div>
                          <p className="font-medium">
                            {member?.name ?? a.user_id}
                          </p>
                          <p className="text-xs text-muted-foreground">
                            {member?.email ?? ""} ·{" "}
                            <span className="uppercase">{a.assignment_role}</span>
                          </p>
                        </div>
                        <Button
                          size="sm"
                          variant="ghost"
                          className="text-destructive"
                          disabled={unassignMutation.isPending}
                          onClick={() =>
                            setUnassignTarget({
                              userId: a.user_id,
                              label: member?.name ?? member?.email ?? a.user_id,
                            })
                          }
                        >
                          <Trash2 className="h-4 w-4" />
                        </Button>
                      </div>
                    )
                  })}
                </div>
              )}
            </CardContent>
          </Card>
        </TabsContent>

        <TabsContent value="sales">
          <Card className="rounded-2xl">
            <CardHeader className="flex flex-row items-center justify-between">
              <CardTitle className="font-display text-lg">
                Event Sales
              </CardTitle>
              <div className="flex gap-1.5">
                {["", "online", "pos"].map((ch) => (
                  <Button
                    key={ch || "all"}
                    size="sm"
                    variant={salesChannel === ch ? "default" : "outline"}
                    className="rounded-full capitalize"
                    onClick={() => {
                      setSalesChannel(ch)
                      setSalesPage(1)
                    }}
                  >
                    {ch || "All"}
                  </Button>
                ))}
              </div>
            </CardHeader>
            <CardContent>
              <DataTable
                columns={salesColumns}
                rows={salesQuery.data?.data ?? []}
                rowKey={(b) => b.id}
                loading={salesQuery.isLoading}
                emptyTitle="No sales for this event yet"
              />
              <Pagination
                page={salesPage}
                limit={15}
                total={salesQuery.data?.meta?.total ?? 0}
                onPageChange={setSalesPage}
              />
            </CardContent>
          </Card>
        </TabsContent>

        <TabsContent value="attendance">
          <Card className="rounded-2xl">
            <CardHeader>
              <CardTitle className="font-display text-lg">
                Gate Attendance
              </CardTitle>
            </CardHeader>
            <CardContent>
              <DataTable
                columns={attendanceColumns}
                rows={attendanceQuery.data?.data ?? []}
                rowKey={(a) => a.check_in_id}
                loading={attendanceQuery.isLoading}
                emptyTitle="No check-ins recorded yet"
              />
              <Pagination
                page={attPage}
                limit={15}
                total={attendanceQuery.data?.meta?.total ?? 0}
                onPageChange={setAttPage}
              />
            </CardContent>
          </Card>

          {(conflictsQuery.data?.data?.length ?? 0) > 0 ? (
            <Card className="mt-4 rounded-2xl border-destructive/40 bg-destructive/5">
              <CardHeader>
                <CardTitle className="font-display text-base text-destructive">
                  Duplicate Scan Conflicts ({conflictsQuery.data?.meta?.total ?? conflictsQuery.data?.data?.length})
                </CardTitle>
                <CardDescription>
                  Tickets scanned multiple times (including offline sync collisions). Original check-in remains intact.
                </CardDescription>
              </CardHeader>
              <CardContent className="space-y-2 text-xs">
                {conflictsQuery.data?.data?.map((c) => (
                  <div
                    key={c.id}
                    className="flex flex-wrap items-center justify-between gap-2 rounded-lg border bg-background px-3 py-2"
                  >
                    <span className="font-mono font-semibold">{c.ticket_number}</span>
                    <span>
                      Attempted by {c.scanner_name || c.scanner_email || c.scanner_id.slice(0, 8)} at {formatDateTime(c.attempted_at)}
                    </span>
                    <Badge variant="destructive" className="rounded-full">
                      {c.reason}
                    </Badge>
                  </div>
                ))}
              </CardContent>
            </Card>
          ) : null}
        </TabsContent>
      </Tabs>

      {/* Ticket Type Create/Edit Dialog */}
      <Dialog open={ttDialogOpen} onOpenChange={setTtDialogOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>
              {editingTT ? "Edit Ticket Type" : "Add Ticket Type"}
            </DialogTitle>
          </DialogHeader>
          <form
            className="space-y-4"
            onSubmit={(e: FormEvent) => {
              e.preventDefault()
              saveTTMutation.mutate()
            }}
          >
            <div className="space-y-2">
              <Label htmlFor="tt-name">Name</Label>
              <Input
                id="tt-name"
                value={ttName}
                onChange={(e) => setTtName(e.target.value)}
                required
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="tt-desc">Description</Label>
              <Input
                id="tt-desc"
                value={ttDesc}
                onChange={(e) => setTtDesc(e.target.value)}
              />
            </div>
            <div className="grid grid-cols-3 gap-3">
              <div className="space-y-2">
                <Label htmlFor="tt-price">Price ({event.currency || "ETB"})</Label>
                <Input
                  id="tt-price"
                  type="number"
                  min={0}
                  step="0.01"
                  value={ttPriceETB}
                  onChange={(e) => setTtPriceETB(e.target.value)}
                  required
                />
              </div>
              <div className="space-y-2">
                <Label htmlFor="tt-qty">Quantity</Label>
                <Input
                  id="tt-qty"
                  type="number"
                  min={editingTT ? editingTT.quantity_sold : 1}
                  value={ttQty}
                  onChange={(e) => setTtQty(e.target.value)}
                  required
                />
              </div>
              <div className="space-y-2">
                <Label htmlFor="tt-max">Max/Order</Label>
                <Input
                  id="tt-max"
                  type="number"
                  min={1}
                  value={ttMaxOrder}
                  onChange={(e) => setTtMaxOrder(e.target.value)}
                  required
                />
              </div>
            </div>
            <div className="grid gap-3 sm:grid-cols-2">
              <DateTimePicker
                id="tt-start"
                label="Sale Starts"
                value={ttSaleStart}
                onChange={setTtSaleStart}
                required={!editingTT}
              />
              <DateTimePicker
                id="tt-end"
                label="Sale Ends"
                value={ttSaleEnd}
                onChange={setTtSaleEnd}
                required={!editingTT}
              />
            </div>
            <DialogFooter>
              <Button
                type="button"
                variant="ghost"
                onClick={() => setTtDialogOpen(false)}
              >
                Cancel
              </Button>
              <Button type="submit" disabled={saveTTMutation.isPending}>
                {saveTTMutation.isPending ? (
                  <Loader2 className="h-4 w-4 animate-spin" />
                ) : null}
                Save
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>
      <Dialog
        open={confirmAction !== null}
        onOpenChange={(open) => {
          if (!open) setConfirmAction(null)
        }}
      >
        <DialogContent>
          <DialogHeader>
            <DialogTitle>
              {confirmAction === "publish"
                ? "Publish Event"
                : confirmAction === "delete"
                  ? "Delete Draft Event"
                  : "Cancel Event"}
            </DialogTitle>
            <DialogDescription>
              {confirmAction === "publish"
                ? `Publish "${event.title}" so attendees can browse and buy tickets?`
                : confirmAction === "delete"
                  ? `Permanently delete draft "${event.title}"? This draft and its ticket types will be removed and cannot be undone.`
                  : `Cancel "${event.title}"? Ticket sales will stop immediately and this cannot be undone.`}
            </DialogDescription>
          </DialogHeader>
          <DialogFooter>
            <Button
              type="button"
              variant="outline"
              onClick={() => setConfirmAction(null)}
            >
              Back
            </Button>
            <Button
              type="button"
              variant={confirmAction === "publish" ? "default" : "destructive"}
              disabled={
                publishMutation.isPending ||
                cancelMutation.isPending ||
                deleteDraftMutation.isPending
              }
              onClick={() => {
                if (confirmAction === "publish") {
                  publishMutation.mutate(undefined, {
                    onSettled: () => setConfirmAction(null),
                  })
                } else if (confirmAction === "cancel") {
                  cancelMutation.mutate(undefined, {
                    onSettled: () => setConfirmAction(null),
                  })
                } else if (confirmAction === "delete") {
                  deleteDraftMutation.mutate(undefined, {
                    onSettled: () => setConfirmAction(null),
                  })
                }
              }}
            >
              {confirmAction === "publish"
                ? "Confirm Publish"
                : confirmAction === "delete"
                  ? "Confirm Delete"
                  : "Confirm Cancel"}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
      <ConfirmDialog
        open={Boolean(unassignTarget)}
        onOpenChange={(open) => {
          if (!open) setUnassignTarget(null)
        }}
        title="Unassign staff member?"
        description={
          unassignTarget
            ? `Remove ${unassignTarget.label} from this event's assigned staff?`
            : ""
        }
        confirmLabel="Unassign"
        variant="destructive"
        loading={unassignMutation.isPending}
        onConfirm={async () => {
          if (!unassignTarget) return
          await unassignMutation.mutateAsync(unassignTarget.userId)
          setUnassignTarget(null)
        }}
      />
    </div>
  )
}
