import { Outlet } from "@tanstack/react-router"

import { SiteHeader } from "@/components/layout/site-header"
import { appConfig } from "@/config/app"

export function RootLayout() {
  return (
    <div className="flex min-h-screen flex-col">
      <SiteHeader />
      <main className="flex-1">
        <Outlet />
      </main>
      <footer className="border-t py-8">
        <div className="container flex flex-col items-center justify-between gap-3 text-sm text-muted-foreground sm:flex-row">
          <p>
            © {new Date().getFullYear()} {appConfig.name}. All rights reserved.
          </p>
          <p>
            {appConfig.locales.length} locales · {appConfig.currency} ·{" "}
            {appConfig.timezone}
          </p>
        </div>
      </footer>
    </div>
  )
}
