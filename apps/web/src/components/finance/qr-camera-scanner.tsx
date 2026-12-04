import { Html5Qrcode } from "html5-qrcode"
import { Camera, Loader2, VideoOff } from "lucide-react"
import { useCallback, useEffect, useId, useRef, useState } from "react"
import { useTranslation } from "react-i18next"

import { Button } from "@/components/ui/button"

type QrCameraScannerProps = {
  onScan: (decodedText: string) => void | Promise<void>
  disabled?: boolean
}

export function QrCameraScanner({ onScan, disabled }: QrCameraScannerProps) {
  const { t } = useTranslation()
  const rawId = useId()
  const readerId = `qr-reader-${rawId.replace(/[^a-zA-Z0-9_-]/g, "")}`
  const scannerRef = useRef<Html5Qrcode | null>(null)
  const [starting, setStarting] = useState(false)
  const [active, setActive] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const stopCamera = useCallback(async () => {
    const instance = scannerRef.current
    scannerRef.current = null
    if (instance) {
      try {
        await instance.stop()
      } catch {
        // ignore stop errors when camera is already stopped
      }
      try {
        instance.clear()
      } catch {
        // ignore clear errors
      }
    }
    setActive(false)
  }, [])

  useEffect(() => {
    return () => {
      void stopCamera()
    }
  }, [stopCamera])

  async function startCamera() {
    setError(null)
    setStarting(true)
    try {
      // Ensure the reader container is visible and laid out before Html5Qrcode measures it.
      await new Promise((resolve) => setTimeout(resolve, 60))
      const cameras = await Html5Qrcode.getCameras()
      if (!cameras || cameras.length === 0) {
        throw new Error(
          t("scan.noCameraFound", { defaultValue: "No camera found" }),
        )
      }
      const back =
        cameras.find((c) => /back|rear|environment/i.test(c.label || "")) ??
        cameras[0]

      const scanner = new Html5Qrcode(readerId)
      scannerRef.current = scanner
      await scanner.start(
        back.id,
        { fps: 10, qrbox: 220 },
        (decodedText) => {
          void stopCamera()
          void onScan(decodedText)
        },
        () => {
          // ignore per-frame decode misses
        },
      )
      setActive(true)
    } catch (err) {
      setError(
        err instanceof Error
          ? err.message
          : t("scan.cameraUnavailable", { defaultValue: "Camera unavailable" }),
      )
      await stopCamera()
    } finally {
      setStarting(false)
    }
  }

  return (
    <div className="space-y-3">
      <div className="flex items-center justify-between gap-2">
        {active ? (
          <Button
            type="button"
            variant="outline"
            size="sm"
            onClick={() => void stopCamera()}
          >
            <VideoOff className="mr-2 h-4 w-4" />
            {t("scan.stopCamera", { defaultValue: "Stop Camera" })}
          </Button>
        ) : (
          <Button
            type="button"
            variant="outline"
            size="sm"
            disabled={disabled || starting}
            onClick={() => void startCamera()}
          >
            {starting ? (
              <Loader2 className="mr-2 h-4 w-4 animate-spin" />
            ) : (
              <Camera className="mr-2 h-4 w-4" />
            )}
            {t("scan.scanQrWithCamera", {
              defaultValue: "Scan QR with Camera",
            })}
          </Button>
        )}
      </div>

      {error ? <p className="text-xs text-destructive">{error}</p> : null}

      <div
        id={readerId}
        className={
          starting || active
            ? "min-h-[260px] w-full overflow-hidden rounded-xl border bg-black"
            : "hidden"
        }
      />
      {active ? (
        <p className="text-xs text-muted-foreground">
          {t("scan.cameraActive", {
            defaultValue: "Camera active — point at a ticket QR code.",
          })}
        </p>
      ) : null}
    </div>
  )
}
