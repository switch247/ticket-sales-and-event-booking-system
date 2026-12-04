import { Link } from "@tanstack/react-router"
import {
  ArrowRight,
  BadgeCheck,
  Mail,
  ShieldCheck,
  Ticket as TickerIcon,
  User,
} from "lucide-react"
import { useEffect, useState } from "react"
import { toast } from "sonner"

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
import { PublicLayout } from "@/components/layout/root-layout"
import { formatCurrency, formatDateTime } from "@/lib/format"
import { salesApi, type Booking, type Ticket } from "@/lib/sales-api"

export function MyAccountPage() {
  const { t } = useTranslation()
  const { user } = useAuth()
  const [bookings, setBookings] = useState<Booking[]>([])
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    let active = true
    async function loadBookings() {
      try {
        setLoading(true)
        const result = await salesApi.listBookings()
        if (!active) return
        setBookings(result.items ?? [])
      } catch (err) {
        if (!active) return
        toast.error(err instanceof Error ? err.message : t("common.error"))
      } finally {
        if (active) setLoading(false)
      }
    }
    void loadBookings()
    return () => {
      active = false
    }
  }, [t])

  if (!user) return null

  const memberSince = new Date(user.created_at).toLocaleDateString("en-US", {
    month: "long",
    year: "numeric",
  })

  return (
    <PublicLayout>
      <div className="space-y-6">
        <div>
          <h1 className="font-display text-3xl font-bold tracking-tight">
            {t("myAccount.title")}
          </h1>
          <p className="mt-1 text-sm text-muted-foreground">
            {t("myAccount.subtitle")}
          </p>
        </div>

        {/* Profile Summary */}
        <Card className="rounded-2xl">
          <CardContent className="flex flex-col justify-between gap-4 p-6 sm:flex-row sm:items-center">
            <div className="flex items-center gap-4">
              <span className="grid h-14 w-14 shrink-0 place-items-center rounded-full bg-primary text-lg font-bold text-primary-foreground">
                {user.name.slice(0, 1).toUpperCase()}
              </span>
              <div>
                <h2 className="font-display text-xl font-bold">{user.name}</h2>
                <p className="text-xs text-muted-foreground">
                  {user.email} · Member since {memberSince}
                </p>
              </div>
            </div>
            <div className="flex items-center gap-2">
              <Badge className="rounded-full capitalize">{user.role}</Badge>
              <Badge variant="outline" className="rounded-full capitalize">
                {user.status}
              </Badge>
            </div>
          </CardContent>
        </Card>

        {/* Personal Details */}
        <Card className="rounded-2xl">
          <CardHeader>
            <div className="flex items-center gap-2.5">
              <span className="grid h-9 w-9 place-items-center rounded-xl bg-primary/15 text-primary">
                <User className="h-4 w-4" />
              </span>
              <div>
                <CardTitle className="font-display text-lg">{t("myAccount.personalDetails")}</CardTitle>
                <CardDescription>
                  {t("bookings.personalDetailsDesc")}
                </CardDescription>
              </div>
            </div>
          </CardHeader>
          <CardContent className="divide-y text-sm">
            <div className="flex flex-col justify-between gap-1 py-3 sm:flex-row sm:items-center">
              <span className="text-muted-foreground">{t("myAccount.name")}</span>
              <span className="font-medium">{user.name}</span>
            </div>
            <div className="flex flex-col justify-between gap-1 py-3 sm:flex-row sm:items-center">
              <span className="text-muted-foreground">{t("myAccount.email")}</span>
              <span className="font-medium">{user.email}</span>
            </div>
            <div className="flex flex-col justify-between gap-1 py-3 sm:flex-row sm:items-center">
              <span className="text-muted-foreground">{t("myAccount.accountRole")}</span>
              <span className="font-medium capitalize">{user.role}</span>
            </div>
          </CardContent>
        </Card>

        {/* Security */}
        <Card className="rounded-2xl">
          <CardHeader>
            <div className="flex items-center gap-2.5">
              <span className="grid h-9 w-9 place-items-center rounded-xl bg-primary/15 text-primary">
                <ShieldCheck className="h-4 w-4" />
              </span>
              <div>
                <CardTitle className="font-display text-lg">{t("myAccount.security")}</CardTitle>
                <CardDescription>
                  {t("myAccount.securityDesc")}
                </CardDescription>
              </div>
            </div>
          </CardHeader>
          <CardContent className="divide-y text-sm">
            <div className="flex items-center justify-between py-3">
              <span className="text-muted-foreground">{t("bookings.emailVerification")}</span>
              <Badge
                variant="secondary"
                className="rounded-full bg-emerald-500/15 text-emerald-500"
              >
                <BadgeCheck className="mr-1 h-3.5 w-3.5" />
                Active
              </Badge>
            </div>
            <div className="flex items-center justify-between py-3">
              <span className="text-muted-foreground">{t("myAccount.password")}</span>
              <span className="font-mono text-muted-foreground">••••••••</span>
            </div>
          </CardContent>
        </Card>

        {/* Quick Link to Tickets (attendees only) */}
        {user.role === "attendee" && (
          <Card className="rounded-2xl border-primary/30 bg-primary/5">
            <CardContent className="flex flex-col justify-between gap-4 p-6 sm:flex-row sm:items-center">
              <div className="flex items-center gap-3">
                <Ticket className="h-5 w-5 text-primary" />
                <div>
                  <p className="font-display font-semibold">
                    {t("bookings.yourTickets")}
                  </p>
                  <p className="text-xs text-muted-foreground">
                    {t("bookings.ticketAccessDesc")}
                  </p>
                </div>
              </div>
              <Button asChild className="rounded-full">
                <Link to="/bookings">
                  {t("bookings.myTickets")}
                  <ArrowRight className="h-4 w-4" />
                </Link>
              </Button>
            </CardContent>
          </Card>
        )}

        <p className="flex items-center gap-1.5 text-xs text-muted-foreground">
          <Mail className="h-3.5 w-3.5" />
          {t("bookings.needHelp")}{" "}
          <a
            href={`mailto:${appConfig.supportEmail}`}
            className="underline hover:text-foreground"
          >
            {appConfig.supportEmail}
          </a>
        </p>
      </div>
    </PublicLayout>
  )
}