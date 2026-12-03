import { Link } from "@tanstack/react-router"
import { useTranslation } from "react-i18next"
import { Loader2 } from "lucide-react"
import { useState, type FormEvent } from "react"

import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Select } from "@/components/ui/select"
import {
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { toast } from "sonner"
import { catalogApi } from "@/lib/catalog-api"
import { useAuth } from "@/app/auth-context"

const CATEGORIES = [
  { value: "concert", label: "Concert" },
  { value: "conference", label: "Conference" },
  { value: "workshop", label: "Workshop" },
  { value: "sports", label: "Sports" },
  { value: "other", label: "Other" },
]

export function EventCreatePage() {
  const { t } = useTranslation()
  const { user } = useAuth()
  const [form, setForm] = useState({
    title: "",
    slug: "",
    description: "",
    category: "other" as const,
    venue: "",
    start_at: "",
    end_at: "",
    timezone: "Africa/Addis_Ababa",
    cover_image: "",
  })
  const [submitting, setSubmitting] = useState(false)

  const isOrganizer = user?.role === "organizer"

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setSubmitting(true)
    try {
      await catalogApi.create({
        title: form.title,
        slug: form.slug,
        description: form.description,
        category: form.category,
        venue: form.venue,
        start_at: form.start_at,
        end_at: form.end_at,
        timezone: form.timezone,
        cover_image: form.cover_image || undefined,
      })
      toast.success(t("events.created"))
      window.location.href = "/events"
    } catch (err) {
      toast.error(err instanceof Error ? err.message : t("common.error"))
    } finally {
      setSubmitting(false)
    }
  }

  if (!isOrganizer) {
    return (
      <div className="container py-10 text-center">
        <h1 className="text-2xl font-semibold">{t("events.organizerOnly")}</h1>
        <p className="mt-2 text-muted-foreground">
          {t("events.organizerOnlyDesc")}
        </p>
      </div>
    )
  }

  return (
    <div className="container py-10">
      <Card className="w-full max-w-2xl">
        <CardHeader>
          <CardTitle>{t("events.createEvent")}</CardTitle>
          <CardDescription>{t("events.createEventDesc")}</CardDescription>
        </CardHeader>
        <CardContent>
          <form className="space-y-5" onSubmit={handleSubmit}>
            <div className="space-y-2">
              <Label htmlFor="title">{t("events.eventTitle")}</Label>
              <Input
                id="title"
                value={form.title}
                onChange={(e) => setForm({ ...form, title: e.target.value })}
                placeholder={t("events.titlePlaceholder")}
                required
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="slug">{t("events.slug")}</Label>
              <Input
                id="slug"
                value={form.slug}
                onChange={(e) => setForm({ ...form, slug: e.target.value })}
                placeholder="summer-concert-2026"
                required
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="description">{t("events.description")}</Label>
              <Input
                id="description"
                value={form.description}
                onChange={(e) =>
                  setForm({ ...form, description: e.target.value })
                }
                required
                minLength={10}
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="category">{t("events.category")}</Label>
              <Select
                value={form.category}
                onValueChange={(value) =>
                  setForm({ ...form, category: value as typeof form.category })
                }
              >
                <SelectTrigger id="category">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {CATEGORIES.map((cat) => (
                    <SelectItem key={cat.value} value={cat.value}>
                      {cat.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
            <div className="space-y-2">
              <Label htmlFor="venue">{t("events.venue")}</Label>
              <Input
                id="venue"
                value={form.venue}
                onChange={(e) => setForm({ ...form, venue: e.target.value })}
                placeholder={t("events.venuePlaceholder")}
                required
              />
            </div>
            <div className="grid gap-4 md:grid-cols-2">
              <div className="space-y-2">
                <Label htmlFor="start_at">{t("events.startsAt")}</Label>
                <Input
                  id="start_at"
                  type="datetime-local"
                  value={form.start_at}
                  onChange={(e) =>
                    setForm({ ...form, start_at: e.target.value })
                  }
                  required
                />
              </div>
              <div className="space-y-2">
                <Label htmlFor="end_at">{t("events.endsAt")}</Label>
                <Input
                  id="end_at"
                  type="datetime-local"
                  value={form.end_at}
                  onChange={(e) => setForm({ ...form, end_at: e.target.value })}
                  required
                />
              </div>
            </div>
            <div className="space-y-2">
              <Label htmlFor="timezone">{t("events.timezone")}</Label>
              <Input
                id="timezone"
                value={form.timezone}
                onChange={(e) =>
                  setForm({ ...form, timezone: e.target.value })
                }
                defaultValue="Africa/Addis_Ababa"
              />
            </div>

            <Button type="submit" className="w-full" disabled={submitting}>
              {submitting ? (
                <Loader2 className="h-4 w-4 animate-spin" />
              ) : null}
              {t("events.createEvent")}
            </Button>
          </form>
        </CardContent>
      </Card>
      <div className="mt-6 text-center">
        <Button asChild variant="outline">
          <Link to="/events">{t("events.backToEvents")}</Link>
        </Button>
      </div>
    </div>
  )
}
