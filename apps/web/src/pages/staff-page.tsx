import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { useTranslation } from "react-i18next"
import { KeyRound, Loader2, ShieldBan, ShieldCheck, UserPlus } from "lucide-react"
import { useState, type FormEvent } from "react"
import { toast } from "sonner"

import { useAuth } from "@/app/auth-context"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Checkbox } from "@/components/ui/checkbox"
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
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { catalogApi, type Event, type StaffUser } from "@/lib/catalog-api"

export function StaffPage() {
  const { t } = useTranslation()
  const { user } = useAuth()
  const queryClient = useQueryClient()

  const isAdmin = user?.role === "admin"
  const isOrganizer = user?.role === "organizer"

  const [addStaffDialog, setAddStaffDialog] = useState(false)
  const [form, setForm] = useState({
    name: "",
    email: "",
    password: "",
    role: "pos" as "pos" | "scanner",
    organizer_id: "",
  })

  const [assignStaff, setAssignStaff] = useState<StaffUser | null>(null)
  const [resetTarget, setResetTarget] = useState<StaffUser | null>(null)
  const [newPassword, setNewPassword] = useState("")

  const staffQuery = useQuery({
    queryKey: ["organizer-staff"],
    queryFn: () => catalogApi.listStaff(),
    enabled: isAdmin || isOrganizer,
  })

  const eventsQuery = useQuery({
    queryKey: ["staff-assignable-events", user?.role],
    queryFn: () =>
      isOrganizer
        ? catalogApi.listByOrganizer({ page: 1, limit: 200 })
        : catalogApi.listPublished({ page: 1, limit: 200 }),
    enabled: isAdmin || isOrganizer,
  })

  const staffAssignmentsQuery = useQuery({
    queryKey: ["staff-events", assignStaff?.id],
    queryFn: () => catalogApi.listStaffEvents(assignStaff!.id),
    enabled: Boolean(assignStaff?.id),
  })

  const createStaffMutation = useMutation({
    mutationFn: () =>
      catalogApi.createStaff({
        name: form.name.trim(),
        email: form.email.trim(),
        password: form.password,
        role: form.role,
        ...(isAdmin && form.organizer_id
          ? { organizer_id: form.organizer_id.trim() }
          : {}),
      }),
    onSuccess: async () => {
      toast.success(t("events.staffCreated"))
      setAddStaffDialog(false)
      setForm({
        name: "",
        email: "",
        password: "",
        role: "pos",
        organizer_id: "",
      })
      await queryClient.invalidateQueries({ queryKey: ["organizer-staff"] })
    },
    onError: (err) => {
      toast.error(err instanceof Error ? err.message : t("common.error"))
    },
  })

  const updateStaffMutation = useMutation({
    mutationFn: (vars: {
      userId: string
      status?: "active" | "suspended"
      password?: string
    }) =>
      catalogApi.updateStaff(vars.userId, {
        ...(vars.status ? { status: vars.status } : {}),
        ...(vars.password ? { password: vars.password } : {}),
      }),
    onSuccess: async () => {
      toast.success("Staff account updated.")
      setResetTarget(null)
      setNewPassword("")
      await queryClient.invalidateQueries({ queryKey: ["organizer-staff"] })
    },
    onError: (err) => {
      toast.error(err instanceof Error ? err.message : t("common.error"))
    },
  })

  const toggleAssignMutation = useMutation({
    mutationFn: async (vars: {
      eventId: string
      staffId: string
      assign: boolean
    }) => {
      if (vars.assign) {
        await catalogApi.assignStaffToEvent(vars.eventId, {
          staff_user_id: vars.staffId,
        })
      } else {
        await catalogApi.unassignStaffFromEvent(vars.eventId, vars.staffId)
      }
    },
    onSuccess: async () => {
      await queryClient.invalidateQueries({
        queryKey: ["staff-events", assignStaff?.id],
      })
    },
    onError: (err) => {
      toast.error(
        err instanceof Error ? err.message : "Assignment update failed",
      )
    },
  })

  if (!isAdmin && !isOrganizer) {
    return (
      <div className="py-10 text-center">
        <h1 className="text-2xl font-semibold">{t("events.staffOnly")}</h1>
      </div>
    )
  }

  const staff = staffQuery.data ?? []
  const events: Event[] = eventsQuery.data?.data ?? []
  const assignedEventIds = new Set(staffAssignmentsQuery.data ?? [])

  return (
    <div className="space-y-6">
      <div className="flex flex-col justify-between gap-4 sm:flex-row sm:items-center">
        <div>
          <h1 className="font-display text-3xl font-bold tracking-tight">
            {t("events.staffManagement")}
          </h1>
          <p className="mt-1 text-sm text-muted-foreground">
            {t("events.staffManagementDesc")}
          </p>
        </div>

        <Button
          onClick={() => setAddStaffDialog(true)}
          className="w-fit rounded-full"
        >
          <UserPlus className="h-4 w-4" />
          {t("events.addStaff")}
        </Button>
      </div>

      <Card className="rounded-2xl">
        <CardHeader>
          <CardTitle className="font-display text-lg">
            {t("events.currentStaff")}
          </CardTitle>
        </CardHeader>
        <CardContent>
          {staffQuery.isLoading ? (
            <div className="flex h-48 items-center justify-center">
              <Loader2 className="h-6 w-6 animate-spin" />
            </div>
          ) : staff.length === 0 ? (
            <p className="py-8 text-center text-sm text-muted-foreground">
              {t("events.noStaff")}
            </p>
          ) : (
            <div className="overflow-x-auto">
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>Name</TableHead>
                    <TableHead>Email</TableHead>
                    <TableHead>Role</TableHead>
                    <TableHead>Status</TableHead>
                    <TableHead className="text-right">Actions</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {staff.map((s) => {
                    const suspended = s.status === "suspended"
                    return (
                      <TableRow key={s.id}>
                        <TableCell className="font-medium">{s.name}</TableCell>
                        <TableCell className="font-mono text-xs text-muted-foreground">
                          {s.email}
                        </TableCell>
                        <TableCell>
                          <Badge
                            variant="outline"
                            className="rounded-full uppercase"
                          >
                            {s.role}
                          </Badge>
                        </TableCell>
                        <TableCell>
                          <Badge
                            variant={suspended ? "destructive" : "secondary"}
                            className="rounded-full capitalize"
                          >
                            {s.status}
                          </Badge>
                        </TableCell>
                        <TableCell className="text-right">
                          <div className="flex flex-wrap justify-end gap-1.5">
                            <Button
                              size="sm"
                              variant="outline"
                              className="rounded-full"
                              onClick={() => setAssignStaff(s)}
                            >
                              Events
                            </Button>
                            <Button
                              size="sm"
                              variant="outline"
                              className="rounded-full"
                              onClick={() => {
                                setResetTarget(s)
                                setNewPassword("")
                              }}
                            >
                              <KeyRound className="h-3.5 w-3.5" />
                              Reset PW
                            </Button>
                            <Button
                              size="sm"
                              variant={suspended ? "default" : "destructive"}
                              className="rounded-full"
                              disabled={updateStaffMutation.isPending}
                              onClick={() =>
                                updateStaffMutation.mutate({
                                  userId: s.id,
                                  status: suspended ? "active" : "suspended",
                                })
                              }
                            >
                              {suspended ? (
                                <>
                                  <ShieldCheck className="h-3.5 w-3.5" />
                                  Reactivate
                                </>
                              ) : (
                                <>
                                  <ShieldBan className="h-3.5 w-3.5" />
                                  Suspend
                                </>
                              )}
                            </Button>
                          </div>
                        </TableCell>
                      </TableRow>
                    )
                  })}
                </TableBody>
              </Table>
            </div>
          )}
        </CardContent>
      </Card>

      {/* Add Staff Dialog */}
      <Dialog open={addStaffDialog} onOpenChange={setAddStaffDialog}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>{t("events.addStaff")}</DialogTitle>
          </DialogHeader>
          <form
            className="space-y-4"
            onSubmit={(e: FormEvent) => {
              e.preventDefault()
              createStaffMutation.mutate()
            }}
          >
            <div className="space-y-2">
              <Label htmlFor="staff-name">{t("events.name")}</Label>
              <Input
                id="staff-name"
                value={form.name}
                onChange={(e) => setForm({ ...form, name: e.target.value })}
                required
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="staff-email">{t("auth.email")}</Label>
              <Input
                id="staff-email"
                type="email"
                value={form.email}
                onChange={(e) => setForm({ ...form, email: e.target.value })}
                required
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="staff-password">{t("auth.password")}</Label>
              <Input
                id="staff-password"
                type="password"
                minLength={8}
                value={form.password}
                onChange={(e) => setForm({ ...form, password: e.target.value })}
                required
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="staff-role">{t("events.role")}</Label>
              <select
                id="staff-role"
                className="h-10 w-full rounded-md border border-input bg-background px-3 text-sm"
                value={form.role}
                onChange={(e) =>
                  setForm({
                    ...form,
                    role: e.target.value as "pos" | "scanner",
                  })
                }
              >
                <option value="pos">{t("events.rolePos")}</option>
                <option value="scanner">{t("events.roleScanner")}</option>
              </select>
            </div>
            {isAdmin ? (
              <div className="space-y-2">
                <Label htmlFor="staff-org-id">{t("events.organizer")}</Label>
                <Input
                  id="staff-org-id"
                  value={form.organizer_id}
                  onChange={(e) =>
                    setForm({ ...form, organizer_id: e.target.value })
                  }
                  placeholder={t("events.organizerIdPlaceholder")}
                />
              </div>
            ) : null}
            <DialogFooter>
              <Button
                type="button"
                variant="ghost"
                onClick={() => setAddStaffDialog(false)}
              >
                {t("admin.cancel")}
              </Button>
              <Button type="submit" disabled={createStaffMutation.isPending}>
                {createStaffMutation.isPending ? (
                  <Loader2 className="h-4 w-4 animate-spin" />
                ) : null}
                {t("events.createStaff")}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>

      {/* Assign Staff to Events Dialog */}
      <Dialog
        open={Boolean(assignStaff)}
        onOpenChange={(open) => {
          if (!open) setAssignStaff(null)
        }}
      >
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Event Assignments</DialogTitle>
            <DialogDescription>
              Assign {assignStaff?.name} to specific events
            </DialogDescription>
          </DialogHeader>
          <div className="max-h-[60vh] space-y-2 overflow-y-auto">
            {events.map((ev) => {
              const checked = assignedEventIds.has(ev.id)
              return (
                <div
                  key={ev.id}
                  className="flex items-center justify-between rounded-xl border p-3 text-sm"
                >
                  <div>
                    <p className="font-medium">{ev.title}</p>
                    <p className="text-xs text-muted-foreground">{ev.venue}</p>
                  </div>
                  <Checkbox
                    checked={checked}
                    disabled={toggleAssignMutation.isPending}
                    onCheckedChange={(val) => {
                      if (!assignStaff) return
                      toggleAssignMutation.mutate({
                        eventId: ev.id,
                        staffId: assignStaff.id,
                        assign: val === true,
                      })
                    }}
                  />
                </div>
              )
            })}
          </div>
        </DialogContent>
      </Dialog>

      {/* Reset Password Dialog */}
      <Dialog
        open={Boolean(resetTarget)}
        onOpenChange={(open) => {
          if (!open) setResetTarget(null)
        }}
      >
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Reset Staff Password</DialogTitle>
            <DialogDescription>
              Set a new temporary password for {resetTarget?.name}. Active
              sessions will be signed out.
            </DialogDescription>
          </DialogHeader>
          <form
            className="space-y-4"
            onSubmit={(e) => {
              e.preventDefault()
              if (!resetTarget) return
              updateStaffMutation.mutate({
                userId: resetTarget.id,
                password: newPassword,
              })
            }}
          >
            <div className="space-y-2">
              <Label htmlFor="reset-staff-pw">New Password</Label>
              <Input
                id="reset-staff-pw"
                type="password"
                minLength={8}
                value={newPassword}
                onChange={(e) => setNewPassword(e.target.value)}
                required
              />
            </div>
            <DialogFooter>
              <Button
                type="button"
                variant="ghost"
                onClick={() => setResetTarget(null)}
              >
                {t("admin.cancel")}
              </Button>
              <Button type="submit" disabled={updateStaffMutation.isPending}>
                {updateStaffMutation.isPending ? (
                  <Loader2 className="h-4 w-4 animate-spin" />
                ) : null}
                Update Password
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>
    </div>
  )
}
