import {
  Navigate,
  Outlet,
  createRootRoute,
  createRoute,
  createRouter,
} from "@tanstack/react-router"

import { RequireAuth } from "@/components/auth/require-auth"
import { AdminLayout } from "@/components/layout/admin-layout"
import { AppShellLayout } from "@/components/layout/app-shell-layout"
import { PublicLayout } from "@/components/layout/root-layout"
import {
  CreateEventRouteComponent,
  DashboardRedirect,
  TicketTypesRedirect,
} from "@/components/layout/route-helpers"
import { AdminDashboardPage } from "@/pages/admin-dashboard-page"
import { AdminEventDetailPage } from "@/pages/admin-event-detail-page"
import { AdminEventsPage } from "@/pages/admin-events-page"
import { AdminFinancePage } from "@/pages/admin-finance-page"
import { AdminMyAccountPage } from "@/pages/admin-my-account-page"
import { AdminOrganizerDetailPage } from "@/pages/admin-organizer-detail-page"
import { AdminOrganizersPage } from "@/pages/admin-organizers-page"
import { AdminPayoutsPage } from "@/pages/admin-payouts-page"
import { AdminSalesPage } from "@/pages/admin-sales-page"
import { AdminSettingsPage } from "@/pages/admin-settings-page"
import { AdminUsersPage } from "@/pages/admin-users-page"
import { BookingDetailPage } from "@/pages/booking-detail-page"
import { BookingsPage } from "@/pages/bookings-page"
import { DashboardPage } from "@/pages/dashboard-page"
import { EventCreatePage } from "@/pages/event-create-page"
import { EventDetailPage } from "@/pages/event-detail-page"
import { EventsPage } from "@/pages/events-page"
import { HomePage } from "@/pages/home-page"
import { LoginPage } from "@/pages/login-page"
import { MyAccountPage } from "@/pages/my-account-page"
import { NotFoundPage } from "@/pages/not-found-page"
import { OrganizerEventDetailPage } from "@/pages/organizer-event-detail-page"
import { OrganizerEventEditPage } from "@/pages/organizer-event-edit-page"
import { OrganizerEventsPage } from "@/pages/organizer-events-page"
import { OrganizerFinancePage } from "@/pages/organizer-finance-page"
import { OrganizerMyAccountPage } from "@/pages/organizer-my-account-page"
import { OrganizerSalesPage } from "@/pages/organizer-sales-page"
import { POSPage } from "@/pages/pos-page"
import { RegisterPage } from "@/pages/register-page"
import { ScanPage } from "@/pages/scan-page"
import { StaffPage } from "@/pages/staff-page"
import { TicketTypesPage } from "@/pages/ticket-types-page"


const rootRoute = createRootRoute({
  component: () => <Outlet />,
  notFoundComponent: () => (
    <PublicLayout>
      <NotFoundPage />
    </PublicLayout>
  ),
})

// 1. Default / Attendee Public Storefront (PublicLayout, no extra sidebar)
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
    <RequireAuth role="attendee">
      <PublicLayout>
        <MyAccountPage />
      </PublicLayout>
    </RequireAuth>
  ),
})

const bookingsRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/bookings",
  component: () => (
    <RequireAuth role="attendee">
      <PublicLayout>
        <BookingsPage />
      </PublicLayout>
    </RequireAuth>
  ),
})

const bookingDetailRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/bookings/$bookingId",
  component: () => (
    <RequireAuth role="attendee">
      <PublicLayout>
        <BookingDetailPage />
      </PublicLayout>
    </RequireAuth>
  ),
})

// 2. Organizer & Operations Slug (/organizer/* — AppShellLayout)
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

const organizerEventDetailRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/organizer/events/$eventId",
  component: () => (
    <RequireAuth role="organizer">
      <AppShellLayout>
        <OrganizerEventDetailPage />
      </AppShellLayout>
    </RequireAuth>
  ),
})

const organizerEventEditRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/organizer/events/$eventId/edit",
  component: () => (
    <RequireAuth role="organizer">
      <AppShellLayout>
        <OrganizerEventEditPage />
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

const organizerSalesRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/organizer/sales",
  component: () => (
    <RequireAuth role="organizer">
      <AppShellLayout>
        <OrganizerSalesPage />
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
    <RequireAuth role={["organizer", "scanner", "pos"] as const}>
      <AppShellLayout>
        <ScanPage />
      </AppShellLayout>
    </RequireAuth>
  ),
})

const organizerMyAccountRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/organizer/my-account",
  component: () => (
    <RequireAuth role={["organizer", "pos", "scanner"] as const}>
      <AppShellLayout>
        <OrganizerMyAccountPage />
      </AppShellLayout>
    </RequireAuth>
  ),
})

// Redirects for legacy alias paths
const dashboardAliasRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/dashboard",
  component: () => (
    <RequireAuth>
      <DashboardRedirect />
    </RequireAuth>
  ),
})

const ticketTypesAliasRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/events/$eventId/ticket-types",
  component: () => (
    <RequireAuth role="organizer">
      <TicketTypesRedirect />
    </RequireAuth>
  ),
})

const staffAliasRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/staff",
  component: () => <Navigate to="/organizer/staff" />,
})

const posAliasRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/pos",
  component: () => <Navigate to="/organizer/pos" />,
})

const scanAliasRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/scan",
  component: () => <Navigate to="/organizer/scan" />,
})

// 3. Dedicated Admin Console Slug (/admin/* — AdminLayout)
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

const adminEventDetailRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/admin/events/$eventId",
  component: () => (
    <RequireAuth role="admin">
      <AdminLayout>
        <AdminEventDetailPage />
      </AdminLayout>
    </RequireAuth>
  ),
})

const adminSalesRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/admin/sales",
  component: () => (
    <RequireAuth role="admin">
      <AdminLayout>
        <AdminSalesPage />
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

const adminFinanceRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/admin/finance",
  component: () => (
    <RequireAuth role="admin">
      <AdminLayout>
        <AdminFinancePage />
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

const adminMyAccountRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/admin/my-account",
  component: () => (
    <RequireAuth role="admin">
      <AdminLayout>
        <AdminMyAccountPage />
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
  organizerEventDetailRoute,
  organizerEventEditRoute,
  organizerTicketTypesRoute,
  organizerFinanceRoute,
  organizerSalesRoute,
  organizerStaffRoute,
  organizerPosRoute,
  organizerScanRoute,
  organizerMyAccountRoute,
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
  adminEventDetailRoute,
  adminSalesRoute,
  adminPayoutsRoute,
  adminFinanceRoute,
  adminSettingsRoute,
  adminMyAccountRoute,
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
