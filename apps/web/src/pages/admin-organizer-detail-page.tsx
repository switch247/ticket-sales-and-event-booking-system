import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { Link, useParams } from "@tanstack/react-router"
import {
  ArrowLeft,
  CalendarDays,
  CheckCircle2,
  DollarSign,
  ExternalLink,
  Ticket,
  Wallet,
  XCircle,
} from "lucide-react"
import { useState } from "react"
import { useTranslation } from "react-i18next"
import { toast } from "sonner"

import { DataTable, type DataColumn } from "@/components/data/data-table"
import { Pagination } from "@/components/data/pagination"
import { StatCard } from "@/components/data/stat-card"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Skeleton } from "@/components/ui/skeleton"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { authApi } from "@/lib/auth-api"
import { catalogApi, type Event } from "@/lib/catalog-api"
import { financeApi, type PayoutRequest } from "@/lib/finance-api"
import { formatCurrency, formatDateTime } from "@/lib/format"

export function AdminOrganizerDetailPage() {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const params = useParams({ strict: false }) as { organizerId?: string }
  const organizerId = params.organizerId ?? ""
  const [payoutPage, setPayoutPage] = useState(1)

  const profileQuery = useQuery({
    queryKey: ["admin-organizer", organizerId],
    queryFn: () => authApi.getOrganizer(organizerId),
    enabled: Boolean(organizerId),
  })

  const dashQuery = useQuery({
    queryKey: ["admin-organizer-dashboard", organizerId],
    queryFn: () => financeApi.getAdminOrganizerDashboard(organizerId),
    enabled: Boolean(organizerId),
  })

  const eventsQuery = useQuery({
    queryKey: ["admin-organizer-events", organizerId],
    queryFn: () => catalogApi.listOrganizerEvents(organizerId),
    enabled: Boolean(organizerId),
  })

  const payoutsQuery = useQuery({
    queryKey: ["admin-organizer-payouts", organizerId, payoutPage],
    queryFn: () =>
      financeApi.listAdminOrganizerPayouts(organizerId, payoutPage, 15),
    enabled: Boolean(organizerId),
  })

  const approveMutation = useMutation({
    mutationFn: () => authApi.approveOrganizer(organizerId),
    onSuccess: async () => {
      toast.success("Organizer approved")
      await queryClient.invalidateQueries({
        queryKey: ["admin-organizer", organizerId],
      })
      await queryClient.invalidateQueries({ queryKey: ["admin-organizers"] })
    },
    onError: (err) => {
      toast.error(err instanceof Error ? err.message : "Failed to approve")
    },
  })

  const rejectMutation = useMutation({
    mutationFn: (reason: string) => authApi.rejectOrganizer(organizerId, reason),
    onSuccess: async () => {
      toast.success("Organizer rejected")
      await queryClient.invalidateQueries({
        queryKey: ["admin-organizer", organizerId],
      })
      await queryClient.invalidateQueries({ queryKey: ["admin-organizers"] })
    },
    onError: (err) => {
      toast.error(err instanceof Error ? err.message : "Failed to reject")
    },
  })

  if (profileQuery.isLoading) {
    return <Skeleton className="h-64 w-full rounded-2xl" />
  }

  const profile = profileQuery.data
  if (!profile) {
    return (
      <div className="py-12 text-center">
        <p className="font-display text-xl font-semibold">
          Organizer not found
        </p>
        <Button asChild className="mt-4 rounded-full">
          <Link to="/admin/organizers">Back to Organizers</Link>
        </Button>
      </div>
    )
  }

  const dash = dashQuery.data
  const events = eventsQuery.data?.data ?? []
  const payouts = payoutsQuery.data?.data ?? []
  const payoutsTotal = payoutsQuery.data?.meta?.total ?? 0

  const eventColumns: DataColumn<Event>[] = [
    {
      key: "title",
      header: "Event",
      render: (ev) => (
        <div className="flex items-center gap-3">
          {ev.cover_image_url ? (
            <img
              src={ev.cover_image_url}
              alt={ev.title}
              className="h-10 w-14 shrink-0 rounded-lg object-cover border"
            />
          ) : (
            <div className="grid h-10 w-14 shrink-0 place-items-center rounded-lg border bg-muted text-muted-foreground">
              <CalendarDays className="h-4 w-4" />
            </div>
          )}
          <div className="min-w-0">
            <Link
              to="/admin/events/$eventId"
              params={{ eventId: ev.id }}
              className="font-semibold hover:text-primary hover:underline"
            >
              {ev.title}
            </Link>
            <p className="text-[11px] capitalize text-muted-foreground">
              {ev.category} · /{ev.slug}
            </p>
          </div>
        </div>
      ),
    },
    {
      key: "venue",
      header: "Venue",
      render: (ev) => <span className="text-xs">{ev.venue}</span>,
    },
    {
      key: "start",
      header: "Schedule",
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
        <Badge variant="outline" className="rounded-full capitalize">
          {ev.status}
        </Badge>
      ),
    },
    {
      key: "actions",
      header: "Preview",
      className: "text-right",
      render: (ev) => (
        <Button asChild variant="ghost" size="sm" className="rounded-full">
          <Link to="/admin/events/$eventId" params={{ eventId: ev.id }}>
            Inspect
            <ExternalLink className="h-3.5 w-3.5" />
          </Link>
        </Button>
      ),
    },
  ]

  const payoutColumns: DataColumn<PayoutRequest>[] = [
    {
      key: "amount",
      header: "Amount",
      render: (p) => (
        <span className="font-semibold">
          {formatCurrency(p.amount_minor, p.currency)}
        </span>
      ),
    },
    {
      key: "status",
      header: "Status",
      render: (p) => (
        <Badge variant="outline" className="rounded-full capitalize">
          {p.status}
        </Badge>
      ),
    },
    {
      key: "date",
      header: "Requested",
      render: (p) => (
        <span className="text-xs text-muted-foreground">
          {formatDateTime(p.requested_at)}
        </span>
      ),
    },
    {
      key: "notes",
      header: "Admin Notes",
      render: (p) => (
        <span className="text-xs text-muted-foreground">
          {p.admin_notes ?? "—"}
        </span>
      ),
    },
  ]

  return (
    <div className="space-y-6">
      <Link
        to="/admin/organizers"
        className="inline-flex items-center gap-1.5 text-xs font-medium text-muted-foreground hover:text-foreground"
      >
        <ArrowLeft className="h-3.5 w-3.5" />
        {t("admin.backToOrganizers", { defaultValue: "Back to Organizers" })}
      </Link>

      <Card className="rounded-2xl">
        <CardHeader className="flex flex-col justify-between gap-4 sm:flex-row sm:items-center">
          <div>
            <div className="flex items-center gap-2">
              <Badge
                variant={
                  profile.approval_status === "approved"
                    ? "default"
                    : profile.approval_status === "rejected"
                      ? "destructive"
                      : "secondary"
                }
                className="rounded-full capitalize"
              >
                {profile.approval_status}
              </Badge>
              {profile.tax_id ? (
                <span className="text-xs text-muted-foreground">
                  TIN: {profile.tax_id}
                </span>
              ) : null}
            </div>
            <CardTitle className="font-display mt-2 text-2xl">
              {profile.business_name}
            </CardTitle>
            <CardDescription>
              {profile.business_phone ?? "No phone"} · Joined{" "}
              {formatDateTime(profile.created_at)}
            </CardDescription>
          </div>

          {profile.approval_status === "pending" ? (
            <div className="flex gap-2">
              <Button
                size="sm"
                className="rounded-full"
                disabled={approveMutation.isPending}
                onClick={() => approveMutation.mutate()}
              >
                <CheckCircle2 className="h-4 w-4" />
                Approve
              </Button>
              <Button
                size="sm"
                variant="destructive"
                className="rounded-full"
                disabled={rejectMutation.isPending}
                onClick={() => {
                  const reason = window.prompt(
                    "Reason for rejection:",
                    "Incomplete business documents",
                  )
                  if (reason) rejectMutation.mutate(reason)
                }}
              >
                <XCircle className="h-4 w-4" />
                Reject
              </Button>
            </div>
          ) : null}
        </CardHeader>
        {profile.description || profile.rejection_reason ? (
          <CardContent className="space-y-2 pt-0 text-sm text-muted-foreground">
            {profile.description ? <p>{profile.description}</p> : null}
            {profile.rejection_reason ? (
              <p className="text-destructive">
                Rejection reason: {profile.rejection_reason}
              </p>
            ) : null}
          </CardContent>
        ) : null}
      </Card>

      {dash ? (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
          <StatCard
            label="Available Balance"
            value={formatCurrency(dash.available_minor, dash.currency)}
            hint={`Reserved: ${formatCurrency(dash.reserved_minor, dash.currency)}`}
            icon={Wallet}
            highlight
          />
          <StatCard
            label="Lifetime Gross"
            value={formatCurrency(dash.lifetime_gross_minor, dash.currency)}
            hint={`Fees: ${formatCurrency(dash.lifetime_fees_minor, dash.currency)}`}
            icon={DollarSign}
          />
          <StatCard
            label="Tickets Sold"
            value={dash.tickets_sold}
            hint={`${dash.events_published}/${dash.events_total} events live`}
            icon={Ticket}
          />
          <StatCard
            label="Lifetime Payouts"
            value={formatCurrency(dash.lifetime_payouts_minor, dash.currency)}
            hint={`${dash.pending_payouts_count} pending`}
            icon={CalendarDays}
          />
        </div>
      ) : null}

      <Tabs defaultValue="events" className="space-y-4">
        <TabsList>
          <TabsTrigger value="events">Events ({events.length})</TabsTrigger>
          <TabsTrigger value="payouts">
            Payout History ({payoutsTotal})
          </TabsTrigger>
        </TabsList>

        <TabsContent value="events">
          <Card className="rounded-2xl">
            <CardContent className="pt-6">
              {eventsQuery.isError ? (
                <p className="text-sm text-destructive">
                  Failed to load organizer events:{" "}
                  {eventsQuery.error instanceof Error
                    ? eventsQuery.error.message
                    : "Unknown error"}
                </p>
              ) : (
                <DataTable
                  columns={eventColumns}
                  rows={events}
                  rowKey={(ev) => ev.id}
                  loading={eventsQuery.isLoading}
                  emptyTitle="No events created by this organizer"
                />
              )}
            </CardContent>
          </Card>
        </TabsContent>

        <TabsContent value="payouts">
          <Card className="rounded-2xl">
            <CardContent className="pt-6">
              <DataTable
                columns={payoutColumns}
                rows={payouts}
                rowKey={(p) => p.id}
                loading={payoutsQuery.isLoading}
                emptyTitle="No payout requests from this organizer"
              />
              <Pagination
                page={payoutPage}
                limit={15}
                total={payoutsTotal}
                onPageChange={setPayoutPage}
              />
            </CardContent>
          </Card>
        </TabsContent>
      </Tabs>
    </div>
  )
}
