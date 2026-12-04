import { Building2, Loader2, Plus, Wallet } from "lucide-react"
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
  type PayoutAccountSchema,
  type PayoutAccountType,
} from "@/lib/finance-api"

type AddPayoutAccountModalProps = {
  open: boolean
  onOpenChange: (open: boolean) => void
  schema: PayoutAccountSchema
  hasExistingAccounts: boolean
  onCreated: (accountId: string) => void
}

export function AddPayoutAccountModal({
  open,
  onOpenChange,
  schema,
  hasExistingAccounts,
  onCreated,
}: AddPayoutAccountModalProps) {
  const { t } = useTranslation()
  const [accountType, setAccountType] = useState<PayoutAccountType>("bank")
  const [label, setLabel] = useState("")
  const [accountName, setAccountName] = useState("")
  const [accountNumber, setAccountNumber] = useState("")
  const [institutionCode, setInstitutionCode] = useState("")
  const [saving, setSaving] = useState(false)

  const institutions =
    accountType === "wallet" ? (schema.wallets ?? []) : (schema.banks ?? [])

  function resetForm() {
    setLabel("")
    setAccountName("")
    setAccountNumber("")
    setInstitutionCode("")
  }

  async function handleSubmit(e: FormEvent) {
    e.preventDefault()
    if (!institutionCode) {
      toast.error(
        t("orgFinance.selectInstitutionError", {
          defaultValue: "Please select a bank or wallet provider",
        }),
      )
      return
    }
    setSaving(true)
    try {
      const created = await financeApi.createPayoutAccount({
        account_type: accountType,
        label,
        account_name: accountName,
        account_number: accountNumber,
        institution_code: institutionCode,
        is_default: !hasExistingAccounts,
      })
      toast.success(
        t("orgFinance.accountAdded", { defaultValue: "Payout account added" }),
      )
      resetForm()
      onCreated(created.id)
      onOpenChange(false)
    } catch (err) {
      toast.error(
        err instanceof Error
          ? err.message
          : t("orgFinance.accountAddFailed", {
              defaultValue: "Failed to add account",
            }),
      )
    } finally {
      setSaving(false)
    }
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>
            {t("orgFinance.addAccountTitle", {
              defaultValue: "Add Payout Account",
            })}
          </DialogTitle>
          <DialogDescription>
            {t("orgFinance.addAccountDesc", {
              defaultValue:
                "Supported institutions are loaded from platform configuration.",
            })}
          </DialogDescription>
        </DialogHeader>

        <form onSubmit={(e) => void handleSubmit(e)} className="space-y-3">
          <div className="flex gap-2">
            <Button
              type="button"
              size="sm"
              variant={accountType === "bank" ? "default" : "outline"}
              onClick={() => {
                setAccountType("bank")
                setInstitutionCode("")
              }}
            >
              <Building2 className="mr-1.5 h-4 w-4" />
              {t("orgFinance.bankAccount", { defaultValue: "Bank Account" })}
            </Button>
            <Button
              type="button"
              size="sm"
              variant={accountType === "wallet" ? "default" : "outline"}
              onClick={() => {
                setAccountType("wallet")
                setInstitutionCode("")
              }}
            >
              <Wallet className="mr-1.5 h-4 w-4" />
              {t("orgFinance.mobileWallet", { defaultValue: "Mobile Wallet" })}
            </Button>
          </div>

          <div className="space-y-1">
            <Label htmlFor="modal-institution-code">
              {accountType === "wallet"
                ? t("orgFinance.walletProvider", {
                    defaultValue: "Wallet Provider",
                  })
                : t("orgFinance.bank", { defaultValue: "Bank" })}
            </Label>
            <select
              id="modal-institution-code"
              aria-label="Institution"
              value={institutionCode}
              onChange={(e) => setInstitutionCode(e.target.value)}
              className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
              required
            >
              <option value="">
                {t("orgFinance.selectInstitution", {
                  defaultValue: "Select institution",
                })}
              </option>
              {institutions.map((inst) => (
                <option key={inst.code} value={inst.code}>
                  {inst.name}
                </option>
              ))}
            </select>
          </div>

          <div className="space-y-1">
            <Label htmlFor="modal-acc-label">
              {t("orgFinance.accountLabel", { defaultValue: "Label" })}
            </Label>
            <Input
              id="modal-acc-label"
              placeholder="e.g. Main CBE Account"
              value={label}
              onChange={(e) => setLabel(e.target.value)}
              required
            />
          </div>

          <div className="space-y-1">
            <Label htmlFor="modal-acc-name">
              {t("orgFinance.accountHolderName", {
                defaultValue: "Account Holder Name",
              })}
            </Label>
            <Input
              id="modal-acc-name"
              placeholder="Abebe Events PLC"
              value={accountName}
              onChange={(e) => setAccountName(e.target.value)}
              required
            />
          </div>

          <div className="space-y-1">
            <Label htmlFor="modal-acc-num">
              {accountType === "wallet"
                ? t("orgFinance.phoneNumber", { defaultValue: "Phone Number" })
                : t("orgFinance.accountNumber", {
                    defaultValue: "Account Number",
                  })}
            </Label>
            <Input
              id="modal-acc-num"
              placeholder={
                accountType === "wallet" ? "0911223344" : "1000123456789"
              }
              value={accountNumber}
              onChange={(e) => setAccountNumber(e.target.value)}
              required
            />
          </div>

          <DialogFooter className="pt-2">
            <Button
              type="button"
              variant="outline"
              onClick={() => onOpenChange(false)}
              disabled={saving}
            >
              {t("common.cancel", { defaultValue: "Cancel" })}
            </Button>
            <Button type="submit" disabled={saving}>
              {saving ? (
                <Loader2 className="mr-2 h-4 w-4 animate-spin" />
              ) : (
                <Plus className="mr-2 h-4 w-4" />
              )}
              {t("orgFinance.saveAccount", { defaultValue: "Save Account" })}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
