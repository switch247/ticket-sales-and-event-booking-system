import { useQuery } from "@tanstack/react-query"
import { Loader2, Plus, Wallet } from "lucide-react"
import { useState, type FormEvent } from "react"
import { useTranslation } from "react-i18next"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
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
import {
  financeApi,
  type OrganizerBalance,
  type PayoutAccount,
} from "@/lib/finance-api"
import { formatCurrency } from "@/lib/format"

type RequestPayoutModalProps = {
  open: boolean
  onOpenChange: (open: boolean) => void
  currency: string
  availableMinor: number
  balances?: OrganizerBalance[]
  accounts: PayoutAccount[]
  selectedAccountId: string
  onSelectAccountId: (id: string) => void
  onSubmitted: () => void
  onOpenAddAccount: () => void
}

export function RequestPayoutModal({
  open,
  onOpenChange,
  currency,
  availableMinor,
  balances = [],
  accounts,
  selectedAccountId,
  onSelectAccountId,
  onSubmitted,
  onOpenAddAccount,
}: RequestPayoutModalProps) {
  const { t } = useTranslation()
  const [selectedCurrency, setSelectedCurrency] = useState(currency)
  const [amountETB, setAmountETB] = useState("")
  const [submitting, setSubmitting] = useState(false)

  const publicSettingsQuery = useQuery({
    queryKey: ["public-settings"],
    queryFn: () => financeApi.getPublicSettings(),
    staleTime: 60_000,
  })
  const defaultCurrency = publicSettingsQuery.data?.default_currency ?? "ETB"
  const exchangeRates = publicSettingsQuery.data?.exchange_rates

  const activeCurrency =
    balances.find((b) => b.currency === selectedCurrency)?.currency ??
    balances[0]?.currency ??
    currency
  const activeAvailableMinor =
    balances.find((b) => b.currency === activeCurrency)?.available_minor ??
    availableMinor
  const rateToDefault =
    activeCurrency !== defaultCurrency ? exchangeRates?.[activeCurrency] : undefined
  const parsedAmount = Number(amountETB)
  const convertedDefaultMinor =
    rateToDefault && Number.isFinite(parsedAmount) && parsedAmount > 0
      ? Math.round(parsedAmount * rateToDefault * 100)
      : null

  async function handleSubmit(e: FormEvent) {
    e.preventDefault()
    const amountMinor = Math.round(Number(amountETB) * 100)
    if (
      !selectedAccountId ||
      !Number.isFinite(amountMinor) ||
      amountMinor <= 0
    ) {
      toast.error(
        t("orgFinance.invalidPayoutInput", {
          defaultValue: "Select an account and enter a valid positive amount",
        }),
      )
      return
    }
    setSubmitting(true)
    try {
      await financeApi.createPayoutRequest({
        payout_account_id: selectedAccountId,
        amount_minor: amountMinor,
        currency: activeCurrency,
        idempotency_key: `payout-${selectedAccountId}-${activeCurrency}-${Date.now()}`,
      })
      toast.success(
        t("orgFinance.payoutSubmitted", {
          defaultValue: "Payout request submitted",
        }),
      )
      setAmountETB("")
      onSubmitted()
      onOpenChange(false)
    } catch (err) {
      toast.error(
        err instanceof Error
          ? err.message
          : t("orgFinance.payoutSubmitFailed", {
              defaultValue: "Failed to submit payout request",
            }),
      )
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            <Wallet className="h-4 w-4 text-primary" />
            {t("orgFinance.requestPayout", { defaultValue: "Request Payout" })}
          </DialogTitle>
          <DialogDescription>
            {t("orgFinance.requestPayoutDesc", {
              defaultValue:
                "Withdraw from your available balance to a saved Ethiopian bank or mobile wallet.",
            })}{" "}
            ({t("orgFinance.availableLabel", { defaultValue: "Available" })}:{" "}
            <span className="font-semibold text-foreground">
              {formatCurrency(activeAvailableMinor, activeCurrency)}
            </span>
            )
          </DialogDescription>
        </DialogHeader>

        <form onSubmit={(e) => void handleSubmit(e)} className="space-y-4">
          {balances.length > 1 ? (
            <div className="space-y-2">
              <Label htmlFor="payout-currency">
                {t("orgFinance.payoutCurrency", { defaultValue: "Currency" })}
              </Label>
              <select
                id="payout-currency"
                value={activeCurrency}
                onChange={(e) => setSelectedCurrency(e.target.value)}
                className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
              >
                {balances.map((b) => (
                  <option key={b.currency} value={b.currency}>
                    {b.currency} — Available:{" "}
                    {formatCurrency(b.available_minor, b.currency)}
                  </option>
                ))}
              </select>
            </div>
          ) : null}
          <div className="space-y-2">
            <div className="flex items-center justify-between gap-2">
              <Label htmlFor="payout-account">
                {t("orgFinance.destinationAccount", {
                  defaultValue: "Destination Account",
                })}
              </Label>
              {accounts.length === 0 ? (
                <Button
                  type="button"
                  variant="link"
                  size="sm"
                  className="h-auto p-0 text-xs"
                  onClick={() => {
                    onOpenChange(false)
                    onOpenAddAccount()
                  }}
                >
                  <Plus className="mr-1 h-3 w-3" />
                  {t("orgFinance.addAccountBtn", {
                    defaultValue: "Add account",
                  })}
                </Button>
              ) : null}
            </div>
            <select
              id="payout-account"
              aria-label="Destination Account"
              value={selectedAccountId}
              onChange={(e) => onSelectAccountId(e.target.value)}
              className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
            >
              <option value="">Select payout account</option>
              {accounts.map((acc) => (
                <option key={acc.id} value={acc.id}>
                  {acc.label} — {acc.bank_name ?? acc.bank_code} (••••
                  {acc.account_number_last4})
                </option>
              ))}
            </select>
          </div>

          <div className="space-y-2">
            <Label htmlFor="payout-amount">
              {t("orgFinance.amountCurrency", {
                currency: activeCurrency,
                defaultValue: `Amount (${activeCurrency})`,
              })}
            </Label>
            <Input
              id="payout-amount"
              type="number"
              step="0.01"
              min="1"
              placeholder="1000.00"
              value={amountETB}
              onChange={(e) => setAmountETB(e.target.value)}
            />
            {rateToDefault ? (
              <p className="text-xs text-muted-foreground">
                {convertedDefaultMinor !== null
                  ? `≈ ${formatCurrency(convertedDefaultMinor, defaultCurrency)} `
                  : ""}
                (1 {activeCurrency} = {rateToDefault.toFixed(2)} {defaultCurrency})
              </p>
            ) : null}
          </div>

          <DialogFooter>
            <Button
              type="button"
              variant="outline"
              onClick={() => onOpenChange(false)}
              disabled={submitting}
            >
              {t("common.cancel", { defaultValue: "Cancel" })}
            </Button>
            <Button
              type="submit"
              disabled={submitting || accounts.length === 0}
            >
              {submitting ? (
                <Loader2 className="mr-2 h-4 w-4 animate-spin" />
              ) : null}
              {t("orgFinance.submitPayoutRequest", {
                defaultValue: "Submit Payout Request",
              })}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
