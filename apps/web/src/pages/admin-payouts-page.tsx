import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { CheckCircle2, Loader2, XCircle } from "lucide-react"
import { useState } from "react"
import { useTranslation } from "react-i18next"
import { toast } from "sonner"

import { DataTable, type DataColumn } from "@/components/data/data-table"
import { Pagination } from "@/components/data/pagination"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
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
import { financeApi, type PayoutRequest } from "@/lib/finance-api"
import { formatCurrency, formatDateTime } from "@/lib/format"

export function AdminPayoutsPage() {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const [status, setStatus] = useState("pending")
  const [page, setPage] = useState(1)
  const [limit, setLimit] = useState(20)
  const [approveTarget, setApproveTarget] = useState<PayoutRequest | null>(null)
  const [approveNotes, setApproveNotes] = useState("")
  const [simulateOutcome, setSimulateOutcome] = useState<
    "succeed" | "bank_timeout" | "account_mismatch"
  >("succeed")
  const [asyncMode, setAsyncMode] = useState(false)
  const [rejectTarget, setRejectTarget] = useState<PayoutRequest | null>(null)
  const [rejectNotes, setRejectNotes] = useState("")

  const publicSettingsQuery = useQuery({
    queryKey: ["public-settings"],
    queryFn: () => financeApi.getPublicSettings(),
    staleTime: 60_000,
  })
  const defaultCurrency = publicSettingsQuery.data?.default_currency ?? "ETB"
  const exchangeRates = publicSettingsQuery.data?.exchange_rates

  const payoutsQuery = useQuery({
    queryKey: ["admin-payouts", status, page, limit],
    queryFn: () =>
      financeApi.listAdminPayouts(status || undefined, page, limit),
  })

  const approveMutation = useMutation({
    mutationFn: (vars: {
      id: string
      notes?: string
      outcome: "succeed" | "bank_timeout" | "account_mismatch"
      asyncMode: boolean
    }) =>
      financeApi.approvePayout(
        vars.id,
        vars.notes,
        vars.outcome,
        vars.asyncMode,
      ),
    onSuccess: async (res) => {
      if (res.status === "processing") {
        toast.info("Payout queued for asynchronous disbursement")
      } else if (res.status === "failed") {
        toast.error(res.failure_reason || "Simulated disbursement failed")
      } else {
        toast.success("Payout approved and posted to ledger")
      }
      setApproveTarget(null)
      setApproveNotes("")
      setSimulateOutcome("succeed")
      setAsyncMode(false)
      await queryClient.invalidateQueries({ queryKey: ["admin-payouts"] })
      await queryClient.invalidateQueries({ queryKey: ["admin-dashboard"] })
    },
    onError: (err) => {
      toast.error(err instanceof Error ? err.message : "Failed to approve")
    },
  })

  const rejectMutation = useMutation({
    mutationFn: (vars: { id: string; notes?: string }) =>
      financeApi.rejectPayout(vars.id, vars.notes),
    onSuccess: async () => {
      toast.success("Payout rejected and reserved balance released")
      setRejectTarget(null)
      setRejectNotes("")
      await queryClient.invalidateQueries({ queryKey: ["admin-payouts"] })
      await queryClient.invalidateQueries({ queryKey: ["admin-dashboard"] })
    },
    onError: (err) => {
      toast.error(err instanceof Error ? err.message : "Failed to reject")
    },
  })

  const payouts = payoutsQuery.data?.data ?? []
  const total = payoutsQuery.data?.meta?.total ?? 0

  const columns: DataColumn<PayoutRequest>[] = [
    {
      key: "organizer",
      header: "Organizer",
      render: (p) => (
        <span className="font-mono text-xs">{p.organizer_id.slice(0, 8)}</span>
      ),
    },
    {
      key: "amount",
      header: "Amount",
      render: (p) => {
        const rate =
          p.currency !== defaultCurrency ? exchangeRates?.[p.currency] : undefined
        return (
          <div>
            <span className="font-semibold">
              {formatCurrency(p.amount_minor, p.currency)}
            </span>
            {rate ? (
              <p className="text-xs text-muted-foreground">
                ≈ {formatCurrency(Math.round(p.amount_minor * rate), defaultCurrency)}
              </p>
            ) : null}
          </div>
        )
      },
    },
    {
      key: "status",
      header: "Status",
      render: (p) => (
        <Badge
          variant={
            p.status === "approved"
              ? "default"
              : p.status === "rejected" || p.status === "failed"
                ? "destructive"
                : "secondary"
          }
          className="rounded-full capitalize"
        >
          {p.status}
        </Badge>
      ),
    },
    {
      key: "requested",
      header: "Requested",
      render: (p) => (
        <span className="text-xs text-muted-foreground">
          {formatDateTime(p.requested_at)}
        </span>
      ),
    },
    {
      key: "notes",
      header: "Notes / Reference",
      render: (p) => (
        <div className="space-y-0.5 text-xs text-muted-foreground">
          <p>{p.admin_notes ?? "—"}</p>
          {p.disbursement_ref ? (
            <p className="font-mono text-[11px]">Ref: {p.disbursement_ref}</p>
          ) : null}
          {p.failure_reason ? (
            <p className="text-destructive">{p.failure_reason}</p>
          ) : null}
        </div>
      ),
    },
    {
      key: "actions",
      header: "",
      className: "text-right",
      render: (p) =>
        p.status === "pending" ? (
          <div className="flex justify-end gap-2">
            <Button
              size="sm"
              className="rounded-full"
              disabled={approveMutation.isPending}
              onClick={() => setApproveTarget(p)}
            >
              <CheckCircle2 className="h-3.5 w-3.5" />
              Approve
            </Button>
            <Button
              size="sm"
              variant="destructive"
              className="rounded-full"
              onClick={() => {
                setRejectTarget(p)
                setRejectNotes("")
              }}
            >
              <XCircle className="h-3.5 w-3.5" />
              Reject
            </Button>
          </div>
        ) : null,
    },
  ]

  return (
    <div className="space-y-6">
      <div>
        <h1 className="font-display text-3xl font-bold tracking-tight">
          {t("adminPayouts.title", { defaultValue: "Organizer Payouts" })}
        </h1>
        <p className="mt-1 text-sm text-muted-foreground">
          {t("adminPayouts.subtitle", {
            defaultValue: "Review, approve, or reject organizer payout requests.",
          })}
        </p>
      </div>

      <Card className="rounded-2xl">
        <CardHeader className="flex flex-col justify-between gap-3 sm:flex-row sm:items-center">
          <CardTitle className="font-display text-lg">
            {t("adminPayouts.requests", { defaultValue: "Payout Requests" })} ({total})
          </CardTitle>
          <div className="flex flex-wrap gap-1.5">
            {["pending", "processing", "approved", "failed", "rejected", "cancelled", ""].map((st) => (
              <Button
                key={st || "all"}
                size="sm"
                variant={status === st ? "default" : "outline"}
                className="rounded-full capitalize"
                onClick={() => {
                  setStatus(st)
                  setPage(1)
                }}
              >
                {st || "All"}
              </Button>
            ))}
          </div>
        </CardHeader>
        <CardContent>
          <DataTable
            columns={columns}
            rows={payouts}
            rowKey={(p) => p.id}
            loading={payoutsQuery.isLoading}
            emptyTitle="No payout requests"
          />
          <Pagination
            page={page}
            limit={limit}
            total={total}
            onPageChange={setPage}
            onLimitChange={setLimit}
          />
        </CardContent>
      </Card>

      <Dialog
        open={Boolean(approveTarget)}
        onOpenChange={(open) => {
          if (!open) setApproveTarget(null)
        }}
      >
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Approve & Disburse Payout</DialogTitle>
            <DialogDescription>
              {approveTarget ? (
                <>
                  Disburse{" "}
                  <span className="font-semibold text-foreground">
                    {formatCurrency(
                      approveTarget.amount_minor,
                      approveTarget.currency,
                    )}
                  </span>
                  {approveTarget.currency !== defaultCurrency &&
                  exchangeRates?.[approveTarget.currency]
                    ? ` (≈ ${formatCurrency(
                        Math.round(
                          approveTarget.amount_minor *
                            exchangeRates[approveTarget.currency],
                        ),
                        defaultCurrency,
                      )} at 1 ${approveTarget.currency} = ${exchangeRates[
                        approveTarget.currency
                      ].toFixed(2)} ${defaultCurrency})`
                    : ""}
                  .
                </>
              ) : (
                ""
              )}
            </DialogDescription>
          </DialogHeader>
          <form
            className="space-y-4"
            onSubmit={(e) => {
              e.preventDefault()
              if (!approveTarget) return
              approveMutation.mutate({
                id: approveTarget.id,
                notes: approveNotes.trim() || undefined,
                outcome: simulateOutcome,
                asyncMode,
              })
            }}
          >
            <div className="space-y-2">
              <Label htmlFor="approve-outcome">
                Simulated Gateway Outcome
              </Label>
              <select
                id="approve-outcome"
                value={simulateOutcome}
                onChange={(e) =>
                  setSimulateOutcome(
                    e.target.value as
                      | "succeed"
                      | "bank_timeout"
                      | "account_mismatch",
                  )
                }
                className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
              >
                <option value="succeed">Succeed (Instant / Async Settlement)</option>
                <option value="bank_timeout">Simulate Bank Timeout (Fail & Release)</option>
                <option value="account_mismatch">Simulate Account Mismatch (Fail & Release)</option>
              </select>
            </div>
            <label className="flex items-center gap-2 text-sm">
              <input
                type="checkbox"
                checked={asyncMode}
                onChange={(e) => setAsyncMode(e.target.checked)}
                className="h-4 w-4 rounded border-input"
              />
              Process asynchronously (starts in processing state)
            </label>
            <div className="space-y-2">
              <Label htmlFor="approve-notes">Administrator Notes</Label>
              <Input
                id="approve-notes"
                value={approveNotes}
                onChange={(e) => setApproveNotes(e.target.value)}
                placeholder="Optional settlement note"
              />
            </div>
            <DialogFooter>
              <Button
                type="button"
                variant="ghost"
                onClick={() => setApproveTarget(null)}
              >
                Cancel
              </Button>
              <Button type="submit" disabled={approveMutation.isPending}>
                {approveMutation.isPending ? (
                  <Loader2 className="h-4 w-4 animate-spin" />
                ) : null}
                Confirm Disbursement
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>

      <Dialog
        open={Boolean(rejectTarget)}
        onOpenChange={(open) => {
          if (!open) setRejectTarget(null)
        }}
      >
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Reject Payout Request</DialogTitle>
            <DialogDescription>
              Provide an optional note explaining why this payout was rejected.
            </DialogDescription>
          </DialogHeader>
          <form
            className="space-y-4"
            onSubmit={(e) => {
              e.preventDefault()
              if (!rejectTarget) return
              rejectMutation.mutate({
                id: rejectTarget.id,
                notes: rejectNotes.trim() || undefined,
              })
            }}
          >
            <div className="space-y-2">
              <Label htmlFor="reject-notes">Administrator Notes</Label>
              <Input
                id="reject-notes"
                value={rejectNotes}
                onChange={(e) => setRejectNotes(e.target.value)}
                placeholder="Invalid bank details"
              />
            </div>
            <DialogFooter>
              <Button
                type="button"
                variant="ghost"
                onClick={() => setRejectTarget(null)}
              >
                Cancel
              </Button>
              <Button
                type="submit"
                variant="destructive"
                disabled={rejectMutation.isPending}
              >
                {rejectMutation.isPending ? (
                  <Loader2 className="h-4 w-4 animate-spin" />
                ) : null}
                Reject Payout
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>
    </div>
  )
}
