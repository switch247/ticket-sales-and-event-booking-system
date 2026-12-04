import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { useState } from "react"
import { useTranslation } from "react-i18next"
import { toast } from "sonner"

import { useAuth } from "@/app/auth-context"
import { DataTable, type DataColumn } from "@/components/data/data-table"
import { Pagination } from "@/components/data/pagination"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import type { Role, UserStatus } from "@/lib/auth-api"
import { financeApi, type AdminUser } from "@/lib/finance-api"

const ROLES: Role[] = ["attendee", "organizer", "pos", "scanner", "admin"]

export function AdminUsersPage() {
  const { t } = useTranslation()
  const { user: currentUser } = useAuth()
  const queryClient = useQueryClient()
  const [roleFilter, setRoleFilter] = useState<string>("")
  const [page, setPage] = useState(1)
  const [limit, setLimit] = useState(20)

  const usersQuery = useQuery({
    queryKey: ["admin-users", roleFilter, page, limit],
    queryFn: () => financeApi.listAdminUsers(roleFilter || undefined, page, limit),
  })

  const updateUserMutation = useMutation({
    mutationFn: (vars: { id: string; role?: Role; status?: UserStatus }) =>
      financeApi.updateAdminUser(vars.id, {
        ...(vars.role ? { role: vars.role } : {}),
        ...(vars.status ? { status: vars.status } : {}),
      }),
    onSuccess: async () => {
      toast.success("User updated")
      await queryClient.invalidateQueries({ queryKey: ["admin-users"] })
    },
    onError: (err) => {
      toast.error(err instanceof Error ? err.message : "Failed to update user")
    },
  })

  const users = usersQuery.data?.data ?? []
  const total = usersQuery.data?.meta?.total ?? 0

  const columns: DataColumn<AdminUser>[] = [
    {
      key: "user",
      header: "User",
      render: (u) => (
        <div>
          <p className="font-semibold">{u.name}</p>
          <p className="text-xs text-muted-foreground">{u.email}</p>
        </div>
      ),
    },
    {
      key: "role",
      header: "Role",
      render: (u) => {
        const self = currentUser?.id === u.id
        return (
          <select
            aria-label={`Role for ${u.email}`}
            disabled={self || updateUserMutation.isPending}
            className="h-8 rounded-md border border-input bg-background px-2 text-xs capitalize disabled:opacity-50"
            value={u.role}
            onChange={(e) =>
              updateUserMutation.mutate({
                id: u.id,
                role: e.target.value as Role,
              })
            }
          >
            {ROLES.map((r) => (
              <option key={r} value={r}>
                {r}
              </option>
            ))}
          </select>
        )
      },
    },
    {
      key: "status",
      header: "Status",
      render: (u) => (
        <Badge
          variant={
            u.status === "active"
              ? "default"
              : u.status === "suspended"
                ? "destructive"
                : "secondary"
          }
          className="rounded-full capitalize"
        >
          {u.status}
        </Badge>
      ),
    },
    {
      key: "actions",
      header: "",
      className: "text-right",
      render: (u) => {
        const self = currentUser?.id === u.id
        if (self) {
          return (
            <span className="text-xs text-muted-foreground">Current admin</span>
          )
        }
        const suspended = u.status === "suspended"
        return (
          <Button
            size="sm"
            variant={suspended ? "outline" : "destructive"}
            className="rounded-full"
            disabled={updateUserMutation.isPending}
            onClick={() =>
              updateUserMutation.mutate({
                id: u.id,
                status: suspended ? "active" : "suspended",
              })
            }
          >
            {suspended ? "Activate" : "Suspend"}
          </Button>
        )
      },
    },
  ]

  return (
    <div className="space-y-6">
      <div>
        <h1 className="font-display text-3xl font-bold tracking-tight">
          {t("adminUsers.title", { defaultValue: "Platform Users" })}
        </h1>
        <p className="mt-1 text-sm text-muted-foreground">
          {t("adminUsers.subtitle", {
            defaultValue:
              "Manage attendees, organizers, POS/scanner staff, and administrator accounts.",
          })}
        </p>
      </div>

      <Card className="rounded-2xl">
        <CardHeader className="flex flex-col justify-between gap-3 sm:flex-row sm:items-center">
          <CardTitle className="font-display text-lg">
            {t("adminUsers.directory", { defaultValue: "Users" })} ({total})
          </CardTitle>
          <div className="flex flex-wrap gap-1.5">
            {["", ...ROLES].map((r) => (
              <Button
                key={r || "all"}
                size="sm"
                variant={roleFilter === r ? "default" : "outline"}
                className="rounded-full capitalize"
                onClick={() => {
                  setRoleFilter(r)
                  setPage(1)
                }}
              >
                {r || "All"}
              </Button>
            ))}
          </div>
        </CardHeader>
        <CardContent>
          <DataTable
            columns={columns}
            rows={users}
            rowKey={(u) => u.id}
            loading={usersQuery.isLoading}
            emptyTitle="No users found"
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
