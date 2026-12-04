import { Link } from "@tanstack/react-router"
import {
  ArrowRight,
  CheckCircle2,
  Settings,
  ShieldAlert,
  Sliders,
  UserCheck,
  Wallet,
} from "lucide-react"
import { useEffect, useState } from "react"

import { useAuth } from "@/app/auth-context"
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
import { financeApi, type AdminDashboard } from "@/lib/finance-api"
import { formatCurrency } from "@/lib/format"

export function AdminDashboardPage() {
  const { user } = useAuth()
  const [stats, setStats] = useState<AdminDashboard | null>(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    let active = true
    async function load() {
      try {
        const data = await financeApi.getAdminDashboard()
        if (active) setStats(data)
      } catch {
        // non-blocking
      } finally {
        if (active) setLoading(false)
      }
    }
    void load()
    return () => {
      active = false
    }
  }, [])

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
            Signed in as {user?.name} ({user?.email})
          </p>
        </div>
        <Badge variant="outline" className="w-fit rounded-full px-3 py-1">
          Role: {user?.role}
        </Badge>
      </div>

      {loading ? (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
          {[1, 2, 3, 4].map((i) => (
            <Skeleton key={i} className="h-32 rounded-2xl" />
          ))}
        </div>
      ) : stats ? (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
          <Card className="rounded-2xl">
            <CardHeader className="pb-2">
              <CardDescription>Gross Sales</CardDescription>
              <CardTitle className="font-display text-2xl">
                {formatCurrency(stats.gross_sales_minor, stats.currency)}
              </CardTitle>
            </CardHeader>
            <CardContent className="text-xs text-muted-foreground">
              {stats.online_bookings_count} online · {stats.pos_bookings_count}{" "}
              POS
            </CardContent>
          </Card>

          <Card className="rounded-2xl">
            <CardHeader className="pb-2">
              <CardDescription>Platform Revenue</CardDescription>
              <CardTitle className="font-display text-2xl text-primary">
                {formatCurrency(stats.platform_revenue_minor, stats.currency)}
              </CardTitle>
            </CardHeader>
            <CardContent className="flex items-center gap-1.5 text-xs text-muted-foreground">
              {stats.ledger_reconciled ? (
                <>
                  <CheckCircle2 className="h-3.5 w-3.5 text-emerald-500" />
                  Ledger reconciled
                </>
              ) : (
                <>
                  <ShieldAlert className="h-3.5 w-3.5 text-destructive" />
                  Attention needed
                </>
              )}
            </CardContent>
          </Card>

          <Card className="rounded-2xl">
            <CardHeader className="pb-2">
              <CardDescription>Pending Payouts</CardDescription>
              <CardTitle className="font-display text-2xl">
                {stats.pending_payouts_count}
              </CardTitle>
            </CardHeader>
            <CardContent className="text-xs text-muted-foreground">
              {formatCurrency(stats.pending_payouts_minor, stats.currency)}{" "}
              queued
            </CardContent>
          </Card>

          <Card className="rounded-2xl">
            <CardHeader className="pb-2">
              <CardDescription>Events &amp; Attendance</CardDescription>
              <CardTitle className="font-display text-2xl">
                {stats.published_events} / {stats.total_events}
              </CardTitle>
            </CardHeader>
            <CardContent className="text-xs text-muted-foreground">
              {stats.pending_organizers} pending organizers ·{" "}
              {stats.tickets_checked_in}/{stats.tickets_issued} checked in
            </CardContent>
          </Card>
        </div>
      ) : null}

      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        {[
          {
            to: "/admin/organizers",
            title: "Organizer Approvals",
            desc: "Review pending organizer applications.",
            icon: UserCheck,
          },
          {
            to: "/admin/payouts",
            title: "Payouts Queue",
            desc: "Approve, process, or reject organizer payouts.",
            icon: Wallet,
          },
          {
            to: "/admin/users",
            title: "Users & Roles",
            desc: "Manage platform accounts, roles, and account status.",
            icon: Sliders,
          },
          {
            to: "/admin/settings",
            title: "Platform Settings",
            desc: "Configure platform fees and payout rules.",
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
              <Button asChild variant="outline" size="sm" className="w-full rounded-full">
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
