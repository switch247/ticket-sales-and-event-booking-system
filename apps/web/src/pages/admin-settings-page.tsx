import { Loader2, Save } from "lucide-react"
import { useEffect, useState, type FormEvent } from "react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Skeleton } from "@/components/ui/skeleton"
import { financeApi, type PayoutAccountSchema } from "@/lib/finance-api"

export function AdminSettingsPage() {
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)
  const [currency, setCurrency] = useState("ETB")
  const [platformFeeBPS, setPlatformFeeBPS] = useState(500)
  const [payoutFeeBPS, setPayoutFeeBPS] = useState(0)
  const [timezone, setTimezone] = useState("Africa/Addis_Ababa")
  const [supportEmail, setSupportEmail] = useState("")
  const [schemaText, setSchemaText] = useState("{}")

  useEffect(() => {
    let active = true
    async function load() {
      try {
        setLoading(true)
        const s = await financeApi.getSettings()
        if (!active) return
        setCurrency(s.default_currency)
        setPlatformFeeBPS(s.platform_fee_bps)
        setPayoutFeeBPS(s.payout_fee_bps)
        setTimezone(s.timezone)
        setSupportEmail(s.support_email ?? "")
        setSchemaText(JSON.stringify(s.payout_account_schema ?? {}, null, 2))
      } catch (err) {
        if (!active) return
        toast.error(
          err instanceof Error ? err.message : "Failed to load settings",
        )
      } finally {
        if (active) setLoading(false)
      }
    }
    void load()
    return () => {
      active = false
    }
  }, [])

  async function handleSave(e: FormEvent) {
    e.preventDefault()
    let parsedSchema: PayoutAccountSchema
    try {
      parsedSchema = JSON.parse(schemaText) as PayoutAccountSchema
    } catch {
      toast.error("Payout account schema must be valid JSON")
      return
    }

    setSaving(true)
    try {
      await financeApi.updateSettings({
        default_currency: currency.toUpperCase(),
        platform_fee_bps: Number(platformFeeBPS),
        payout_fee_bps: Number(payoutFeeBPS),
        timezone,
        support_email: supportEmail,
        payout_account_schema: parsedSchema,
      })
      toast.success("Platform settings saved")
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to save settings")
    } finally {
      setSaving(false)
    }
  }

  if (loading) {
    return (
      <div className="container space-y-4 py-10">
        <Skeleton className="h-8 w-56" />
        <Skeleton className="h-96 w-full" />
      </div>
    )
  }

  return (
    <div className="container max-w-3xl space-y-6 py-10">
      <div>
        <h1 className="text-3xl font-bold tracking-tight">Platform Settings</h1>
        <p className="mt-1 text-muted-foreground">
          Configure platform commission rates, payout fees, and the Ethiopian
          bank/wallet payout schema.
        </p>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Fees & Payout Configuration</CardTitle>
          <CardDescription>
            Fee updates apply to new bookings only; historical bookings preserve
            their original fee snapshot.
          </CardDescription>
        </CardHeader>
        <CardContent>
          <form onSubmit={(e) => void handleSave(e)} className="space-y-4">
            <div className="grid gap-4 sm:grid-cols-2">
              <div className="space-y-1">
                <Label htmlFor="platformFeeBPS">
                  Platform Fee (basis points, 500 = 5%)
                </Label>
                <Input
                  id="platformFeeBPS"
                  type="number"
                  min={0}
                  max={10000}
                  value={platformFeeBPS}
                  onChange={(e) => setPlatformFeeBPS(Number(e.target.value))}
                />
              </div>
              <div className="space-y-1">
                <Label htmlFor="payoutFeeBPS">Payout Fee (basis points)</Label>
                <Input
                  id="payoutFeeBPS"
                  type="number"
                  min={0}
                  max={10000}
                  value={payoutFeeBPS}
                  onChange={(e) => setPayoutFeeBPS(Number(e.target.value))}
                />
              </div>
              <div className="space-y-1">
                <Label htmlFor="currency">Default Currency</Label>
                <Input
                  id="currency"
                  maxLength={3}
                  value={currency}
                  onChange={(e) => setCurrency(e.target.value)}
                />
              </div>
              <div className="space-y-1">
                <Label htmlFor="timezone">Timezone</Label>
                <Input
                  id="timezone"
                  value={timezone}
                  onChange={(e) => setTimezone(e.target.value)}
                />
              </div>
            </div>

            <div className="space-y-1">
              <Label htmlFor="supportEmail">Support Email</Label>
              <Input
                id="supportEmail"
                type="email"
                placeholder="support@ticketflow.local"
                value={supportEmail}
                onChange={(e) => setSupportEmail(e.target.value)}
              />
            </div>

            <div className="space-y-1">
              <Label htmlFor="payoutSchema">
                Payout Account Schema (Ethiopian Banks & Wallets JSON)
              </Label>
              <textarea
                id="payoutSchema"
                rows={12}
                value={schemaText}
                onChange={(e) => setSchemaText(e.target.value)}
                className="w-full rounded-md border border-input bg-background p-3 font-mono text-xs"
              />
            </div>

            <Button type="submit" disabled={saving}>
              {saving ? (
                <Loader2 className="h-4 w-4 animate-spin" />
              ) : (
                <Save className="h-4 w-4" />
              )}
              Save Settings
            </Button>
          </form>
        </CardContent>
      </Card>
    </div>
  )
}

