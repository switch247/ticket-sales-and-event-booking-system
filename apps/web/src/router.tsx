import {
  createRootRoute,
  createRoute,
  createRouter,
} from "@tanstack/react-router"

import { RequireAuth } from "@/components/auth/require-auth"
import { RootLayout } from "@/components/layout/root-layout"
import { AdminOrganizersPage } from "@/pages/admin-organizers-page"
import { BookingsPage } from "@/pages/bookings-page"
import { BookingDetailPage } from "@/pages/booking-detail-page"
import { DashboardPage } from "@/pages/dashboard-page"
import { EventCreatePage } from "@/pages/event-create-page"
import { EventDetailPage } from "@/pages/event-detail-page"
import { EventsPage } from "@/pages/events-page"
import { HomePage } from "@/pages/home-page"
import { LoginPage } from "@/pages/login-page"
import { NotFoundPage } from "@/pages/not-found-page"
import { POSPage } from "@/pages/pos-page"
import { RegisterPage } from "@/pages/register-page"
import { ScanPage } from "@/pages/scan-page"
import { StaffPage } from "@/pages/staff-page"
import { TicketTypesPage } from "@/pages/ticket-types-page"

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

const eventDetailRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/events/$eventId",
  component: EventDetailPage,
})

const eventCreateRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/events/create",
  component: () => (
    <RequireAuth role="organizer">
      <EventCreatePage />
    </RequireAuth>
  ),
})

const ticketTypesRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/events/$eventId/ticket-types",
  component: () => (
    <RequireAuth role="organizer">
      <TicketTypesPage />
    </RequireAuth>
  ),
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

const staffRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/staff",
  component: () => (
    <RequireAuth role={["admin", "organizer"] as const}>
      <StaffPage />
    </RequireAuth>
  ),
})

const bookingsRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/bookings",
  component: () => (
    <RequireAuth role="attendee">
      <BookingsPage />
    </RequireAuth>
  ),
})

const bookingDetailRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/bookings/$bookingId",
  component: () => (
    <RequireAuth role="attendee">
      <BookingDetailPage />
    </RequireAuth>
  ),
})

const posRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/pos",
  component: () => (
    <RequireAuth role={["admin", "organizer", "pos"] as const}>
      <POSPage />
    </RequireAuth>
  ),
})

const scanRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/scan",
  component: () => (
    <RequireAuth role={["scanner", "pos"] as const}>
      <ScanPage />
    </RequireAuth>
  ),
})

const routeTree = rootRoute.addChildren([
  homeRoute,
  eventsRoute,
  eventDetailRoute,
  eventCreateRoute,
  ticketTypesRoute,
  loginRoute,
  registerRoute,
  dashboardRoute,
  adminOrganizersRoute,
  staffRoute,
  bookingsRoute,
  bookingDetailRoute,
  posRoute,
  scanRoute,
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
