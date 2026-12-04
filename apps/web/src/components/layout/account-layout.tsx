import { Link, useRouterState } from "@tanstack/react-router"
import { useTranslation } from "react-i18next"
import { ArrowRight as ArrowRightIcon, LogOut, Ticket, User } from "lucide-react"
import type { ReactNode } from "react"

import { useAuth } from "@/app/auth-context"
import { PublicLayout } from "@/components/layout/root-layout"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"

export function AccountLayout({ children }: { children: ReactNode }) {
  const { t } = useTranslation()
  const { user, logout } = useAuth()
  const pathname = useRouterState({ select: (s) => s.location.pathname })

  const ACCOUNT_NAV = [
    { to: "/my-account", label: "Account details", icon: User, exact: true },
    ...(user?.role === "attendee"
      ? [{ to: "/bookings", label: "My tickets", icon: Ticket, exact: false }]
      : []),
  ]

  return (
    <PublicLayout>
      <div className="container py-10">
        <div className="grid gap-8 lg:grid-cols-12">
          {/* Left Account Sidebar */}
          <aside className="lg:col-span-4 xl:col-span-3">
            <div className="sticky top-24 rounded-2xl border bg-card p-5 shadow-sm flex flex-col h-full">
              <nav className="flex-1 space-y-1">
                {ACCOUNT_NAV.map((item) => {
                  const active = item.exact
                    ? pathname === item.to
                    : pathname.startsWith(item.to)
                  return (
                    <Link
                      key={item.to}
                      to={item.to}
                      className={`flex items-center gap-3 rounded-xl px-3.5 py-2.5 text-sm font-medium transition-colors ${
                        active
                          ? "bg-primary/15 text-primary font-semibold"
                          : "text-muted-foreground hover:bg-muted hover:text-foreground"
                      }`}
                    >
                      <item.icon className="h-4 w-4 shrink-0" />
                      {item.label}
                    </Link>
                  )
                })}
              </nav>

              {/* Account Card at bottom - clickable to /my-account */}
              <Link
                to="/my-account"
                className="flex flex-col gap-3 rounded-xl border bg-primary/50 p-4 shadow-sm hover:bg-primary/100 transition-all cursor-pointer group"
              >
                <div className="flex items-center gap-3">
                  <div className="flex h-10 w-10 items-center justify-center rounded-full bg-primary text-primary-foreground text-sm font-bold">
                    {user?.name.slice(0, 1).toUpperCase()}
                  </div>
                  <div className="min-w-0">
                    <p className="truncate font-display text-sm font-bold leading-none">
                      {user?.name}
                    </p>
                    <p className="truncate text-xs text-muted-foreground leading-none">
                      {user?.email}
                    </p>
                    <Badge variant="outline" className="mt-1 rounded-full px-2 py-0 text-[10px] capitalize">
                      {user?.role}
                    </Badge>
                  </div>
                  <div className="ml-auto">
                    <ArrowRightIcon className="h-4 w-4 text-muted-foreground group-hover:text-primary transition-colors" />
                  </div>
                </div>
                <p className="text-[10px] text-muted-foreground leading-none mt-1">
                  {t("nav.manageAccount")}
                </p>
              </Link>

              <div className="mt-5 border-t pt-4">
                <Button
                  variant="ghost"
                  className="w-full justify-start gap-3 rounded-xl text-muted-foreground hover:text-destructive"
                  onClick={() => void logout()}
                >
                  <LogOut className="h-4 w-4" />
                  {t("nav.logout")}
                </Button>
              </div>
            </div>
          </aside>

          {/* Right Content Area */}
          <div className="min-w-0 lg:col-span-8 xl:col-span-9">{children}</div>
        </div>
      </div>
    </PublicLayout>
  )
}
