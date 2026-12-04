import { Loader2, QrCode, RotateCcw } from "lucide-react"
import { useState, type FormEvent } from "react"
import { useTranslation } from "react-i18next"
import { toast } from "sonner"

import { QrCameraScanner } from "@/components/finance/qr-camera-scanner"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { formatCurrency } from "@/lib/format"
import { salesApi, type ValidateTicketResponse } from "@/lib/sales-api"

type RefundBookingModalProps = {
  open: boolean
  onOpenChange: (open: boolean) => void
  initialReference?: string
  onRefunded: () => void
}

export function RefundBookingModal({
  open,
  onOpenChange,
  initialReference,
  onRefunded,
}: RefundBookingModalProps) {
  const { t } = useTranslation()
  const [refundRef, setRefundRef] = useState(initialReference ?? "")
  const [refunding, setRefunding] = useState(false)
  const [resolvingQr, setResolvingQr] = useState(false)
  const [showScanner, setShowScanner] = useState(false)
  const [scannedInfo, setScannedInfo] = useState<ValidateTicketResponse | null>(
    null,
  )

  function handleClose(nextOpen: boolean) {
    if (!nextOpen) {
      setShowScanner(false)
      setScannedInfo(null)
      setRefundRef(initialReference ?? "")
    }
    onOpenChange(nextOpen)
  }

  async function handleQrDecoded(qrToken: string) {
    setResolvingQr(true)
    setShowScanner(false)
    try {
      const validation = await salesApi.validateTicket(qrToken.trim())
      setScannedInfo(validation)
      setRefundRef(validation.booking.reference)
      toast.success(
        t("orgFinance.qrResolved", {
          defaultValue: `Resolved booking ${validation.booking.reference}`,
        }),
      )
    } catch (err) {
      toast.error(
        err instanceof Error
          ? err.message
          : t("orgFinance.qrResolveFailed", {
              defaultValue: "Could not resolve ticket QR code",
            }),
      )
    } finally {
      setResolvingQr(false)
    }
  }

  async function handleSubmit(e: FormEvent) {
    e.preventDefault()
    const ref = refundRef.trim()
    if (!ref) {
      toast.error(
        t("orgFinance.enterBookingRef", {
          defaultValue: "Enter a booking reference",
        }),
      )
      return
    }
    setRefunding(true)
    try {
      await salesApi.refundBooking(ref)
      toast.success(
        t("orgFinance.bookingRefunded", {
          ref,
          defaultValue: `Booking ${ref} refunded`,
        }),
      )
      onRefunded()
      handleClose(false)
    } catch (err) {
      toast.error(
        err instanceof Error
          ? err.message
          : t("orgFinance.refundFailed", { defaultValue: "Refund failed" }),
      )
    } finally {
      setRefunding(false)
    }
  }

  return (
    <Dialog open={open} onOpenChange={handleClose}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            <RotateCcw className="h-4 w-4 text-primary" />
            {t("orgFinance.refundTitle", { defaultValue: "Refund a Booking" })}
          </DialogTitle>
          <DialogDescription>
            {t("orgFinance.refundDescription", {
              defaultValue:
                "Reverse a paid booking for one of your events. Tickets are marked refunded, inventory is restored, and the ledger is posted.",
            })}
          </DialogDescription>
        </DialogHeader>

        <form onSubmit={(e) => void handleSubmit(e)} className="space-y-4">
          <div className="space-y-2">
            <div className="flex items-center justify-between gap-2">
              <Label htmlFor="refund-ref">
                {t("orgFinance.bookingReference", {
                  defaultValue: "Booking Reference",
                })}
              </Label>
              <Button
                type="button"
                variant="ghost"
                size="sm"
                className="h-7 px-2 text-xs"
                onClick={() => setShowScanner((prev) => !prev)}
                disabled={refunding || resolvingQr}
              >
                <QrCode className="mr-1.5 h-3.5 w-3.5" />
                {showScanner
                  ? t("orgFinance.hideScanner", { defaultValue: "Hide Scanner" })
                  : t("orgFinance.scanTicketQr", {
                      defaultValue: "Scan Ticket QR",
                    })}
              </Button>
            </div>
            <Input
              id="refund-ref"
              placeholder="e.g. TFAB12CD"
              value={refundRef}
              onChange={(e) => {
                setRefundRef(e.target.value)
                setScannedInfo(null)
              }}
              disabled={refunding || resolvingQr}
            />
          </div>

          {showScanner ? (
            <div className="rounded-xl border bg-muted/30 p-3">
              <QrCameraScanner
                onScan={handleQrDecoded}
                disabled={refunding || resolvingQr}
              />
            </div>
          ) : null}

          {resolvingQr ? (
            <div className="flex items-center gap-2 text-xs text-muted-foreground">
              <Loader2 className="h-3.5 w-3.5 animate-spin" />
              {t("orgFinance.resolvingQr", {
                defaultValue: "Looking up booking from QR code...",
              })}
            </div>
          ) : null}

          {scannedInfo ? (
            <div className="rounded-xl border bg-muted/40 p-3 text-xs space-y-1">
              <div className="flex items-center justify-between gap-2">
                <span className="font-semibold text-foreground">
                  {scannedInfo.event_title}
                </span>
                <Badge variant="outline" className="capitalize">
                  {scannedInfo.booking.status}
                </Badge>
              </div>
              <p className="text-muted-foreground">
                Ref:{" "}
                <span className="font-mono text-foreground">
                  {scannedInfo.booking.reference}
                </span>{" "}
                ·{" "}
                {formatCurrency(
                  scannedInfo.booking.total_minor,
                  scannedInfo.booking.currency,
                )}
              </p>
            </div>
          ) : null}

          <DialogFooter>
            <Button
              type="button"
              variant="outline"
              onClick={() => handleClose(false)}
              disabled={refunding}
            >
              {t("common.cancel", { defaultValue: "Cancel" })}
            </Button>
            <Button
              type="submit"
              variant="destructive"
              disabled={refunding || resolvingQr || !refundRef.trim()}
            >
              {refunding ? (
                <Loader2 className="mr-2 h-4 w-4 animate-spin" />
              ) : null}
              {t("orgFinance.refundBooking", {
                defaultValue: "Refund Booking",
              })}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
