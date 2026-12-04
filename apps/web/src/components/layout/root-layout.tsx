import { Link, Outlet } from "@tanstack/react-router"
import { Ticket } from "lucide-react"
import type { ReactNode } from "react"

import { SiteHeader } from "@/components/layout/site-header"
import { appConfig } from "@/config/app"

export function PublicLayout({ children }: { children: ReactNode }) {
  return (
    <div className="flex min-h-screen flex-col">
      <SiteHeader />
      <main className="flex-1 px-6">{children}</main>
      <footer className="border-t bg-card/40 py-12">
        <div className="container grid gap-8 sm:grid-cols-2 lg:grid-cols-4">
          <div className="space-y-3">
            <Link to="/" className="flex items-center gap-2.5 font-bold">
              <span className="grid h-8 w-8 place-items-center rounded-lg bg-primary text-primary-foreground">
                <Ticket className="h-4 w-4" />
              </span>
              <span className="font-display text-lg tracking-tight">
                {appConfig.name}
              </span>
            </Link>
            <p className="text-sm text-muted-foreground">
              {appConfig.description} Instant QR ticketing, local payments, and
              seamless gate entry.
            </p>

          </div>

          <div className="space-y-2.5 text-sm">
            <p className="font-semibold text-foreground">Explore</p>
            <ul className="space-y-2 text-muted-foreground">
              <li>
                <Link to="/events" className="hover:text-foreground transition-colors">
                  All Events
                </Link>
              </li>
              <li>
                <Link
                  to="/events"
                  search={{ category: "concert" }}
                  className="hover:text-foreground transition-colors"
                >
                  Concerts &amp; Music
                </Link>
              </li>
              <li>
                <Link
                  to="/events"
                  search={{ category: "conference" }}
                  className="hover:text-foreground transition-colors"
                >
                  Conferences &amp; Tech
                </Link>
              </li>
            </ul>
          </div>

          <div className="space-y-2.5 text-sm">
            <p className="font-semibold text-foreground">Account</p>
            <ul className="space-y-2 text-muted-foreground">
              <li>
                <Link to="/bookings" className="hover:text-foreground transition-colors">
                  My Bookings
                </Link>
              </li>
              <li>
                <Link to="/login" className="hover:text-foreground transition-colors">
                  Sign in
                </Link>
              </li>
              <li>
                <Link to="/register" className="hover:text-foreground transition-colors">
                  Create an account
                </Link>
              </li>
            </ul>
          </div>

          <div className="space-y-2.5 text-sm">
            <p className="font-semibold text-foreground">For Organizers</p>
            <p className="text-muted-foreground">
              Publish events, manage tiers, and track real-time sales.
            </p>
            <Link
              to="/register"
              className="inline-flex items-center rounded-full bg-primary px-4 py-1.5 text-xs font-semibold text-primary-foreground transition-opacity hover:opacity-90"
            >
              Host an Event
            </Link>
          </div>
        </div>

        <div className="container mt-10 flex flex-col items-center justify-between gap-3 border-t pt-6 text-xs text-muted-foreground sm:flex-row">
          <p className="text-xs text-muted-foreground">
            © {new Date().getFullYear()} {appConfig.name}. All rights reserved.
          </p>
          <p>
            {appConfig.locales.length} locales · {appConfig.currency} ·{" "}
            {appConfig.timezone}
          </p>
        </div>

      </footer >
    </div >
  )
}

export function RootLayout() {
  return (
    <PublicLayout>
      <Outlet />
    </PublicLayout>
  )
}
