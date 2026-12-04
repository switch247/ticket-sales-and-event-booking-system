import { ChevronLeft, ChevronRight } from "lucide-react"
import { useTranslation } from "react-i18next"

import { Button } from "@/components/ui/button"

type PaginationProps = {
  page: number
  limit: number
  total: number
  onPageChange: (nextPage: number) => void
  onLimitChange?: (nextLimit: number) => void
  pageSizeOptions?: number[]
}

const DEFAULT_PAGE_SIZES = [10, 20, 50, 100]

export function Pagination({
  page,
  limit,
  total,
  onPageChange,
  onLimitChange,
  pageSizeOptions = DEFAULT_PAGE_SIZES,
}: PaginationProps) {
  const { t } = useTranslation()
  const totalPages = Math.max(1, Math.ceil(total / Math.max(1, limit)))
  if (total <= 0) return null

  const start = (page - 1) * limit + 1
  const end = Math.min(page * limit, total)

  return (
    <div className="mt-6 flex flex-col items-center justify-between gap-3 border-t pt-4 sm:flex-row">
      <div className="flex flex-wrap items-center gap-3">
        <p className="text-xs text-muted-foreground sm:text-sm">
          {t("common.showingRange", {
            start,
            end,
            total,
            defaultValue: `Showing ${start}–${end} of ${total}`,
          })}
        </p>

        {onLimitChange ? (
          <label className="inline-flex items-center gap-1.5 text-xs text-muted-foreground">
            <span>{t("common.perPage", { defaultValue: "Rows" })}:</span>
            <select
              aria-label={t("common.perPage", { defaultValue: "Rows per page" })}
              className="h-7 rounded-full border border-input bg-background px-2 text-xs text-foreground"
              value={limit}
              onChange={(e) => {
                onLimitChange(Number(e.target.value))
                onPageChange(1)
              }}
            >
              {pageSizeOptions.map((size) => (
                <option key={size} value={size}>
                  {size}
                </option>
              ))}
            </select>
          </label>
        ) : null}
      </div>

      {totalPages > 1 ? (
        <div className="flex items-center gap-1.5">
          <Button
            type="button"
            variant="outline"
            size="sm"
            className="rounded-full"
            disabled={page <= 1}
            onClick={() => onPageChange(Math.max(1, page - 1))}
          >
            <ChevronLeft className="h-4 w-4" />
            {t("common.previous", { defaultValue: "Previous" })}
          </Button>
          <span className="px-2 text-xs font-medium text-muted-foreground">
            {page} / {totalPages}
          </span>
          <Button
            type="button"
            variant="outline"
            size="sm"
            className="rounded-full"
            disabled={page >= totalPages}
            onClick={() => onPageChange(Math.min(totalPages, page + 1))}
          >
            {t("common.next", { defaultValue: "Next" })}
            <ChevronRight className="h-4 w-4" />
          </Button>
        </div>
      ) : null}
    </div>
  )
}
