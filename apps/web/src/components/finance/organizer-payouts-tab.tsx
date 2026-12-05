import { useQuery } from "@tanstack/react-query"
import { Plus, Wallet, XCircle } from "lucide-react"
import { useState } from "react"
import { useTranslation } from "react-i18next"
import { toast } from "sonner"

import { Pagination } from "@/components/data/pagination"
import { ConfirmDialog } from "@/components/shared/confirm-dialog"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { financeApi, type PayoutRequest } from "@/lib/finance-api"
import { formatCurrency, formatDateTime } from "@/lib/format"

type OrganizerPayoutsTabProps = {
  payouts: PayoutRequest[]
  total: number
  page: number
  limit: number
  onPageChange: (page: number) => void
  onLimitChange: (limit: number) => void
  onRefresh: () => void
  onOpenRequestPayout: () => void
}

export function OrganizerPayoutsTab({
  payouts,
  total,
  page,
  limit,
  onPageChange,
  onLimitChange,
  onRefresh,
  onOpenRequestPayout,
}: OrganizerPayoutsTabProps) {
  const { t } = useTranslation()
  const [cancelTarget, setCancelTarget] = useState<PayoutRequest | null>(null)
  const [cancelling, setCancelling] = useState(false)

  const publicSettingsQuery = useQuery({
    queryKey: ["public-settings"],
    queryFn: () => financeApi.getPublicSettings(),
    staleTime: 60_000,
  })
  const defaultCurrency = publicSettingsQuery.data?.default_currency ?? "ETB"
  const exchangeRates = publicSettingsQuery.data?.exchange_rates

  async function handleConfirmCancel() {
    if (!cancelTarget) return
    setCancelling(true)
    try {
      await financeApi.cancelPayoutRequest(cancelTarget.id)
      toast.success(
        t("orgFinance.payoutCancelled", {
          defaultValue: "Payout request cancelled and funds released",
        }),
      )
      setCancelTarget(null)
      onRefresh()
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to cancel")
    } finally {
      setCancelling(false)
    }
  }

  return (
    <Card>
      <CardHeader className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <CardTitle className="text-base">
            {t("orgFinance.payoutRequests", {
              defaultValue: "Payout Requests",
            })}
          </CardTitle>
          <CardDescription>
            {t("orgFinance.payoutRequestsDesc", {
              defaultValue:
                "Track pending, approved, and rejected withdrawal requests.",
            })}
          </CardDescription>
        </div>
        <Button size="sm" onClick={onOpenRequestPayout}>
          <Plus className="mr-1.5 h-4 w-4" />
          {t("orgFinance.requestPayout", { defaultValue: "Request Payout" })}
        </Button>
      </CardHeader>
      <CardContent className="space-y-3">
        {payouts.length === 0 ? (
          <div className="flex flex-col items-center justify-center py-10 text-center text-muted-foreground">
            <Wallet className="mb-2 h-8 w-8 opacity-40" />
            <p className="text-sm">
              {t("orgFinance.noPayouts", {
                defaultValue: "No payout requests submitted yet.",
              })}
            </p>
          </div>
        ) : (
          <div className="space-y-2">
            {payouts.map((req) => (
              <div
                key={req.id}
                className="flex flex-wrap items-center justify-between gap-2 rounded-lg border p-3 text-sm"
              >
                <div>
                  <div className="flex flex-wrap items-center gap-2">
                    <span className="font-semibold">
                      {formatCurrency(req.amount_minor, req.currency)}
                    </span>
                    {req.currency !== defaultCurrency &&
                    exchangeRates?.[req.currency] ? (
                      <span className="text-xs text-muted-foreground">
                        (≈{" "}
                        {formatCurrency(
                          Math.round(
                            req.amount_minor * exchangeRates[req.currency],
                          ),
                          defaultCurrency,
                        )}
                        )
                      </span>
                    ) : null}
                    <span className="text-xs text-muted-foreground">
                      Requested {formatDateTime(req.requested_at)}
                    </span>
                  </div>
                  {req.disbursement_ref ? (
                    <p className="mt-1 font-mono text-xs text-muted-foreground">
                      Ref: {req.disbursement_ref}
                    </p>
                  ) : null}
                  {req.failure_reason ? (
                    <p className="mt-1 text-xs text-destructive">
                      Failure: {req.failure_reason}
                    </p>
                  ) : null}
                  {req.admin_notes ? (
                    <p className="mt-1 text-xs text-muted-foreground">
                      Admin note: {req.admin_notes}
                    </p>
                  ) : null}
                </div>
                <div className="flex items-center gap-2">
                  <Badge
                    variant={
                      req.status === "approved"
                        ? "default"
                        : req.status === "rejected" || req.status === "failed"
                          ? "destructive"
                          : "secondary"
                    }
                    className="capitalize"
                  >
                    {req.status}
                  </Badge>
                  {req.status === "pending" ? (
                    <Button
                      size="sm"
                      variant="outline"
                      onClick={() => setCancelTarget(req)}
                    >
                      <XCircle className="mr-1.5 h-3.5 w-3.5" />
                      {t("common.cancel", { defaultValue: "Cancel" })}
                    </Button>
                  ) : null}
                </div>
              </div>
            ))}
          </div>
        )}

        <Pagination
          page={page}
          limit={limit}
          total={total}
          onPageChange={onPageChange}
          onLimitChange={onLimitChange}
        />
      </CardContent>

      <ConfirmDialog
        open={Boolean(cancelTarget)}
        onOpenChange={(open) => {
          if (!open) setCancelTarget(null)
        }}
        title={t("orgFinance.confirmCancelPayoutTitle", {
          defaultValue: "Cancel payout request?",
        })}
        description={
          cancelTarget
            ? t("orgFinance.confirmCancelPayoutDesc", {
                amount: formatCurrency(
                  cancelTarget.amount_minor,
                  cancelTarget.currency,
                ),
                defaultValue: `Cancel your ${formatCurrency(cancelTarget.amount_minor, cancelTarget.currency)} payout request and release the reserved funds back to your available balance?`,
              })
            : ""
        }
        confirmLabel={t("orgFinance.confirmCancelPayoutBtn", {
          defaultValue: "Yes, Cancel Payout",
        })}
        variant="destructive"
        loading={cancelling}
        onConfirm={handleConfirmCancel}
      />
    </Card>
  )
}
