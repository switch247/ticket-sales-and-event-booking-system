import { Navigate, useParams } from "@tanstack/react-router"

import { useAuth } from "@/app/auth-context"
import { AppShellLayout } from "@/components/layout/app-shell-layout"
import { PublicLayout } from "@/components/layout/root-layout"
import { EventCreatePage } from "@/pages/event-create-page"

export function CreateEventRouteComponent() {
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

export function DashboardRedirect() {
  const { user } = useAuth()
  if (user?.role === "admin") return <Navigate to="/admin" />
  if (user?.role === "attendee") return <Navigate to="/my-account" />
  return <Navigate to="/organizer" />
}

export function TicketTypesRedirect() {
  const params = useParams({ strict: false }) as { eventId?: string }
  return (
    <Navigate
      to="/organizer/events/$eventId/ticket-types"
      params={{ eventId: params.eventId ?? "" }}
    />
  )
}
