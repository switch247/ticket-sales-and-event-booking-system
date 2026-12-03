import { useTranslation } from "react-i18next"
import { Smartphone, CheckCircle2, AlertCircle, Search, Phone } from "lucide-react"
import { useState } from "react"

import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Badge } from "@/components/ui/badge"
import { toast } from "sonner"
import { salesApi, type ValidateTicketResponse } from "@/lib/sales-api"
import { useAuth } from "@/app/auth-context"

export function ScanPage() {
  const { t } = useTranslation()
  const { user } = useAuth()
  const [qrToken, setQrToken] = useState("")
  const [scanning, setScanning] = useState(false)
  const [result, setResult] = useState<ValidateTicketResponse | null>(null)
  const [showResult, setShowResult] = useState(false)

  const isScanner =
    user?.role === "scanner" || user?.role ==="pos" || user?.role === "admin" || user?.role === "organizer"

  async function handleValidate() {
    if (!qrToken.trim()) return
    setScanning(true)
    setResult(null)
    setShowResult(false)
    try {
      const validation = await salesApi.validateTicket(qrToken)
      setResult(validation)
      setShowResult(true)
      if (validation.valid) {
        toast.success(t("scan.validTicket"))
      } else {
        toast.error(validation.reason || t("scan.invalidTicket"))
      }
    } catch (err) {
      toast.error(err instanceof Error ? err.message : t("common.error"))
    } finally {
      setScanning(false)
    }
  }

  async function handleCheckIn() {
    if (!result) return
    setScanning(true)
    try {
      await salesApi.checkInTicket(result.ticket.qr_token)
      setResult((prev) => ({
        ...prev!,
        ticket: { ...prev!.ticket, status: "used" as const },
      }))
      toast.success(t("scan.checkedIn"))
    } catch (err) {
      toast.error(err instanceof Error ? err.message : t("common.error"))
    } finally {
      setScanning(false)
    }
  }

  function reset() {
    setQrToken("")
    setResult(null)
    setShowResult(false)
  }

  if (!isScanner) {
    return (
      <div className="container py-10 text-center">
        <h1 className="text-2xl font-semibold">{t("scan.staffOnly")}</h1>
        <p className="mt-2 text-muted-foreground">
          {t("scan.staffOnlyDesc")}
        </p>
      </div>
    )
  }

  return (
    <div className="container py-10">
      <div className="flex flex-col justify-between gap-4 md:flex-row md:items-center mb-6">
        <div>
          <h1 className="text-3xl font-bold tracking-tight">
            {t("scan.title")}
          </h1>
          <p className="mt-2 text-muted-foreground">
            {t("scan.subtitle")}
          </p>
        </div>
        <div className="flex items-center gap-2">
          <Smartphone className="h-5 w-5 text-primary" />
          <span className="font-medium text-muted-foreground">
            {t("scan.scannerReady")}
          </span>
        </div>
      </div>

      <div className="grid gap-6 md:grid-cols-3">
        {/* Scan input */}
        <Card className="col-span-1 md:col-span-2">
          <CardHeader>
            <CardTitle>{t("scan.scanTicket")}</CardTitle>
          </CardHeader>
          <CardContent className="space-y-4">
            <div className="relative">
              <Search className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
              <Input
                id="qrToken"
                placeholder={t("scan.qrPlaceholder")}
                value={qrToken}
                onChange={(e) => setQrToken(e.target.value)}
                onKeyDown={(e) => e.key === "Enter" && handleValidate()}
                className="pl-10"
                disabled={scanning}
              />
            </div>
            <Button
              onClick={handleValidate}
              disabled={scanning || !qrToken.trim()}
              className="w-full"
            >
              {scanning ? (
                  <Smartphone className="h-4 w-4 animate-spin mr-2" />
                ) : null}
              {t("scan.validate")}
            </Button>
            <Button
              variant="outline"
              onClick={reset}
              disabled={!showResult || scanning}
              className="w-full"
            >
              {t("scan.reset")}
            </Button>
          </CardContent>
        </Card>

        {/* Result */}
        {showResult && result && (
          <Card className="col-span-1 md:col-span-1">
            <CardHeader>
              <CardTitle>{t("scan.ticketInfo")}</CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="flex items-center justify-between">
                <div>
                  <p className="text-xs font-semibold text-muted-foreground uppercase tracking-wider">
                    {result.ticket.ticket_number}
                  </p>
                  <p className="font-bold text-xl">
                    {result.ticket.qr_token.substring(0, 8)}…
                  </p>
                </div>
                <Badge
                  variant={
                    result.ticket.status === "used"
                      ? "destructive"
                      : result.ticket.status === "valid"
                      ? "default"
                      : "secondary"
                  }
                >
                  {result.ticket.status}
                </Badge>
              </div>

              <div className="grid grid-cols-2 gap-2 text-sm">
                <div className="flex flex-col gap-1">
                  <span className="text-muted-foreground">
                    {t("scan.event")}
                  </span>
                  <span className="font-medium">
                    {result.event_title}
                  </span>
                </div>
                <div className="flex flex-col gap-1 text-right">
                  <span className="text-muted-foreground">
                    {t("scan.booking")}
                  </span>
                  <span className="font-medium">
                    #{result.booking.reference}
                  </span>
                </div>
              </div>

              <div className="pt-4 border-t">
                <p className="text-sm text-muted-foreground mb-2">
                  {new Date(result.event_start_at).toLocaleString()}
                </p>
                {result.ticket.status === "used" ? (
                  <div className="flex items-center gap-2 text-xs text-destructive">
                    <AlertCircle className="h-3 w-3" />
                    <span>{t("scan.alreadyCheckedIn")}</span>
                  </div>
                ) : (
                  <Button
                    onClick={handleCheckIn}
                    disabled={scanning}
                    className="w-full"
                  >
                    {scanning ? (
                      <Smartphone className="h-4 w-4 animate-spin mr-2" />
                    ) : null}
                    <CheckCircle2 className="h-4 w-4 mr-2" />
                    {t("scan.checkIn")}
                  </Button>
                )}
              </div>
            </CardContent>
          </Card>
        )}

        {!showResult && (
          <Card className="col-span-1 md:col-span-1">
            <CardHeader>
              <CardTitle>{t("scan.howTo")}</CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="flex items-center gap-3">
                <Phone className="h-4 w-4 text-muted-foreground" />
                <p className="text-sm">
                  {t("scan.scanInstructions")}
                </p>
              </div>
              <div className="flex items-center gap-3">
                <Search className="h-4 w-4 text-muted-foreground" />
                <p className="text-sm">
                  {t("scan.enterToken")}
                </p>
              </div>
              <div className="flex items-center gap-3">
                <CheckCircle2 className="h-4 w-4 text-muted-foreground" />
                <p className="text-sm">
                  {t("scan.ticketValid")}
                </p>
              </div>
            </CardContent>
          </Card>
        )}
      </div>
    </div>
  )
}
