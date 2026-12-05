import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { Link } from "@tanstack/react-router"
import { Check, Eye, Loader2, RefreshCw, X } from "lucide-react"
import { useState } from "react"
import { useTranslation } from "react-i18next"
import { toast } from "sonner"

import { DataTable, type DataColumn } from "@/components/data/data-table"
import { Pagination } from "@/components/data/pagination"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent } from "@/components/ui/card"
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
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { ApiError } from "@/lib/api"
import {
  authApi,
  type OrganizerApprovalStatus,
  type OrganizerProfile,
} from "@/lib/auth-api"
import { formatDateTime } from "@/lib/format"

type OrganizerFilterStatus = OrganizerApprovalStatus | "all"

const statuses: OrganizerFilterStatus[] = [
  "all",
  "pending",
  "approved",
  "rejected",
  "suspended",
]

const STATUS_VARIANTS: Record<
  OrganizerApprovalStatus,
  "default" | "secondary" | "destructive" | "outline"
> = {
  approved: "default",
  pending: "secondary",
  rejected: "destructive",
  suspended: "destructive",
}

export function AdminOrganizersPage() {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const [status, setStatus] = useState<OrganizerFilterStatus>("all")
  const [page, setPage] = useState(1)
  const [limit, setLimit] = useState(12)
  const [rejectingId, setRejectingId] = useState<string | null>(null)
  const [reason, setReason] = useState("")

  const query = useQuery({
    queryKey: ["admin", "organizers", status, page, limit],
    queryFn: () => authApi.listOrganizers(status, page, limit),
  })

  const approve = useMutation({
    mutationFn: (id: string) => authApi.approveOrganizer(id),
    onSuccess: async () => {
      toast.success(t("admin.approvedToast"))
      await queryClient.invalidateQueries({ queryKey: ["admin", "organizers"] })
    },
    onError: (error) => {
      toast.error(error instanceof ApiError ? error.message : t("common.error"))
    },
  })

  const reject = useMutation({
    mutationFn: ({ id, reason }: { id: string; reason: string }) =>
      authApi.rejectOrganizer(id, reason),
    onSuccess: async () => {
      toast.success(t("admin.rejectedToast"))
      setRejectingId(null)
      setReason("")
      await queryClient.invalidateQueries({ queryKey: ["admin", "organizers"] })
    },
    onError: (error) => {
      toast.error(error instanceof ApiError ? error.message : t("common.error"))
    },
  })

  const items = query.data?.data ?? []
  const total = query.data?.meta?.total ?? items.length

  const columns: DataColumn<OrganizerProfile>[] = [
    {
      key: "business",
      header: "Organization",
      render: (profile) => (
        <div className="max-w-xs space-y-0.5">
          <Link
            to="/admin/organizers/$organizerId"
            params={{ organizerId: profile.id }}
            className="font-semibold hover:text-primary hover:underline"
          >
            {profile.business_name}
          </Link>
          {profile.description ? (
            <p className="truncate text-xs text-muted-foreground">
              {profile.description}
            </p>
          ) : null}
        </div>
      ),
    },
    {
      key: "contact",
      header: "Contact & Tax ID",
      render: (profile) => (
        <div className="space-y-0.5 text-xs text-muted-foreground">
          <p>{profile.business_phone || "—"}</p>
          {profile.tax_id ? (
            <p className="font-mono text-[11px]">TIN: {profile.tax_id}</p>
          ) : null}
          {profile.verification_doc_url ? (
            <a
              href={profile.verification_doc_url}
              target="_blank"
              rel="noreferrer"
              className="inline-block text-[11px] font-medium text-primary hover:underline"
            >
              View verification doc
            </a>
          ) : null}
        </div>
      ),
    },
    {
      key: "status",
      header: "Status",
      render: (profile) => (
        <div className="space-y-1">
          <Badge
            variant={STATUS_VARIANTS[profile.approval_status] ?? "outline"}
            className="rounded-full capitalize"
          >
            {profile.approval_status}
          </Badge>
          {profile.rejection_reason ? (
            <p className="max-w-[200px] truncate text-[11px] text-destructive">
              {profile.rejection_reason}
            </p>
          ) : null}
        </div>
      ),
    },
    {
      key: "submitted",
      header: t("admin.submitted"),
      render: (profile) => (
        <span className="text-xs text-muted-foreground">
          {formatDateTime(profile.created_at)}
        </span>
      ),
    },
    {
      key: "actions",
      header: "Actions",
      className: "text-right",
      render: (profile) => (
        <div className="flex flex-wrap justify-end gap-1.5">
          <Button asChild variant="outline" size="sm" className="rounded-full">
            <Link
              to="/admin/organizers/$organizerId"
              params={{ organizerId: profile.id }}
            >
              <Eye className="h-3.5 w-3.5" />
              View
            </Link>
          </Button>
          {profile.approval_status === "pending" ? (
            <>
              <Button
                size="sm"
                className="rounded-full"
                onClick={() => approve.mutate(profile.id)}
                disabled={approve.isPending}
              >
                {approve.isPending ? (
                  <Loader2 className="h-3.5 w-3.5 animate-spin" />
                ) : (
                  <Check className="h-3.5 w-3.5" />
                )}
                {t("admin.approve")}
              </Button>
              <Button
                size="sm"
                variant="outline"
                className="rounded-full"
                onClick={() => setRejectingId(profile.id)}
              >
                <X className="h-3.5 w-3.5" />
                {t("admin.reject")}
              </Button>
            </>
          ) : null}
        </div>
      ),
    },
  ]

  return (
    <div className="space-y-6">
      <div className="flex flex-col justify-between gap-3 sm:flex-row sm:items-end">
        <div>
          <p className="text-xs font-bold uppercase tracking-widest text-primary">
            {t("admin.eyebrow")}
          </p>
          <h1 className="font-display text-3xl font-bold tracking-tight">
            {t("admin.organizerApprovals")}
          </h1>
          <p className="mt-1 text-sm text-muted-foreground">
            {t("admin.organizerApprovalsSubtitle")}
          </p>
        </div>
        <Button
          variant="outline"
          className="w-fit rounded-full"
          onClick={() => void query.refetch()}
          disabled={query.isFetching}
        >
          <RefreshCw
            className={`h-4 w-4 ${query.isFetching ? "animate-spin" : ""}`}
          />
          {t("common.retry")}
        </Button>
      </div>

      <Tabs
        value={status}
        onValueChange={(value) => {
          setStatus(value as OrganizerFilterStatus)
          setPage(1)
        }}
      >
        <TabsList className="flex-wrap">
          {statuses.map((value) => (
            <TabsTrigger key={value} value={value} className="capitalize">
              {value === "all"
                ? t("common.all", { defaultValue: "All" })
                : t(`admin.status.${value}`)}
            </TabsTrigger>
          ))}
        </TabsList>

        {statuses.map((value) => (
          <TabsContent key={value} value={value} className="mt-5 space-y-4">
            {query.isError ? (
              <Card>
                <CardContent className="p-6 text-sm text-destructive">
                  {query.error instanceof ApiError
                    ? query.error.message
                    : t("common.error")}
                </CardContent>
              </Card>
            ) : (
              <>
                <DataTable
                  columns={columns}
                  rows={items}
                  loading={query.isLoading}
                  emptyTitle={t("admin.empty")}
                  rowKey={(row) => row.id}
                />
                <Pagination
                  page={page}
                  limit={limit}
                  total={total}
                  onPageChange={setPage}
                  onLimitChange={setLimit}
                  pageSizeOptions={[12, 24, 50, 100]}
                />
              </>
            )}
          </TabsContent>
        ))}
      </Tabs>

      <Dialog
        open={rejectingId !== null}
        onOpenChange={(open) => {
          if (!open) {
            setRejectingId(null)
            setReason("")
          }
        }}
      >
        <DialogContent>
          <DialogHeader>
            <DialogTitle>{t("admin.rejectTitle")}</DialogTitle>
            <DialogDescription>
              {t("admin.rejectSubtitle")}
            </DialogDescription>
          </DialogHeader>
          <div className="space-y-2">
            <Label htmlFor="reject-reason">{t("admin.reason")}</Label>
            <Input
              id="reject-reason"
              value={reason}
              onChange={(event) => setReason(event.target.value)}
              placeholder={t("admin.reasonPlaceholder")}
            />
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setRejectingId(null)}>
              {t("admin.cancel")}
            </Button>
            <Button
              variant="destructive"
              disabled={reason.trim().length < 3 || reject.isPending}
              onClick={() => {
                if (rejectingId) {
                  reject.mutate({ id: rejectingId, reason })
                }
              }}
            >
              {reject.isPending ? (
                <Loader2 className="h-4 w-4 animate-spin" />
              ) : null}
              {t("admin.confirmReject")}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}
