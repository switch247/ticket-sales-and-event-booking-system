import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { useState } from "react"
import { useTranslation } from "react-i18next"
import { Check, Loader2, RefreshCw, X } from "lucide-react"
import { toast } from "sonner"

import { authApi, type OrganizerApprovalStatus } from "@/lib/auth-api"
import { ApiError } from "@/lib/api"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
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
import { Skeleton } from "@/components/ui/skeleton"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"

const statuses: OrganizerApprovalStatus[] = [
  "pending",
  "approved",
  "rejected",
  "suspended",
]

export function AdminOrganizersPage() {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const [status, setStatus] = useState<OrganizerApprovalStatus>("pending")
  const [rejectingId, setRejectingId] = useState<string | null>(null)
  const [reason, setReason] = useState("")

  const query = useQuery({
    queryKey: ["admin", "organizers", status],
    queryFn: () => authApi.listOrganizers(status),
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

  return (
    <div className="container space-y-6 py-10">
      <div className="flex flex-col justify-between gap-3 sm:flex-row sm:items-end">
        <div>
          <p className="text-sm text-muted-foreground">{t("admin.eyebrow")}</p>
          <h1 className="text-3xl font-bold tracking-tight">
            {t("admin.organizerApprovals")}
          </h1>
          <p className="mt-1 text-muted-foreground">
            {t("admin.organizerApprovalsSubtitle")}
          </p>
        </div>
        <Button
          variant="outline"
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
        onValueChange={(value) => setStatus(value as OrganizerApprovalStatus)}
      >
        <TabsList>
          {statuses.map((value) => (
            <TabsTrigger key={value} value={value}>
              {t(`admin.status.${value}`)}
            </TabsTrigger>
          ))}
        </TabsList>

        {statuses.map((value) => (
          <TabsContent key={value} value={value} className="mt-5">
            {query.isLoading ? (
              <div className="space-y-3">
                <Skeleton className="h-28 w-full" />
                <Skeleton className="h-28 w-full" />
              </div>
            ) : query.isError ? (
              <Card>
                <CardContent className="p-6 text-sm text-destructive">
                  {query.error instanceof ApiError
                    ? query.error.message
                    : t("common.error")}
                </CardContent>
              </Card>
            ) : items.length === 0 ? (
              <Card>
                <CardContent className="p-10 text-center text-sm text-muted-foreground">
                  {t("admin.empty")}
                </CardContent>
              </Card>
            ) : (
              <div className="space-y-3">
                {items.map((profile) => (
                  <Card key={profile.id}>
                    <CardHeader className="flex-row items-start justify-between gap-4 space-y-0">
                      <div>
                        <CardTitle className="text-lg">
                          {profile.business_name}
                        </CardTitle>
                        <CardDescription>
                          {t("admin.submitted")}:{" "}
                          {new Date(profile.created_at).toLocaleDateString()}
                        </CardDescription>
                      </div>
                      <Badge variant="outline">{profile.approval_status}</Badge>
                    </CardHeader>
                    <CardContent className="space-y-3">
                      {profile.business_phone ? (
                        <p className="text-sm text-muted-foreground">
                          {t("admin.phone")}: {profile.business_phone}
                        </p>
                      ) : null}
                      {profile.description ? (
                        <p className="text-sm text-muted-foreground">
                          {profile.description}
                        </p>
                      ) : null}
                      {profile.rejection_reason ? (
                        <p className="text-sm text-destructive">
                          {profile.rejection_reason}
                        </p>
                      ) : null}

                      {value === "pending" ? (
                        <div className="flex flex-wrap gap-2">
                          <Button
                            onClick={() => approve.mutate(profile.id)}
                            disabled={approve.isPending}
                          >
                            {approve.isPending ? (
                              <Loader2 className="h-4 w-4 animate-spin" />
                            ) : (
                              <Check className="h-4 w-4" />
                            )}
                            {t("admin.approve")}
                          </Button>
                          <Button
                            variant="outline"
                            onClick={() => setRejectingId(profile.id)}
                          >
                            <X className="h-4 w-4" />
                            {t("admin.reject")}
                          </Button>
                        </div>
                      ) : null}
                    </CardContent>
                  </Card>
                ))}
              </div>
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
