import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { Loader2, Pencil, Save, Settings } from "lucide-react"
import { useState, type FormEvent } from "react"
import { useTranslation } from "react-i18next"
import { toast } from "sonner"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Checkbox } from "@/components/ui/checkbox"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Skeleton } from "@/components/ui/skeleton"
import { financeApi, type PlatformSettings } from "@/lib/finance-api"

function AdminSettingsForm({
  settings,
  isEditing,
  onDone,
}: {
  settings: PlatformSettings
  isEditing: boolean
  onDone: () => void
}) {
  const queryClient = useQueryClient()
  const [currency, setCurrency] = useState(settings.default_currency)
  const [platformFeeBps, setPlatformFeeBps] = useState(
    String(settings.platform_fee_bps),
  )
  const [payoutFeeBps, setPayoutFeeBps] = useState(
    String(settings.payout_fee_bps),
  )
  const [timezone, setTimezone] = useState(settings.timezone)
  const [supportEmail, setSupportEmail] = useState(settings.support_email ?? "")
  const [posCanScan, setPosCanScan] = useState(Boolean(settings.pos_can_scan))
  const [refundOnline, setRefundOnline] = useState(
    Boolean(settings.refund_enabled_for_online),
  )
  const [refundPOS, setRefundPOS] = useState(
    Boolean(settings.refund_enabled_for_pos),
  )
  const [rates, setRates] = useState<Array<{ code: string; rate: string }>>(() => {
    const src = settings.exchange_rates ?? {
      ETB: 1,
      USD: 168,
      EUR: 190,
      GBP: 215,
    }
    return Object.entries(src).map(([code, rate]) => ({
      code,
      rate: String(rate),
    }))
  })

  const saveMutation = useMutation({
    mutationFn: () => {
      const exchange_rates: Record<string, number> = {}
      for (const row of rates) {
        const c = row.code.trim().toUpperCase()
        const r = Number(row.rate)
        if (c.length === 3 && Number.isFinite(r) && r > 0) {
          exchange_rates[c] = r
        }
      }
      return financeApi.updateSettings({
        default_currency: currency.trim().toUpperCase(),
        platform_fee_bps: Number(platformFeeBps) || 0,
        payout_fee_bps: Number(payoutFeeBps) || 0,
        timezone: timezone.trim(),
        support_email: supportEmail.trim() || undefined,
        pos_can_scan: posCanScan,
        refund_enabled_for_online: refundOnline,
        refund_enabled_for_pos: refundPOS,
        exchange_rates,
      })
    },
    onSuccess: async () => {
      toast.success("Platform settings saved")
      await queryClient.invalidateQueries({ queryKey: ["admin-settings"] })
      await queryClient.invalidateQueries({ queryKey: ["public-settings"] })
      onDone()
    },
    onError: (err) => {
      toast.error(err instanceof Error ? err.message : "Failed to save settings")
    },
  })

  if (!isEditing) {
    return (
      <div className="divide-y text-sm">
        <div className="flex items-center justify-between py-3">
          <span className="text-muted-foreground">Default Currency</span>
          <span className="font-mono font-semibold">
            {settings.default_currency}
          </span>
        </div>
        <div className="flex items-center justify-between py-3">
          <span className="text-muted-foreground">Timezone</span>
          <span className="font-medium">{settings.timezone}</span>
        </div>
        <div className="flex items-center justify-between py-3">
          <span className="text-muted-foreground">Platform Fee</span>
          <span className="font-medium">
            {(settings.platform_fee_bps / 100).toFixed(2)}% (
            {settings.platform_fee_bps} bps)
          </span>
        </div>
        <div className="flex items-center justify-between py-3">
          <span className="text-muted-foreground">Payout Fee</span>
          <span className="font-medium">
            {(settings.payout_fee_bps / 100).toFixed(2)}% (
            {settings.payout_fee_bps} bps)
          </span>
        </div>
        <div className="flex items-center justify-between py-3">
          <span className="text-muted-foreground">Support Email</span>
          <span className="font-medium">
            {settings.support_email || "Not set"}
          </span>
        </div>
        <div className="flex items-center justify-between py-3">
          <span className="text-muted-foreground">
            POS Staff Can Scan Tickets
          </span>
          <Badge variant={settings.pos_can_scan ? "default" : "secondary"}>
            {settings.pos_can_scan ? "Enabled" : "Disabled"}
          </Badge>
        </div>
        <div className="flex items-center justify-between py-3">
          <span className="text-muted-foreground">Online Booking Refunds</span>
          <Badge
            variant={
              settings.refund_enabled_for_online ? "default" : "secondary"
            }
          >
            {settings.refund_enabled_for_online ? "Enabled" : "Disabled"}
          </Badge>
        </div>
        <div className="flex items-center justify-between py-3">
          <span className="text-muted-foreground">POS Sale Refunds</span>
          <Badge
            variant={settings.refund_enabled_for_pos ? "default" : "secondary"}
          >
            {settings.refund_enabled_for_pos ? "Enabled" : "Disabled"}
          </Badge>
        </div>
        <div className="flex flex-col gap-2 py-3 sm:flex-row sm:items-center sm:justify-between">
          <span className="text-muted-foreground">
            Exchange Rates (to {settings.default_currency})
          </span>
          <div className="flex flex-wrap gap-1.5">
            {Object.entries(
              settings.exchange_rates ?? {
                ETB: 1,
                USD: 168,
                EUR: 190,
                GBP: 215,
              },
            ).map(([code, rate]) => (
              <Badge key={code} variant="outline" className="font-mono text-xs">
                1 {code} = {rate} {settings.default_currency}
              </Badge>
            ))}
          </div>
        </div>
      </div>
    )
  }

  return (
    <form
      className="space-y-5"
      onSubmit={(e: FormEvent) => {
        e.preventDefault()
        saveMutation.mutate()
      }}
    >
      <div className="grid gap-4 sm:grid-cols-2">
        <div className="space-y-2">
          <Label htmlFor="default-currency">Default Currency</Label>
          <Input
            id="default-currency"
            value={currency}
            onChange={(e) => setCurrency(e.target.value)}
            maxLength={3}
            required
          />
        </div>
        <div className="space-y-2">
          <Label htmlFor="timezone">Timezone</Label>
          <Input
            id="timezone"
            value={timezone}
            onChange={(e) => setTimezone(e.target.value)}
            required
          />
        </div>
      </div>

      <div className="grid gap-4 sm:grid-cols-2">
        <div className="space-y-2">
          <Label htmlFor="platform-fee-bps">
            Platform Fee (BPS, 500 = 5%)
          </Label>
          <Input
            id="platform-fee-bps"
            type="number"
            min={0}
            max={10000}
            value={platformFeeBps}
            onChange={(e) => setPlatformFeeBps(e.target.value)}
            required
          />
        </div>
        <div className="space-y-2">
          <Label htmlFor="payout-fee-bps">Payout Fee (BPS)</Label>
          <Input
            id="payout-fee-bps"
            type="number"
            min={0}
            max={10000}
            value={payoutFeeBps}
            onChange={(e) => setPayoutFeeBps(e.target.value)}
            required
          />
        </div>
      </div>

      <div className="space-y-2">
        <Label htmlFor="support-email">Support Email</Label>
        <Input
          id="support-email"
          type="email"
          value={supportEmail}
          onChange={(e) => setSupportEmail(e.target.value)}
          placeholder="support@ticketflow.local"
        />
      </div>

      <div className="space-y-3 rounded-xl border p-4">
        <p className="text-xs font-bold uppercase tracking-wider text-primary">
          Permissions &amp; Policies
        </p>

        <label className="flex cursor-pointer items-center justify-between gap-3 text-sm">
          <div>
            <p className="font-medium">Allow POS staff to scan tickets</p>
            <p className="text-xs text-muted-foreground">
              Grants POS accounts access to the Gate Scanner for their assigned events.
            </p>
          </div>
          <Checkbox
            checked={posCanScan}
            onCheckedChange={(v) => setPosCanScan(v === true)}
          />
        </label>

        <label className="flex cursor-pointer items-center justify-between gap-3 border-t pt-3 text-sm">
          <div>
            <p className="font-medium">Enable online booking refunds</p>
            <p className="text-xs text-muted-foreground">
              Allow attendees to request refunds on paid online bookings.
            </p>
          </div>
          <Checkbox
            checked={refundOnline}
            onCheckedChange={(v) => setRefundOnline(v === true)}
          />
        </label>

        <label className="flex cursor-pointer items-center justify-between gap-3 border-t pt-3 text-sm">
          <div>
            <p className="font-medium">Enable POS sale refunds</p>
            <p className="text-xs text-muted-foreground">
              Allow organizers/admins to reverse cash POS bookings.
            </p>
          </div>
          <Checkbox
            checked={refundPOS}
            onCheckedChange={(v) => setRefundPOS(v === true)}
          />
        </label>
      </div>

      <div className="space-y-3 rounded-xl border p-4">
        <div className="flex items-center justify-between">
          <div>
            <p className="text-xs font-bold uppercase tracking-wider text-primary">
              Exchange Rates (1 Unit → {currency.toUpperCase() || "ETB"})
            </p>
            <p className="text-xs text-muted-foreground">
              Used for multi-currency dashboard aggregation and checkout conversion hints.
            </p>
          </div>
          <Button
            type="button"
            variant="outline"
            size="sm"
            onClick={() =>
              setRates((prev) => [...prev, { code: "", rate: "1" }])
            }
          >
            Add Currency
          </Button>
        </div>
        <div className="grid gap-2 sm:grid-cols-2">
          {rates.map((row, idx) => (
            <div key={idx} className="flex items-center gap-2">
              <Input
                value={row.code}
                onChange={(e) =>
                  setRates((prev) =>
                    prev.map((item, i) =>
                      i === idx
                        ? { ...item, code: e.target.value.toUpperCase() }
                        : item,
                    ),
                  )
                }
                placeholder="USD"
                maxLength={3}
                className="w-24 font-mono uppercase"
              />
              <Input
                type="number"
                step="0.01"
                min="0.0001"
                value={row.rate}
                onChange={(e) =>
                  setRates((prev) =>
                    prev.map((item, i) =>
                      i === idx ? { ...item, rate: e.target.value } : item,
                    ),
                  )
                }
                placeholder="168"
                className="font-mono"
              />
            </div>
          ))}
        </div>
      </div>

      <div className="flex justify-end gap-2">
        <Button
          type="button"
          variant="outline"
          className="rounded-full"
          onClick={() => {
            setCurrency(settings.default_currency)
            setPlatformFeeBps(String(settings.platform_fee_bps))
            setPayoutFeeBps(String(settings.payout_fee_bps))
            setTimezone(settings.timezone)
            setSupportEmail(settings.support_email ?? "")
            setPosCanScan(Boolean(settings.pos_can_scan))
            setRefundOnline(Boolean(settings.refund_enabled_for_online))
            setRefundPOS(Boolean(settings.refund_enabled_for_pos))
            onDone()
          }}
        >
          Cancel
        </Button>
        <Button
          type="submit"
          className="rounded-full px-6"
          disabled={saveMutation.isPending}
        >
          {saveMutation.isPending ? (
            <Loader2 className="h-4 w-4 animate-spin" />
          ) : (
            <Save className="h-4 w-4" />
          )}
          Save Settings
        </Button>
      </div>
    </form>
  )
}

