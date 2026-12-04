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
  Video,
  WifiOff,
} from "lucide-react"
import { useCallback, useEffect, useRef, useState } from "react"
import { toast } from "sonner"

import { useAuth } from "@/app/auth-context"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { formatDateTime } from "@/lib/format"
import {
  getPendingValidations,
  removePendingValidation,
  savePendingValidation,
} from "@/lib/offline"
import { Html5Qrcode } from "html5-qrcode"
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
  const [cameraActive, setCameraActive] = useState(false)
  const [cameraError, setCameraError] = useState<string | null>(null)
  const [offline, setOffline] = useState(!navigator.onLine)
  const [pendingCount, setPendingCount] = useState(0)

  const scannerRef = useRef<Html5Qrcode | null>(null)

  const isScanner =
    user?.role === "scanner" ||
    user?.role === "pos" ||
    user?.role === "admin" ||
    user?.role === "organizer"

  const eventId = result?.booking.event_id
  const attendanceQuery = useQuery({
    queryKey: ["event-attendance", eventId],
    queryFn: () => salesApi.listEventAttendance(eventId!, 1, 25),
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
        const pending = await getPendingValidations()
        if (active) setPendingCount(pending.length)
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
    for (const p of pending) {
      try {
        await salesApi.validateTicket(p.qrToken)
        await removePendingValidation(p.id)
        synced++
      } catch {
        // keep queued
      }
    }
    setPendingCount(pending.length - synced)
    if (synced > 0) {
      toast.success(`${synced} offline validation(s) synced`)
      setAttTick()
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

  async function startCamera() {
    setCameraError(null)
    setScanning(true)
    try {
      const cameras = await Html5Qrcode.getCameras()
      if (!cameras || cameras.length === 0) {
        throw new Error("No camera found")
      }
      // Prefer the rear/environment camera for scanning.
      const back = cameras.find(
        (c: { id: string; label?: string }) =>
          /back|rear|environment/i.test(c.label || ""),
      ) ?? cameras[0]
      const reader = document.createElement("div")
      reader.id = "qr-reader"
      const container = document.getElementById("qr-camera-container")
      if (container) container.innerHTML = ""
      const el = document.getElementById("qr-reader")
      if (el) el.innerHTML = ""

      scannerRef.current = new Html5Qrcode("qr-reader")
      await scannerRef.current.start(back.id, {
        fps: 10,
        qrbox: 250,
      },
      (decodedText: string) => {
        // Stop on first successful decode and validate.
        void stopCamera()
        void handleValidate(decodedText)
      },
      () => {
        // per-scan errors are ignored (continuous scanning)
      })
      setCameraActive(true)
    } catch (err) {
      setCameraError(
        err instanceof Error ? err.message : "Camera unavailable",
      )
      toast.error(t("scan.cameraUnavailable"))
    } finally {
      setScanning(false)
    }
  }

  async function stopCamera() {
    if (scannerRef.current) {
      try {
        await scannerRef.current.stop()
        await scannerRef.current.clear()
      } catch {
        // ignore
      }
      scannerRef.current = null
    }
    setCameraActive(false)
    const container = document.getElementById("qr-camera-container")
    if (container) container.innerHTML = ""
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
        <div className="flex items-center gap-2">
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

      {pendingCount > 0 && (
        <Card className="border-amber-500/50 bg-amber-500/10">
          <CardContent className="p-4">
            <div className="flex items-center gap-2">
              <RefreshCw className="h-4 w-4" />
              <span className="text-sm">
                {pendingCount} offline validation(s) awaiting sync
              </span>
            </div>
            <Button
              size="sm"
              onClick={() => void syncPending()}
              disabled={!navigator.onLine}
              className="ml-3"
            >
              Sync Now
            </Button>
          </CardContent>
        </Card>
      )}

      <div className="grid gap-6 md:grid-cols-3">
        <Card className="md:col-span-2">
          <CardHeader>
            <CardTitle>{t("scan.scanTicket")}</CardTitle>
          </CardHeader>
          <CardContent className="space-y-4">
            {/* Camera scanner */}
            <div id="qr-camera-container" className="mb-4" />
            {!cameraActive ? (
              <div className="flex gap-2">
                <Button
                  onClick={() => void startCamera()}
                  disabled={scanning || offline}
                  className="flex-1"
                >
                  <Video className="h-4 w-4 mr-2" />
                  {t("scan.useCamera")}
                </Button>
                {cameraError && (
                  <span className="text-xs text-destructive">
                    {cameraError}
                  </span>
                )}
              </div>
            ) : (
              <div className="flex gap-2">
                <Button
                  onClick={() => void stopCamera()}
                  variant="outline"
                  disabled={scanning}
                  className="flex-1"
                >
                  <Smartphone className="h-4 w-4 mr-2" />
                  {t("scan.stopCamera")}
                </Button>
              </div>
            )}
            {/* Manual entry */}
            <div className="border-t pt-4">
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
                  disabled={scanning || cameraActive}
                />
              </div>
              <div className="flex gap-2">
                <Button
                  onClick={() => void handleValidate(qrToken)}
                  disabled={scanning || cameraActive || !qrToken.trim()}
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
              {cameraActive ? (
                <div className="flex items-center gap-3">
                  <Video className="h-4 w-4 shrink-0" />
                  <p>{t("scan.cameraActive")}</p>
                </div>
              ) : null}
            </CardContent>
          </Card>
        )}
      </div>

      {attendance.length > 0 ? (
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2 text-base">
              <Users className="h-4 w-4" />
              Checked-in Attendance ({attendance.length})
            </CardTitle>
          </CardHeader>
          <CardContent className="space-y-2 text-sm">
            {attendance.map((rec) => (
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
                </div>
                <span className="text-xs text-muted-foreground">
                  {formatDateTime(rec.checked_in_at)}
                </span>
              </div>
            ))}
          </CardContent>
        </Card>
      ) : null}
    </div>
  )
}
