import {
  Outlet,
  createRootRoute,
  createRoute,
  createRouter,
} from "@tanstack/react-router"

import { useAuth } from "@/app/auth-context"
import { RequireAuth } from "@/components/auth/require-auth"
import { AccountLayout } from "@/components/layout/account-layout"
import { AdminLayout } from "@/components/layout/admin-layout"
import { AppShellLayout } from "@/components/layout/app-shell-layout"
import { PublicLayout } from "@/components/layout/root-layout"
import { AdminDashboardPage } from "@/pages/admin-dashboard-page"
import { AdminOrganizersPage } from "@/pages/admin-organizers-page"
import { AdminOrganizerDetailPage } from "@/pages/admin-organizer-detail-page"
import { AdminEventsPage } from "@/pages/admin-events-page"
import { AdminPayoutsPage } from "@/pages/admin-payouts-page"
import { AdminSettingsPage } from "@/pages/admin-settings-page"
import { AdminUsersPage } from "@/pages/admin-users-page"
import { BookingsPage } from "@/pages/bookings-page"
import { BookingDetailPage } from "@/pages/booking-detail-page"
import { DashboardPage } from "@/pages/dashboard-page"
import { EventCreatePage } from "@/pages/event-create-page"
import { EventDetailPage } from "@/pages/event-detail-page"
import { EventsPage } from "@/pages/events-page"
import { HomePage } from "@/pages/home-page"
import { LoginPage } from "@/pages/login-page"
import { MyAccountPage } from "@/pages/my-account-page"
import { NotFoundPage } from "@/pages/not-found-page"
import { OrganizerEventsPage } from "@/pages/organizer-events-page"
import { OrganizerFinancePage } from "@/pages/organizer-finance-page"
import { POSPage } from "@/pages/pos-page"
import { RegisterPage } from "@/pages/register-page"
import { ScanPage } from "@/pages/scan-page"
import { StaffPage } from "@/pages/staff-page"
import { TicketTypesPage } from "@/pages/ticket-types-page"

function CreateEventRouteComponent() {
  const { user } = useAuth()
  if (user?.role === "organizer") {
    return (
      <AppShellLayout>
        <EventCreatePage />
      </AppShellLayout>
    )
  }
  return (
    <PublicLayout>
      <EventCreatePage />
    </PublicLayout>
  )
}

const rootRoute = createRootRoute({
  component: () => <Outlet />,
  notFoundComponent: () => (
    <PublicLayout>
      <NotFoundPage />
    </PublicLayout>
  ),
})

// 1. Default / Attendee Public Storefront & Account Profile (/my-account)
const homeRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/",
  component: () => (
    <PublicLayout>
      <HomePage />
    </PublicLayout>
  ),
})

const eventsRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/events",
  component: () => (
    <PublicLayout>
      <EventsPage />
    </PublicLayout>
  ),
})

const eventDetailRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/events/$eventId",
  component: () => (
    <PublicLayout>
      <EventDetailPage />
    </PublicLayout>
  ),
})

const eventCreateRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/events/create",
  component: CreateEventRouteComponent,
})

const loginRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/login",
  component: () => (
    <PublicLayout>
      <LoginPage />
    </PublicLayout>
  ),
})

const registerRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/register",
  component: () => (
    <PublicLayout>
      <RegisterPage />
    </PublicLayout>
  ),
})

const myAccountRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/my-account",
  component: () => (
    <RequireAuth role={["attendee", "organizer", "pos", "scanner", "admin"] as const}>
      <AccountLayout>
        <MyAccountPage />
      </AccountLayout>
    </RequireAuth>
  ),
})

const bookingsRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/bookings",
  component: () => (
    <RequireAuth role="attendee">
      <AccountLayout>
        <BookingsPage />
      </AccountLayout>
    </RequireAuth>
  ),
})

const bookingDetailRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/bookings/$bookingId",
  component: () => (
    <RequireAuth role="attendee">
      <AccountLayout>
        <BookingDetailPage />
      </AccountLayout>
    </RequireAuth>
  ),
})

// 2. Organizer & Operations Slug (/organizer/* — includes Organizer Dashboard, POS 2.4, Scanner 2.5)
const organizerDashboardRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/organizer",
  component: () => (
    <RequireAuth role={["organizer", "pos", "scanner"] as const}>
      <AppShellLayout>
        <DashboardPage />
      </AppShellLayout>
    </RequireAuth>
  ),
})

const organizerEventsRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/organizer/events",
  component: () => (
    <RequireAuth role="organizer">
      <AppShellLayout>
        <OrganizerEventsPage />
      </AppShellLayout>
    </RequireAuth>
  ),
})

const organizerCreateEventRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/organizer/events/create",
  component: () => (
    <RequireAuth role="organizer">
      <AppShellLayout>
        <EventCreatePage />
      </AppShellLayout>
    </RequireAuth>
  ),
})

const organizerTicketTypesRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/organizer/events/$eventId/ticket-types",
  component: () => (
    <RequireAuth role="organizer">
      <AppShellLayout>
        <TicketTypesPage />
      </AppShellLayout>
    </RequireAuth>
  ),
})

const organizerFinanceRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/organizer/finance",
  component: () => (
    <RequireAuth role="organizer">
      <AppShellLayout>
        <OrganizerFinancePage />
      </AppShellLayout>
    </RequireAuth>
  ),
})

const organizerStaffRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/organizer/staff",
  component: () => (
    <RequireAuth role="organizer">
      <AppShellLayout>
        <StaffPage />
      </AppShellLayout>
    </RequireAuth>
  ),
})

const organizerPosRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/organizer/pos",
  component: () => (
    <RequireAuth role={["organizer", "pos"] as const}>
      <AppShellLayout>
        <POSPage />
      </AppShellLayout>
    </RequireAuth>
  ),
})

const organizerScanRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/organizer/scan",
  component: () => (
    <RequireAuth role={["scanner", "pos"] as const}>
      <AppShellLayout>
        <ScanPage />
      </AppShellLayout>
    </RequireAuth>
  ),
})

// Backward-compatible aliases for existing links
const dashboardAliasRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/dashboard",
  component: () => (
    <RequireAuth>
      <AppShellLayout>
        <DashboardPage />
      </AppShellLayout>
    </RequireAuth>
  ),
})

const ticketTypesAliasRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/events/$eventId/ticket-types",
  component: () => (
    <RequireAuth role="organizer">
      <AppShellLayout>
        <TicketTypesPage />
      </AppShellLayout>
    </RequireAuth>
  ),
})

const staffAliasRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/staff",
  component: () => (
    <RequireAuth role={["admin", "organizer"] as const}>
      <AppShellLayout>
        <StaffPage />
      </AppShellLayout>
    </RequireAuth>
  ),
})

const posAliasRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/pos",
  component: () => (
    <RequireAuth role={["admin", "organizer", "pos"] as const}>
      <AppShellLayout>
        <POSPage />
      </AppShellLayout>
    </RequireAuth>
  ),
})

const scanAliasRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/scan",
  component: () => (
    <RequireAuth role={["scanner", "pos"] as const}>
      <AppShellLayout>
        <ScanPage />
      </AppShellLayout>
    </RequireAuth>
  ),
})

// 3. Dedicated Admin Console Slug (/admin/*)
const adminDashboardRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/admin",
  component: () => (
    <RequireAuth role="admin">
      <AdminLayout>
        <AdminDashboardPage />
      </AdminLayout>
    </RequireAuth>
  ),
})

const adminOrganizersRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/admin/organizers",
  component: () => (
    <RequireAuth role="admin">
      <AdminLayout>
        <AdminOrganizersPage />
      </AdminLayout>
    </RequireAuth>
  ),
})

const adminOrganizerDetailRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/admin/organizers/$organizerId",
  component: () => (
    <RequireAuth role="admin">
      <AdminLayout>
        <AdminOrganizerDetailPage />
      </AdminLayout>
    </RequireAuth>
  ),
})

const adminUsersRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/admin/users",
  component: () => (
    <RequireAuth role="admin">
      <AdminLayout>
        <AdminUsersPage />
      </AdminLayout>
    </RequireAuth>
  ),
})

const adminEventsRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/admin/events",
  component: () => (
    <RequireAuth role="admin">
      <AdminLayout>
        <AdminEventsPage />
      </AdminLayout>
    </RequireAuth>
  ),
})

const adminPayoutsRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/admin/payouts",
  component: () => (
    <RequireAuth role="admin">
      <AdminLayout>
        <AdminPayoutsPage />
      </AdminLayout>
    </RequireAuth>
  ),
})

const adminSettingsRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/admin/settings",
  component: () => (
    <RequireAuth role="admin">
      <AdminLayout>
        <AdminSettingsPage />
      </AdminLayout>
    </RequireAuth>
  ),
})

const routeTree = rootRoute.addChildren([
  homeRoute,
  eventsRoute,
  eventDetailRoute,
  eventCreateRoute,
  loginRoute,
  registerRoute,
  myAccountRoute,
  bookingsRoute,
  bookingDetailRoute,
  organizerDashboardRoute,
  organizerEventsRoute,
  organizerCreateEventRoute,
  organizerTicketTypesRoute,
  organizerFinanceRoute,
  organizerStaffRoute,
  organizerPosRoute,
  organizerScanRoute,
  dashboardAliasRoute,
  ticketTypesAliasRoute,
  staffAliasRoute,
  posAliasRoute,
  scanAliasRoute,
  adminDashboardRoute,
  adminOrganizersRoute,
  adminOrganizerDetailRoute,
  adminUsersRoute,
  adminEventsRoute,
  adminPayoutsRoute,
  adminSettingsRoute,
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
