import { Link, useRouterState } from "@tanstack/react-router"
import { useTranslation } from "react-i18next"
import {
  BarChart3,
  BookOpen,
  CalendarDays,
  ExternalLink,
  LayoutDashboard,
  LogOut,
  Menu,
  PanelLeftClose,
  PanelLeftOpen,
  Settings,
  ShieldCheck,
  User,
  UserCheck,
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

const ADMIN_NAV = [
  { to: "/admin", label: "Dashboard", icon: LayoutDashboard, exact: true },
  { to: "/admin/organizers", label: "Organizers", icon: UserCheck },
  { to: "/admin/users", label: "Users", icon: Users },
  { to: "/admin/events", label: "Events", icon: CalendarDays },
  { to: "/admin/sales", label: "Sales", icon: BarChart3 },
  { to: "/admin/payouts", label: "Payouts", icon: Wallet },
  { to: "/admin/finance", label: "Financial Reports", icon: BookOpen },
  { to: "/admin/settings", label: "Platform Settings", icon: Settings },
  { to: "/admin/my-account", label: "My Account", icon: User },
]

export function AdminLayout({ children }: { children: ReactNode }) {
  const { t } = useTranslation()
  const { user, logout } = useAuth()
  const [mobileOpen, setMobileOpen] = useState(false)
  const [collapsed, setCollapsed] = useState(() => {
    try {
      return localStorage.getItem("tf_admin_sidebar_collapsed") === "true"
    } catch {
      return false
    }
  })
  const pathname = useRouterState({ select: (s) => s.location.pathname })

  const toggleCollapsed = () => {
    setCollapsed((prev) => {
      const next = !prev
      try {
        localStorage.setItem("tf_admin_sidebar_collapsed", String(next))
      } catch {
        // ignore storage errors
      }
      return next
    })
  }

  const renderSidebarContent = (isCollapsed: boolean) => (
    <div
      className={`flex h-full flex-col justify-between text-zinc-100 ${
        isCollapsed ? "p-2.5" : "p-4"
      }`}
    >
      <div className="space-y-6">
        <Link
          to="/admin"
          title={`${appConfig.name} Admin Console`}
          className={`flex items-center font-bold ${
            isCollapsed ? "justify-center px-0" : "gap-2.5 px-2"
          }`}
        >
          <span className="grid h-9 w-9 shrink-0 place-items-center rounded-xl bg-primary text-primary-foreground shadow">
            <ShieldCheck className="h-5 w-5" />
          </span>
          {!isCollapsed ? (
            <div>
              <p className="font-display text-base leading-none tracking-tight text-white">
                {appConfig.name}
              </p>
              <p className="mt-1 text-[10px] font-bold uppercase tracking-widest text-primary">
                Admin Console
              </p>
            </div>
          ) : null}
        </Link>

        {user ? (
          isCollapsed ? (
            <div
              title={`${user.name} (${user.email}) · Administrator`}
              className="mx-auto grid h-9 w-9 place-items-center rounded-full border border-white/15 bg-white/[0.06] text-xs font-bold text-white"
            >
              {user.name.slice(0, 1).toUpperCase()}
            </div>
          ) : (
            <div className="rounded-2xl border border-white/10 bg-white/[0.04] p-3.5">
              <p className="truncate text-sm font-semibold text-white">
                {user.name}
              </p>
              <p className="truncate text-xs text-zinc-400">{user.email}</p>
              <div className="mt-3 flex items-center justify-between border-t border-white/10 pt-2.5 text-xs">
                <span className="text-zinc-400">{t("dashboard.role")}</span>
                <Badge className="rounded-full bg-primary px-2.5 py-0.5 text-[11px] font-bold text-primary-foreground">
                  Administrator
                </Badge>
              </div>
            </div>
          )
        ) : null}

        <nav className="space-y-1">
          {ADMIN_NAV.map((item) => {
            const active = item.exact
              ? pathname === item.to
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
                    : "text-zinc-300 hover:bg-white/[0.06] hover:text-white"
                }`}
              >
                <item.icon className="h-4 w-4 shrink-0" />
                {!isCollapsed ? <span>{item.label}</span> : null}
              </Link>
            )
          })}
        </nav>
      </div>

      <div className="space-y-2 border-t border-white/10 pt-4">
        <Link
          to="/"
          title="Public Storefront"
          className={`flex items-center rounded-xl py-2 text-sm text-zinc-400 transition-colors hover:bg-white/[0.06] hover:text-white ${
            isCollapsed ? "justify-center px-2" : "justify-between px-3"
          }`}
        >
          {!isCollapsed ? <span>Public Storefront</span> : null}
          <ExternalLink className="h-3.5 w-3.5 shrink-0" />
        </Link>
        <Button
          variant="ghost"
          title={t("nav.logout")}
          className={`w-full rounded-xl text-zinc-300 hover:bg-white/[0.06] hover:text-red-400 ${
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
      {/* Dedicated Dark Admin Sidebar */}
      <aside
        className={`hidden shrink-0 border-r border-white/10 bg-[#0D1017] transition-[width] duration-200 lg:block ${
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
          <aside className="relative z-10 w-72 bg-[#0D1017] shadow-2xl">
            <div className="flex justify-end p-2">
              <Button
                variant="ghost"
                size="icon"
                className="text-white"
                onClick={() => setMobileOpen(false)}
                aria-label="Close admin sidebar"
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
              aria-label="Open admin menu"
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
              <Badge className="rounded-full border border-primary/30 bg-primary/15 text-primary">
                Admin
              </Badge>
              <span className="font-display text-sm font-semibold sm:text-base">
                Platform Administration
              </span>
            </div>
          </div>

          <div className="flex items-center gap-1.5">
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
}
