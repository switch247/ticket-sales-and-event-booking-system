import { useQuery } from "@tanstack/react-query"
import {
  CheckCircle2,
  DollarSign,
  Download,
  RefreshCw,
  ShieldAlert,
  TrendingUp,
  Wallet,
} from "lucide-react"
import { useState } from "react"
import { useTranslation } from "react-i18next"

import { DataTable, type DataColumn } from "@/components/data/data-table"
import { Pagination } from "@/components/data/pagination"
import { StatCard } from "@/components/data/stat-card"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { financeApi, type LedgerEntry } from "@/lib/finance-api"
import { formatCurrency, formatDateTime } from "@/lib/format"

const KIND_VARIANTS: Record<
  string,
  "default" | "secondary" | "destructive" | "outline"
> = {
  sale: "default",
  payout: "secondary",
  refund: "destructive",
  fee: "outline",
}

export function AdminFinancePage() {
  const { t } = useTranslation()
  const [page, setPage] = useState(1)
  const [limit, setLimit] = useState(20)

  const dashQuery = useQuery({
    queryKey: ["admin-dashboard"],
    queryFn: financeApi.getAdminDashboard,
  })

  const reconcileQuery = useQuery({
    queryKey: ["admin-reconcile"],
    queryFn: financeApi.reconcilePlatform,
  })

  const ledgerQuery = useQuery({
    queryKey: ["admin-ledger", page, limit],
    queryFn: () => financeApi.listAdminLedger(page, limit),
  })

  const dash = dashQuery.data
  const recon = reconcileQuery.data
  const rows = ledgerQuery.data?.data ?? []
  const total = ledgerQuery.data?.meta?.total ?? 0

  const columns: DataColumn<LedgerEntry>[] = [
    {
      key: "kind",
      header: t("adminFinance.kind", { defaultValue: "Transaction" }),
      render: (e) => (
        <Badge
          variant={KIND_VARIANTS[e.transaction_kind] ?? "outline"}
          className="rounded-full capitalize"
        >
          {e.transaction_kind}
        </Badge>
      ),
    },
    {
      key: "account",
      header: t("adminFinance.account", { defaultValue: "Ledger Account" }),
      render: (e) => (
        <span className="rounded-md bg-muted px-2 py-0.5 font-mono text-xs">
          {e.account_type}
        </span>
      ),
    },
    {
      key: "description",
      header: t("adminFinance.description", { defaultValue: "Description" }),
      render: (e) => <span className="text-sm">{e.description}</span>,
    },
    {
      key: "amount",
      header: t("adminFinance.amount", { defaultValue: "Amount" }),
      render: (e) => (
        <span
          className={`font-semibold tabular-nums ${
            e.amount_minor < 0 ? "text-rose-500" : "text-emerald-600 dark:text-emerald-400"
          }`}
        >
          {e.amount_minor >= 0 ? "+" : ""}
          {formatCurrency(e.amount_minor, e.currency)}
        </span>
      ),
    },
    {
      key: "date",
      header: t("adminFinance.date", { defaultValue: "Posted" }),
      render: (e) => (
        <span className="text-xs text-muted-foreground">
          {formatDateTime(e.created_at)}
        </span>
      ),
    },
  ]

  return (
    <div className="space-y-6">
      <div className="flex flex-col justify-between gap-3 sm:flex-row sm:items-center">
        <div>
          <p className="text-xs font-bold uppercase tracking-widest text-primary">
            {t("adminFinance.eyebrow", { defaultValue: "Treasury & Audit" })}
          </p>
          <h1 className="font-display text-3xl font-bold tracking-tight">
            {t("adminFinance.title", {
              defaultValue: "Financial Reports & Ledger",
            })}
          </h1>
          <p className="mt-1 text-sm text-muted-foreground">
            {t("adminFinance.subtitle", {
              defaultValue:
                "Double-entry ledger transactions, organizer liabilities, and platform reconciliation.",
            })}
          </p>
        </div>

        <div className="flex flex-wrap gap-2">
          <Button
            variant="outline"
            size="sm"
            className="rounded-full"
            onClick={() => {
              void reconcileQuery.refetch()
              void ledgerQuery.refetch()
            }}
          >
            <RefreshCw
              className={`h-3.5 w-3.5 ${reconcileQuery.isFetching ? "animate-spin" : ""}`}
            />
            {t("adminFinance.refresh", { defaultValue: "Re-verify" })}
          </Button>
          <Button
            size="sm"
            variant="outline"
            className="rounded-full"
            onClick={() =>
              window.open("/api/v1/admin/reports/sales.csv", "_blank")
            }
          >
            <Download className="h-3.5 w-3.5" />
            {t("adminFinance.exportCsv", { defaultValue: "Export Sales CSV" })}
          </Button>
        </div>
      </div>

      {recon ? (
        <Card
          className={`rounded-2xl border ${
            recon.is_reconciled
              ? "border-emerald-200/80 bg-emerald-50/40 dark:border-emerald-500/30 dark:bg-emerald-500/5"
              : "border-destructive/40 bg-destructive/10"
          }`}
        >
          <CardContent className="flex flex-col justify-between gap-3 p-4 sm:flex-row sm:items-center">
            <div className="flex items-center gap-3">
              {recon.is_reconciled ? (
                <CheckCircle2 className="h-5 w-5 shrink-0 text-emerald-600/80 dark:text-emerald-400" />
              ) : (
                <ShieldAlert className="h-5 w-5 shrink-0 text-destructive" />
              )}
              <div>
                <p className="text-sm font-semibold">
                  {recon.is_reconciled
                    ? t("adminFinance.reconciledOk", {
                        defaultValue: "All double-entry ledger accounts balanced",
                      })
                    : t("adminFinance.reconciledWarn", {
                        defaultValue: "Ledger reconciliation mismatch detected",
                      })}
                </p>
                <p className="text-xs text-muted-foreground">
                  {recon.imbalanced_transaction_count} imbalanced transactions ·
                  Snapshot vs Ledger diff:{" "}
                  {formatCurrency(
                    recon.organizer_snapshot_balance_minor -
                      recon.organizer_ledger_payable_minor,
                    "ETB",
                  )}
                </p>
              </div>
            </div>
            <Badge
              variant={recon.is_reconciled ? "default" : "destructive"}
              className="w-fit rounded-full"
            >
              {recon.is_reconciled ? "Balanced" : "Attention Required"}
            </Badge>
          </CardContent>
        </Card>
      ) : null}

      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <StatCard
          label={t("adminFinance.grossVolume", {
            defaultValue: "Gross Sales Volume",
          })}
          value={formatCurrency(dash?.gross_sales_minor ?? 0, dash?.currency ?? "ETB")}
          hint={`${dash?.tickets_sold ?? 0} tickets sold`}
          icon={TrendingUp}
        />
        <StatCard
          label={t("adminFinance.platformRevenue", {
            defaultValue: "Platform Fee Revenue",
          })}
          value={formatCurrency(
            dash?.platform_revenue_minor ?? recon?.total_platform_revenue_minor ?? 0,
            dash?.currency ?? "ETB",
          )}
          hint="Net retained platform fees"
          icon={DollarSign}
          highlight
        />
        <StatCard
          label={t("adminFinance.ledgerPayable", {
            defaultValue: "Organizer Ledger Payable",
          })}
          value={formatCurrency(
            dash?.organizer_payable_minor ?? recon?.organizer_ledger_payable_minor ?? 0,
            dash?.currency ?? "ETB",
          )}
          hint={`Snapshot: ${formatCurrency(recon?.organizer_snapshot_balance_minor ?? 0, dash?.currency ?? "ETB")}`}
          icon={Wallet}
        />
        <StatCard
          label={t("adminFinance.pendingPayouts", {
            defaultValue: "Pending Payouts",
          })}
          value={formatCurrency(dash?.pending_payouts_minor ?? 0, dash?.currency ?? "ETB")}
          hint={`${dash?.pending_payouts_count ?? 0} awaiting review`}
          icon={CheckCircle2}
        />
      </div>

      {(dash?.currency_balances?.length ?? 0) > 1 ? (
        <div className="flex flex-wrap items-center gap-2 rounded-xl border bg-muted/30 px-4 py-3 text-xs">
          <span className="font-semibold text-muted-foreground">
            Per-Currency Platform Balances:
          </span>
          {dash?.currency_balances?.map((cb) => (
            <Badge key={cb.currency} variant="outline" className="font-mono">
              {cb.currency}: {formatCurrency(cb.balance_minor, cb.currency)} (Gross:{" "}
              {formatCurrency(cb.lifetime_gross_minor, cb.currency)})
            </Badge>
          ))}
        </div>
      ) : null}

      <Card className="rounded-2xl">
        <CardHeader>
          <CardTitle className="font-display text-lg">
            {t("adminFinance.ledgerTitle", {
              defaultValue: "Platform Ledger Entries",
            })}{" "}
            ({total})
          </CardTitle>
          <CardDescription>
            {t("adminFinance.ledgerDesc", {
              defaultValue:
                "Immutable credit and debit entries posted across sales, fees, refunds, and payouts.",
            })}
          </CardDescription>
        </CardHeader>
        <CardContent>
          <DataTable
            columns={columns}
            rows={rows}
            rowKey={(e) => e.id}
            loading={ledgerQuery.isLoading}
            emptyTitle={t("adminFinance.empty", {
              defaultValue: "No ledger entries yet",
            })}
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
    </div>
  )
}
