import { Clock } from "lucide-react"
import { useEffect, useState } from "react"

import { Badge } from "@/components/ui/badge"

type ReservationCountdownProps = {
  expiresAt?: string
  onExpired?: () => void
  className?: string
}

function calcRemainingSeconds(expiresAt: string | undefined, nowMs: number): number {
  if (!expiresAt) return 0
  return Math.max(0, Math.floor((new Date(expiresAt).getTime() - nowMs) / 1000))
}

export function ReservationCountdown({
  expiresAt,
  onExpired,
  className,
}: ReservationCountdownProps) {
  const [nowMs, setNowMs] = useState(() => Date.now())
  const remaining = calcRemainingSeconds(expiresAt, nowMs)

  useEffect(() => {
    if (!expiresAt) return

    let fired = calcRemainingSeconds(expiresAt, Date.now()) <= 0
    if (fired) {
      onExpired?.()
      return
    }

    const timer = window.setInterval(() => {
      const current = Date.now()
      setNowMs(current)
      if (calcRemainingSeconds(expiresAt, current) <= 0 && !fired) {
        fired = true
        window.clearInterval(timer)
        onExpired?.()
      }
    }, 1000)

    return () => window.clearInterval(timer)
  }, [expiresAt, onExpired])

  if (!expiresAt) return null

  const mins = Math.floor(remaining / 60)
  const secs = remaining % 60
  const formatted = `${String(mins).padStart(2, "0")}:${String(secs).padStart(2, "0")}`

  return (
    <Badge
      variant={remaining <= 120 ? "destructive" : "secondary"}
      className={className}
    >
      <Clock className="mr-1 h-3 w-3" />
      {remaining <= 0 ? "Reservation expired" : `Reserved · ${formatted}`}
    </Badge>
  )
}
