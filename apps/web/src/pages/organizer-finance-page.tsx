import { useQuery, useQueryClient } from "@tanstack/react-query"
import { BookOpen, QrCode, Wallet } from "lucide-react"
import { useMemo, useState } from "react"
import { useTranslation } from "react-i18next"

import { AddPayoutAccountModal } from "@/components/finance/add-payout-account-modal"
import { OrganizerAccountsTab } from "@/components/finance/organizer-accounts-tab"
import { OrganizerLedgerTab } from "@/components/finance/organizer-ledger-tab"
import { OrganizerPayoutsTab } from "@/components/finance/organizer-payouts-tab"
import { RefundBookingModal } from "@/components/finance/refund-booking-modal"
import { RequestPayoutModal } from "@/components/finance/request-payout-modal"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Skeleton } from "@/components/ui/skeleton"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import {
  financeApi,
  type LedgerEntry,
  type OrganizerBalance,
  type PayoutAccount,
  type PayoutAccountSchema,
  type PayoutRequest,
} from "@/lib/finance-api"
import { formatCurrency } from "@/lib/format"

export function OrganizerFinancePage() {
  const { t } = useTranslation()
  const queryClient = useQueryClient()

  const [selectedAccountId, setSelectedAccountId] = useState("")
  const [payoutPage, setPayoutPage] = useState(1)
  const [payoutLimit, setPayoutLimit] = useState(10)
  const [ledgerPage, setLedgerPage] = useState(1)
  const [ledgerLimit, setLedgerLimit] = useState(15)

  const [refundModalOpen, setRefundModalOpen] = useState(false)
  const [requestPayoutModalOpen, setRequestPayoutModalOpen] = useState(false)
  const [addAccountModalOpen, setAddAccountModalOpen] = useState(false)

  const summaryQuery = useQuery({
    queryKey: ["organizer-finance-summary"],
    queryFn: async () => {
      const [balRes, balsRes, dashRes, schemaRes, accRes] = await Promise.all([
        financeApi.getOrganizerBalance(),
        financeApi.listOrganizerBalances().catch(() => [] as OrganizerBalance[]),
        financeApi.getOrganizerDashboard().catch(() => null),
        financeApi.getPayoutSchema(),
        financeApi.listPayoutAccounts(),
      ])
      return {
        balance: balRes,
        balances: balsRes.length > 0 ? balsRes : balRes ? [balRes] : [],
        dashboard: dashRes,
        schema: schemaRes.payout_account_schema ?? {},
        accounts: accRes ?? [],
      }
    },
  })

  const payoutsQuery = useQuery({
    queryKey: ["organizer-finance-payouts", payoutPage, payoutLimit],
    queryFn: () => financeApi.listOrganizerPayouts(payoutPage, payoutLimit),
  })

  const ledgerQuery = useQuery({
    queryKey: ["organizer-finance-ledger", ledgerPage, ledgerLimit],
    queryFn: () => financeApi.listOrganizerLedger(ledgerPage, ledgerLimit),
  })

  const balance: OrganizerBalance | null = summaryQuery.data?.balance ?? null
  const balances: OrganizerBalance[] = summaryQuery.data?.balances ?? []
  const dashboard = summaryQuery.data?.dashboard ?? null
  const schema: PayoutAccountSchema = summaryQuery.data?.schema ?? {}
  const accounts: PayoutAccount[] = useMemo(
    () => summaryQuery.data?.accounts ?? [],
    [summaryQuery.data?.accounts],
  )
  const payouts: PayoutRequest[] = payoutsQuery.data?.data ?? []
  const payoutsTotal = payoutsQuery.data?.meta?.total ?? payouts.length
  const ledger: LedgerEntry[] = ledgerQuery.data?.data ?? []
  const ledgerTotal = ledgerQuery.data?.meta?.total ?? ledger.length

  const effectiveSelectedAccountId =
    selectedAccountId ||
    (accounts.find((a) => a.is_default) ?? accounts[0])?.id ||
    ""

  const triggerRefresh = () => {
    void queryClient.invalidateQueries({
      queryKey: ["organizer-finance-summary"],
    })
    void queryClient.invalidateQueries({
      queryKey: ["organizer-finance-payouts"],
    })
    void queryClient.invalidateQueries({
      queryKey: ["organizer-finance-ledger"],
    })
  }

  if (summaryQuery.isLoading && !balance) {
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

  const currency = dashboard?.currency ?? balance?.currency ?? "ETB"
  const displayAvailableMinor =
    dashboard?.available_minor ?? balance?.available_minor ?? 0
  const displayBalanceMinor =
    dashboard?.balance_minor ?? balance?.balance_minor ?? 0
  const displayReservedMinor =
    dashboard?.reserved_minor ?? balance?.reserved_minor ?? 0
  const displayGrossMinor =
    dashboard?.lifetime_gross_minor ?? balance?.lifetime_gross_minor ?? 0
  const displayFeesMinor =
    dashboard?.lifetime_fees_minor ?? balance?.lifetime_fees_minor ?? 0
  const displayPayoutsMinor =
    dashboard?.lifetime_payouts_minor ?? balance?.lifetime_payouts_minor ?? 0

  return (
    <div className="container space-y-6 py-10">
      <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h1 className="text-3xl font-bold tracking-tight">
            {t("orgFinance.title", {
              defaultValue: "Organizer Finance & Payouts",
            })}
          </h1>
          <p className="mt-1 text-muted-foreground">
            {t("orgFinance.subtitle", {
              defaultValue:
                "Track ticket revenue, platform fees, payout destinations, and ledger postings.",
            })}
          </p>
        </div>

        <Button
          variant="outline"
          onClick={() => setRefundModalOpen(true)}
        >
          <QrCode className="mr-2 h-4 w-4" />
          {t("orgFinance.refundBooking", { defaultValue: "Refund Booking" })}
        </Button>
      </div>

      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <Card>
          <CardHeader className="pb-2">
            <CardDescription>Available to Withdraw ({currency})</CardDescription>
            <CardTitle className="text-2xl text-primary">
              {formatCurrency(displayAvailableMinor, currency)}
            </CardTitle>
          </CardHeader>
          <CardContent className="text-xs text-muted-foreground">
            Total balance:{" "}
            {formatCurrency(displayBalanceMinor, currency)}
          </CardContent>
        </Card>
        <Card>
          <CardHeader className="pb-2">
            <CardDescription>Reserved (Pending Payouts)</CardDescription>
            <CardTitle className="text-2xl">
              {formatCurrency(displayReservedMinor, currency)}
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
              {formatCurrency(displayGrossMinor, currency)}
            </CardTitle>
          </CardHeader>
          <CardContent className="text-xs text-muted-foreground">
            Fees: {formatCurrency(displayFeesMinor, currency)}
          </CardContent>
        </Card>
        <Card>
          <CardHeader className="pb-2">
            <CardDescription>Lifetime Payouts</CardDescription>
            <CardTitle className="text-2xl">
              {formatCurrency(displayPayoutsMinor, currency)}
            </CardTitle>
          </CardHeader>
          <CardContent className="text-xs text-muted-foreground">
            Disbursed to your bank or wallet
          </CardContent>
        </Card>
      </div>

      {balances.length > 1 ? (
        <div className="flex flex-wrap items-center gap-2 rounded-xl border bg-muted/30 px-4 py-3 text-xs">
          <span className="font-semibold text-muted-foreground">
            Per-Currency Balances:
          </span>
          {balances.map((b) => (
            <Badge key={b.currency} variant="outline" className="font-mono">
              {b.currency}: {formatCurrency(b.available_minor, b.currency)} avail
              {b.reserved_minor > 0
                ? ` (${formatCurrency(b.reserved_minor, b.currency)} reserved)`
                : ""}
            </Badge>
          ))}
        </div>
      ) : null}

      <Tabs defaultValue="payouts" className="space-y-4">
        <TabsList>
          <TabsTrigger value="payouts" className="gap-1.5">
            <Wallet className="h-4 w-4" />
            {t("orgFinance.tabPayouts", { defaultValue: "Payouts" })}
          </TabsTrigger>
          <TabsTrigger value="accounts">
            {t("orgFinance.tabAccounts", {
              defaultValue: `Payout Accounts (${accounts.length})`,
            })}
          </TabsTrigger>
          <TabsTrigger value="ledger" className="gap-1.5">
            <BookOpen className="h-4 w-4" />
            {t("orgFinance.tabLedger", { defaultValue: "Ledger" })}
          </TabsTrigger>
        </TabsList>

        <TabsContent value="payouts">
          <OrganizerPayoutsTab
            payouts={payouts}
            total={payoutsTotal}
            page={payoutPage}
            limit={payoutLimit}
            onPageChange={setPayoutPage}
            onLimitChange={(nextLimit) => {
              setPayoutLimit(nextLimit)
              setPayoutPage(1)
            }}
            onRefresh={triggerRefresh}
            onOpenRequestPayout={() => setRequestPayoutModalOpen(true)}
          />
        </TabsContent>

        <TabsContent value="accounts">
          <OrganizerAccountsTab
            accounts={accounts}
            onOpenAddAccount={() => setAddAccountModalOpen(true)}
            onRefresh={triggerRefresh}
          />
        </TabsContent>

        <TabsContent value="ledger">
          <OrganizerLedgerTab
            entries={ledger}
            total={ledgerTotal}
            page={ledgerPage}
            limit={ledgerLimit}
            onPageChange={setLedgerPage}
            onLimitChange={(nextLimit) => {
              setLedgerLimit(nextLimit)
              setLedgerPage(1)
            }}
          />
        </TabsContent>
      </Tabs>

      <RefundBookingModal
        open={refundModalOpen}
        onOpenChange={setRefundModalOpen}
        onRefunded={triggerRefresh}
      />

      <RequestPayoutModal
        open={requestPayoutModalOpen}
        onOpenChange={setRequestPayoutModalOpen}
        currency={currency}
        availableMinor={balance?.available_minor ?? 0}
        balances={balances}
        accounts={accounts}
        selectedAccountId={effectiveSelectedAccountId}
        onSelectAccountId={setSelectedAccountId}
        onSubmitted={triggerRefresh}
        onOpenAddAccount={() => setAddAccountModalOpen(true)}
      />

      <AddPayoutAccountModal
        open={addAccountModalOpen}
        onOpenChange={setAddAccountModalOpen}
        schema={schema}
        hasExistingAccounts={accounts.length > 0}
        onCreated={(accountId) => {
          setSelectedAccountId(accountId)
          triggerRefresh()
        }}
      />
    </div>
  )
}
