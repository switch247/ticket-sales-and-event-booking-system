import { Link, useRouterState } from "@tanstack/react-router"
import { useTranslation } from "react-i18next"
import {
  ExternalLink,
  LayoutDashboard,
  LogOut,
  Menu,
  Settings,
  ShieldCheck,
  Sliders,
  UserCheck,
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
  { to: "/admin", label: "Admin Dashboard", icon: LayoutDashboard, exact: true },
  { to: "/admin/organizers", label: "Organizer Approvals", icon: UserCheck },
  { to: "/admin/users", label: "Users", icon: Sliders },
  { to: "/admin/events", label: "Events", icon: LayoutDashboard },
  { to: "/admin/payouts", label: "Payouts", icon: Wallet },
  { to: "/admin/settings", label: "Platform Settings", icon: Settings },
]

export function AdminLayout({ children }: { children: ReactNode }) {
  const { t } = useTranslation()
  const { user, logout } = useAuth()
  const [mobileOpen, setMobileOpen] = useState(false)
  const pathname = useRouterState({ select: (s) => s.location.pathname })

  const sidebarContent = (
    <div className="flex h-full flex-col justify-between p-4 text-zinc-100">
      <div className="space-y-6">
        <Link to="/admin" className="flex items-center gap-2.5 px-2 font-bold">
          <span className="grid h-9 w-9 place-items-center rounded-xl bg-primary text-primary-foreground shadow">
            <ShieldCheck className="h-5 w-5" />
          </span>
          <div>
            <p className="font-display text-base leading-none tracking-tight text-white">
              {appConfig.name}
            </p>
            <p className="mt-1 text-[10px] font-bold uppercase tracking-widest text-primary">
              Admin Console
            </p>
          </div>
        </Link>

        {user ? (
          <div className="rounded-2xl border border-white/10 bg-white/[0.04] p-3.5">
            <p className="truncate text-sm font-semibold text-white">
              {user.name}
            </p>
            <p className="truncate text-xs text-zinc-400">{user.email}</p>
            <div className="mt-3 flex items-center justify-between border-t border-white/10 pt-2.5 text-xs">
              <span className="text-zinc-400">Role</span>
              <Badge className="rounded-full bg-primary px-2.5 py-0.5 text-[11px] font-bold text-primary-foreground">
                Administrator
              </Badge>
            </div>
          </div>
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
                onClick={() => setMobileOpen(false)}
                className={`flex items-center gap-3 rounded-xl px-3 py-2.5 text-sm font-medium transition-colors ${
                  active
                    ? "bg-primary text-primary-foreground shadow-sm"
                    : "text-zinc-300 hover:bg-white/[0.06] hover:text-white"
                }`}
              >
                <item.icon className="h-4 w-4 shrink-0" />
                {item.label}
              </Link>
            )
          })}
        </nav>
      </div>

      <div className="space-y-2 border-t border-white/10 pt-4">
        <Link
          to="/"
          className="flex items-center justify-between rounded-xl px-3 py-2 text-sm text-zinc-400 transition-colors hover:bg-white/[0.06] hover:text-white"
        >
          <span>Public Storefront</span>
          <ExternalLink className="h-3.5 w-3.5" />
        </Link>
        <Button
          variant="ghost"
          className="w-full justify-start gap-3 rounded-xl text-zinc-300 hover:bg-white/[0.06] hover:text-red-400"
          onClick={() => void logout()}
        >
          <LogOut className="h-4 w-4" />
          {t("nav.logout")}
        </Button>
      </div>
    </div>
  )

  return (
    <div className="flex min-h-screen bg-background">
      {/* Dedicated Dark Admin Sidebar */}
      <aside className="hidden w-64 shrink-0 border-r border-white/10 bg-[#0D1017] lg:block">
        <div className="sticky top-0 h-screen overflow-y-auto">
          {sidebarContent}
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
            {sidebarContent}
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
            <div className="flex items-center gap-2">
              <Badge className="rounded-full bg-primary/15 text-primary border border-primary/30">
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
