import {
  CheckCircle2,
  CreditCard,
  Loader2,
  Minus,
  Plus,
  Printer,
  Receipt,
  RotateCcw,
  Ticket,
} from "lucide-react"
import { QRCodeSVG } from "qrcode.react"
import { useRef } from "react"
import { useTranslation } from "react-i18next"

import {
  PosEventSelector,
  type POSEventOption,
} from "@/components/pos/pos-event-selector"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Separator } from "@/components/ui/separator"
import type { TicketType } from "@/lib/catalog-api"
import { formatCurrency, formatDateTime } from "@/lib/format"
import { printTicketReceipt } from "@/lib/print"
import type { Booking } from "@/lib/sales-api"

type PosSellTabProps = {
  events: POSEventOption[]
  eventsLoading: boolean
  selectedEvent: POSEventOption | null
  onSelectEvent: (event: POSEventOption) => void
  ticketTypes: TicketType[]
  selectedTicketTypeId: string
  onSelectTicketType: (id: string) => void
  quantity: number
  onChangeQuantity: (qty: number) => void
  customerName: string
  customerEmail: string
  onChangeCustomerName: (name: string) => void
  onChangeCustomerEmail: (email: string) => void
  submitting: boolean
  onSubmit: () => void
  onClear: () => void
  lastSale: Booking | null
}

