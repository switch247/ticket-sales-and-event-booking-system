import { useTranslation } from "react-i18next"

import { Pagination } from "@/components/data/pagination"
import { Badge } from "@/components/ui/badge"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import type { LedgerEntry } from "@/lib/finance-api"
import { formatCurrency, formatDateTime } from "@/lib/format"

type OrganizerLedgerTabProps = {
  entries: LedgerEntry[]
  total: number
  page: number
  limit: number
  onPageChange: (page: number) => void
  onLimitChange: (limit: number) => void
}

export function OrganizerLedgerTab({
  entries,
  total,
  page,
  limit,
  onPageChange,
  onLimitChange,
}: OrganizerLedgerTabProps) {
  const { t } = useTranslation()

  return (
    <Card>
      <CardHeader>
        <CardTitle className="text-base">
          {t("orgFinance.ledgerEntries", { defaultValue: "Ledger Entries" })}
        </CardTitle>
        <CardDescription>
          {t("orgFinance.ledgerEntriesDesc", {
            defaultValue:
              "Immutable double-entry postings for ticket sales, fees, refunds, and payouts.",
          })}
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-3 text-sm">
        {entries.length === 0 ? (
          <p className="py-6 text-center text-sm text-muted-foreground">
            {t("orgFinance.noLedger", {
              defaultValue: "No ledger postings yet.",
            })}
          </p>
        ) : (
          <div className="space-y-2">
            {entries.map((entry) => (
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
    </Card>
  )
}
