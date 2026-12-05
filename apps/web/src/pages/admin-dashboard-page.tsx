import { useQuery } from "@tanstack/react-query"
import { Link } from "@tanstack/react-router"
import {
  ArrowRight,
  BarChart3,
  BookOpen,
  CalendarDays,
  CheckCircle2,
  Clock3,
  CreditCard,
  DollarSign,
  Settings,
  ShieldAlert,
  Ticket,
  TrendingUp,
  UserCheck,
  Users,
  Wallet,
  XCircle,
} from "lucide-react"
import { useTranslation } from "react-i18next"
import {
  Bar,
  BarChart,
  CartesianGrid,
  Cell,
  Legend,
  Pie,
  PieChart,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts"

import { useAuth } from "@/app/auth-context"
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
import { financeApi } from "@/lib/finance-api"
import { formatCount, formatCurrency } from "@/lib/format"

export function AdminDashboardPage() {
  const { t } = useTranslation()
  const { user } = useAuth()

  const statsQuery = useQuery({
    queryKey: ["admin-dashboard"],
    queryFn: financeApi.getAdminDashboard,
  })

  const stats = statsQuery.data

  return (
    <div className="space-y-8">
      <div className="flex flex-col justify-between gap-4 sm:flex-row sm:items-center">
        <div>
          <p className="text-xs font-bold uppercase tracking-widest text-primary">
            Admin Console
          </p>
          <h1 className="font-display text-3xl font-bold tracking-tight">
            Platform Overview
          </h1>
          <p className="text-sm text-muted-foreground">
            {user?.name} ({user?.email})
          </p>
        </div>
        <Badge variant="outline" className="w-fit rounded-full px-3 py-1">
          {t("dashboard.role")}: {user?.role}
        </Badge>
      </div>

      {statsQuery.isLoading ? (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-5">
          {[1, 2, 3, 4, 5].map((i) => (
            <Skeleton key={i} className="h-28 rounded-2xl" />
          ))}
        </div>
      ) : stats ? (
        <>
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-5">
            <StatCard
              label="Total Organizers"
              value={formatCount(stats.total_organizers)}
              hint={`${formatCount(stats.pending_organizers)} pending · ${formatCount(stats.approved_organizers)} approved`}
              icon={Users}
            />
            <StatCard
              label="Total Events"
              value={formatCount(stats.total_events)}
              hint={`${formatCount(stats.published_events)} published`}
              icon={CalendarDays}
            />
            <StatCard
              label="Tickets Sold"
              value={formatCount(stats.tickets_sold)}
              hint={`${formatCount(stats.tickets_checked_in)} checked in`}
              icon={Ticket}
            />
            <StatCard
              label="Online Sales"
              value={formatCount(stats.online_bookings_count)}
              icon={TrendingUp}
            />
            <StatCard
              label="POS Sales"
              value={formatCount(stats.pos_bookings_count)}
              icon={CreditCard}
            />
            <StatCard
              label="Total Ticket Revenue"
              value={formatCurrency(stats.gross_sales_minor, stats.currency)}
              icon={DollarSign}
            />
            <StatCard
              label="Platform Fees"
              value={formatCurrency(stats.platform_revenue_minor, stats.currency)}
              hint={
                stats.ledger_reconciled
                  ? "Ledger reconciled"
                  : "Attention needed"
              }
              icon={stats.ledger_reconciled ? CheckCircle2 : ShieldAlert}
              highlight
            />
            <StatCard
              label="Pending Payouts"
              value={formatCount(stats.pending_payouts_count)}
              hint={formatCurrency(stats.pending_payouts_minor, stats.currency)}
              icon={Clock3}
            />
            <StatCard
              label="Approved Payouts"
              value={formatCount(stats.approved_payouts_count)}
              hint={formatCurrency(
                stats.approved_payouts_total_minor,
                stats.currency,
              )}
              icon={Wallet}
            />
            <StatCard
              label="Rejected Payouts"
              value={formatCount(stats.rejected_payouts_count)}
              icon={XCircle}
            />
          </div>

          {(stats.pending_organizers > 0 || stats.pending_payouts_count > 0) && (
            <Card className="rounded-2xl border-primary/30 bg-primary/5">
              <CardHeader>
                <CardTitle className="font-display text-lg">
                  Needs Attention
                </CardTitle>
                <CardDescription>
                  Pending reviews requiring administrator action.
                </CardDescription>
              </CardHeader>
              <CardContent className="flex flex-wrap gap-3">
                {stats.pending_organizers > 0 ? (
                  <Button asChild size="sm" className="rounded-full">
                    <Link to="/admin/organizers">
                      {stats.pending_organizers} Pending Organizers
                      <ArrowRight className="h-3.5 w-3.5" />
                    </Link>
                  </Button>
                ) : null}
                {stats.pending_payouts_count > 0 ? (
                  <Button asChild size="sm" variant="outline" className="rounded-full">
                    <Link to="/admin/payouts">
                      {stats.pending_payouts_count} Pending Payouts
                      <ArrowRight className="h-3.5 w-3.5" />
                    </Link>
                  </Button>
                ) : null}
              </CardContent>
            </Card>
          )}

          <div className="grid gap-5 lg:grid-cols-2">
            <Card className="rounded-2xl">
              <CardHeader>
                <CardTitle className="font-display text-lg">
                  Platform Funnel & Channel Volume
                </CardTitle>
                <CardDescription>
                  Ticket issuance, sales, check-ins, and booking channels.
                </CardDescription>
              </CardHeader>
              <CardContent className="h-64">
                <ResponsiveContainer width="100%" height="100%">
                  <BarChart
                    data={[
                      { metric: "Issued", count: stats.tickets_issued },
                      { metric: "Sold", count: stats.tickets_sold },
                      { metric: "Checked In", count: stats.tickets_checked_in },
                      { metric: "Online", count: stats.online_bookings_count },
                      { metric: "POS", count: stats.pos_bookings_count },
                    ]}
                  >
                    <CartesianGrid strokeDasharray="3 3" opacity={0.25} />
                    <XAxis dataKey="metric" tick={{ fontSize: 11 }} />
                    <YAxis tick={{ fontSize: 11 }} />
                    <Tooltip />
                    <Bar dataKey="count" fill="#10b981" radius={[4, 4, 0, 0]} />
                  </BarChart>
                </ResponsiveContainer>
              </CardContent>
            </Card>

            <Card className="rounded-2xl">
              <CardHeader>
                <CardTitle className="font-display text-lg">
                  Revenue & Payouts ({stats.currency})
                </CardTitle>
                <CardDescription>
                  Platform fees vs. organizer payable and payout disbursements.
                </CardDescription>
              </CardHeader>
              <CardContent className="h-64">
                <ResponsiveContainer width="100%" height="100%">
                  <PieChart>
                    <Pie
                      data={[
                        {
                          name: "Platform Fees",
                          value: Number(
                            (stats.platform_revenue_minor / 100).toFixed(2),
                          ),
                        },
                        {
                          name: "Organizer Payable",
                          value: Number(
                            (stats.organizer_payable_minor / 100).toFixed(2),
                          ),
                        },
                        {
                          name: "Pending Payouts",
                          value: Number(
                            (stats.pending_payouts_minor / 100).toFixed(2),
                          ),
                        },
                        {
                          name: "Approved Payouts",
                          value: Number(
                            (stats.approved_payouts_total_minor / 100).toFixed(2),
                          ),
                        },
                      ]}
                      dataKey="value"
                      nameKey="name"
                      innerRadius={45}
                      outerRadius={75}
                      paddingAngle={3}
                    >
                      <Cell fill="#10b981" />
                      <Cell fill="#3b82f6" />
                      <Cell fill="#f59e0b" />
                      <Cell fill="#8b5cf6" />
                    </Pie>
                    <Tooltip />
                    <Legend />
                  </PieChart>
                </ResponsiveContainer>
              </CardContent>
            </Card>
          </div>
        </>
      ) : null}

      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        {[
          {
            to: "/admin/organizers",
            title: "Organizer Directory",
            desc: "Review applications and inspect organizer balances.",
            icon: UserCheck,
          },
          {
            to: "/admin/sales",
            title: "Platform Sales",
            desc: "Monitor online & POS sales and export CSV reports.",
            icon: BarChart3,
          },
          {
            to: "/admin/finance",
            title: "Financial Reports",
            desc: "Audit the append-only ledger and reconciliation.",
            icon: BookOpen,
          },
          {
            to: "/admin/settings",
            title: "Platform Settings",
            desc: "Configure fees, refund rules, and POS scan access.",
            icon: Settings,
          },
        ].map((card) => (
          <Card key={card.to} className="rounded-2xl">
            <CardHeader>
              <span className="grid h-10 w-10 place-items-center rounded-xl bg-primary/15 text-primary">
                <card.icon className="h-5 w-5" />
              </span>
              <CardTitle className="font-display pt-2 text-lg">
                {card.title}
              </CardTitle>
              <CardDescription>{card.desc}</CardDescription>
            </CardHeader>
            <CardContent>
              <Button
                asChild
                variant="outline"
                size="sm"
                className="w-full rounded-full"
              >
                <Link to={card.to}>
                  Open
                  <ArrowRight className="h-3.5 w-3.5" />
                </Link>
              </Button>
            </CardContent>
          </Card>
        ))}
      </div>
    </div>
  )
}