export function PosSellTab({
  events,
  eventsLoading,
  selectedEvent,
  onSelectEvent,
  ticketTypes,
  selectedTicketTypeId,
  onSelectTicketType,
  quantity,
  onChangeQuantity,
  customerName,
  customerEmail,
  onChangeCustomerName,
  onChangeCustomerEmail,
  submitting,
  onSubmit,
  onClear,
  lastSale,
}: PosSellTabProps) {
  const { t } = useTranslation()
  const receiptQrRef = useRef<HTMLDivElement>(null)
  const selectedTicketType = ticketTypes.find(
    (tt) => tt.id === selectedTicketTypeId,
  )
  const maxQty =
    selectedTicketType?.max_per_order ?? selectedTicketType?.remaining ?? 10
  const lineTotal = selectedTicketType
    ? selectedTicketType.price_minor * quantity
    : 0
  const currency =
    selectedTicketType?.currency ?? selectedEvent?.currency ?? "ETB"

  return (
    <div className="grid gap-6 lg:grid-cols-12">
      <div className="space-y-4 lg:col-span-7 print:hidden">
        <PosEventSelector
          events={events}
          selectedEvent={selectedEvent}
          loading={eventsLoading}
          onSelect={onSelectEvent}
        />

        <Card>
          <CardHeader className="pb-3">
            <CardTitle className="flex items-center gap-2 text-base">
              <Ticket className="h-4 w-4" />
              {t("pos.selectTicketType")}
            </CardTitle>
          </CardHeader>
          <CardContent>
            {!selectedEvent ? (
              <p className="py-6 text-center text-sm text-muted-foreground">
                {t("pos.selectEventFirst")}
              </p>
            ) : ticketTypes.length === 0 ? (
              <p className="py-6 text-center text-sm text-muted-foreground">
                {t("pos.noTicketTypes")}
              </p>
            ) : (
              <div className="grid gap-2 sm:grid-cols-2">
                {ticketTypes.map((tt) => {
                  const remaining = tt.remaining
                  const lowStock = remaining <= 5 && remaining > 0
                  const outOfStock = remaining <= 0
                  const isSelected = selectedTicketTypeId === tt.id
                  return (
                    <button
                      key={tt.id}
                      type="button"
                      onClick={() => onSelectTicketType(tt.id)}
                      disabled={outOfStock}
                      className={`flex items-center justify-between gap-3 rounded-xl border p-3 text-left transition-all ${isSelected
                        ? "border-primary bg-primary/5 shadow-sm"
                        : outOfStock
                          ? "border-border opacity-50 cursor-not-allowed"
                          : "border-border hover:border-primary/50 hover:bg-muted/50"
                        }`}
                    >
                      <div className="min-w-0 flex-1">
                        <div className="flex items-center gap-2">
                          <span className="truncate font-medium">
                            {tt.name}
                          </span>
                          {lowStock ? (
                            <span className="rounded bg-amber-50 px-1.5 py-0.5 text-[11px] font-medium text-amber-700">
                              {remaining} left
                            </span>
                          ) : null}
                          {outOfStock ? (
                            <span className="rounded bg-destructive/10 px-1.5 py-0.5 text-[11px] font-medium text-destructive">
                              Sold out
                            </span>
                          ) : null}
                        </div>
                        <p className="mt-1 text-xs text-muted-foreground">
                          {formatCurrency(tt.price_minor, tt.currency)} / ticket
                        </p>
                      </div>
                      {isSelected ? (
                        <CheckCircle2 className="h-4 w-4 shrink-0 text-primary" />
                      ) : null}
                    </button>
                  )
                })}
              </div>
            )}
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="pb-3">
            <CardTitle className="text-base">{t("pos.saleDetails")}</CardTitle>
          </CardHeader>
          <CardContent className="grid gap-2 sm:grid-cols-2">
            <div className="space-y-2">
              <Label htmlFor="pos-quantity">{t("pos.quantity")}</Label>
              <div className="flex items-center gap-2">
                <Button
                  type="button"
                  variant="outline"
                  size="icon"
                  className="h-9 w-9 rounded-full"
                  disabled={!selectedTicketType || quantity <= 1 || submitting}
                  onClick={() => onChangeQuantity(Math.max(1, quantity - 1))}
                >
                  <Minus className="h-4 w-4" />
                </Button>
                <Input
                  id="pos-quantity"
                  type="number"
                  min={1}
                  max={maxQty}
                  value={quantity}
                  onChange={(e) => {
                    const val = Math.max(
                      1,
                      Math.min(maxQty, Number(e.target.value) || 1),
                    )
                    onChangeQuantity(val)
                  }}
                  disabled={!selectedTicketType || submitting}
                  className="w-16 text-center"
                />
                <Button
                  type="button"
                  variant="outline"
                  size="icon"
                  className="h-9 w-9 rounded-full"
                  disabled={
                    !selectedTicketType || quantity >= maxQty || submitting
                  }
                  onClick={() =>
                    onChangeQuantity(Math.min(maxQty, quantity + 1))
                  }
                >
                  <Plus className="h-4 w-4" />
                </Button>
              </div>
            </div>

            <div className="flex flex-col gap-2 ">
              <div className="space-y-2">
                <Label htmlFor="customer_name">{t("pos.customerName")}</Label>
                <Input
                  id="customer_name"
                  value={customerName}
                  onChange={(e) => onChangeCustomerName(e.target.value)}
                  placeholder={t("pos.customerNamePlaceholder")}
                />
              </div>

              <div className="space-y-2">
                <Label htmlFor="customer_email">{t("pos.customerEmail")}</Label>
                <Input
                  id="customer_email"
                  type="email"
                  value={customerEmail}
                  onChange={(e) => onChangeCustomerEmail(e.target.value)}
                  placeholder={t("pos.customerEmailPlaceholder")}
                />
              </div>
            </div>
          </CardContent>
        </Card>
      </div>

      <div className="space-y-4 lg:col-span-5">
        <Card className="print:hidden">
          <CardHeader className="pb-3">
            <CardTitle className="text-base">
              {t("pos.checkoutSummary", { defaultValue: "Checkout Summary" })}
            </CardTitle>
          </CardHeader>
          <CardContent className="space-y-4">
            <div className="rounded-xl bg-primary/10 p-4 text-sm space-y-1.5">
              <div className="flex justify-between font-semibold">
                <span>{t("pos.lineTotal")}</span>
                <span className="text-lg font-bold text-primary">
                  {formatCurrency(lineTotal, currency)}
                </span>
              </div>
              <div className="flex justify-between text-xs text-muted-foreground">
                <span>{t("pos.channel")}</span>
                <span>POS / Cash</span>
              </div>
            </div>
            <Separator />
            <div className="flex gap-2">
              <Button
                type="button"
                variant="outline"
                onClick={onClear}
                disabled={submitting}
                size="lg"
              >
                <RotateCcw className="mr-1.5 h-4 w-4" />
                {t("common.clear", { defaultValue: "Clear" })}
              </Button>
              <Button
                type="button"
                onClick={onSubmit}
                disabled={!selectedTicketType || submitting || quantity < 1}
                className="flex-1"
                size="lg"
              >
                {submitting ? (
                  <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                ) : (
                  <CreditCard className="mr-2 h-4 w-4" />
                )}
                {t("pos.completeSale")}
              </Button>
            </div>
          </CardContent>
        </Card>

        {lastSale ? (
          <Card className="border-primary/40">
            <CardHeader className="flex flex-row items-center justify-between">
              <div>
                <CardTitle className="flex items-center gap-2 text-base">
                  <Receipt className="h-5 w-5 text-primary" />
                  Issued POS Receipt #{lastSale.reference}
                </CardTitle>
                <p className="text-sm text-muted-foreground">
                  Total: {formatCurrency(lastSale.total_minor, lastSale.currency)}{" "}
                  · Cash
                </p>
              </div>
              <Button
                type="button"
                variant="outline"
                size="sm"
                className="print:hidden"
                onClick={() =>
                  printTicketReceipt(
                    {
                      reference: lastSale.reference,
                      eventTitle: selectedEvent?.title,
                      venue: selectedEvent?.venue,
                      startAt: selectedEvent?.start_at
                        ? formatDateTime(selectedEvent.start_at)
                        : undefined,
                      totalFormatted: formatCurrency(
                        lastSale.total_minor,
                        lastSale.currency,
                      ),
                      customerName: lastSale.customer_name,
                      tickets: (lastSale.tickets ?? []).map((tk) => ({
                        ticketNumber: tk.ticket_number,
                        qrValue: tk.qr_token,
                      })),
                      paper: { preset: "4x6" },
                    },
                    receiptQrRef.current,
                  )
                }
              >
                <Printer className="mr-1.5 h-4 w-4" />
                Print Receipt
              </Button>
            </CardHeader>
            <CardContent
              ref={receiptQrRef}
              className="grid gap-3 sm:grid-cols-2"
            >
              {(lastSale.tickets ?? []).map((tk) => (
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
              ))}
            </CardContent>
          </Card>
        ) : (
          <Card className="print:hidden">
            <CardHeader>
              <CardTitle className="text-base">{t("pos.readyForSale")}</CardTitle>
            </CardHeader>
            <CardContent className="flex flex-col items-center justify-center py-8 text-muted-foreground">
              <CreditCard className="mb-2 h-8 w-8 opacity-40" />
              <p className="text-sm text-center">
                {t("pos.selectEventAndTicket")}
              </p>
            </CardContent>
          </Card>
        )}
      </div>
    </div>
  )
}
