import { Link, useNavigate } from "@tanstack/react-router"
import { useTranslation } from "react-i18next"
import {
  ArrowRight,
  BadgeCheck,
  CalendarDays,
  LayoutDashboard,
  PlusCircle,
  ShieldCheck,
  Smartphone,
  TrendingUp,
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
  CardFooter,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import {
  financeApi,
  type OrganizerDashboard,
} from "@/lib/finance-api"
import { formatCurrency, formatDateTime } from "@/lib/format"

export function DashboardPage() {
  const { t } = useTranslation()
  const { user, organizer } = useAuth()
  const navigate = useNavigate()
  const [orgDash, setOrgDash] = useState<OrganizerDashboard | null>(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    if (user?.role === "admin") {
      void navigate({ to: "/admin" })
      return
    }
    if (user?.role === "attendee") {
      void navigate({ to: "/my-account" })
      return
    }
    let active = true
    async function loadRoleStats() {
      if (!user) return
      try {
        if (user.role === "organizer") {
          setLoading(true)
          const data = await financeApi.getOrganizerDashboard()
          if (active) {
            setOrgDash(data)
            setLoading(false)
          }
        } else {
          if (active) setLoading(false)
        }
      } catch {
        if (active) setLoading(false)
      }
    }
    void loadRoleStats()
    return () => {
      active = false
    }
  }, [user, navigate])

  if (!user || user.role === "admin" || user.role === "attendee") return null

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
          <p className="text-sm text-muted-foreground">
            {user.role === "organizer"
              ? t("dashboard.organizerSubtitle")
              : t("dashboard.workspaceSubtitle")}
          </p>
        </div>
        <div className="flex items-center gap-2">
          <Badge
            variant={user.role === "organizer" ? "default" : "outline"}
            className="flex items-center gap-2 rounded-full px-3.5 py-1 text-xs font-semibold capitalize"
          >
            <ShieldCheck className="mr-1.5 h-3.5 w-3.5" />
            {user.role}
          </Badge>
        </div>
      </div>

      {/* KPI Cards */}
      {user.role === "organizer" && orgDash ? (
        <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
          <Card>
            <CardHeader className="pb-2">
              <CardDescription className="flex items-center gap-2">
                <Wallet className="h-4 w-4 text-primary" />
                {t("dashboard.availableBalance")}
              </CardDescription>
              <CardTitle className="text-2xl tabular-nums text-primary">
                {formatCurrency(orgDash.available_minor, orgDash.currency)}
              </CardTitle>
            </CardHeader>
            <CardContent className="flex items-center justify-between py-4 border-t">
              <span className="text-xs text-muted-foreground">
                {t("dashboard.totalBalance")}
              </span>
              <span className="text-xs font-medium tabular-nums">
                {formatCurrency(orgDash.balance_minor, orgDash.currency)}
              </span>
            </CardContent>
          </Card>

          <Card>
            <CardHeader className="pb-2">
              <CardDescription className="flex items-center gap-2">
                <TrendingUp className="h-4 w-4 text-primary" />
                {t("dashboard.lifetimeGross")}
              </CardDescription>
              <CardTitle className="text-2xl tabular-nums text-primary">
                {formatCurrency(orgDash.lifetime_gross_minor, orgDash.currency)}
              </CardTitle>
            </CardHeader>
            <CardContent className="flex items-center justify-between py-4 border-t">
              <span className="text-xs text-muted-foreground">
                {t("dashboard.platformFees")}
              </span>
              <span className="text-xs font-medium tabular-nums text-destructive">
                {formatCurrency(orgDash.lifetime_fees_minor, orgDash.currency)}
              </span>
            </CardContent>
          </Card>

          <Card>
            <CardHeader className="pb-2">
              <CardDescription className="flex items-center gap-2">
                <CalendarDays className="h-4 w-4 text-primary" />
                {t("dashboard.ticketsSold")}
              </CardDescription>
              <CardTitle className="text-2xl font-bold">
                {orgDash.tickets_sold}
              </CardTitle>
            </CardHeader>
            <CardContent className="flex items-center justify-between py-4 border-t">
              <span className="text-xs text-muted-foreground">
                {t("dashboard.online")}
              </span>
              <span className="text-xs font-medium">
                {orgDash.online_bookings_count}
              </span>
              <span className="text-xs text-muted-foreground">
                {t("dashboard.pos")}
              </span>
              <span className="text-xs font-medium">
                {orgDash.pos_bookings_count}
              </span>
            </CardContent>
          </Card>

          <Card>
            <CardHeader className="pb-2">
              <CardDescription className="flex items-center gap-2">
                <Smartphone className="h-4 w-4 text-primary" />
                {t("dashboard.checkedIn")}
              </CardDescription>
              <CardTitle className="text-2xl font-bold">
                {orgDash.tickets_checked_in}
              </CardTitle>
            </CardHeader>
            <CardContent className="flex items-center justify-between py-4 border-t">
              <span className="text-xs text-muted-foreground">
                {t("dashboard.eventsLive")}
              </span>
              <span className="text-xs font-medium">
                {orgDash.events_published} / {orgDash.events_total}
              </span>
            </CardContent>
          </Card>
        </div>
      ) : null}

      {/* Organizer events section */}
      {user.role === "organizer" ? (
        <>
          <div className="flex items-center justify-between">
            <h2 className="text-xl font-bold">{t("dashboard.myEvents")}</h2>
            <Link
              to="/organizer/events/create"
              className="flex items-center gap-1.5 text-sm font-medium text-primary hover:text-primary/80"
            >
              <PlusCircle className="h-4 w-4" />
              {t("dashboard.createEvent")}
            </Link>
          </div>
          <Card>
            <CardContent className="p-0">
              {loading ? (
                <div className="p-8 flex flex-col items-center justify-center text-muted-foreground">
                  <div className="h-4 w-12 animate-pulse rounded-full mb-3 bg-muted" />
                  <p className="text-sm">{t("dashboard.loadingEvents")}</p>
                </div>
              ) : orgDash && orgDash.events.length > 0 ? (
                <div className="divide-y">
                  {orgDash.events.map((ev) => (
                    <div
                      key={ev.event_id}
                      className="flex items-center justify-between gap-4 p-4 hover:bg-muted/50 transition-colors"
                    >
                      <div className="flex-1 min-w-0">
                        <Link
                          to="/events/$eventId"
                          params={{ eventId: ev.event_id }}
                          className="text-foreground hover:text-primary/80"
                        >
                          <p className="font-semibold truncate">{ev.title}</p>
                          <p className="text-xs text-muted-foreground truncate">
                          {formatDateTime(ev.start_at)}
                        </p>
                        </Link>
                        <div className="mt-1 flex flex-wrap gap-2 text-xs">
                          <Badge variant="outline" className="capitalize">
                            {ev.status}
                          </Badge>
                          <span className="text-muted-foreground">
                            {ev.tickets_sold} / {ev.tickets_total}
                            {t("dashboard.tickets")}
                          </span>
                          <span className="text-muted-foreground">
                            {ev.tickets_checked_in} {t("dashboard.checkedInShort")}
                          </span>
                        </div>
                      </div>
                      <div className="text-right">
                        <p className="font-semibold tabular-nums">
                          {formatCurrency(ev.net_minor, orgDash.currency)}
                        </p>
                        <p className="text-xs text-muted-foreground">
                          {t("dashboard.net")}
                        </p>
                      </div>
                    </div>
                  ))}
                </div>
              ) : (
                <div className="p-8 flex flex-col items-center justify-center text-muted-foreground">
                  <LayoutDashboard className="h-8 w-8 mb-3 opacity-50" />
                  <p className="text-sm">{t("dashboard.noEvents")}</p>
                  <Link
                    to="/organizer/events/create"
                    className="mt-4 text-sm font-medium text-primary underline underline-offset-4"
                  >
                    {t("dashboard.createFirstEvent")}
                  </Link>
                </div>
              )}
            </CardContent>
          </Card>
        </>
      ) : null}

      {/* Account card at bottom - links to /my-account */}
      <Card className="border-t-2 border-primary">
        <CardHeader className="flex flex-row items-center justify-between gap-4">
          <div className="flex items-center gap-3">
            <div className="flex h-10 w-10 items-center justify-center rounded-full bg-primary text-primary-foreground text-sm font-bold">
              {user.name.slice(0, 1).toUpperCase()}
            </div>
            <div>
              <p className="font-semibold leading-tight">{user.name}</p>
              <p className="text-xs text-muted-foreground leading-none">
                {user.email}
              </p>
            </div>
          </div>
          <Badge variant="outline" className="capitalize">
            {user.status}
          </Badge>
        </CardHeader>
        <CardContent className="grid gap-2 text-sm py-4">
          <div className="flex items-center gap-2 border-b border-b-muted/40 pb-2">
            <ShieldCheck className="h-4 w-4 text-muted-foreground" />
            <span className="font-medium">{t("dashboard.accountRole")}:</span>
            <span className="ml-auto text-muted-foreground capitalize">
              {user.role}
            </span>
          </div>
          {organizer && (
            <div className="flex items-center gap-2 border-b border-b-muted/40 pb-2">
              <BadgeCheck className="h-4 w-4 text-muted-foreground" />
              <span className="font-medium">
                {t("dashboard.businessName")}
              </span>
              <span className="ml-auto text-muted-foreground">
                {organizer.business_name}
              </span>
            </div>
          )}
          <div className="flex items-center gap-2">
            <BadgeCheck className="h-4 w-4 text-muted-foreground" />
            <span className="font-medium">{t("dashboard.accountStatus")}:</span>
            <Badge variant="outline" className="ml-auto capitalize">
              {user.status}
            </Badge>
          </div>
        </CardContent>
        <CardFooter className="flex items-center justify-between pt-4">
          <Button asChild variant="outline" className="w-full">
            <Link to="/my-account">
              <ArrowRight className="h-4 w-4 mr-2" />
              {t("dashboard.manageAccount")}
            </Link>
          </Button>
        </CardFooter>
      </Card>
    </div>
  )
}
