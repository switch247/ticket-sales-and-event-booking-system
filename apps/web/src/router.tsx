import {
  createRootRoute,
  createRoute,
  createRouter,
} from "@tanstack/react-router"

import { RequireAuth } from "@/components/auth/require-auth"
import { RootLayout } from "@/components/layout/root-layout"
import { AdminOrganizersPage } from "@/pages/admin-organizers-page"
import { DashboardPage } from "@/pages/dashboard-page"
import { EventsPage } from "@/pages/events-page"
import { HomePage } from "@/pages/home-page"
import { LoginPage } from "@/pages/login-page"
import { NotFoundPage } from "@/pages/not-found-page"
import { RegisterPage } from "@/pages/register-page"

const rootRoute = createRootRoute({
  component: RootLayout,
  notFoundComponent: NotFoundPage,
})

const homeRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/",
  component: HomePage,
})

const eventsRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/events",
  component: EventsPage,
})

const loginRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/login",
  component: LoginPage,
})

const registerRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/register",
  component: RegisterPage,
})

const dashboardRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/dashboard",
  component: () => (
    <RequireAuth>
      <DashboardPage />
    </RequireAuth>
  ),
})

const adminOrganizersRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/admin/organizers",
  component: () => (
    <RequireAuth role="admin">
      <AdminOrganizersPage />
    </RequireAuth>
  ),
})

const routeTree = rootRoute.addChildren([
  homeRoute,
  eventsRoute,
  loginRoute,
  registerRoute,
  dashboardRoute,
  adminOrganizersRoute,
])

export const router = createRouter({
  routeTree,
  defaultPreload: "intent",
  scrollRestoration: true,
})

declare module "@tanstack/react-router" {
  interface Register {
    router: typeof router
  }
}
