import { useQuery } from "@tanstack/react-query"
import { Link, useNavigate } from "@tanstack/react-router"
import { useTranslation } from "react-i18next"
import {
  AlertTriangle,
  ArrowRight,
  CalendarDays,
  CheckCircle2,
  Clock3,
  CreditCard,
  DollarSign,
  PlusCircle,
  ShieldCheck,
  Smartphone,
  Ticket,
  TrendingUp,
  Users,
  Wallet,
} from "lucide-react"
import { useEffect } from "react"

import { useAuth } from "@/app/auth-context"
import { EmptyState } from "@/components/data/empty-state"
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
import { catalogApi } from "@/lib/catalog-api"
import { financeApi } from "@/lib/finance-api"
import { formatCount, formatCurrency, formatDateTime } from "@/lib/format"
import { salesApi } from "@/lib/sales-api"

export function DashboardPage() {
  const { t } = useTranslation()
  const { user, organizer } = useAuth()
  const navigate = useNavigate()

  useEffect(() => {
    if (user?.role === "admin") {
      void navigate({ to: "/admin" })
    } else if (user?.role === "attendee") {
      void navigate({ to: "/my-account" })
    }
  }, [user, navigate])

  const orgDashQuery = useQuery({
    queryKey: ["organizer-dashboard"],
    queryFn: financeApi.getOrganizerDashboard,
    enabled: user?.role === "organizer",
  })

  const staffEventsQuery = useQuery({
    queryKey: ["staff-my-events"],
    queryFn: catalogApi.listMyStaffEventDetails,
    enabled: user?.role === "pos" || user?.role === "scanner",
  })

  const posSalesQuery = useQuery({
    queryKey: ["pos-my-sales-overview"],
    queryFn: () => salesApi.listPOSSales(undefined, 1, 50),
    enabled: user?.role === "pos",
  })

  if (!user || user.role === "admin" || user.role === "attendee") return null

  const orgDash = orgDashQuery.data
  const staffEvents = staffEventsQuery.data ?? []
  const posSales = posSalesQuery.data?.data ?? []

  return (
    <div className="space-y-8">
      <div className="flex flex-col justify-between gap-4 sm:flex-row sm:items-center">
        <div>
          <p className="text-xs font-bold uppercase tracking-widest text-primary">
            {t("dashboard.eyebrow")}
          </p>
          <h1 className="font-display text-3xl font-bold tracking-tight">
            {t("dashboard.greeting", { name: user.name })}
          </h1>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          {user.role === "organizer" && organizer ? (
            <Badge
              variant={
                organizer.approval_status === "approved"
                  ? "default"
                  : organizer.approval_status === "pending"
                    ? "secondary"
                    : "destructive"
              }
              className="w-fit rounded-full px-3.5 py-1 text-xs font-semibold capitalize"
            >
              {organizer.approval_status === "approved"
                ? "Verified Organizer"
                : `Unverified (${organizer.approval_status})`}
            </Badge>
          ) : null}
          <Badge className="w-fit rounded-full px-3.5 py-1 text-xs font-semibold capitalize">
            <ShieldCheck className="mr-1.5 h-3.5 w-3.5" />
            {t("dashboard.role")}: {user.role}
          </Badge>
        </div>
      </div>

      {user.role === "organizer" &&
      organizer &&
      organizer.approval_status !== "approved" ? (
        <Card className="rounded-2xl border-amber-500/40 bg-amber-500/10">
          <CardContent className="flex flex-col justify-between gap-4 p-5 sm:flex-row sm:items-center">
            <div className="flex items-start gap-3">
              <AlertTriangle className="mt-0.5 h-5 w-5 shrink-0 text-amber-600 dark:text-amber-400" />
              <div className="space-y-1">
                <p className="font-semibold text-foreground">
                  Account verification {organizer.approval_status}
                </p>
                <p className="text-sm text-muted-foreground">
                  {organizer.approval_status === "pending"
                    ? "Your organizer profile is awaiting administrator approval. You cannot create or publish events until verified."
                    : organizer.rejection_reason
                      ? `Reason: ${organizer.rejection_reason}`
                      : "Your organizer profile is currently not approved to create or publish events."}
                </p>
              </div>
            </div>
            <Button asChild variant="outline" className="w-fit rounded-full">
              <Link to="/organizer/my-account">View Business Profile</Link>
            </Button>
          </CardContent>
        </Card>
      ) : null}

      {/* Organizer 10 KPIs (§3.9) + Event Performance */}
      {user.role === "organizer" ? (
        orgDashQuery.isLoading ? (
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-5">
            {[1, 2, 3, 4, 5].map((i) => (
              <Skeleton key={i} className="h-28 rounded-2xl" />
            ))}
          </div>
        ) : orgDash ? (
          <div className="space-y-6">
            <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-5">
              <StatCard
                label="Total Events"
                value={formatCount(orgDash.events_total)}
                hint={`${formatCount(orgDash.events_published)} published`}
                icon={CalendarDays}
              />
              <StatCard
                label="Tickets Sold"
                value={formatCount(orgDash.tickets_sold)}
                hint={`${formatCount(orgDash.tickets_checked_in)} checked in`}
                icon={Ticket}
              />
              <StatCard
                label="Online Sales"
                value={formatCount(orgDash.online_bookings_count)}
                hint="Online bookings"
                icon={TrendingUp}
              />
              <StatCard
                label="POS Sales"
                value={formatCount(orgDash.pos_bookings_count)}
                hint="Cash gate sales"
                icon={CreditCard}
              />
              <StatCard
                label="Available Balance"
                value={formatCurrency(orgDash.available_minor, orgDash.currency)}
                hint={`Reserved: ${formatCurrency(orgDash.reserved_minor, orgDash.currency)}`}
                icon={Wallet}
                highlight
              />
              <StatCard
                label="Gross Ticket Revenue"
                value={formatCurrency(orgDash.lifetime_gross_minor, orgDash.currency)}
                icon={DollarSign}
              />
              <StatCard
                label="Platform Fees"
                value={formatCurrency(orgDash.lifetime_fees_minor, orgDash.currency)}
                icon={DollarSign}
              />
              <StatCard
                label="Net Payable Income"
                value={formatCurrency(orgDash.net_payable_minor, orgDash.currency)}
                icon={CheckCircle2}
              />
              <StatCard
                label="Pending Payouts"
                value={formatCount(orgDash.pending_payouts_count)}
                hint={formatCurrency(orgDash.pending_payouts_minor, orgDash.currency)}
                icon={Clock3}
              />
              <StatCard
                label="Approved Payouts"
                value={formatCount(orgDash.approved_payouts_count)}
                hint={formatCurrency(orgDash.approved_payouts_minor, orgDash.currency)}
                icon={Wallet}
              />
            </div>

            {orgDash.events.length > 0 ? (
              <Card className="rounded-2xl">
                <CardHeader className="flex flex-row items-center justify-between">
                  <div>
                    <CardTitle className="font-display text-lg">
                      Event Performance Breakdown
                    </CardTitle>
                    <CardDescription>
                      Click any event to manage ticket types, staff, sales, and attendance.
                    </CardDescription>
                  </div>
                  <Button asChild size="sm" variant="outline" className="rounded-full">
                    <Link to="/organizer/events">All My Events</Link>
                  </Button>
                </CardHeader>
                <CardContent className="space-y-2 text-sm">
                  {orgDash.events.map((ev) => (
                    <Link
                      key={ev.event_id}
                      to="/organizer/events/$eventId"
                      params={{ eventId: ev.event_id }}
                      className="flex flex-wrap items-center justify-between gap-2 rounded-xl border p-3.5 transition-colors hover:bg-muted/50"
                    >
                      <div>
                        <p className="font-semibold">{ev.title}</p>
                        <p className="text-xs text-muted-foreground">
                          {ev.tickets_sold}/{ev.tickets_total} sold ·{" "}
                          {ev.tickets_checked_in} checked in ·{" "}
                          {ev.online_sales_count} online / {ev.pos_sales_count} POS
                        </p>
                      </div>
                      <div className="text-right">
                        <p className="font-semibold text-primary">
                          Net {formatCurrency(ev.net_minor, orgDash.currency)}
                        </p>
                        <p className="text-xs text-muted-foreground">
                          Gross {formatCurrency(ev.gross_minor, orgDash.currency)}
                        </p>
                      </div>
                    </Link>
                  ))}
                </CardContent>
              </Card>
            ) : null}
          </div>
        ) : null
      ) : null}

      {/* POS & Scanner Role Views: Assigned Events */}
      {user.role === "pos" || user.role === "scanner" ? (
        <div className="space-y-6">
          {user.role === "pos" ? (
            <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
              <StatCard
                label="Assigned Events"
                value={staffEvents.length}
                icon={CalendarDays}
              />
              <StatCard
                label="My POS Sales"
                value={posSales.length}
                icon={CreditCard}
              />
              <StatCard
                label="POS Gross Recorded"
                value={formatCurrency(
                  posSales.reduce((acc, b) => acc + b.total_minor, 0),
                  posSales[0]?.currency ?? "ETB",
                )}
                icon={Wallet}
                highlight
              />
            </div>
          ) : null}

          <Card className="rounded-2xl">
            <CardHeader className="flex flex-row items-center justify-between">
              <div>
                <CardTitle className="font-display text-lg">
                  My Assigned Events
                </CardTitle>
                <CardDescription>
                  You can only operate on events assigned to your account.
                </CardDescription>
              </div>
              <Button asChild size="sm" className="rounded-full">
                <Link
                  to={
                    user.role === "pos"
                      ? "/organizer/pos"
                      : "/organizer/scan"
                  }
                >
                  {user.role === "pos" ? (
                    <>
                      <CreditCard className="h-4 w-4" />
                      Open POS Terminal
                    </>
                  ) : (
                    <>
                      <Smartphone className="h-4 w-4" />
                      Open Gate Scanner
                    </>
                  )}
                </Link>
              </Button>
            </CardHeader>
            <CardContent>
              {staffEventsQuery.isLoading ? (
                <Skeleton className="h-28 w-full rounded-xl" />
              ) : staffEvents.length === 0 ? (
                <EmptyState
                  icon={CalendarDays}
                  title="No assigned events yet"
                  description="Ask your organizer to assign you to an event."
                />
              ) : (
                <div className="grid gap-3 sm:grid-cols-2">
                  {staffEvents.map((ev) => (
                    <div
                      key={ev.id}
                      className="flex items-center justify-between rounded-xl border p-4"
                    >
                      <div className="min-w-0 space-y-1">
                        <p className="truncate font-semibold">{ev.title}</p>
                        <p className="text-xs text-muted-foreground">
                          {ev.venue} · {formatDateTime(ev.start_at)}
                        </p>
                      </div>
                      <Button
                        asChild
                        size="sm"
                        variant="outline"
                        className="ml-3 shrink-0 rounded-full"
                      >
                        <Link
                          to={
                            user.role === "pos"
                              ? "/organizer/pos"
                              : "/organizer/scan"
                          }
                        >
                          Open
                          <ArrowRight className="h-3.5 w-3.5" />
                        </Link>
                      </Button>
                    </div>
                  ))}
                </div>
              )}
            </CardContent>
          </Card>
        </div>
      ) : null}

      {/* Quick Actions & Account Summary */}
      <div className="grid gap-5 md:grid-cols-2">
        {user.role === "organizer" && organizer ? (
          <Card className="rounded-2xl">
            <CardHeader>
              <CardDescription>{t("dashboard.organizerProfile")}</CardDescription>
              <CardTitle className="font-display text-lg">
                {organizer.business_name}
              </CardTitle>
            </CardHeader>
            <CardContent className="flex items-center justify-between text-sm">
              <Badge
                variant={
                  organizer.approval_status === "approved"
                    ? "default"
                    : "secondary"
                }
                className="rounded-full capitalize"
              >
                {organizer.approval_status}
              </Badge>
              <Button asChild size="sm" variant="outline" className="rounded-full">
                <Link to="/organizer/my-account">Manage Profile</Link>
              </Button>
            </CardContent>
          </Card>
        ) : null}

        <Card className="rounded-2xl">
          <CardHeader>
            <CardDescription>{t("dashboard.quickLinks")}</CardDescription>
            <CardTitle className="font-display text-lg">
              {t("dashboard.explore")}
            </CardTitle>
          </CardHeader>
          <CardContent className="flex flex-wrap gap-2">
            {user.role === "organizer" ? (
              <>
                <Button asChild size="sm" className="rounded-full">
                  <Link to="/organizer/events/create">
                    <PlusCircle className="h-4 w-4" />
                    {t("events.createEvent")}
                  </Link>
                </Button>
                <Button asChild size="sm" variant="outline" className="rounded-full">
                  <Link to="/organizer/finance">
                    <Wallet className="h-4 w-4" />
                    {t("nav.finance")}
                  </Link>
                </Button>
                <Button asChild size="sm" variant="outline" className="rounded-full">
                  <Link to="/organizer/staff">
                    <Users className="h-4 w-4" />
                    {t("events.staffManagement")}
                  </Link>
                </Button>
              </>
            ) : null}
            <Button asChild size="sm" variant="outline" className="rounded-full">
              <Link to="/organizer/my-account">My Account</Link>
            </Button>
          </CardContent>
        </Card>
      </div>
    </div>
  )
}
