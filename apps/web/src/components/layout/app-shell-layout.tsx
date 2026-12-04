import { useQuery } from "@tanstack/react-query"
import { Link, useRouterState } from "@tanstack/react-router"
import { useTranslation } from "react-i18next"
import {
  AlertTriangle,
  CalendarDays,
  CreditCard,
  ExternalLink,
  LayoutDashboard,
  LogOut,
  Menu,
  PanelLeftClose,
  PanelLeftOpen,
  PlusCircle,
  ShieldCheck,
  Smartphone,
  Ticket,
  User,
  Users,
  Wallet,
  X,
} from "lucide-react"
import { useState, type ReactNode } from "react"

import { useAuth } from "@/app/auth-context"
import { LanguageSwitcher } from "@/components/layout/language-switcher"
import { ThemeToggle } from "@/components/layout/theme-toggle"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { appConfig } from "@/config/app"
import type { Role } from "@/lib/auth-api"
import { financeApi } from "@/lib/finance-api"

type NavItem = {
  to: string
  label: string
  icon: typeof LayoutDashboard
  roles: Role[]
}

const ROLE_LABELS: Record<Role, string> = {
  attendee: "Attendee",
  organizer: "Organizer",
  pos: "POS Staff",
  scanner: "Gate Scanner",
  admin: "Administrator",
}