export function AdminSettingsPage() {
  const { t } = useTranslation()
  const [isEditing, setIsEditing] = useState(false)
  const settingsQuery = useQuery({
    queryKey: ["admin-settings"],
    queryFn: financeApi.getSettings,
  })

  if (settingsQuery.isLoading || !settingsQuery.data) {
    return <Skeleton className="h-96 w-full max-w-2xl rounded-2xl" />
  }

  return (
    <div className="max-w-2xl space-y-6">
      <div>
        <h1 className="font-display text-3xl font-bold tracking-tight">
          {t("adminSettings.title", { defaultValue: "Platform Settings" })}
        </h1>
        <p className="mt-1 text-sm text-muted-foreground">
          {t("adminSettings.subtitle", {
            defaultValue:
              "Configure platform fees, currency, refund policies, and role permissions.",
          })}
        </p>
      </div>

      <Card className="rounded-2xl">
        <CardHeader className="flex flex-row items-start justify-between gap-4">
          <div>
            <CardTitle className="font-display flex items-center gap-2 text-lg">
              <Settings className="h-5 w-5 text-primary" />
              {t("adminSettings.cardTitle", {
                defaultValue: "General & Financial Configuration",
              })}
            </CardTitle>
            <CardDescription>
              {t("adminSettings.cardDesc", {
                defaultValue:
                  "Stored in PostgreSQL and applied immediately across the platform.",
              })}
            </CardDescription>
          </div>
          {!isEditing ? (
            <Button
              type="button"
              variant="outline"
              size="sm"
              className="rounded-full"
              onClick={() => setIsEditing(true)}
            >
              <Pencil className="h-3.5 w-3.5" />
              {t("adminSettings.editBtn", { defaultValue: "Edit Settings" })}
            </Button>
          ) : null}
        </CardHeader>
        <CardContent>
          <AdminSettingsForm
            key={settingsQuery.data.updated_at}
            settings={settingsQuery.data}
            isEditing={isEditing}
            onDone={() => setIsEditing(false)}
          />
        </CardContent>
      </Card>
    </div>
  )
}
