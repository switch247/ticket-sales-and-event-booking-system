import { useQuery } from "@tanstack/react-query"
import { CheckCircle2, ShieldAlert } from "lucide-react"
import { useState } from "react"

import { DataTable, type DataColumn } from "@/components/data/data-table"
import { Pagination } from "@/components/data/pagination"
import { StatCard } from "@/components/data/stat-card"
import { Badge } from "@/components/ui/badge"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { financeApi, type LedgerEntry } from "@/lib/finance-api"
import { formatCurrency, formatDateTime } from "@/lib/format"

export function AdminFinancePage() {
  const [page, setPage] = useState(1)

  const reconcileQuery = useQuery({
    queryKey: ["admin-reconcile"],
    queryFn: financeApi.reconcilePlatform,
  })

  const ledgerQuery = useQuery({
    queryKey: ["admin-ledger", page],
    queryFn: () => financeApi.listAdminLedger(page, 25),
  })

  const recon = reconcileQuery.data
  const rows = ledgerQuery.data?.data ?? []
  const total = ledgerQuery.data?.meta?.total ?? 0

  const columns: DataColumn<LedgerEntry>[] = [
    {
      key: "kind",
      header: "Kind",
      render: (e) => (
        <Badge variant="outline" className="rounded-full capitalize">
          {e.transaction_kind}
        </Badge>
      ),
    },
    {
      key: "account",
      header: "Account",
      render: (e) => (
        <span className="font-mono text-xs">{e.account_type}</span>
      ),
    },
    {
      key: "description",
      header: "Description",
      render: (e) => <span className="text-sm">{e.description}</span>,
    },
    {
      key: "amount",
      header: "Amount",
      render: (e) => (
        <span className="font-semibold tabular-nums">
          {formatCurrency(e.amount_minor, e.currency)}
        </span>
      ),
    },
    {
      key: "date",
      header: "Date",
      render: (e) => (
        <span className="text-xs text-muted-foreground">
          {formatDateTime(e.created_at)}
        </span>
      ),
    },
  ]

  return (
    <div className="space-y-6">
      <div>
        <h1 className="font-display text-3xl font-bold tracking-tight">
          Financial Reports &amp; Ledger
        </h1>
        <p className="mt-1 text-sm text-muted-foreground">
          Double-entry ledger transactions and platform reconciliation status.
        </p>
      </div>

      {recon ? (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
          <StatCard
            label="Ledger Integrity"
            value={recon.is_reconciled ? "Reconciled" : "Mismatch"}
            hint={`${recon.imbalanced_transaction_count} imbalanced txns`}
            icon={recon.is_reconciled ? CheckCircle2 : ShieldAlert}
            highlight={recon.is_reconciled}
          />
          <StatCard
            label="Total Platform Revenue"
            value={formatCurrency(recon.total_platform_revenue_minor, "ETB")}
          />
          <StatCard
            label="Organizer Ledger Payable"
            value={formatCurrency(recon.organizer_ledger_payable_minor, "ETB")}
          />
          <StatCard
            label="Organizer Snapshot Balance"
            value={formatCurrency(recon.organizer_snapshot_balance_minor, "ETB")}
          />
        </div>
      ) : null}

      <Card className="rounded-2xl">
        <CardHeader>
          <CardTitle className="font-display text-lg">
            Platform Ledger ({total})
          </CardTitle>
        </CardHeader>
        <CardContent>
          <DataTable
            columns={columns}
            rows={rows}
            rowKey={(e) => e.id}
            loading={ledgerQuery.isLoading}
            emptyTitle="No ledger entries yet"
          />
          <Pagination
            page={page}
            limit={25}
            total={total}
            onPageChange={setPage}
          />
        </CardContent>
      </Card>
    </div>
  )
}
