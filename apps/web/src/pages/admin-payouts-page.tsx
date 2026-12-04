import { CheckCircle2, ShieldCheck, XCircle } from "lucide-react"
import { useEffect, useState } from "react"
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
import { Input } from "@/components/ui/input"
import { Skeleton } from "@/components/ui/skeleton"
import {
  financeApi,
  type LedgerEntry,
  type PayoutRequest,
  type ReconciliationReport,
} from "@/lib/finance-api"
import { formatCurrency, formatDateTime } from "@/lib/format"

export function AdminPayoutsPage() {
  const [statusFilter, setStatusFilter] = useState("pending")
  const [refreshTick, setRefreshTick] = useState(0)
  const [payouts, setPayouts] = useState<PayoutRequest[]>([])
  const [ledger, setLedger] = useState<LedgerEntry[]>([])
  const [recon, setRecon] = useState<ReconciliationReport | null>(null)
  const [notes, setNotes] = useState<Record<string, string>>({})
  const [loading, setLoading] = useState(true)
  const [actingId, setActingId] = useState<string | null>(null)

  useEffect(() => {
    let active = true
    async function load() {
      try {
        setLoading(true)
        const [payRes, ledRes, recRes] = await Promise.all([
          financeApi.listAdminPayouts(statusFilter || undefined, 1, 30),
          financeApi.listAdminLedger(1, 25),
          financeApi.reconcilePlatform(),
        ])
        if (!active) return
        setPayouts(payRes.data ?? [])
        setLedger(ledRes.data ?? [])
        setRecon(recRes)
      } catch (err) {
        if (!active) return
        toast.error(err instanceof Error ? err.message : "Failed to load payouts")
      } finally {
        if (active) setLoading(false)
      }
    }
    void load()
    return () => {
      active = false
    }
  }, [statusFilter, refreshTick])

  async function handleReview(id: string, action: "approve" | "reject") {
    setActingId(id)
    try {
      const note = notes[id]?.trim() || undefined
      if (action === "approve") {
        await financeApi.approvePayout(id, note)
        toast.success("Payout approved and posted to ledger")
      } else {
        await financeApi.rejectPayout(id, note)
        toast.success("Payout rejected and balance reservation released")
      }
      setRefreshTick((n) => n + 1)
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Action failed")
    } finally {
      setActingId(null)
    }
  }

  return (
    <div className="container space-y-6 py-10">
      <div className="flex flex-col justify-between gap-4 sm:flex-row sm:items-center">
        <div>
          <h1 className="text-3xl font-bold tracking-tight">
            Admin Payouts & Ledger
          </h1>
          <p className="mt-1 text-muted-foreground">
            Approve or reject organizer payout requests and inspect double-entry
            reconciliation.
          </p>
        </div>
        {recon ? (
          <Badge
            variant={recon.is_reconciled ? "default" : "destructive"}
            className="w-fit gap-1.5 px-3 py-1"
          >
            <ShieldCheck className="h-4 w-4" />
            {recon.is_reconciled
              ? "Ledger Reconciled"
              : "Reconciliation Mismatch"}
          </Badge>
        ) : null}
      </div>

      {recon ? (
        <div className="grid gap-4 sm:grid-cols-3">
          <Card>
            <CardHeader className="pb-2">
              <CardDescription>Total Platform Revenue</CardDescription>
              <CardTitle className="text-2xl">
                {formatCurrency(recon.total_platform_revenue_minor)}
              </CardTitle>
            </CardHeader>
          </Card>
          <Card>
            <CardHeader className="pb-2">
              <CardDescription>Organizer Payable (Ledger)</CardDescription>
              <CardTitle className="text-2xl">
                {formatCurrency(recon.organizer_ledger_payable_minor)}
              </CardTitle>
            </CardHeader>
          </Card>
          <Card>
            <CardHeader className="pb-2">
              <CardDescription>Organizer Balances (Snapshot)</CardDescription>
              <CardTitle className="text-2xl">
                {formatCurrency(recon.organizer_snapshot_balance_minor)}
              </CardTitle>
            </CardHeader>
          </Card>
        </div>
      ) : null}

      <div className="flex flex-wrap gap-2">
        {["pending", "approved", "rejected", ""].map((s) => (
          <Button
            key={s || "all"}
            size="sm"
            variant={statusFilter === s ? "default" : "outline"}
            onClick={() => setStatusFilter(s)}
            className="capitalize"
          >
            {s || "All"}
          </Button>
        ))}
      </div>

      {loading ? (
        <div className="space-y-3">
          {[1, 2, 3].map((i) => (
            <Skeleton key={i} className="h-24" />
          ))}
        </div>
      ) : payouts.length === 0 ? (
        <Card>
          <CardContent className="py-8 text-center text-sm text-muted-foreground">
            No payout requests matching this filter.
          </CardContent>
        </Card>
      ) : (
        <div className="space-y-3">
          {payouts.map((req) => (
            <Card key={req.id}>
              <CardContent className="flex flex-col justify-between gap-4 p-5 md:flex-row md:items-center">
                <div className="space-y-1 text-sm">
                  <div className="flex items-center gap-2">
                    <span className="text-lg font-bold">
                      {formatCurrency(req.amount_minor, req.currency)}
                    </span>
                    <Badge
                      variant={
                        req.status === "approved"
                          ? "default"
                          : req.status === "rejected"
                            ? "destructive"
                            : "secondary"
                      }
                      className="capitalize"
                    >
                      {req.status}
                    </Badge>
                  </div>
                  <p className="text-xs text-muted-foreground">
                    Organizer: {req.organizer_id.slice(0, 8)} · Account:{" "}
                    {req.payout_account_id.slice(0, 8)} · Requested{" "}
                    {formatDateTime(req.requested_at)}
                  </p>
                  {req.admin_notes ? (
                    <p className="text-xs text-muted-foreground">
                      Notes: {req.admin_notes}
                    </p>
                  ) : null}
                </div>

                {req.status === "pending" ? (
                  <div className="flex flex-wrap items-center gap-2">
                    <Input
                      placeholder="Optional admin notes"
                      value={notes[req.id] ?? ""}
                      onChange={(e) =>
                        setNotes((prev) => ({
                          ...prev,
                          [req.id]: e.target.value,
                        }))
                      }
                      className="w-48"
                    />
                    <Button
                      size="sm"
                      disabled={actingId === req.id}
                      onClick={() => void handleReview(req.id, "approve")}
                    >
                      <CheckCircle2 className="h-4 w-4" />
                      Approve
                    </Button>
                    <Button
                      size="sm"
                      variant="destructive"
                      disabled={actingId === req.id}
                      onClick={() => void handleReview(req.id, "reject")}
                    >
                      <XCircle className="h-4 w-4" />
                      Reject
                    </Button>
                  </div>
                ) : null}
              </CardContent>
            </Card>
          ))}
        </div>
      )}

      <Card>
        <CardHeader>
          <CardTitle className="text-base">Recent Platform Ledger</CardTitle>
        </CardHeader>
        <CardContent className="space-y-2 text-sm">
          {ledger.length === 0 ? (
            <p className="text-muted-foreground">No ledger entries recorded.</p>
          ) : (
            ledger.map((e) => (
              <div
                key={e.id}
                className="flex flex-wrap items-center justify-between gap-2 rounded-lg border p-3"
              >
                <div>
                  <Badge variant="outline" className="mr-2">
                    {e.account_type}
                  </Badge>
                  <span>{e.description}</span>
                </div>
                <span className="font-mono font-semibold">
                  {e.amount_minor >= 0 ? "+" : ""}
                  {formatCurrency(e.amount_minor, e.currency)}
                </span>
              </div>
            ))
          )}
        </CardContent>
      </Card>
    </div>
  )
}

