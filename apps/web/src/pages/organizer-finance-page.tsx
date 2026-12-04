import {
  Building2,
  Loader2,
  Plus,
  Trash2,
  Wallet,
  XCircle,
} from "lucide-react"
import { useEffect, useState, type FormEvent } from "react"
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
import { Label } from "@/components/ui/label"
import { Skeleton } from "@/components/ui/skeleton"
import {
  financeApi,
  type LedgerEntry,
  type OrganizerBalance,
  type PayoutAccount,
  type PayoutAccountSchema,
  type PayoutAccountType,
  type PayoutRequest,
} from "@/lib/finance-api"
import { formatCurrency, formatDateTime } from "@/lib/format"
import { salesApi } from "@/lib/sales-api"

export function OrganizerFinancePage() {
  const [balance, setBalance] = useState<OrganizerBalance | null>(null)
  const [refundRef, setRefundRef] = useState("")
  const [refunding, setRefunding] = useState(false)
  const [schema, setSchema] = useState<PayoutAccountSchema>({})
  const [accounts, setAccounts] = useState<PayoutAccount[]>([])
  const [payouts, setPayouts] = useState<PayoutRequest[]>([])
  const [ledger, setLedger] = useState<LedgerEntry[]>([])
  const [loading, setLoading] = useState(true)
  const [refreshTick, setRefreshTick] = useState(0)

  const [accountType, setAccountType] = useState<PayoutAccountType>("bank")
  const [label, setLabel] = useState("")
  const [accountName, setAccountName] = useState("")
  const [accountNumber, setAccountNumber] = useState("")
  const [institutionCode, setInstitutionCode] = useState("")
  const [savingAccount, setSavingAccount] = useState(false)

  const [selectedAccountId, setSelectedAccountId] = useState("")
  const [amountETB, setAmountETB] = useState("")
  const [requestingPayout, setRequestingPayout] = useState(false)

  useEffect(() => {
    let active = true
    async function loadAll() {
      try {
        setLoading(true)
        const [balRes, schemaRes, accRes, payRes, ledRes] = await Promise.all([
          financeApi.getOrganizerBalance(),
          financeApi.getPayoutSchema(),
          financeApi.listPayoutAccounts(),
          financeApi.listOrganizerPayouts(1, 20),
          financeApi.listOrganizerLedger(1, 25),
        ])
        if (!active) return
        setBalance(balRes)
        setSchema(schemaRes.payout_account_schema ?? {})
        const list = accRes ?? []
        setAccounts(list)
        setPayouts(payRes.data ?? [])
        setLedger(ledRes.data ?? [])
        if (list.length > 0) {
          setSelectedAccountId((prev) => {
            if (prev) return prev
            const def = list.find((a) => a.is_default) ?? list[0]
            return def.id
          })
        }
      } catch (err) {
        if (!active) return
        toast.error(err instanceof Error ? err.message : "Failed to load finance")
      } finally {
        if (active) setLoading(false)
      }
    }
    void loadAll()
    return () => {
      active = false
    }
  }, [refreshTick])

  const institutions =
    accountType === "wallet" ? (schema.wallets ?? []) : (schema.banks ?? [])

  async function handleAddAccount(e: FormEvent) {
    e.preventDefault()
    if (!institutionCode) {
      toast.error("Please select a bank or wallet provider")
      return
    }
    setSavingAccount(true)
    try {
      const created = await financeApi.createPayoutAccount({
        account_type: accountType,
        label,
        account_name: accountName,
        account_number: accountNumber,
        institution_code: institutionCode,
        is_default: accounts.length === 0,
      })
      toast.success("Payout account added")
      setLabel("")
      setAccountName("")
      setAccountNumber("")
      setInstitutionCode("")
      setSelectedAccountId(created.id)
      setRefreshTick((n) => n + 1)
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to add account")
    } finally {
      setSavingAccount(false)
    }
  }

  async function handleDeactivateAccount(id: string) {
    try {
      await financeApi.deactivatePayoutAccount(id)
      toast.success("Payout account removed")
      setRefreshTick((n) => n + 1)
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to remove")
    }
  }

  async function handleRequestPayout(e: FormEvent) {
    e.preventDefault()
    const amountMinor = Math.round(Number(amountETB) * 100)
    if (!selectedAccountId || !Number.isFinite(amountMinor) || amountMinor <= 0) {
      toast.error("Select an account and enter a valid positive amount")
      return
    }
    setRequestingPayout(true)
    try {
      await financeApi.createPayoutRequest({
        payout_account_id: selectedAccountId,
        amount_minor: amountMinor,
        idempotency_key: `payout-${selectedAccountId}-${Date.now()}`,
      })
      toast.success("Payout request submitted")
      setAmountETB("")
      setRefreshTick((n) => n + 1)
    } catch (err) {
      toast.error(
        err instanceof Error ? err.message : "Failed to submit payout request",
      )
    } finally {
      setRequestingPayout(false)
    }
  }

  async function handleCancelPayout(id: string) {
    try {
      await financeApi.cancelPayoutRequest(id)
      toast.success("Payout request cancelled and funds released")
      setRefreshTick((n) => n + 1)
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to cancel")
    }
  }

  async function handleRefundBooking(e: FormEvent) {
    e.preventDefault()
    const ref = refundRef.trim()
    if (!ref) {
      toast.error("Enter a booking reference")
      return
    }
    setRefunding(true)
    try {
      await salesApi.refundBooking(ref)
      toast.success(`Booking ${ref} refunded`)
      setRefundRef("")
      setRefreshTick((n) => n + 1)
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Refund failed")
    } finally {
      setRefunding(false)
    }
  }

  if (loading && !balance) {
    return (
      <div className="container space-y-4 py-10">
        <Skeleton className="h-8 w-56" />
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
          {[1, 2, 3, 4].map((i) => (
            <Skeleton key={i} className="h-28" />
          ))}
        </div>
      </div>
    )
  }

  const currency = balance?.currency ?? "ETB"

  return (
    <div className="container space-y-8 py-10">
      <div>
        <h1 className="text-3xl font-bold tracking-tight">
          Organizer Finance & Payouts
        </h1>
        <p className="mt-1 text-muted-foreground">
          Track ticket revenue, platform fees, payout destinations, and ledger
          postings.
        </p>
      </div>

      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <Card>
          <CardHeader className="pb-2">
            <CardDescription>Available to Withdraw</CardDescription>
            <CardTitle className="text-2xl text-primary">
              {formatCurrency(balance?.available_minor ?? 0, currency)}
            </CardTitle>
          </CardHeader>
          <CardContent className="text-xs text-muted-foreground">
            Total balance:{" "}
            {formatCurrency(balance?.balance_minor ?? 0, currency)}
          </CardContent>
        </Card>
        <Card>
          <CardHeader className="pb-2">
            <CardDescription>Reserved (Pending Payouts)</CardDescription>
            <CardTitle className="text-2xl">
              {formatCurrency(balance?.reserved_minor ?? 0, currency)}
            </CardTitle>
          </CardHeader>
          <CardContent className="text-xs text-muted-foreground">
            Locked until approved or rejected
          </CardContent>
        </Card>
        <Card>
          <CardHeader className="pb-2">
            <CardDescription>Lifetime Gross Sales</CardDescription>
            <CardTitle className="text-2xl">
              {formatCurrency(balance?.lifetime_gross_minor ?? 0, currency)}
            </CardTitle>
          </CardHeader>
          <CardContent className="text-xs text-muted-foreground">
            Fees: {formatCurrency(balance?.lifetime_fees_minor ?? 0, currency)}
          </CardContent>
        </Card>
        <Card>
          <CardHeader className="pb-2">
            <CardDescription>Lifetime Payouts</CardDescription>
            <CardTitle className="text-2xl">
              {formatCurrency(balance?.lifetime_payouts_minor ?? 0, currency)}
            </CardTitle>
          </CardHeader>
          <CardContent className="text-xs text-muted-foreground">
            Disbursed to your bank or wallet
          </CardContent>
        </Card>
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="text-base">Refund a Booking</CardTitle>
          <CardDescription>
            Reverse a paid booking for one of your events. Tickets are marked
            refunded, inventory is restored, and the ledger is posted.
          </CardDescription>
        </CardHeader>
        <CardContent>
          <form onSubmit={handleRefundBooking} className="space-y-3 max-w-md">
            <div className="space-y-2">
              <Label htmlFor="refund-ref">Booking Reference</Label>
              <Input
                id="refund-ref"
                placeholder="e.g. TFAB12CD"
                value={refundRef}
                onChange={(e) => setRefundRef(e.target.value)}
              />
            </div>
            <Button
              type="submit"
              disabled={refunding || !refundRef.trim()}
              className="w-full"
            >
              {refunding ? (
                <Loader2 className="h-4 w-4 animate-spin" />
              ) : null}
              Refund Booking
            </Button>
          </form>
        </CardContent>
      </Card>

      <div className="grid gap-6 lg:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle>Request Payout</CardTitle>
            <CardDescription>
              Withdraw from your available balance to a saved Ethiopian bank or
              mobile wallet.
            </CardDescription>
          </CardHeader>
          <CardContent>
            <form
              onSubmit={(e) => void handleRequestPayout(e)}
              className="space-y-4"
            >
              <div className="space-y-2">
                <Label htmlFor="payout-account">Destination Account</Label>
                <select
                  id="payout-account"
                  aria-label="Destination Account"
                  value={selectedAccountId}
                  onChange={(e) => setSelectedAccountId(e.target.value)}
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
                <Label htmlFor="payout-amount">Amount ({currency})</Label>
                <Input
                  id="payout-amount"
                  type="number"
                  step="0.01"
                  min="1"
                  placeholder="1000.00"
                  value={amountETB}
                  onChange={(e) => setAmountETB(e.target.value)}
                />
              </div>
              <Button
                type="submit"
                disabled={requestingPayout || accounts.length === 0}
                className="w-full"
              >
                {requestingPayout ? (
                  <Loader2 className="h-4 w-4 animate-spin" />
                ) : null}
                Submit Payout Request
              </Button>
            </form>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>Add Payout Account</CardTitle>
            <CardDescription>
              Supported institutions are loaded from platform configuration.
            </CardDescription>
          </CardHeader>
          <CardContent>
            <form
              onSubmit={(e) => void handleAddAccount(e)}
              className="space-y-3"
            >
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
                  <Building2 className="h-4 w-4" />
                  Bank Account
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
                  <Wallet className="h-4 w-4" />
                  Mobile Wallet
                </Button>
              </div>

              <div className="space-y-1">
                <Label htmlFor="institution-code">
                  {accountType === "wallet" ? "Wallet Provider" : "Bank"}
                </Label>
                <select
                  id="institution-code"
                  aria-label="Institution"
                  value={institutionCode}
                  onChange={(e) => setInstitutionCode(e.target.value)}
                  className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
                  required
                >
                  <option value="">Select institution</option>
                  {institutions.map((inst) => (
                    <option key={inst.code} value={inst.code}>
                      {inst.name}
                    </option>
                  ))}
                </select>
              </div>

              <div className="grid gap-3 sm:grid-cols-2">
                <div className="space-y-1">
                  <Label htmlFor="acc-label">Label</Label>
                  <Input
                    id="acc-label"
                    placeholder="Primary CBE"
                    value={label}
                    onChange={(e) => setLabel(e.target.value)}
                    required
                  />
                </div>
                <div className="space-y-1">
                  <Label htmlFor="acc-name">Account Holder Name</Label>
                  <Input
                    id="acc-name"
                    placeholder="Abebe Events PLC"
                    value={accountName}
                    onChange={(e) => setAccountName(e.target.value)}
                    required
                  />
                </div>
              </div>

              <div className="space-y-1">
                <Label htmlFor="acc-number">
                  {accountType === "wallet"
                    ? "Wallet Phone / ID"
                    : "Bank Account Number"}
                </Label>
                <Input
                  id="acc-number"
                  placeholder={
                    accountType === "wallet" ? "+251911223344" : "1000123456789"
                  }
                  value={accountNumber}
                  onChange={(e) => setAccountNumber(e.target.value)}
                  required
                />
              </div>

              <Button type="submit" disabled={savingAccount} className="w-full">
                {savingAccount ? (
                  <Loader2 className="h-4 w-4 animate-spin" />
                ) : (
                  <Plus className="h-4 w-4" />
                )}
                Save Payout Account
              </Button>
            </form>
          </CardContent>
        </Card>
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="text-base">Saved Payout Accounts</CardTitle>
        </CardHeader>
        <CardContent className="space-y-2">
          {accounts.length === 0 ? (
            <p className="text-sm text-muted-foreground">
              No payout accounts configured yet.
            </p>
          ) : (
            accounts.map((acc) => (
              <div
                key={acc.id}
                className="flex flex-wrap items-center justify-between gap-2 rounded-lg border p-3 text-sm"
              >
                <div>
                  <span className="font-semibold">{acc.label}</span>
                  <span className="ml-2 text-muted-foreground">
                    {acc.bank_name ?? acc.bank_code} · {acc.account_name} · ••••
                    {acc.account_number_last4}
                  </span>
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
                    onClick={() => void handleDeactivateAccount(acc.id)}
                  >
                    <Trash2 className="h-4 w-4 text-destructive" />
                  </Button>
                </div>
              </div>
            ))
          )}
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle className="text-base">Payout Requests</CardTitle>
        </CardHeader>
        <CardContent className="space-y-2">
          {payouts.length === 0 ? (
            <p className="text-sm text-muted-foreground">
              No payout requests submitted yet.
            </p>
          ) : (
            payouts.map((req) => (
              <div
                key={req.id}
                className="flex flex-wrap items-center justify-between gap-2 rounded-lg border p-3 text-sm"
              >
                <div>
                  <span className="font-semibold">
                    {formatCurrency(req.amount_minor, req.currency)}
                  </span>
                  <span className="ml-2 text-xs text-muted-foreground">
                    Requested {formatDateTime(req.requested_at)}
                  </span>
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
                        : req.status === "rejected"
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
                      onClick={() => void handleCancelPayout(req.id)}
                    >
                      <XCircle className="h-3.5 w-3.5" />
                      Cancel
                    </Button>
                  ) : null}
                </div>
              </div>
            ))
          )}
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle className="text-base">Ledger Entries</CardTitle>
        </CardHeader>
        <CardContent className="space-y-2 text-sm">
          {ledger.length === 0 ? (
            <p className="text-sm text-muted-foreground">
              No ledger postings yet.
            </p>
          ) : (
            ledger.map((entry) => (
              <div
                key={entry.id}
                className="flex flex-wrap items-center justify-between gap-2 rounded-lg border p-3"
              >
                <div>
                  <Badge variant="outline" className="mr-2 capitalize">
                    {entry.transaction_kind}
                  </Badge>
                  <span className="font-medium">{entry.description}</span>
                  <span className="ml-2 text-xs text-muted-foreground">
                    {formatDateTime(entry.created_at)}
                  </span>
                </div>
                <span
                  className={`font-mono font-semibold ${
                    entry.amount_minor >= 0
                      ? "text-emerald-600 dark:text-emerald-400"
                      : "text-destructive"
                  }`}
                >
                  {entry.amount_minor >= 0 ? "+" : ""}
                  {formatCurrency(entry.amount_minor, entry.currency)}
                </span>
              </div>
            ))
          )}
        </CardContent>
      </Card>
    </div>
  )
}

