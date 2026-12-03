import { useTranslation } from "react-i18next"
import { Loader2, UserPlus } from "lucide-react"
import { useState, type FormEvent } from "react"

import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { toast } from "sonner"
import { catalogApi } from "@/lib/catalog-api"
import { useAuth } from "@/app/auth-context"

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
      window.location.reload()
    } catch (err) {
      toast.error(err instanceof Error ? err.message : t("common.error"))
    } finally {
      setSubmitting(false)
    }
  }

  if (!isAdmin && !isOrganizer) {
    return (
      <div className="container py-10 text-center">
        <h1 className="text-2xl font-semibold">{t("events.staffOnly")}</h1>
      </div>
    )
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

      <div className="grid gap-6 md:grid-cols-3">
        <Card>
          <CardHeader>
            <CardTitle>{t("events.addStaff")}</CardTitle>
          </CardHeader>
          <CardContent className="space-y-5">
            <form className="space-y-5" onSubmit={handleSubmit}>
              <div className="space-y-2">
                <Label htmlFor="name">{t("events.name")}</Label>
                <Input
                  id="name"
                  value={form.name}
                  onChange={(e) => setForm({ ...form, name: e.target.value })}
                  required
                />
              </div>
              <div className="space-y-2">
                <Label htmlFor="email">{t("events.email")}</Label>
                <Input
                  id="email"
                  type="email"
                  value={form.email}
                  onChange={(e) => setForm({ ...form, email: e.target.value })}
                  required
                />
              </div>
              <div className="space-y-2">
                <Label htmlFor="password">{t("events.password")}</Label>
                <Input
                  id="password"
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
                <Label htmlFor="role">{t("events.role")}</Label>
                <select
                  id="role"
                  value={form.role}
                  onChange={(e) =>
                    setForm({ ...form, role: e.target.value as "pos" | "scanner" })
                  }
                  className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background file:border-0 file:text-sm file:font-medium placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50"
                >
                  <option value="pos">{t("events.rolePos")}</option>
                  <option value="scanner">{t("events.roleScanner")}</option>
                </select>
              </div>
              {isAdmin ? (
                <div className="space-y-2">
                  <Label htmlFor="organizer_id">{t("events.organizer")}</Label>
                  <Input
                    id="organizer_id"
                    value={form.organizer_id}
                    onChange={(e) =>
                      setForm({ ...form, organizer_id: e.target.value })
                    }
                    placeholder={t("events.organizerIdPlaceholder")}
                  />
                </div>
              ) : null}
              <Button type="submit" className="w-full" disabled={submitting}>
                {submitting ? (
                  <Loader2 className="h-4 w-4 animate-spin" />
                ) : null}
                <UserPlus className="h-4 w-4 mr-2" />
                {t("events.createStaff")}
              </Button>
            </form>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>{t("events.currentStaff")}</CardTitle>
          </CardHeader>
          <CardContent>
            <p className="text-sm text-muted-foreground text-center py-4">
              {t("events.noStaff")}
            </p>
          </CardContent>
        </Card>
      </div>
    </div>
  )
}
