import { CreditCard, Printer, Receipt } from "lucide-react"
import { QRCodeSVG } from "qrcode.react"
import { useRef, useState } from "react"
import { useTranslation } from "react-i18next"

import { Pagination } from "@/components/data/pagination"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { formatCurrency, formatDateTime } from "@/lib/format"
import { printTicketReceipt } from "@/lib/print"
import type { Booking } from "@/lib/sales-api"

type PosHistoryTabProps = {
  eventTitle?: string
  sales: Booking[]
  total: number
  page: number
  limit: number
  onPageChange: (page: number) => void
  onLimitChange: (limit: number) => void
}

export function PosHistoryTab({
  eventTitle,
  sales,
  total,
  page,
  limit,
  onPageChange,
  onLimitChange,
}: PosHistoryTabProps) {
  const { t } = useTranslation()
  const [previewSale, setPreviewSale] = useState<Booking | null>(null)
  const previewQrRef = useRef<HTMLDivElement>(null)

  return (
    <>
      <Card>
        <CardHeader>
          <CardTitle className="text-base">{t("pos.recentSales")}</CardTitle>
          <CardDescription>
            {eventTitle
              ? t("pos.recentSalesForEvent", {
                  title: eventTitle,
                  defaultValue: `Cash gate sales recorded for ${eventTitle}.`,
                })
              : t("pos.recentSalesAll", {
                  defaultValue:
                    "Persisted cash gate sales across your accessible events.",
                })}
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-3">
          {sales.length === 0 ? (
            <div className="flex flex-col items-center justify-center py-10 text-muted-foreground">
              <CreditCard className="mb-2 h-8 w-8 opacity-40" />
              <p className="text-sm">{t("pos.noSalesYet")}</p>
            </div>
          ) : (
            <div className="space-y-2 text-sm">
              {sales.map((sale) => (
                <div
                  key={sale.id}
                  className="flex flex-wrap items-center justify-between gap-2 rounded-lg border p-3"
                >
                  <div>
                    <span className="font-mono font-semibold">
                      #{sale.reference}
                    </span>
                    <span className="ml-2 text-muted-foreground">
                      {sale.customer_name ?? "Walk-in"}
                    </span>
                    <Badge variant="outline" className="ml-2 capitalize">
                      {sale.status}
                    </Badge>
                    {sale.tickets && sale.tickets.length > 0 ? (
                      <span className="ml-2 text-xs text-muted-foreground">
                        ({sale.tickets.length} ticket
                        {sale.tickets.length > 1 ? "s" : ""})
                      </span>
                    ) : null}
                  </div>
                  <div className="flex items-center gap-3">
                    <span className="font-semibold tabular-nums">
                      {formatCurrency(sale.total_minor, sale.currency)}
                    </span>
                    <span className="text-xs text-muted-foreground">
                      {formatDateTime(sale.created_at)}
                    </span>
                    <Button
                      type="button"
                      size="sm"
                      variant="outline"
                      onClick={() => setPreviewSale(sale)}
                    >
                      <Printer className="mr-1.5 h-3.5 w-3.5" />
                      {t("pos.receipt", { defaultValue: "Receipt" })}
                    </Button>
                  </div>
                </div>
              ))}
            </div>
          )}

          <Pagination
            page={page}
            limit={limit}
            total={total}
            onPageChange={onPageChange}
            onLimitChange={onLimitChange}
          />
        </CardContent>
      </Card>

      <Dialog
        open={Boolean(previewSale)}
        onOpenChange={(open) => {
          if (!open) setPreviewSale(null)
        }}
      >
        <DialogContent className="sm:max-w-lg">
          <DialogHeader>
            <DialogTitle className="flex items-center gap-2">
              <Receipt className="h-4 w-4 text-primary" />
              {previewSale
                ? `POS Receipt #${previewSale.reference}`
                : "POS Receipt"}
            </DialogTitle>
            <DialogDescription>
              {previewSale
                ? `${previewSale.customer_name ?? "Walk-in"} · ${formatCurrency(previewSale.total_minor, previewSale.currency)} · ${formatDateTime(previewSale.created_at)}`
                : ""}
            </DialogDescription>
          </DialogHeader>

          {previewSale ? (
            <div
              ref={previewQrRef}
              className="grid max-h-[55vh] gap-3 overflow-y-auto sm:grid-cols-2"
            >
              {(previewSale.tickets ?? []).length === 0 ? (
                <p className="col-span-full py-4 text-center text-sm text-muted-foreground">
                  No tickets attached to this booking.
                </p>
              ) : (
                (previewSale.tickets ?? []).map((tk) => (
                  <div
                    key={tk.id}
                    className="flex flex-col items-center gap-2 rounded-xl border p-3"
                  >
                    <p className="font-mono text-xs font-semibold">
                      {tk.ticket_number}
                    </p>
                    <div className="rounded-lg bg-white p-2">
                      <QRCodeSVG value={tk.qr_token} size={96} />
                    </div>
                    <p className="font-mono text-[11px] text-muted-foreground">
                      {tk.qr_token.slice(0, 14)}…
                    </p>
                  </div>
                ))
              )}
            </div>
          ) : null}

          <DialogFooter>
            <Button
              type="button"
              variant="outline"
              onClick={() => setPreviewSale(null)}
            >
              {t("common.close", { defaultValue: "Close" })}
            </Button>
            {previewSale ? (
              <Button
                type="button"
                onClick={() =>
                  printTicketReceipt(
                    {
                      reference: previewSale.reference,
                      eventTitle,
                      totalFormatted: formatCurrency(
                        previewSale.total_minor,
                        previewSale.currency,
                      ),
                      customerName: previewSale.customer_name,
                      tickets: (previewSale.tickets ?? []).map((tk) => ({
                        ticketNumber: tk.ticket_number,
                        qrValue: tk.qr_token,
                      })),
                      paper: { preset: "4x6" },
                    },
                    previewQrRef.current,
                  )
                }
              >
                <Printer className="mr-1.5 h-4 w-4" />
                {t("pos.printReceipt4x6", {
                  defaultValue: "Print Receipt (4×6)",
                })}
              </Button>
            ) : null}
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </>
  )
}
