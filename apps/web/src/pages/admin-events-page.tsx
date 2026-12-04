import { useEffect, useState } from "react"
import { Loader2, RefreshCw } from "lucide-react"

import { toast } from "sonner"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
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
import { financeApi } from "@/lib/finance-api"
import { formatDateTime } from "@/lib/format"

const statusVariant: Record<
  string,
  "default" | "destructive" | "outline" | "secondary"
> = {
  draft: "secondary",
  published: "default",
  cancelled: "destructive",
}

async function downloadCSV(url: string, filename: string) {
  const res = await fetch(url)
  if (!res.ok) throw new Error(`CSV export failed (${res.status})`)
  const blob = await res.blob()
  const href = URL.createObjectURL(blob)
  const a = document.createElement("a")
  a.href = href
  a.download = filename
  document.body.appendChild(a)
  a.click()
  document.body.removeChild(a)
  URL.revokeObjectURL(href)
}

export function AdminEventsPage() {
  const [events, setEvents] = useState<Event[]>([])
  const [loading, setLoading] = useState(false)
  const [exporting, setExporting] = useState(false)

  async function load() {
    setLoading(true)
    try {
      const res = await financeApi.listAdminEvents(undefined, 1, 100)
      setEvents(res.data ?? [])
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to load events")
    } finally {
      setLoading(false)
    }
  }

  async function handleExportCSV() {
    setExporting(true)
    try {
      await downloadCSV("/admin/reports/sales.csv", "sales-report.csv")
      toast.success("Sales report exported")
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "CSV export failed")
    } finally {
      setExporting(false)
    }
  }

  useEffect(() => {
    void load()
  }, [])

  if (loading) {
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
        <div>
          <h1 className="text-3xl font-bold tracking-tight">All Events</h1>
          <p className="mt-1 text-muted-foreground">
            View and moderate every event across the platform.
          </p>
        </div>
        <div className="flex items-center gap-2">
          <Button
            onClick={() => void handleExportCSV()}
            disabled={exporting}
          >
            {exporting ? (
              <Loader2 className="mr-2 h-4 w-4 animate-spin" />
            ) : null}
            Export Sales CSV
          </Button>
          <Button onClick={() => void load()}>
            <RefreshCw className="mr-2 h-4 w-4" />
            Refresh
          </Button>
        </div>
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="text-base">Event Directory</CardTitle>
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
                  <TableHead className="w-32">Organizer</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {events.length === 0 ? (
                  <TableRow>
                    <TableCell colSpan={7} className="text-center py-8 text-muted-foreground">
                      No events found.
                    </TableCell>
                  </TableRow>
                ) : (
                  events.map((ev) => (
                    <TableRow key={ev.id}>
                      <TableCell className="font-medium">
                        {ev.title}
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
                      <TableCell className="font-mono text-xs text-muted-foreground truncate">
                        {ev.organizer_id}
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
