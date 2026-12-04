import { useState } from "react"
import { Loader2, RefreshCw } from "lucide-react"

import { useAuth } from "@/app/auth-context"
import { toast } from "sonner"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Select } from "@/components/ui/select"
import {
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import type { Role, UserStatus } from "@/lib/auth-api"
import { financeApi, type AdminUser } from "@/lib/finance-api"
import { formatDateTime } from "@/lib/format"

export function AdminUsersPage() {
  const { user } = useAuth()
  const [users, setUsers] = useState<AdminUser[]>([])
  const [loading, setLoading] = useState(false)
  const [saving, setSaving] = useState<Set<string>>(new Set())

  const isSelf = (id: string) => user?.id === id

  async function load() {
    setLoading(true)
    try {
      const res = await financeApi.listAdminUsers(undefined, 1, 100)
      setUsers(res.data ?? [])
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to load users")
    } finally {
      setLoading(false)
    }
  }

  async function handleUpdate(id: string, field: "role" | "status", value: string) {
    if (isSelf(id) && field === "role") {
      toast.error("You cannot change your own role")
      return
    }
    setSaving((prev) => new Set([...prev, id]))
    try {
      const patch: { role?: Role; status?: UserStatus } = {}
      if (field === "role") patch.role = value as Role
      if (field === "status") patch.status = value as UserStatus
      await financeApi.updateAdminUser(id, patch)
      setUsers((prev) =>
        prev.map((u) => (u.id === id ? { ...u, [field]: value } : u)),
      )
      toast.success("User updated")
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to update user")
    } finally {
      setSaving((prev) => {
        const next = new Set(prev)
        next.delete(id)
        return next
      })
    }
  }

  if (loading) {
    return (
      <div className="container py-10">
        <div className="space-y-3">
          {[1, 2, 3].map((i) => (
            <Loader2 key={i} className="h-5 w-5 animate-spin" />
          ))}
        </div>
      </div>
    )
  }

  return (
    <div className="container space-y-6 py-10">
      <div className="flex flex-col justify-between gap-4 sm:flex-row sm:items-center">
        <div>
          <h1 className="text-3xl font-bold tracking-tight">Platform Users</h1>
          <p className="mt-1 text-muted-foreground">
            Manage platform accounts, roles, and account status.
          </p>
        </div>
        <Button onClick={() => void load()}>
          <RefreshCw className="mr-2 h-4 w-4" />
          Refresh
        </Button>
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="text-base">Users &amp; Roles</CardTitle>
        </CardHeader>
        <CardContent>
          <div className="overflow-x-auto">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead className="w-32">Name</TableHead>
                  <TableHead>Email</TableHead>
                  <TableHead className="w-48">Role</TableHead>
                  <TableHead className="w-48">Status</TableHead>
                  <TableHead className="w-40">Organizer</TableHead>
                  <TableHead className="w-32">Created</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {users.length === 0 ? (
                  <TableRow>
                    <TableCell colSpan={6} className="text-center py-8 text-muted-foreground">
                      No users found.
                    </TableCell>
                  </TableRow>
                ) : (
                  users.map((u) => (
                    <TableRow key={u.id}>
                      <TableCell className="font-medium">
                        {u.name}
                      </TableCell>
                      <TableCell className="font-mono text-xs text-muted-foreground">
                        {u.email}
                      </TableCell>
                      <TableCell>
                        <Select
                          onValueChange={(value) =>
                            void handleUpdate(u.id, "role", value)
                          }
                          disabled={saving.has(u.id)}
                        >
                          <SelectTrigger className="w-32 h-9">
                            <SelectValue placeholder={u.role} />
                          </SelectTrigger>
                          <SelectContent>
                            {[
                              "attendee",
                              "organizer",
                              "pos",
                              "scanner",
                              "admin",
                            ].map((r) => (
                              <SelectItem key={r} value={r}>
                                {r}
                              </SelectItem>
                            ))}
                          </SelectContent>
                        </Select>
                      </TableCell>
                      <TableCell>
                        <Select
                          onValueChange={(value) =>
                            void handleUpdate(u.id, "status", value)
                          }
                          disabled={saving.has(u.id)}
                        >
                          <SelectTrigger className="w-32 h-9">
                            <SelectValue placeholder={u.status} />
                          </SelectTrigger>
                          <SelectContent>
                            {["active", "suspended", "pending"].map((st) => (
                              <SelectItem key={st} value={st}>
                                {st}
                              </SelectItem>
                            ))}
                          </SelectContent>
                        </Select>
                      </TableCell>
                      <TableCell className="text-muted-foreground text-sm">
                        {u.organizer_id ?? "—"}
                      </TableCell>
                      <TableCell className="text-muted-foreground text-sm">
                        {formatDateTime(u.created_at)}
                      </TableCell>
                    </TableRow>
                  ))
                )}
              </TableBody>
            </Table>
          </div>
        </CardContent>
      </Card>
    </div>
  )
}
