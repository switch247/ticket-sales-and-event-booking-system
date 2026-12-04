import { Link, useParams } from "@tanstack/react-router"
import { useEffect, useState } from "react"
import { ArrowLeft, RefreshCw } from "lucide-react"

import { toast } from "sonner"
import { Badge } from "@/components/ui/badge"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import type { Event } from "@/lib/catalog-api"
import { catalogApi } from "@/lib/catalog-api"
import { authApi, type OrganizerProfile } from "@/lib/auth-api"
import { formatDateTime } from "@/lib/format"

const statusVariant: Record<
  string,
  "default" | "destructive" | "outline" | "secondary"
> = {
  pending: "secondary",
  approved: "default",
  rejected: "destructive",
  suspended: "destructive",
}

export function AdminOrganizerDetailPage() {
  const { organizerId } = useParams({ strict: false }) as {
    organizerId?: string
  }
  const [profile, setProfile] = useState<OrganizerProfile | null>(null)
  const [events, setEvents] = useState<Event[]>([])
  const [loading, setLoading] = useState(true)

  async function load() {
    if (!organizerId) return
    setLoading(true)
    try {
      const [profRes, evRes] = await Promise.all([
        authApi.getOrganizer(organizerId),
        catalogApi.listOrganizerEvents(organizerId),
      ])
      setProfile(profRes)
      setEvents(evRes.data ?? [])
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to load organizer")
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    void load()
  }, [organizerId])

  if (loading || !profile) {
    return (
      <div className="container py-10">
        <div className="space-y-3">
          {[1, 2, 3].map((i) => (
            <RefreshCw key={i} className="h-5 w-5 animate-spin" />
          ))}
        </div>
      </div>
    )
  }

  return (
    <div className="container space-y-6 py-10">
      <div className="flex flex-col justify-between gap-4 sm:flex-row sm:items-center">
        <Link
          to="/admin/organizers"
          className="flex items-center gap-2 text-sm text-muted-foreground hover:text-foreground"
        >
          <ArrowLeft className="h-4 w-4" /> Organizers
        </Link>
        <div>
          <h1 className="text-3xl font-bold tracking-tight">
            {profile.business_name}
          </h1>
          <p className="mt-1 text-muted-foreground">
            Organizer profile and events
          </p>
        </div>
      </div>

      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <Card>
          <CardHeader className="pb-2">
            <CardDescription>Approval Status</CardDescription>
            <CardTitle className="text-xl">
              <Badge variant={statusVariant[profile.approval_status] ?? "outline"}>
                {profile.approval_status}
              </Badge>
            </CardTitle>
          </CardHeader>
        </Card>
        <Card>
          <CardHeader className="pb-2">
            <CardDescription>Total Events</CardDescription>
            <CardTitle className="text-2xl">{events.length}</CardTitle>
          </CardHeader>
        </Card>
        <Card>
          <CardHeader className="pb-2">
            <CardDescription>Submitted</CardDescription>
            <CardTitle className="text-xl">
              {formatDateTime(profile.created_at)}
            </CardTitle>
          </CardHeader>
        </Card>
      </div>

      <Card>
        <CardHeader>
          <div className="flex items-center gap-2">
            <CardTitle className="text-base">Organizer Events</CardTitle>
          </div>
        </CardHeader>
        <CardContent>
          <div className="overflow-x-auto">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead className="w-48">Title</TableHead>
                  <TableHead className="w-32">Category</TableHead>
                  <TableHead className="w-40">Venue</TableHead>
                  <TableHead className="w-32">Starts</TableHead>
                  <TableHead className="w-32">Status</TableHead>
                  <TableHead className="w-32">Currency</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {events.length === 0 ? (
                  <TableRow>
                    <TableCell colSpan={6} className="text-center py-8 text-muted-foreground">
                      This organizer has no events yet.
                    </TableCell>
                  </TableRow>
                ) : (
                  events.map((ev) => (
                    <TableRow key={ev.id}>
                      <TableCell className="font-medium">
                        <Link to="/events/$eventId" params={{ eventId: ev.id }}>
                          {ev.title}
                        </Link>
                      </TableCell>
                      <TableCell className="text-muted-foreground text-sm capitalize">
                        {ev.category}
                      </TableCell>
                      <TableCell className="text-muted-foreground text-sm truncate max-w-xs">
                        {ev.venue}
                      </TableCell>
                      <TableCell className="font-mono text-xs text-muted-foreground">
                        {formatDateTime(ev.start_at)}
                      </TableCell>
                      <TableCell>
                        <Badge variant={statusVariant[ev.status] ?? "outline"}>
                          {ev.status}
                        </Badge>
                      </TableCell>
                      <TableCell className="font-mono text-xs text-muted-foreground">
                        {ev.currency}
                      </TableCell>
                    </TableRow>
                  ))
                )}
              </TableBody>
            </Table>
          </div>
        </CardContent>
      </Card>
    </div>
  )
}
