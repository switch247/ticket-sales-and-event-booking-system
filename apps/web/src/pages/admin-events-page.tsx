import { useQuery } from "@tanstack/react-query"
import { Link } from "@tanstack/react-router"
import { ArrowRight } from "lucide-react"
import { useState } from "react"

import { DataTable, type DataColumn } from "@/components/data/data-table"
import { Pagination } from "@/components/data/pagination"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import type { Event } from "@/lib/catalog-api"
import { financeApi } from "@/lib/finance-api"
import { formatDateTime } from "@/lib/format"

export function AdminEventsPage() {
  const [status, setStatus] = useState("")
  const [page, setPage] = useState(1)

  const eventsQuery = useQuery({
    queryKey: ["admin-events", status, page],
    queryFn: () => financeApi.listAdminEvents(status || undefined, page, 20),
  })

  const events = eventsQuery.data?.data ?? []
  const total = eventsQuery.data?.meta?.total ?? 0

  const columns: DataColumn<Event>[] = [
    {
      key: "title",
      header: "Event",
      render: (ev) => (
        <div>
          <p className="font-semibold">{ev.title}</p>
          <p className="text-xs text-muted-foreground">{ev.venue}</p>
        </div>
      ),
    },
    {
      key: "category",
      header: "Category",
      render: (ev) => (
        <Badge variant="outline" className="rounded-full capitalize">
          {ev.category}
        </Badge>
      ),
    },
    {
      key: "start",
      header: "Start Date",
      render: (ev) => (
        <span className="text-xs text-muted-foreground">
          {formatDateTime(ev.start_at)}
        </span>
      ),
    },
    {
      key: "status",
      header: "Status",
      render: (ev) => (
        <Badge
          variant={
            ev.status === "published"
              ? "default"
              : ev.status === "cancelled"
                ? "destructive"
                : "secondary"
          }
          className="rounded-full capitalize"
        >
          {ev.status}
        </Badge>
      ),
    },
    {
      key: "actions",
      header: "",
      className: "text-right",
      render: (ev) => (
        <Button asChild size="sm" variant="outline" className="rounded-full">
          <Link to="/admin/events/$eventId" params={{ eventId: ev.id }}>
            Inspect
            <ArrowRight className="h-3.5 w-3.5" />
          </Link>
        </Button>
      ),
    },
  ]

  return (
    <div className="space-y-6">
      <div>
        <h1 className="font-display text-3xl font-bold tracking-tight">
          All Events
        </h1>
        <p className="mt-1 text-sm text-muted-foreground">
          Browse and moderate every event across the platform.
        </p>
      </div>

      <Card className="rounded-2xl">
        <CardHeader className="flex flex-col justify-between gap-3 sm:flex-row sm:items-center">
          <CardTitle className="font-display text-lg">
            Event Directory ({total})
          </CardTitle>
          <div className="flex flex-wrap gap-1.5">
            {["", "published", "draft", "cancelled"].map((st) => (
              <Button
                key={st || "all"}
                size="sm"
                variant={status === st ? "default" : "outline"}
                className="rounded-full capitalize"
                onClick={() => {
                  setStatus(st)
                  setPage(1)
                }}
              >
                {st || "All"}
              </Button>
            ))}
          </div>
        </CardHeader>
        <CardContent>
          <DataTable
            columns={columns}
            rows={events}
            rowKey={(ev) => ev.id}
            loading={eventsQuery.isLoading}
            emptyTitle="No events found"
          />
          <Pagination
            page={page}
            limit={20}
            total={total}
            onPageChange={setPage}
          />
        </CardContent>
      </Card>
    </div>
  )
}