export function AppShellLayout({ children }: { children: ReactNode }) {
  const { t } = useTranslation()
  const { user, organizer, logout } = useAuth()
  const [mobileOpen, setMobileOpen] = useState(false)
  const [collapsed, setCollapsed] = useState(() => {
    try {
      return localStorage.getItem("tf_org_sidebar_collapsed") === "true"
    } catch {
      return false
    }
  })
  const pathname = useRouterState({ select: (s) => s.location.pathname })

  const toggleCollapsed = () => {
    setCollapsed((prev) => {
      const next = !prev
      try {
        localStorage.setItem("tf_org_sidebar_collapsed", String(next))
      } catch {
        // ignore storage errors
      }
      return next
    })
  }

  const publicSettingsQuery = useQuery({
    queryKey: ["public-settings"],
    queryFn: financeApi.getPublicSettings,
    staleTime: 60_000,
  })

  const posCanScan = publicSettingsQuery.data?.pos_can_scan ?? false
  const role = user?.role ?? "organizer"

  const workspaceNav: NavItem[] = [
    {
      to: "/organizer",
      label: t("nav.dashboard", { defaultValue: "Overview" }),
      icon: LayoutDashboard,
      roles: ["organizer", "pos", "scanner"],
    },
    {
      to: "/organizer/events",
      label: t("events.myEvents", { defaultValue: "My Events" }),
      icon: CalendarDays,
      roles: ["organizer"],
    },
    {
      to: "/organizer/events/create",
      label: t("events.createEvent", { defaultValue: "Create Event" }),
      icon: PlusCircle,
      roles: ["organizer"],
    },
    {
      to: "/organizer/staff",
      label: t("events.staffManagement", { defaultValue: "Staff" }),
      icon: Users,
      roles: ["organizer"],
    },
    {
      to: "/organizer/finance",
      label: t("nav.finance", { defaultValue: "Finance & Payouts" }),
      icon: Wallet,
      roles: ["organizer"],
    },
    {
      to: "/organizer/pos",
      label: t("nav.posSales", { defaultValue: "POS Terminal" }),
      icon: CreditCard,
      roles: ["organizer", "pos"],
    },
    {
      to: "/organizer/scan",
      label: t("nav.scan", { defaultValue: "Gate Scanner" }),
      icon: Smartphone,
      roles: posCanScan ? ["pos", "scanner"] : ["scanner"],
    },
    {
      to: "/organizer/my-account",
      label: t("myAccount.title", { defaultValue: "My Account" }),
      icon: User,
      roles: ["organizer", "pos", "scanner"],
    },
  ]

  const navItems = workspaceNav.filter((item) => item.roles.includes(role))

  const renderSidebarContent = (isCollapsed: boolean) => (
    <div
      className={`flex h-full flex-col justify-between ${
        isCollapsed ? "p-2.5" : "p-4"
      }`}
    >
      <div className="space-y-6">
        <Link
          to="/"
          title={`${appConfig.name} · Organizer & Ops`}
          className={`flex items-center font-bold ${
            isCollapsed ? "justify-center px-0" : "gap-2.5 px-2"
          }`}
        >
          <span className="grid h-9 w-9 shrink-0 place-items-center rounded-xl bg-primary text-primary-foreground shadow-sm">
            <Ticket className="h-5 w-5" />
          </span>
          {!isCollapsed ? (
            <div>
              <p className="font-display text-base leading-none tracking-tight">
                {appConfig.name}
              </p>
              <p className="mt-1 text-[11px] font-medium text-muted-foreground">
                Organizer &amp; Ops
              </p>
            </div>
          ) : null}
        </Link>

        {user ? (
          isCollapsed ? (
            <div
              title={`${user.name} (${user.email}) · ${ROLE_LABELS[role]}`}
              className="mx-auto grid h-9 w-9 place-items-center rounded-full bg-primary text-xs font-bold text-primary-foreground"
            >
              {user.name.slice(0, 1).toUpperCase()}
            </div>
          ) : (
            <div className="rounded-2xl border bg-muted/40 p-3.5">
              <div className="flex items-center gap-3">
                <span className="grid h-9 w-9 shrink-0 place-items-center rounded-full bg-primary text-xs font-bold text-primary-foreground">
                  {user.name.slice(0, 1).toUpperCase()}
                </span>
                <div className="min-w-0">
                  <p className="truncate text-sm font-semibold">{user.name}</p>
                  <p className="truncate text-xs text-muted-foreground">
                    {user.email}
                  </p>
                </div>
              </div>
              <div className="mt-3 flex items-center justify-between border-t pt-2.5 text-xs">
                <span className="text-muted-foreground">{t("dashboard.role")}</span>
                <Badge className="rounded-full px-2.5 py-0.5 text-[11px] font-semibold capitalize">
                  <ShieldCheck className="mr-1 h-3 w-3" />
                  {ROLE_LABELS[role]}
                </Badge>
              </div>
            </div>
          )
        ) : null}

        <nav className="space-y-1">
          {navItems.map((item) => {
            const active =
              item.to === "/organizer"
                ? pathname === "/organizer"
                : item.to === "/organizer/events"
                  ? pathname === "/organizer/events" ||
                    (pathname.startsWith("/organizer/events/") &&
                      pathname !== "/organizer/events/create")
                  : pathname.startsWith(item.to)
            return (
              <Link
                key={item.to}
                to={item.to}
                title={item.label}
                onClick={() => setMobileOpen(false)}
                className={`flex items-center rounded-xl py-2.5 text-sm font-medium transition-colors ${
                  isCollapsed ? "justify-center px-2" : "gap-3 px-3"
                } ${
                  active
                    ? "bg-primary text-primary-foreground shadow-sm"
                    : "text-muted-foreground hover:bg-muted hover:text-foreground"
                }`}
              >
                <item.icon className="h-4 w-4 shrink-0" />
                {!isCollapsed ? <span>{item.label}</span> : null}
              </Link>
            )
          })}
        </nav>
      </div>

      <div className="space-y-2 border-t pt-4">
        <Link
          to="/events"
          title={t("events.browse")}
          className={`flex items-center rounded-xl py-2 text-sm text-muted-foreground transition-colors hover:bg-muted hover:text-foreground ${
            isCollapsed ? "justify-center px-2" : "justify-between px-3"
          }`}
        >
          {!isCollapsed ? <span>{t("events.browse")}</span> : null}
          <ExternalLink className="h-3.5 w-3.5 shrink-0" />
        </Link>
        <Button
          variant="ghost"
          title={t("nav.logout")}
          className={`w-full rounded-xl text-muted-foreground hover:text-destructive ${
            isCollapsed ? "justify-center px-2" : "justify-start gap-3"
          }`}
          onClick={() => void logout()}
        >
          <LogOut className="h-4 w-4 shrink-0" />
          {!isCollapsed ? <span>{t("nav.logout")}</span> : null}
        </Button>
      </div>
    </div>
  )

  return (
    <div className="flex min-h-screen bg-background">
      {/* Desktop Sidebar */}
      <aside
        className={`hidden shrink-0 border-r bg-card/50 transition-[width] duration-200 lg:block ${
          collapsed ? "w-[72px]" : "w-64"
        }`}
      >
        <div className="sticky top-0 h-screen overflow-y-auto">
          {renderSidebarContent(collapsed)}
        </div>
      </aside>

      {/* Mobile Drawer */}
      {mobileOpen ? (
        <div className="fixed inset-0 z-50 flex lg:hidden">
          <div
            className="fixed inset-0 bg-black/60 backdrop-blur-sm"
            onClick={() => setMobileOpen(false)}
          />
          <aside className="relative z-10 w-72 bg-card shadow-2xl">
            <div className="flex justify-end p-2">
              <Button
                variant="ghost"
                size="icon"
                onClick={() => setMobileOpen(false)}
                aria-label="Close sidebar"
              >
                <X className="h-5 w-5" />
              </Button>
            </div>
            {renderSidebarContent(false)}
          </aside>
        </div>
      ) : null}

      <div className="flex min-w-0 flex-1 flex-col">
        <header className="sticky top-0 z-30 flex h-16 items-center justify-between border-b bg-background/85 px-4 backdrop-blur-xl sm:px-6">
          <div className="flex items-center gap-3">
            <Button
              variant="ghost"
              size="icon"
              className="lg:hidden"
              onClick={() => setMobileOpen(true)}
              aria-label="Open menu"
            >
              <Menu className="h-5 w-5" />
            </Button>
            <Button
              variant="ghost"
              size="icon"
              className="hidden lg:inline-flex"
              onClick={toggleCollapsed}
              aria-label={collapsed ? "Expand sidebar" : "Collapse sidebar"}
              title={collapsed ? "Expand sidebar" : "Collapse sidebar"}
            >
              {collapsed ? (
                <PanelLeftOpen className="h-5 w-5" />
              ) : (
                <PanelLeftClose className="h-5 w-5" />
              )}
            </Button>
            <div className="flex items-center gap-2">
              <span className="font-display text-sm font-semibold sm:text-base">
                {ROLE_LABELS[role]} Workspace
              </span>
              <Badge
                variant="outline"
                className="hidden rounded-full capitalize sm:inline-flex"
              >
                {role}
              </Badge>
            </div>
          </div>

          <div className="flex items-center gap-1.5">
            <Button
              asChild
              variant="outline"
              size="sm"
              className="hidden rounded-full sm:inline-flex"
            >
              <Link to="/">Public Site</Link>
            </Button>
            <LanguageSwitcher />
            <ThemeToggle />
          </div>
        </header>

        {user?.role === "organizer" &&
        organizer &&
        organizer.approval_status !== "approved" ? (
          <div className="border-b border-amber-500/30 bg-amber-500/10 px-4 py-2.5 text-xs text-amber-700 dark:text-amber-300 sm:px-6">
            <div className="mx-auto flex max-w-6xl items-center gap-2">
              <AlertTriangle className="h-4 w-4 shrink-0" />
              <span>
                Organizer approval status:{" "}
                <strong className="capitalize">{organizer.approval_status}</strong>.{" "}
                {organizer.approval_status === "pending"
                  ? t("dashboard.pendingNote")
                  : organizer.rejection_reason}
              </span>
            </div>
          </div>
        ) : null}

        <main className="flex-1 p-4 sm:p-6 lg:p-8">
          <div className="mx-auto max-w-6xl">{children}</div>
        </main>
      </div>
    </div>
  )
}
