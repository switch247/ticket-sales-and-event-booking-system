import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { Link, useNavigate, useParams } from "@tanstack/react-router"
import { ArrowLeft, Loader2 } from "lucide-react"
import { useState, type FormEvent } from "react"
import { useTranslation } from "react-i18next"
import { toast } from "sonner"

import { DateTimePicker } from "@/components/shared/date-time-picker"
import { ImageUploadField } from "@/components/shared/image-upload-field"
import { TimezoneSelect } from "@/components/shared/timezone-select"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Skeleton } from "@/components/ui/skeleton"
import { catalogApi, type Event, type EventCategory } from "@/lib/catalog-api"
import { useEventCategories } from "@/lib/constants"

function EventEditForm({ ev }: { ev: Event }) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const categories = useEventCategories()

  const [title, setTitle] = useState(ev.title)
  const [description, setDescription] = useState(ev.description)
  const [category, setCategory] = useState<EventCategory>(ev.category)
  const [venue, setVenue] = useState(ev.venue)
  const [startAt, setStartAt] = useState(
    ev.start_at ? ev.start_at.slice(0, 16) : "",
  )
  const [endAt, setEndAt] = useState(ev.end_at ? ev.end_at.slice(0, 16) : "")
  const [timezone, setTimezone] = useState(ev.timezone || "Africa/Addis_Ababa")
  const [coverImage, setCoverImage] = useState(ev.cover_image_url ?? "")

  const updateMutation = useMutation({
    mutationFn: () =>
      catalogApi.update(ev.id, {
        title: title.trim(),
        description: description.trim(),
        category,
        venue: venue.trim(),
        start_at: new Date(startAt).toISOString(),
        end_at: new Date(endAt).toISOString(),
        timezone,
        cover_image: coverImage.trim(),
      }),
    onSuccess: async () => {
      toast.success(t("events.updated"))
      await queryClient.invalidateQueries({
        queryKey: ["organizer-event", ev.id],
      })
      await queryClient.invalidateQueries({ queryKey: ["organizer-events"] })
      void navigate({
        to: "/organizer/events/$eventId",
        params: { eventId: ev.id },
      })
    },
    onError: (err) => {
      toast.error(err instanceof Error ? err.message : t("common.error"))
    },
  })

  function handleSubmit(e: FormEvent) {
    e.preventDefault()
    updateMutation.mutate()
  }

  return (
    <form className="space-y-5" onSubmit={handleSubmit}>
      <div className="space-y-2">
        <Label htmlFor="edit-title">{t("events.eventTitle")}</Label>
        <Input
          id="edit-title"
          value={title}
          onChange={(e) => setTitle(e.target.value)}
          required
        />
      </div>

      <div className="space-y-2">
        <Label htmlFor="edit-category">{t("events.category")}</Label>
        <Select
          value={category}
          onValueChange={(v) => setCategory(v as EventCategory)}
        >
          <SelectTrigger id="edit-category">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {categories.map((c) => (
              <SelectItem key={c.value} value={c.value}>
                {c.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>

      <div className="space-y-2">
        <Label htmlFor="edit-desc">{t("events.description")}</Label>
        <textarea
          id="edit-desc"
          rows={5}
          className="w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
          value={description}
          onChange={(e) => setDescription(e.target.value)}
          minLength={10}
          required
        />
      </div>

      <div className="grid gap-4 sm:grid-cols-2">
        <div className="space-y-2">
          <Label htmlFor="edit-venue">{t("events.venue")}</Label>
          <Input
            id="edit-venue"
            value={venue}
            onChange={(e) => setVenue(e.target.value)}
            required
          />
        </div>
        <TimezoneSelect
          id="edit-tz"
          label={t("events.timezone")}
          value={timezone}
          onChange={setTimezone}
        />
      </div>

      <div className="grid gap-4 sm:grid-cols-2">
        <DateTimePicker
          id="edit-start"
          label={t("events.startsAt")}
          value={startAt}
          onChange={setStartAt}
          required
        />
        <DateTimePicker
          id="edit-end"
          label={t("events.endsAt")}
          value={endAt}
          onChange={setEndAt}
          required
        />
      </div>

      <ImageUploadField
        label={t("events.uploadCover", { defaultValue: "Cover Image" })}
        description={t("events.coverImageDesc", {
          defaultValue: "Upload an image to storage or paste a public URL.",
        })}
        value={coverImage}
        onChange={setCoverImage}
      />

      <Button
        type="submit"
        className="rounded-full px-6"
        disabled={updateMutation.isPending || ev.status === "cancelled"}
      >
        {updateMutation.isPending ? (
          <Loader2 className="h-4 w-4 animate-spin" />
        ) : null}
        Save Changes
      </Button>
    </form>
  )
}

export function OrganizerEventEditPage() {
  const { t } = useTranslation()
  const params = useParams({ strict: false }) as { eventId?: string }
  const eventId = params.eventId ?? ""

  const eventQuery = useQuery({
    queryKey: ["organizer-event", eventId],
    queryFn: () => catalogApi.get(eventId),
    enabled: Boolean(eventId),
  })

  if (eventQuery.isLoading) {
    return <Skeleton className="h-96 w-full rounded-2xl" />
  }

  const ev = eventQuery.data
  if (!ev) return null

  return (
    <div className="max-w-3xl space-y-6">
      <Link
        to="/organizer/events/$eventId"
        params={{ eventId }}
        className="inline-flex items-center gap-1.5 text-xs font-medium text-muted-foreground hover:text-foreground"
      >
        <ArrowLeft className="h-3.5 w-3.5" />
        Back to Event Hub
      </Link>

      <Card className="rounded-2xl">
        <CardHeader>
          <CardTitle className="font-display text-2xl">
            {t("events.editEvent")}
          </CardTitle>
        </CardHeader>
        <CardContent>
          <EventEditForm key={ev.updated_at} ev={ev} />
        </CardContent>
      </Card>
    </div>
  )
}
