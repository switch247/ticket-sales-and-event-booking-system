import { Link } from "@tanstack/react-router"
import { useTranslation } from "react-i18next"
import {
  LayoutDashboard,
  LogOut,
  Menu,
  Search,
  ShieldCheck,
  Ticket,
} from "lucide-react"

import { useAuth } from "@/app/auth-context"
import { Button } from "@/components/ui/button"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { LanguageSwitcher } from "@/components/layout/language-switcher"
import { ThemeToggle } from "@/components/layout/theme-toggle"
import { appConfig } from "@/config/app"

export function SiteHeader() {
  const { t } = useTranslation()
  const { user, status, logout } = useAuth()
  const authenticated = status === "authenticated" && user

  return (
    <header className="sticky top-0 z-40 w-full border-b border-border/60 bg-background/80 backdrop-blur-xl">
      <div className="container flex h-16 items-center justify-between gap-4">
        <Link to="/" className="flex items-center gap-2.5 font-bold">
          <span className="grid h-9 w-9 place-items-center rounded-xl bg-primary text-primary-foreground shadow-sm">
            <Ticket className="h-5 w-5" />
          </span>
          <span className="font-display text-lg tracking-tight">{appConfig.name}</span>
        </Link>

        <nav className="hidden items-center gap-1 rounded-full border border-border/70 bg-muted/60 p-1 backdrop-blur-md md:flex dark:bg-white/[0.05]">
          <Button asChild variant="ghost" size="sm" className="rounded-full px-4">
            <Link to="/">{t("nav.home")}</Link>
          </Button>
          <Button asChild variant="ghost" size="sm" className="rounded-full px-4">
            <Link to="/events">{t("nav.events")}</Link>
          </Button>
          <Button asChild variant="ghost" size="sm" className="rounded-full px-4">
            <Link to="/events/create">{t("events.createEvent")}</Link>
          </Button>
        </nav>

        <div className="flex items-center gap-1.5">
          <Button
            asChild
            variant="ghost"
            size="icon"
            className="rounded-full"
            aria-label={t("events.searchPlaceholder")}
          >
            <Link to="/events">
              <Search className="h-4 w-4" />
            </Link>
          </Button>
          <LanguageSwitcher />
          <ThemeToggle />

          {authenticated ? (
            <DropdownMenu>
              <DropdownMenuTrigger asChild>
                <Button variant="outline" size="sm" className="gap-2">
                  <span className="grid h-6 w-6 place-items-center rounded-full bg-primary text-[11px] font-bold text-primary-foreground">
                    {user.name.slice(0, 1).toUpperCase()}
                  </span>
                  <span className="hidden max-w-28 truncate sm:inline">
                    {user.name}
                  </span>
                </Button>
              </DropdownMenuTrigger>
              <DropdownMenuContent align="end" className="w-56">
                <DropdownMenuLabel className="font-normal">
                  <p className="text-sm font-medium">{user.name}</p>
                  <p className="text-xs text-muted-foreground">{user.email}</p>
                  <p className="mt-1 text-xs capitalize text-muted-foreground">
                    {user.role}
                  </p>
                </DropdownMenuLabel>
                <DropdownMenuSeparator />
                {user.role === "attendee" ? (
                  <>
                    <DropdownMenuItem asChild>
                      <Link to="/my-account">
                        <LayoutDashboard className="h-4 w-4" />
                        My Account
                      </Link>
                    </DropdownMenuItem>
                    <DropdownMenuItem asChild>
                      <Link to="/bookings">
                        <Ticket className="h-4 w-4" />
                        My Tickets
                      </Link>
                    </DropdownMenuItem>
                  </>
                ) : (
                  <DropdownMenuItem asChild>
                    <Link to={user.role === "admin" ? "/admin" : "/organizer"}>
                      <LayoutDashboard className="h-4 w-4" />
                      {user.role === "admin" ? "Admin Console" : "Organizer Hub"}
                    </Link>
                  </DropdownMenuItem>
                )}
                {user.role === "admin" ? (
                  <DropdownMenuItem asChild>
                    <Link to="/admin/organizers">
                      <ShieldCheck className="h-4 w-4" />
                      {t("admin.approvals")}
                    </Link>
                  </DropdownMenuItem>
                ) : null}
                <DropdownMenuSeparator />
                <DropdownMenuItem onClick={() => void logout()}>
                  <LogOut className="h-4 w-4" />
                  {t("nav.logout")}
                </DropdownMenuItem>
              </DropdownMenuContent>
            </DropdownMenu>
          ) : (
            <Button asChild size="sm" className="hidden rounded-full px-5 font-semibold shadow-sm sm:inline-flex">
              <Link to="/login">{t("nav.login")}</Link>
            </Button>
          )}

          <DropdownMenu>
            <DropdownMenuTrigger asChild className="md:hidden">
              <Button variant="ghost" size="icon" aria-label="Open menu">
                <Menu className="h-5 w-5" />
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end">
              <DropdownMenuItem asChild>
                <Link to="/">{t("nav.home")}</Link>
              </DropdownMenuItem>
              <DropdownMenuItem asChild>
                <Link to="/events">{t("nav.events")}</Link>
              </DropdownMenuItem>
              <DropdownMenuItem asChild>
                <Link to="/events/create">{t("events.createEvent")}</Link>
              </DropdownMenuItem>
              {authenticated ? (
                <>
                  <DropdownMenuItem asChild>
                    <Link to="/dashboard">{t("nav.dashboard")}</Link>
                  </DropdownMenuItem>
                  {user.role === "admin" ? (
                    <DropdownMenuItem asChild>
                      <Link to="/admin/organizers">{t("admin.approvals")}</Link>
                    </DropdownMenuItem>
                  ) : null}
                  <DropdownMenuItem onClick={() => void logout()}>
                    {t("nav.logout")}
                  </DropdownMenuItem>
                </>
              ) : (
                <>
                  <DropdownMenuItem asChild>
                    <Link to="/login">{t("nav.login")}</Link>
                  </DropdownMenuItem>
                  <DropdownMenuItem asChild>
                    <Link to="/register">{t("nav.register")}</Link>
                  </DropdownMenuItem>
                </>
              )}
            </DropdownMenuContent>
          </DropdownMenu>
        </div>
      </div>
    </header>
  )
}
