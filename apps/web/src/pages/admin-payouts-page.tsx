import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { CheckCircle2, Loader2, XCircle } from "lucide-react"
import { useState } from "react"
import { useTranslation } from "react-i18next"
import { toast } from "sonner"

import { DataTable, type DataColumn } from "@/components/data/data-table"
import { Pagination } from "@/components/data/pagination"
import { ConfirmDialog } from "@/components/shared/confirm-dialog"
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
  const [rejectTarget, setRejectTarget] = useState<PayoutRequest | null>(null)
  const [rejectNotes, setRejectNotes] = useState("")

  const payoutsQuery = useQuery({
    queryKey: ["admin-payouts", status, page, limit],
    queryFn: () =>
      financeApi.listAdminPayouts(status || undefined, page, limit),
  })

  const approveMutation = useMutation({
    mutationFn: (id: string) => financeApi.approvePayout(id),
    onSuccess: async () => {
      toast.success("Payout approved and posted to ledger")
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
      render: (p) => (
        <span className="font-semibold">
          {formatCurrency(p.amount_minor, p.currency)}
        </span>
      ),
    },
    {
      key: "status",
      header: "Status",
      render: (p) => (
        <Badge
          variant={
            p.status === "approved"
              ? "default"
              : p.status === "rejected"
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
      header: "Notes",
      render: (p) => (
        <span className="text-xs text-muted-foreground">
          {p.admin_notes ?? "—"}
        </span>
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
            {["pending", "approved", "rejected", "cancelled", ""].map((st) => (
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

      <ConfirmDialog
        open={Boolean(approveTarget)}
        onOpenChange={(open) => {
          if (!open) setApproveTarget(null)
        }}
        title="Approve payout request?"
        description={
          approveTarget
            ? `Approve ${formatCurrency(approveTarget.amount_minor, approveTarget.currency)} payout and post the disbursement to the ledger?`
            : ""
        }
        confirmLabel="Approve Payout"
        loading={approveMutation.isPending}
        onConfirm={async () => {
          if (!approveTarget) return
          await approveMutation.mutateAsync(approveTarget.id)
          setApproveTarget(null)
        }}
      />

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
