import { useQuery, useQueryClient } from "@tanstack/react-query"
import { useTranslation } from "react-i18next"
import {
  AlertCircle,
  CheckCircle2,
  Phone,
  RefreshCw,
  Search,
  Smartphone,
  Users,
  WifiOff,
} from "lucide-react"
import { useCallback, useEffect, useState } from "react"
import { toast } from "sonner"

import { useAuth } from "@/app/auth-context"
import { QrCameraScanner } from "@/components/finance/qr-camera-scanner"
import { PwaInstallButton } from "@/components/shared/pwa-install-button"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { ApiError } from "@/lib/api"
import { catalogApi } from "@/lib/catalog-api"
import { formatDateTime } from "@/lib/format"
import {
  clearOfflineConflicts,
  getOfflineConflicts,
  getPendingValidations,
  removePendingValidation,
  saveOfflineConflict,
  savePendingValidation,
  type OfflineConflict,
} from "@/lib/offline"
import {
  salesApi,
  type AttendanceRecord,
  type ValidateTicketResponse,
} from "@/lib/sales-api"

export function ScanPage() {
  const { t } = useTranslation()
  const { user } = useAuth()
  const queryClient = useQueryClient()
  const [qrToken, setQrToken] = useState("")
  const [scanning, setScanning] = useState(false)
  const [result, setResult] = useState<ValidateTicketResponse | null>(null)
  const [selectedEventId, setSelectedEventId] = useState("")
  const [offline, setOffline] = useState(!navigator.onLine)
  const [pendingCount, setPendingCount] = useState(0)
  const [offlineConflicts, setOfflineConflicts] = useState<OfflineConflict[]>([])

  const isScanner =
    user?.role === "scanner" ||
    user?.role === "pos" ||
    user?.role === "admin" ||
    user?.role === "organizer"

  const assignedEventsQuery = useQuery({
    queryKey: ["scanner-assigned-events", user?.role],
    queryFn: async () => {
      if (user?.role === "organizer") {
        const res = await catalogApi.listByOrganizer({ page: 1, limit: 100 })
        return res.data ?? []
      }
      return catalogApi.listMyStaffEventDetails()
    },
    enabled:
      user?.role === "scanner" ||
      user?.role === "pos" ||
      user?.role === "organizer",
    retry: false,
  })
  const assignedEvents = assignedEventsQuery.data ?? []

  const eventId =
    result?.booking.event_id ||
    selectedEventId ||
    assignedEvents[0]?.id ||
    ""
  const attendanceQuery = useQuery({
    queryKey: ["event-attendance", eventId],
    queryFn: () => salesApi.listEventAttendance(eventId, 1, 25),
    enabled: Boolean(eventId),
    retry: false,
  })
  const attendance: AttendanceRecord[] = attendanceQuery.data?.data ?? []
  const setAttTick = useCallback(() => {
    void queryClient.invalidateQueries({ queryKey: ["event-attendance", eventId] })
  }, [queryClient, eventId])

  useEffect(() => {
    const handleOnline = () => setOffline(false)
    const handleOffline = () => setOffline(true)
    window.addEventListener("online", handleOnline)
    window.addEventListener("offline", handleOffline)
    return () => {
      window.removeEventListener("online", handleOnline)
      window.removeEventListener("offline", handleOffline)
    }
  }, [])

  useEffect(() => {
    let active = true
    async function loadPending() {
      try {
        const [pending, conflicts] = await Promise.all([
          getPendingValidations(),
          getOfflineConflicts(),
        ])
        if (active) {
          setPendingCount(pending.length)
          setOfflineConflicts(conflicts)
        }
      } catch {
        // offline store unavailable
      }
    }
    void loadPending()
    return () => {
      active = false
    }
  }, [])

  const syncPending = useCallback(async () => {
    const pending = await getPendingValidations()
    let synced = 0
    let conflicts = 0
    for (const p of pending) {
      try {
        await salesApi.checkInTicket(p.qrToken)
        await removePendingValidation(p.id)
        synced++
      } catch (err) {
        if (
          err instanceof ApiError &&
          (err.status === 409 || err.status === 400 || err.status === 404)
        ) {
          await saveOfflineConflict({
            qrToken: p.qrToken,
            eventId: p.eventId,
            attemptedAt: p.attemptedAt,
            reason: err.message,
          })
          await removePendingValidation(p.id)
          conflicts++
        }
        // Keep transient network/5xx errors queued for retry
      }
    }
    const [remaining, updatedConflicts] = await Promise.all([
      getPendingValidations(),
      getOfflineConflicts(),
    ])
    setPendingCount(remaining.length)
    setOfflineConflicts(updatedConflicts)
    if (synced > 0) {
      toast.success(`${synced} offline check-in(s) synced`)
      setAttTick()
    }
    if (conflicts > 0) {
      toast.error(
        `${conflicts} offline scan(s) had conflicts (duplicate or invalid ticket)`,
      )
    }
  }, [setAttTick])

  useEffect(() => {
    if (!offline || pendingCount === 0) return
    const timer = setInterval(() => {
      if (navigator.onLine) void syncPending()
    }, 5000)
    return () => clearInterval(timer)
  }, [offline, pendingCount, syncPending])

  async function handleValidate(token: string) {
    if (!token.trim()) return
    setScanning(true)
    setResult(null)
    try {
      const validation = await salesApi.validateTicket(token)
      setResult(validation)
      if (validation.valid) {
        toast.success(t("scan.validTicket"))
      } else {
        toast.error(validation.reason || t("scan.invalidTicket"))
      }
    } catch {
      // Offline or API failure: queue for later sync
      await savePendingValidation(token)
      const pending = await getPendingValidations()
      setPendingCount(pending.length)
      setResult({
        ticket: {
          id: "offline",
          ticket_number: "offline",
          qr_token: token,
          status: "valid" as const,
          issued_at: new Date().toISOString(),
        },
        booking: {
          id: "offline",
          reference: "offline",
          event_id: "",
          channel: "online",
          status: "pending",
          subtotal_minor: 0,
          platform_fee_minor: 0,
          total_minor: 0,
          currency: "ETB",
          created_at: new Date().toISOString(),
        },
        event_title: "Offline",
        event_start_at: new Date().toISOString(),
        valid: false,
        reason: "Offline - queued for sync",
      })
      toast.error(t("scan.offlineQueued"))
    } finally {
      setScanning(false)
    }
  }

  async function handleCheckIn() {
    if (!result) return
    setScanning(true)
    try {
      await salesApi.checkInTicket(result.ticket.qr_token)
      setResult((prev) =>
        prev
          ? {
              ...prev,
              valid: false,
              ticket: { ...prev.ticket, status: "used" },
            }
          : null,
      )
      toast.success(t("scan.checkedIn"))
      setAttTick()
    } catch (err) {
      toast.error(err instanceof Error ? err.message : t("common.error"))
    } finally {
      setScanning(false)
    }
  }

  function reset() {
    setQrToken("")
    setResult(null)
  }

  if (!isScanner) {
    return (
      <div className="container py-10 text-center">
        <h1 className="text-2xl font-semibold">{t("scan.staffOnly")}</h1>
        <p className="mt-2 text-muted-foreground">{t("scan.staffOnlyDesc")}</p>
      </div>
    )
  }

  return (
    <div className="container space-y-6 py-10">
      <div className="flex flex-col justify-between gap-4 md:flex-row md:items-center">
        <div>
          <h1 className="text-3xl font-bold tracking-tight">
            {t("scan.title")}
          </h1>
          <p className="mt-2 text-muted-foreground">{t("scan.subtitle")}</p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <PwaInstallButton label="Install Scanner App" />
          {offline ? (
            <Badge variant="destructive" className="flex items-center gap-1">
              <WifiOff className="h-3.5 w-3.5" />
              Offline
            </Badge>
          ) : (
            <Smartphone className="h-5 w-5 text-primary" />
          )}
          <span className="font-medium text-muted-foreground">
            {t("scan.scannerReady")}
          </span>
        </div>
      </div>

      {offline ? (
        <Card className="border-destructive/50 bg-destructive/10">
          <CardContent className="flex items-center gap-3 p-4 text-sm">
            <WifiOff className="h-5 w-5 shrink-0 text-destructive" />
            <div>
              <p className="font-semibold text-destructive">
                Offline Mode Active
              </p>
              <p className="text-xs text-muted-foreground">
                You are currently offline. Scanned QR tokens are queued locally as check-ins and will automatically sync (and flag any duplicate-scan conflicts) when your connection returns.
              </p>
            </div>
          </CardContent>
        </Card>
      ) : null}

      {pendingCount > 0 && (
        <Card className="border-amber-500/50 bg-amber-500/10">
          <CardContent className="flex items-center justify-between p-4">
            <div className="flex items-center gap-2">
              <RefreshCw className="h-4 w-4" />
              <span className="text-sm">
                {pendingCount} offline check-in(s) awaiting sync
              </span>
            </div>
            <Button
              size="sm"
              onClick={() => void syncPending()}
              disabled={offline}
              className="ml-3"
            >
              Sync Now
            </Button>
          </CardContent>
        </Card>
      )}

      {offlineConflicts.length > 0 && (
        <Card className="border-destructive/40 bg-destructive/5">
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="flex items-center gap-2 text-sm font-semibold text-destructive">
              <AlertCircle className="h-4 w-4" />
              Duplicate / Sync Conflicts ({offlineConflicts.length})
            </CardTitle>
            <Button
              size="sm"
              variant="ghost"
              onClick={async () => {
                await clearOfflineConflicts()
                setOfflineConflicts([])
              }}
            >
              Dismiss
            </Button>
          </CardHeader>
          <CardContent className="space-y-2 text-xs">
            {offlineConflicts.map((c) => (
              <div
                key={c.id}
                className="flex flex-wrap items-center justify-between gap-2 rounded-lg border bg-background px-3 py-2"
              >
                <span className="font-mono">{c.qrToken.slice(0, 14)}...</span>
                <span className="text-destructive">{c.reason}</span>
                <span className="text-muted-foreground">
                  Scanned: {formatDateTime(c.attemptedAt)}
                </span>
              </div>
            ))}
          </CardContent>
        </Card>
      )}

      <div className="grid gap-6 md:grid-cols-3">
        <Card className="md:col-span-2">
          <CardHeader>
            <CardTitle>{t("scan.scanTicket")}</CardTitle>
          </CardHeader>
          <CardContent className="space-y-4">
            <QrCameraScanner
              onScan={(token) => {
                setQrToken(token)
                return handleValidate(token)
              }}
              disabled={scanning}
            />
            {/* Manual entry */}
            <div className="space-y-3 border-t pt-4">
              <div className="relative">
                <Search className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
                <Input
                  id="qrToken"
                  placeholder={t("scan.qrPlaceholder")}
                  value={qrToken}
                  onChange={(e) => setQrToken(e.target.value)}
                  onKeyDown={(e) => {
                    if (e.key === "Enter") void handleValidate(qrToken)
                  }}
                  className="pl-10"
                  disabled={scanning}
                />
              </div>
              <div className="flex gap-2">
                <Button
                  onClick={() => void handleValidate(qrToken)}
                  disabled={scanning || !qrToken.trim()}
                  className="flex-1"
                >
                  {t("scan.validate")}
                </Button>
                <Button
                  variant="outline"
                  onClick={reset}
                  disabled={!result || scanning}
                >
                  {t("scan.reset")}
                </Button>
              </div>
            </div>
          </CardContent>
        </Card>

        {result ? (
          <Card>
            <CardHeader>
              <CardTitle>{t("scan.ticketInfo")}</CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="flex items-center justify-between">
                <div>
                  <p className="font-mono text-xs font-semibold text-muted-foreground">
                    {result.ticket.ticket_number}
                  </p>
                  <p className="font-mono text-sm font-bold">
                    {result.ticket.qr_token.slice(0, 10)}…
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

              <div className="space-y-1 text-sm">
                <p>
                  <span className="text-muted-foreground">
                    {t("scan.event")}:
                  </span>{" "}
                  <span className="font-medium">{result.event_title}</span>
                </p>
                <p>
                  <span className="text-muted-foreground">
                    {t("scan.booking")}:
                  </span>{" "}
                  <span className="font-mono font-medium">
                    #{result.booking.reference}
                  </span>
                </p>
                <p className="text-xs text-muted-foreground">
                  {formatDateTime(result.event_start_at)}
                </p>
              </div>

              {result.ticket.status === "used" ? (
                <div className="flex items-center gap-2 rounded-lg bg-destructive/10 p-3 text-xs text-destructive">
                  <AlertCircle className="h-4 w-4 shrink-0" />
                  <span>{t("scan.alreadyCheckedIn")}</span>
                </div>
              ) : result.reason === "Offline - queued for sync" ? (
                <div className="flex items-center gap-2 rounded-lg bg-amber-500/10 p-3 text-xs text-amber-800">
                  <RefreshCw className="h-4 w-4 shrink-0" />
                  <span>Queued while offline - will sync on reconnect</span>
                </div>
              ) : (
                <Button
                  onClick={() => void handleCheckIn()}
                  disabled={scanning}
                  className="w-full"
                >
                  <CheckCircle2 className="h-4 w-4" />
                  {t("scan.checkIn")}
                </Button>
              )}
            </CardContent>
          </Card>
        ) : (
          <Card>
            <CardHeader>
              <CardTitle>{t("scan.howTo")}</CardTitle>
            </CardHeader>
            <CardContent className="space-y-3 text-sm text-muted-foreground">
              <div className="flex items-center gap-3">
                <Phone className="h-4 w-4 shrink-0" />
                <p>{t("scan.scanInstructions")}</p>
              </div>
              <div className="flex items-center gap-3">
                <Search className="h-4 w-4 shrink-0" />
                <p>{t("scan.enterToken")}</p>
              </div>
              <div className="flex items-center gap-3">
                <CheckCircle2 className="h-4 w-4 shrink-0" />
                <p>{t("scan.ticketValid")}</p>
              </div>
            </CardContent>
          </Card>
        )}
      </div>

      {assignedEvents.length > 0 || attendance.length > 0 ? (
        <Card>
          <CardHeader className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            <CardTitle className="flex items-center gap-2 text-base">
              <Users className="h-4 w-4" />
              Checked-in Attendance ({attendance.length})
            </CardTitle>
            {assignedEvents.length > 1 ? (
              <select
                aria-label="Select assigned event"
                value={eventId}
                onChange={(e) => setSelectedEventId(e.target.value)}
                className="h-9 rounded-md border border-input bg-background px-3 text-sm"
              >
                {assignedEvents.map((ev) => (
                  <option key={ev.id} value={ev.id}>
                    {ev.title}
                  </option>
                ))}
              </select>
            ) : null}
          </CardHeader>
          <CardContent className="space-y-2 text-sm">
            {attendance.length === 0 ? (
              <p className="py-4 text-center text-muted-foreground">
                No check-ins recorded for this event yet.
              </p>
            ) : (
              attendance.map((rec) => (
                <div
                  key={rec.check_in_id}
                  className="flex flex-wrap items-center justify-between gap-2 rounded-lg border p-3"
                >
                  <div>
                    <span className="font-mono font-semibold">
                      {rec.ticket_number}
                    </span>
                    <span className="ml-2 text-muted-foreground">
                      #{rec.booking_ref} · {rec.customer_name ?? "Guest"}
                    </span>
                    <span className="ml-2 text-xs text-muted-foreground">
                      · Scanned by{" "}
                      <span className="font-medium text-foreground">
                        {rec.scanner_email ??
                          rec.scanner_name ??
                          rec.scanner_id.slice(0, 8)}
                      </span>
                    </span>
                  </div>
                  <span className="text-xs text-muted-foreground">
                    {formatDateTime(rec.checked_in_at)}
                  </span>
                </div>
              ))
            )}
          </CardContent>
        </Card>
      ) : null}
    </div>
  )
}
