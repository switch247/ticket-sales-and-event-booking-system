import { Building2, Plus, Trash2, Wallet } from "lucide-react"
import { useState } from "react"
import { useTranslation } from "react-i18next"
import { toast } from "sonner"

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
import { financeApi, type PayoutAccount } from "@/lib/finance-api"

type OrganizerAccountsTabProps = {
  accounts: PayoutAccount[]
  onOpenAddAccount: () => void
  onRefresh: () => void
}

export function OrganizerAccountsTab({
  accounts,
  onOpenAddAccount,
  onRefresh,
}: OrganizerAccountsTabProps) {
  const { t } = useTranslation()
  const [removeTarget, setRemoveTarget] = useState<PayoutAccount | null>(null)
  const [removing, setRemoving] = useState(false)

  async function handleConfirmDeactivate() {
    if (!removeTarget) return
    setRemoving(true)
    try {
      await financeApi.deactivatePayoutAccount(removeTarget.id)
      toast.success(
        t("orgFinance.accountRemoved", {
          defaultValue: "Payout account removed",
        }),
      )
      setRemoveTarget(null)
      onRefresh()
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to remove")
    } finally {
      setRemoving(false)
    }
  }

  return (
    <Card>
      <CardHeader className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <CardTitle className="text-base">
            {t("orgFinance.savedAccounts", {
              defaultValue: "Saved Payout Accounts",
            })}
          </CardTitle>
          <CardDescription>
            {t("orgFinance.savedAccountsDesc", {
              defaultValue:
                "Manage Ethiopian bank accounts and mobile wallets used for withdrawals.",
            })}
          </CardDescription>
        </div>
        <Button size="sm" onClick={onOpenAddAccount}>
          <Plus className="mr-1.5 h-4 w-4" />
          {t("orgFinance.addAccountTitle", {
            defaultValue: "Add Payout Account",
          })}
        </Button>
      </CardHeader>
      <CardContent className="space-y-2">
        {accounts.length === 0 ? (
          <div className="flex flex-col items-center justify-center py-10 text-center text-muted-foreground">
            <Wallet className="mb-2 h-8 w-8 opacity-40" />
            <p className="text-sm">
              {t("orgFinance.noAccounts", {
                defaultValue: "No payout accounts configured yet.",
              })}
            </p>
          </div>
        ) : (
          accounts.map((acc) => (
            <div
              key={acc.id}
              className="flex flex-wrap items-center justify-between gap-2 rounded-lg border p-3 text-sm"
            >
              <div className="flex items-center gap-3">
                <div className="flex h-9 w-9 items-center justify-center rounded-lg bg-muted">
                  {acc.account_type === "wallet" ? (
                    <Wallet className="h-4 w-4 text-muted-foreground" />
                  ) : (
                    <Building2 className="h-4 w-4 text-muted-foreground" />
                  )}
                </div>
                <div>
                  <p className="font-semibold">{acc.label}</p>
                  <p className="text-xs text-muted-foreground">
                    {acc.bank_name ?? acc.bank_code} · {acc.account_name} · ••••
                    {acc.account_number_last4}
                  </p>
                </div>
              </div>
              <div className="flex items-center gap-2">
                <Badge variant="outline" className="capitalize">
                  {acc.account_type}
                </Badge>
                {acc.is_default ? <Badge>Default</Badge> : null}
                <Button
                  size="icon"
                  variant="ghost"
                  aria-label="Remove account"
                  onClick={() => setRemoveTarget(acc)}
                >
                  <Trash2 className="h-4 w-4 text-destructive" />
                </Button>
              </div>
            </div>
          ))
        )}
      </CardContent>

      <ConfirmDialog
        open={Boolean(removeTarget)}
        onOpenChange={(open) => {
          if (!open) setRemoveTarget(null)
        }}
        title={t("orgFinance.confirmRemoveAccountTitle", {
          defaultValue: "Remove payout account?",
        })}
        description={
          removeTarget
            ? `Remove "${removeTarget.label}" (••••${removeTarget.account_number_last4}) from your active payout destinations?`
            : ""
        }
        confirmLabel={t("common.remove", { defaultValue: "Remove" })}
        variant="destructive"
        loading={removing}
        onConfirm={handleConfirmDeactivate}
      />
    </Card>
  )
}
