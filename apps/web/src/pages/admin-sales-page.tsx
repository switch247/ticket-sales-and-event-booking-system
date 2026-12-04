import { useQuery } from "@tanstack/react-query"
import { Download } from "lucide-react"
import { useState } from "react"
import { useTranslation } from "react-i18next"

import { DataTable, type DataColumn } from "@/components/data/data-table"
import { Pagination } from "@/components/data/pagination"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { financeApi } from "@/lib/finance-api"
import { formatCurrency, formatDateTime } from "@/lib/format"
import type { Booking } from "@/lib/sales-api"

export function AdminSalesPage() {
  const { t } = useTranslation()
  const [channel, setChannel] = useState("")
  const [status, setStatus] = useState("")
  const [page, setPage] = useState(1)
  const [limit, setLimit] = useState(20)

  const salesQuery = useQuery({
    queryKey: ["admin-sales", channel, status, page, limit],
    queryFn: () =>
      financeApi.listAdminSales({
        channel: channel || undefined,
        status: status || undefined,
        page,
        limit,
      }),
  })

  const rows = salesQuery.data?.data ?? []
  const total = salesQuery.data?.meta?.total ?? 0

  const columns: DataColumn<Booking>[] = [
    {
      key: "ref",
      header: "Reference",
      render: (b) => <span className="font-mono text-xs">#{b.reference}</span>,
    },
    {
      key: "channel",
      header: "Channel",
      render: (b) => (
        <Badge variant="outline" className="rounded-full capitalize">
          {b.channel}
        </Badge>
      ),
    },
    {
      key: "status",
      header: "Status",
      render: (b) => (
        <Badge
          variant={b.status === "paid" ? "default" : "secondary"}
          className="rounded-full capitalize"
        >
          {b.status}
        </Badge>
      ),
    },
    {
      key: "fee",
      header: "Platform Fee",
      render: (b) => (
        <span className="text-xs text-muted-foreground">
          {formatCurrency(b.platform_fee_minor, b.currency)}
        </span>
      ),
    },
    {
      key: "total",
      header: "Total",
      render: (b) => (
        <span className="font-semibold">
          {formatCurrency(b.total_minor, b.currency)}
        </span>
      ),
    },
    {
      key: "attendance",
      header: "Attendance",
      render: (b) => {
        const totalTickets = b.tickets_total ?? 0
        const checkedIn = b.tickets_checked_in ?? 0
        if (totalTickets === 0) {
          return <span className="text-xs text-muted-foreground">—</span>
        }
        return (
          <Badge
            variant={
              checkedIn === totalTickets
                ? "default"
                : checkedIn > 0
                  ? "secondary"
                  : "outline"
            }
            className="rounded-full font-mono text-xs"
          >
            {checkedIn} / {totalTickets}
          </Badge>
        )
      },
    },
    {
      key: "date",
      header: "Date",
      render: (b) => (
        <span className="text-xs text-muted-foreground">
          {formatDateTime(b.created_at)}
        </span>
      ),
    },
  ]

  return (
    <div className="space-y-6">
      <div className="flex flex-col justify-between gap-4 sm:flex-row sm:items-center">
        <div>
          <h1 className="font-display text-3xl font-bold tracking-tight">
            {t("adminSales.title", { defaultValue: "Platform Sales" })}
          </h1>
          <p className="mt-1 text-sm text-muted-foreground">
            {t("adminSales.subtitle", {
              defaultValue:
                "Monitor online and point-of-sale ticket transactions across all events.",
            })}
          </p>
        </div>

        <Button asChild variant="outline" className="w-fit rounded-full">
          <a href="/api/v1/admin/reports/sales.csv" download="sales.csv">
            <Download className="h-4 w-4" />
            {t("adminSales.exportCsv", { defaultValue: "Export CSV" })}
          </a>
        </Button>
      </div>

      <Card className="rounded-2xl">
        <CardHeader className="flex flex-col justify-between gap-3 sm:flex-row sm:items-center">
          <CardTitle className="font-display text-lg">
            {t("adminSales.bookings", { defaultValue: "All Bookings" })} ({total})
          </CardTitle>
          <div className="flex flex-wrap gap-2">
            {["", "online", "pos"].map((ch) => (
              <Button
                key={ch || "all-ch"}
                size="sm"
                variant={channel === ch ? "default" : "outline"}
                className="rounded-full capitalize"
                onClick={() => {
                  setChannel(ch)
                  setPage(1)
                }}
              >
                {ch || "All channels"}
              </Button>
            ))}
            {["", "paid", "pending", "refunded", "cancelled"].map((st) => (
              <Button
                key={st || "all-st"}
                size="sm"
                variant={status === st ? "secondary" : "ghost"}
                className="rounded-full capitalize"
                onClick={() => {
                  setStatus(st)
                  setPage(1)
                }}
              >
                {st || "All statuses"}
              </Button>
            ))}
          </div>
        </CardHeader>
        <CardContent>
          <DataTable
            columns={columns}
            rows={rows}
            rowKey={(b) => b.id}
            loading={salesQuery.isLoading}
            emptyTitle="No sales match these filters"
          />
          <Pagination
            page={page}
            limit={limit}
            total={total}
            onPageChange={setPage}
            onLimitChange={setLimit}
          />
        </CardContent>
      </Card>
    </div>
  )
}
