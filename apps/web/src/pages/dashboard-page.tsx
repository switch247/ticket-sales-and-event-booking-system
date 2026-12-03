import { Link } from "@tanstack/react-router"
import { useTranslation } from "react-i18next"
import {
  BadgeCheck,
  CalendarDays,
  Clock3,
  LogOut,
  ShieldCheck,
  XCircle,
} from "lucide-react"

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

const statusVariant = {
  approved: "default",
  pending: "secondary",
  rejected: "destructive",
  suspended: "destructive",
} as const

export function DashboardPage() {
  const { t } = useTranslation()
  const { user, organizer, logout } = useAuth()

  if (!user) return null

  return (
    <div className="container space-y-8 py-10">
      <div className="flex flex-col justify-between gap-4 sm:flex-row sm:items-center">
        <div>
          <p className="text-sm text-muted-foreground">{t("dashboard.eyebrow")}</p>
          <h1 className="text-3xl font-bold tracking-tight">
            {t("dashboard.greeting", { name: user.name })}
          </h1>
        </div>
        <Button variant="outline" onClick={() => void logout()}>
          <LogOut className="h-4 w-4" />
          {t("nav.logout")}
        </Button>
      </div>

      <div className="grid gap-5 md:grid-cols-3">
        <Card>
          <CardHeader>
            <CardDescription>{t("dashboard.account")}</CardDescription>
            <CardTitle className="text-lg">{user.email}</CardTitle>
          </CardHeader>
          <CardContent className="space-y-2 text-sm">
            <p className="flex items-center gap-2">
              <ShieldCheck className="h-4 w-4 text-muted-foreground" />
              {t("dashboard.role")}:{" "}
              <Badge variant="outline">{user.role}</Badge>
            </p>
            <p className="flex items-center gap-2">
              <BadgeCheck className="h-4 w-4 text-muted-foreground" />
              {t("dashboard.status")}:{" "}
              <Badge variant="outline">{user.status}</Badge>
            </p>
          </CardContent>
        </Card>

        {user.role === "organizer" ? (
          <Card>
            <CardHeader>
              <CardDescription>{t("dashboard.organizerProfile")}</CardDescription>
              <CardTitle className="text-lg">
                {organizer?.business_name ?? user.name}
              </CardTitle>
            </CardHeader>
            <CardContent className="space-y-2 text-sm">
              <p className="flex items-center gap-2">
                {organizer?.approval_status === "approved" ? (
                  <BadgeCheck className="h-4 w-4 text-primary" />
                ) : organizer?.approval_status === "rejected" ? (
                  <XCircle className="h-4 w-4 text-destructive" />
                ) : (
                  <Clock3 className="h-4 w-4 text-muted-foreground" />
                )}
                <Badge
                  variant={
                    statusVariant[organizer?.approval_status ?? "pending"]
                  }
                >
                  {organizer?.approval_status ?? "pending"}
                </Badge>
              </p>
              {organizer?.rejection_reason ? (
                <p className="text-destructive">{organizer.rejection_reason}</p>
              ) : null}
              {organizer?.approval_status === "pending" ? (
                <p className="text-muted-foreground">
                  {t("dashboard.pendingNote")}
                </p>
              ) : null}
            </CardContent>
          </Card>
        ) : null}

        <Card>
          <CardHeader>
            <CardDescription>{t("dashboard.quickLinks")}</CardDescription>
            <CardTitle className="text-lg">{t("dashboard.explore")}</CardTitle>
          </CardHeader>
          <CardContent className="flex flex-wrap gap-2">
            <Button asChild variant="secondary">
              <Link to="/events">
                <CalendarDays className="h-4 w-4" />
                {t("nav.events")}
              </Link>
            </Button>
            {user.role === "admin" ? (
              <Button asChild>
                <Link to="/admin/organizers">
                  <ShieldCheck className="h-4 w-4" />
                  {t("admin.approvals")}
                </Link>
              </Button>
            ) : null}
          </CardContent>
        </Card>
      </div>
    </div>
  )
}
