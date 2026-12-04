import { Link, useRouterState } from "@tanstack/react-router"
import { useTranslation } from "react-i18next"
import {
  ChevronLeft,
  ChevronRight,
  CreditCard,
  ExternalLink,
  LayoutDashboard,
  LogOut,
  Menu,
  ShieldCheck,
  Smartphone,
  Ticket,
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

type NavItem = {
  to: string
  label: string
  icon: typeof LayoutDashboard
  roles: Role[]
}

const WORKSPACE_NAV: NavItem[] = [
  {
    to: "/organizer",
    label: "Overview",
    icon: LayoutDashboard,
    roles: ["organizer", "pos", "scanner"],
  },
  {
    to: "/organizer/events",
    label: "My Events",
    icon: LayoutDashboard,
    roles: ["organizer"],
  },
  {
    to: "/organizer/events/create",
    label: "Create Event",
    icon: LayoutDashboard,
    roles: ["attendee", "organizer", "pos", "scanner", "admin"],
  },
  {
    to: "/organizer/finance",
    label: "Finance & Payouts",
    icon: Wallet,
    roles: ["organizer"],
  },
  {
    to: "/organizer/staff",
    label: "Staff",
    icon: Users,
    roles: ["organizer"],
  },
  {
    to: "/organizer/pos",
    label: "POS Terminal",
    icon: CreditCard,
    roles: ["organizer", "pos"],
  },
  {
    to: "/organizer/scan",
    label: "Gate Scanner",
    icon: Smartphone,
    roles: ["pos", "scanner"],
  },
]

const ROLE_LABELS: Record<Role, string> = {
  attendee: "Attendee",
  organizer: "Organizer",
  pos: "POS Staff",
  scanner: "Gate Scanner",
  admin: "Administrator",
}

export function AppShellLayout({ children }: { children: ReactNode }) {
  const { t } = useTranslation()
  const { user, logout } = useAuth()
  const [mobileOpen, setMobileOpen] = useState(false)
  const [collapsed, setCollapsed] = useState(false)
  const pathname = useRouterState({ select: (s) => s.location.pathname })

  const role = user?.role ?? "organizer"
  const navItems = WORKSPACE_NAV.filter((item) => item.roles.includes(role))

  const toggleSidebar = () => setCollapsed(!collapsed)

  return (
    <div className="flex min-h-screen bg-background">
      {/* Desktop Sidebar */}
      <aside
        className={`
          hidden shrink-0 border-r bg-card/50 lg:block transition-all duration-300
          ${collapsed ? "w-16" : "w-64"}
        `}
      >
        <div className="sticky top-0 h-screen overflow-y-auto flex flex-col">
          {/* Logo */}
          <div className="p-4">
            <Link to="/" className="flex items-center gap-2.5 px-2 font-bold">
              <span className="grid h-9 w-9 place-items-center rounded-xl bg-primary text-primary-foreground shadow-sm">
                <Ticket className="h-5 w-5" />
              </span>
              {!collapsed && (
                <div>
                  <p className="font-display text-base leading-none tracking-tight">
                    {appConfig.name}
                  </p>
                  <p className="mt-1 text-[11px] font-medium text-muted-foreground">
                    Organizer &amp; Ops
                  </p>
                </div>
              )}
            </Link>
          </div>

          <nav className="flex-1 space-y-1 mt-4">
            {navItems.map((item) => {
              const active =
                pathname === item.to ||
                (item.to !== "/organizer" && pathname.startsWith(item.to))
              return (
                <Link
                  key={item.to}
                  to={item.to}
                  onClick={() => setMobileOpen(false)}
                  className={`flex items-center gap-3 rounded-sm px-3 py-2.5 text-sm font-medium transition-colors ${
                    active
                      ? "bg-primary text-primary-foreground shadow-sm"
                      : "text-muted-foreground hover:bg-muted hover:text-foreground"
                  }`}
                >
                  <item.icon className={`h-4 w-4 shrink-0 ${collapsed ? "mx-auto" : ""}`} />
                  {!collapsed && item.label}
                </Link>
              )
            })}
          </nav>

          <div className="space-y-2 border-t pt-4 pb-4">
            <Link
              to="/events"
              className="flex items-center justify-between rounded-xl px-3 py-2 text-sm text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
            >
              <span>Browse Events</span>
              <ExternalLink className="h-3.5 w-3.5" />
            </Link>
          </div>

          {/* Account card at bottom - clickable to /my-account */}
          {user && !collapsed && (
            <Link
              to="/my-account"
              className="flex flex-col gap-3 rounded-xl border bg-card/50 p-4 shadow-sm hover:bg-primary/50 hover:border-b-primary/50 transition-all cursor-pointer"
            >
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
                <div className="ml-auto">
                  <ChevronRight className="h-4 w-4 text-muted-foreground group-hover:text-primary transition-colors" />
                </div>
              </div>
              <div className="mt-3 flex items-center justify-between border-t pt-2.5 text-xs">
                <span className="text-muted-foreground">Role</span>
                <Badge className="rounded-full px-2.5 py-0.5 text-[11px] font-semibold capitalize">
                  <ShieldCheck className="mr-1 h-3 w-3" />
                  {ROLE_LABELS[role]}
                </Badge>
              </div>
            </Link>
          )}

          <div className="mt-4">
            <Button
              variant="ghost"
              className="w-full justify-start gap-3 rounded-xl text-muted-foreground hover:text-destructive"
              onClick={() => void logout()}
            >
              <LogOut className="h-4 w-4" />
              {t("nav.logout")}
            </Button>
          </div>

          {/* Sidebar toggle */}
          <div className="p-2">
            <Button
              variant="outline"
              size="icon"
              onClick={toggleSidebar}
              className="w-full"
            >
              {collapsed ? (
                <ChevronRight className="h-4 w-4" />
              ) : (
                <ChevronLeft className="h-4 w-4" />
              )}
            </Button>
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
              {/* Mobile user card */}
              {user && (
                <div className="rounded-2xl border bg-muted/40 p-3.5 mb-4">
                  <div className="flex items-center gap-3">
                    <span className="grid h-9 w-9 shrink-0 place-items-center rounded-full bg-primary text-xs font-bold text-primary-foreground">
                      {user.name.slice(0, 1).toUpperCase()}
                    </span>
                    <div className="min-w-0">
                      <p className="truncate text-sm font-semibold">{user.name}</p>
                      <p className="truncate text-xs text-muted-foreground">
                        {user.email}
                      </p>
                      <Badge
                        variant="outline"
                        className="mt-1 rounded-full px-2 py-0 text-[10px] capitalize"
                      >
                        {ROLE_LABELS[role]}
                      </Badge>
                    </div>
                    <div className="ml-auto">
                      <Link to="/my-account" className="text-muted-foreground hover:text-primary">
                        <ChevronRight className="h-4 w-4" />
                      </Link>
                    </div>
                  </div>
                  <p className="text-[10px] text-muted-foreground leading-none mt-1">
                    {t("nav.manageAccount")}
                  </p>
                </div>
              )}
              <nav className="space-y-1 p-4">
                {navItems.map((item) => {
                  const active =
                    pathname === item.to ||
                    (item.to !== "/organizer" && pathname.startsWith(item.to))
                  return (
                    <Link
                      key={item.to}
                      to={item.to}
                      onClick={() => setMobileOpen(false)}
                      className={`flex items-center gap-3 rounded-xl px-3 py-2.5 text-sm font-medium transition-colors ${active
                        ? "bg-primary text-primary-foreground shadow-sm"
                        : "text-muted-foreground hover:bg-muted hover:text-foreground"
                      }`}
                    >
                      <item.icon className="h-4 w-4 shrink-0" />
                      {item.label}
                    </Link>
                  )
                )}
              </nav>
              <div className="space-y-2 border-t pt-4 pb-4 p-4">
                <Link
                  to="/events"
                  className="flex items-center justify-between rounded-xl px-3 py-2 text-sm text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
                >
                  <span>Browse Events</span>
                  <ExternalLink className="h-3.5 w-3.5" />
                </Link>
                <Button
                  variant="ghost"
                  className="w-full justify-start gap-3 rounded-xl text-muted-foreground hover:text-destructive"
                  onClick={() => void logout()}
                >
                  <LogOut className="h-4 w-4" />
                  {t("nav.logout")}
                </Button>
              </div>
            </aside>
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
                <div className="flex items-center gap-2">
                  <span className="font-display text-sm font-semibold sm:text-base">
                    {ROLE_LABELS[role]} Workspace
                  </span>
                  <Badge variant="outline" className="hidden rounded-full capitalize sm:inline-flex">
                    {role}
                  </Badge>
                </div>
              </div>

              <div className="flex items-center gap-1.5">
                <Button asChild variant="outline" size="sm" className="hidden rounded-full sm:inline-flex">
                  <Link to="/">Public Site</Link>
                </Button>
                <LanguageSwitcher />
                <ThemeToggle />
              </div>
            </header>

            <main className="flex-1 p-4 sm:p-6 lg:p-8">
              <div className="mx-auto max-w-6xl">{children}</div>
            </main>
          </div>
        </div>
      )
    )
  }