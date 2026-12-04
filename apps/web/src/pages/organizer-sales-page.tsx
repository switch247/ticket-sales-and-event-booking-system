import { useQuery, useQueryClient } from "@tanstack/react-query"
import { QrCode, Receipt, RotateCcw } from "lucide-react"
import { useState } from "react"
import { useTranslation } from "react-i18next"

import { DataTable, type DataColumn } from "@/components/data/data-table"
import { Pagination } from "@/components/data/pagination"
import { RefundBookingModal } from "@/components/finance/refund-booking-modal"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { financeApi } from "@/lib/finance-api"
import { formatCurrency, formatDateTime } from "@/lib/format"
import type { Booking } from "@/lib/sales-api"

export function OrganizerSalesPage() {
  const { t } = useTranslation()
  const queryClient = useQueryClient()

  const [channel, setChannel] = useState("")
  const [status, setStatus] = useState("")
  const [page, setPage] = useState(1)
  const [limit, setLimit] = useState(20)
  const [refundModalOpen, setRefundModalOpen] = useState(false)
  const [prefilledRef, setPrefilledRef] = useState<string | undefined>(undefined)

  const salesQuery = useQuery({
    queryKey: ["organizer-sales", channel, status, page, limit],
    queryFn: () =>
      financeApi.listOrganizerSales({
        channel: channel || undefined,
        status: status || undefined,
        page,
        limit,
      }),
  })

  const rows = salesQuery.data?.data ?? []
  const total = salesQuery.data?.meta?.total ?? rows.length

  function openRefund(ref?: string) {
    setPrefilledRef(ref)
    setRefundModalOpen(true)
  }

  const columns: DataColumn<Booking>[] = [
    {
      key: "reference",
      header: t("sales.reference", { defaultValue: "Reference" }),
      render: (b) => (
        <span className="font-mono text-xs font-semibold">#{b.reference}</span>
      ),
    },
    {
      key: "channel",
      header: t("sales.channel", { defaultValue: "Channel" }),
      render: (b) => (
        <Badge
          variant={b.channel === "pos" ? "secondary" : "outline"}
          className="rounded-full uppercase"
        >
          {b.channel === "pos" ? "Cash (POS)" : "Online"}
        </Badge>
      ),
    },
    {
      key: "customer",
      header: t("sales.customer", { defaultValue: "Customer" }),
      render: (b) => (
        <span className="text-sm">{b.customer_name ?? "Walk-in / Attendee"}</span>
      ),
    },
    {
      key: "total",
      header: t("sales.total", { defaultValue: "Total" }),
      render: (b) => (
        <span className="font-semibold tabular-nums">
          {formatCurrency(b.total_minor, b.currency)}
        </span>
      ),
    },
    {
      key: "status",
      header: t("sales.status", { defaultValue: "Status" }),
      render: (b) => (
        <Badge
          variant={
            b.status === "paid"
              ? "default"
              : b.status === "refunded"
                ? "destructive"
                : "secondary"
          }
          className="rounded-full capitalize"
        >
          {b.status}
        </Badge>
      ),
    },
    {
      key: "attendance",
      header: t("sales.attendance", { defaultValue: "Attendance" }),
      render: (b) => {
        const totalTickets = b.tickets_total ?? 0
        const checkedIn = b.tickets_checked_in ?? 0
        if (totalTickets === 0) {
          return <span className="text-xs text-muted-foreground">—</span>
        }
        const allCheckedIn = checkedIn === totalTickets
        return (
          <Badge
            variant={
              allCheckedIn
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
      key: "created_at",
      header: t("sales.date", { defaultValue: "Date" }),
      render: (b) => (
        <span className="text-xs text-muted-foreground">
          {formatDateTime(b.created_at)}
        </span>
      ),
    },
    {
      key: "actions",
      header: t("common.actions", { defaultValue: "Actions" }),
      render: (b) =>
        b.status === "paid" ? (
          <Button
            size="sm"
            variant="outline"
            onClick={() => openRefund(b.reference)}
          >
            <RotateCcw className="mr-1.5 h-3.5 w-3.5" />
            {t("orgFinance.refund", { defaultValue: "Refund" })}
          </Button>
        ) : (
          <span className="text-xs text-muted-foreground">—</span>
        ),
    },
  ]

  return (
    <div className="container space-y-6 py-10">
      <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h1 className="flex items-center gap-2 text-3xl font-bold tracking-tight">
            <Receipt className="h-7 w-7 text-primary" />
            {t("orgSales.title", { defaultValue: "Sales & Refunds" })}
          </h1>
          <p className="mt-1 text-muted-foreground">
            {t("orgSales.subtitle", {
              defaultValue:
                "Compare online bookings and cash POS sales across your events, and process refunds.",
            })}
          </p>
        </div>

        <Button variant="outline" onClick={() => openRefund()}>
          <QrCode className="mr-2 h-4 w-4" />
          {t("orgFinance.refundBooking", { defaultValue: "Refund Booking" })}
        </Button>
      </div>

      <Card>
        <CardHeader className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <CardTitle className="text-base">
              {t("orgSales.allBookings", { defaultValue: "All Sold Bookings" })}
            </CardTitle>
            <CardDescription>
              {t("orgSales.filterHint", {
                defaultValue: "Filter by sales channel (Online vs Cash POS) or booking status.",
              })}
            </CardDescription>
          </div>
          <div className="flex flex-wrap items-center gap-2">
            {(
              [
                { value: "", label: "All Channels" },
                { value: "online", label: "Online" },
                { value: "pos", label: "Cash (POS)" },
              ] as const
            ).map((opt) => (
              <Button
                key={opt.value || "all"}
                size="sm"
                variant={channel === opt.value ? "default" : "outline"}
                onClick={() => {
                  setChannel(opt.value)
                  setPage(1)
                }}
              >
                {opt.label}
              </Button>
            ))}

            <select
              aria-label="Filter by status"
              value={status}
              onChange={(e) => {
                setStatus(e.target.value)
                setPage(1)
              }}
              className="h-9 rounded-md border border-input bg-background px-3 text-sm"
            >
              <option value="">All Statuses</option>
              <option value="paid">Paid</option>
              <option value="refunded">Refunded</option>
              <option value="pending">Pending</option>
              <option value="cancelled">Cancelled</option>
            </select>
          </div>
        </CardHeader>

        <CardContent className="space-y-4">
          <DataTable
            columns={columns}
            rows={rows}
            rowKey={(b) => b.id}
            loading={salesQuery.isLoading}
            emptyTitle={t("orgSales.empty", {
              defaultValue: "No matching sales found",
            })}
          />
          <Pagination
            page={page}
            limit={limit}
            total={total}
            onPageChange={setPage}
            onLimitChange={(nextLimit) => {
              setLimit(nextLimit)
              setPage(1)
            }}
          />
        </CardContent>
      </Card>

      <RefundBookingModal
        key={prefilledRef ?? "manual"}
        open={refundModalOpen}
        onOpenChange={(open) => {
          setRefundModalOpen(open)
          if (!open) setPrefilledRef(undefined)
        }}
        initialReference={prefilledRef}
        onRefunded={() => {
          void queryClient.invalidateQueries({ queryKey: ["organizer-sales"] })
          void queryClient.invalidateQueries({
            queryKey: ["organizer-finance-summary"],
          })
        }}
      />
    </div>
  )
}
