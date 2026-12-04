import { useTranslation } from "react-i18next"
import { Loader2, UserPlus } from "lucide-react"
import { useEffect, useState, type FormEvent } from "react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Badge } from "@/components/ui/badge"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import {
  Select,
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
import { useAuth } from "@/app/auth-context"
import {
  catalogApi,
  type Event,
  type StaffUser,
} from "@/lib/catalog-api"
import { formatDateTime } from "@/lib/format"

export function StaffPage() {
  const { t } = useTranslation()
  const { user } = useAuth()
  const [form, setForm] = useState({
    name: "",
    email: "",
    password: "",
    role: "pos" as "pos" | "scanner",
    organizer_id: "",
  })
  const [submitting, setSubmitting] = useState(false)

  const [staff, setStaff] = useState<StaffUser[]>([])
  const [events, setEvents] = useState<Event[]>([])
  const [staffLoading, setStaffLoading] = useState(true)

  const [assignDialog, setAssignDialog] = useState(false)
  const [addStaffDialog, setAddStaffDialog] = useState(false)
  const [assignStaffId, setAssignStaffId] = useState("")
  const [assignStaffName, setAssignStaffName] = useState("")
  const [assignments, setAssignments] = useState<Record<string, boolean>>({})

  const isAdmin = user?.role === "admin"
  const isOrganizer = user?.role === "organizer"

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setSubmitting(true)
    try {
      const input = {
        name: form.name,
        email: form.email,
        password: form.password,
        role: form.role,
        ...(isAdmin && form.organizer_id ? { organizer_id: form.organizer_id } : {}),
      }
      await catalogApi.createStaff(input)
      toast.success(t("events.staffCreated"))
      setForm({
        name: "",
        email: "",
        password: "",
        role: "pos",
        organizer_id: "",
      })
      await loadStaff()
    } catch (err) {
      toast.error(err instanceof Error ? err.message : t("common.error"))
    } finally {
      setSubmitting(false)
    }
  }

  async function loadStaff() {
    setStaffLoading(true)
    try {
      const [staffRes, eventsRes] = await Promise.all([
        catalogApi.listStaff(),
        isOrganizer ? catalogApi.listByOrganizer() : catalogApi.listPublished({ page: 1, limit: 200 }),
      ])
      setStaff(staffRes ?? [])
      setEvents(
        Array.isArray(eventsRes) ? eventsRes : (eventsRes.data ?? []),
      )
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to load staff")
    } finally {
      setStaffLoading(false)
    }
  }

  useEffect(() => {
    void loadStaff()
  }, [])

  const normalizedEvents = events

  useEffect(() => {
    if (!assignDialog || !assignStaffId) return
    let active = true
    async function load() {
      try {
        const eventIds = await catalogApi.listStaffEvents(assignStaffId)
        const map = Object.fromEntries(
          normalizedEvents.map((e) => [e.id, false]),
        )
        for (const id of eventIds) map[id] = true
        if (active) setAssignments(map)
      } catch {
        // ignore assignment load errors; toggles still work
      }
    }
    void load()
    return () => {
      active = false
    }
  }, [assignDialog, assignStaffId, normalizedEvents])

  if (!isAdmin && !isOrganizer) {
    return (
      <div className="container py-10 text-center">
        <h1 className="text-2xl font-semibold">{t("events.staffOnly")}</h1>
        <p className="mt-2 text-muted-foreground">{t("events.staffManagementDesc")}</p>
      </div>
    )
  }

  async function toggleAssignment(eventId: string, checked: boolean) {
    if (!assignStaffId) return
    try {
      if (checked) {
        await catalogApi.assignStaffToEvent(eventId, { staff_user_id: assignStaffId })
      } else {
        await catalogApi.unassignStaffFromEvent(eventId, assignStaffId)
      }
      setAssignments((prev) => ({ ...prev, [eventId]: checked }))
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Assignment update failed")
      setAssignments((prev) => ({ ...prev, [eventId]: !checked }))
    }
  }

  return (
    <div className="container py-10">
      <div className="flex flex-col justify-between gap-4 md:flex-row md:items-center mb-6">
        <div>
          <h1 className="text-3xl font-bold tracking-tight">
            {t("events.staffManagement")}
          </h1>
          <p className="mt-2 text-muted-foreground">
            {t("events.staffManagementDesc")}
          </p>
        </div>
      </div>

      <div className="flex items-center justify-between">
        <Button
          variant="outline"
          onClick={() => {
            setForm({
              name: "",
              email: "",
              password: "",
              role: "pos",
              organizer_id: "",
            })
            setAddStaffDialog(true)
          }}
          className="w-full md:w-auto"
        >
          <UserPlus className="mr-2 h-4 w-4" />
          {t("events.addStaff")}
        </Button>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>{t("events.currentStaff")}</CardTitle>
        </CardHeader>
        <CardContent>
          {staffLoading && staff.length === 0 ? (
            <div className="h-64 flex items-center justify-center">
              <Loader2 className="h-6 w-6 animate-spin" />
            </div>
          ) : staff.length === 0 ? (
            <p className="text-sm text-muted-foreground text-center py-8">
              {t("events.noStaff")}
            </p>
          ) : (
            <div className="overflow-x-auto">
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead className="w-40">Name</TableHead>
                    <TableHead>Email</TableHead>
                    <TableHead className="w-32">Role</TableHead>
                    <TableHead className="w-32">Organization</TableHead>
                    <TableHead className="w-40">Assigned Events</TableHead>
                    <TableHead className="w-32">Actions</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {staff.map((s) => (
                    <TableRow key={s.id}>
                      <TableCell className="font-medium">{s.name}</TableCell>
                      <TableCell className="font-mono text-xs text-muted-foreground">
                        {s.email}
                      </TableCell>
                      <TableCell>
                        <Badge variant="outline" className="capitalize">
                          {s.role}
                        </Badge>
                      </TableCell>
                      <TableCell className="text-muted-foreground text-sm">
                        {s.organizer_id ?? "—"}
                      </TableCell>
                      <TableCell className="text-muted-foreground text-sm">
                        —
                      </TableCell>
                      <TableCell>
                        <Button
                          size="sm"
                          onClick={() => {
                            setAssignStaffId(s.id)
                            setAssignStaffName(s.name)
                            setAssignments({})
                            setAssignDialog(true)
                          }}
                        >
                          Manage Events
                        </Button>
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </div>
          )}
        </CardContent>
      </Card>

      <Dialog
        open={assignDialog}
        onOpenChange={(open) => {
          setAssignDialog(open)
          if (!open) {
            setAssignStaffId("")
            setAssignStaffName("")
            setAssignments({})
          }
        }}
      >
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Event Assignments</DialogTitle>
            <DialogDescription>
              Assign {assignStaffName} to events
            </DialogDescription>
          </DialogHeader>
          <div className="space-y-2 max-h-[60vh] overflow-y-auto">
            {normalizedEvents.map((ev: Event) => {
              const checked = assignments[ev.id] ?? false
              return (
                <div
                  key={ev.id}
                  className="flex items-center justify-between gap-2 p-3 rounded-lg border bg-muted/50"
                >
                  <div className="flex items-center gap-3">
                    <span className="font-medium truncate w-48">
                      {ev.title}
                    </span>
                    <span className="text-xs text-muted-foreground">
                      {formatDateTime(ev.start_at)}
                    </span>
                  </div>
                  <Select
                    onValueChange={(value) =>
                      toggleAssignment(ev.id, value === "assigned")
                    }
                    defaultValue={checked ? "assigned" : "unassigned"}
                  >
                    <SelectTrigger className="w-32 h-9">
                      <SelectValue
                        placeholder={checked ? "Assigned" : "Unassigned"}
                      />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem value="assigned">Assign</SelectItem>
                      <SelectItem value="unassigned">Unassign</SelectItem>
                    </SelectContent>
                  </Select>
                </div>
              )
            })}
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setAssignDialog(false)}>
              Done
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* Add staff member modal */}
      <Dialog
        open={addStaffDialog}
        onOpenChange={(open) => {
          setAddStaffDialog(open)
          if (!open) {
            setForm({
              name: "",
              email: "",
              password: "",
              role: "pos",
              organizer_id: "",
            })
          }
        }}
      >
        <DialogContent>
          <DialogHeader>
            <DialogTitle>{t("events.addStaff")}</DialogTitle>
            <DialogDescription>
              {t("events.staffManagementDesc")}
            </DialogDescription>
          </DialogHeader>
          <form id="add-staff-form" className="space-y-5" onSubmit={handleSubmit}>
            <div className="space-y-2">
              <Label htmlFor="add-staff-name">{t("events.name")}</Label>
              <Input
                id="add-staff-name"
                value={form.name}
                onChange={(e) => setForm({ ...form, name: e.target.value })}
                required
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="add-staff-email">{t("events.email")}</Label>
              <Input
                id="add-staff-email"
                type="email"
                value={form.email}
                onChange={(e) => setForm({ ...form, email: e.target.value })}
                required
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="add-staff-password">{t("events.password")}</Label>
              <Input
                id="add-staff-password"
                type="password"
                value={form.password}
                onChange={(e) =>
                  setForm({ ...form, password: e.target.value })
                }
                required
                minLength={8}
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="add-staff-role">{t("events.role")}</Label>
              <Select
                onValueChange={(value: string) =>
                  setForm({ ...form, role: value as "pos" | "scanner" })
                }
              >
                <SelectTrigger className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background file:border-0 file:text-sm file:font-medium placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50">
                  <SelectValue placeholder={form.role} />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="pos">{t("events.rolePos")}</SelectItem>
                  <SelectItem value="scanner">{t("events.roleScanner")}</SelectItem>
                </SelectContent>
              </Select>
            </div>
            {isAdmin ? (
              <div className="space-y-2">
                <Label htmlFor="add-staff-organizer_id">{t("events.organizer")}</Label>
                <Input
                  id="add-staff-organizer_id"
                  value={form.organizer_id}
                  onChange={(e) =>
                    setForm({ ...form, organizer_id: e.target.value })
                  }
                  placeholder={t("events.organizerIdPlaceholder")}
                />
              </div>
            ) : null}
          </form>
          <DialogFooter>
            <Button
              variant="outline"
              onClick={() => setAddStaffDialog(false)}
              disabled={submitting}
            >
              Cancel
            </Button>
            <Button
              type="submit"
              form="add-staff-form"
              disabled={submitting}
            >
              {submitting ? (
                <Loader2 className="h-4 w-4 animate-spin" />
              ) : null}
              <UserPlus className="h-4 w-4 mr-2" />
              {t("events.createStaff")}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}
