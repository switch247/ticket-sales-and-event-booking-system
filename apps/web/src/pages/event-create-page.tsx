import { Link, useNavigate } from "@tanstack/react-router"
import { useMutation, useQueryClient } from "@tanstack/react-query"
import { useTranslation } from "react-i18next"
import {
  AlertTriangle,
  ArrowLeft,
  ArrowRight,
  CalendarDays,
  ImagePlus,
  Loader2,
  MapPin,
  Ticket,
  Upload,
} from "lucide-react"
import { useState } from "react"
import { toast } from "sonner"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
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
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Textarea } from "@/components/ui/textarea"
import {
  CURRENCY_OPTIONS,
  EVENT_CATEGORIES,
  EVENT_STEPS,
  getCategoryLabel,
  MAX_DESCRIPTION_LENGTH,
  MIN_DESCRIPTION_LENGTH,
  SLUG_MAX_LENGTH,
  TITLE_MAX_LENGTH,
} from "@/lib/constants"
import { catalogApi, type EventCategory } from "@/lib/catalog-api"
import { useAuth } from "@/app/auth-context"

function slugify(value: string): string {
  return value
    .toLowerCase()
    .trim()
    .replace(/[^a-z0-9\s-]/g, "")
    .replace(/\s+/g, "-")
    .replace(/-+/g, "-")
    .replace(/^-+|-+$/g, "")
    .slice(0, SLUG_MAX_LENGTH)
}

export function EventCreatePage() {
  const { t } = useTranslation()
  const { user, organizer } = useAuth()
  const navigate = useNavigate()
  const queryClient = useQueryClient()

  const isOrganizer = user?.role === "organizer"
  const [currentStep, setCurrentStep] = useState(1)
  const [coverImageDialog, setCoverImageDialog] = useState(false)
  const [coverImageFile, setCoverImageFile] = useState<File | null>(null)
  const [coverImagePreview, setCoverImagePreview] = useState<string | null>(
    null,
  )
  const [coverImageUrl, setCoverImageUrl] = useState("")

  const [form, setForm] = useState<{
    title: string
    slug: string
    description: string
    category: EventCategory
    venue: string
    start_at: string
    end_at: string
    timezone: string
    currency: string
    cover_image?: string
  }>({
    title: "",
    slug: "",
    description: "",
    category: "concert",
    venue: "",
    start_at: "",
    end_at: "",
    timezone: "Africa/Addis_Ababa",
    currency: "ETB",
    cover_image: "",
  })

  const [slugTouched, setSlugTouched] = useState(false)
  const [submitting, setSubmitting] = useState(false)


  const createMutation = useMutation({
    mutationFn: async (input: typeof form) => {
      const startAt = new Date(input.start_at).toISOString()
      const endAt = new Date(input.end_at).toISOString()
      return catalogApi.create({
        title: input.title,
        slug: input.slug,
        description: input.description,
        category: input.category,
        venue: input.venue,
        start_at: startAt,
        end_at: endAt,
        timezone: input.timezone,
        currency: input.currency,
        cover_image: input.cover_image || undefined,
      })
    },
    onSuccess: (created) => {
      toast.success(t("events.eventCreated"))
      queryClient.invalidateQueries({ queryKey: ["organizer-events"] })
      setSubmitting(false)
      void navigate({
        to: "/events/$eventId/ticket-types",
        params: { eventId: created.id },
      })
    },
    onError: (err) => {
      setSubmitting(false)
      toast.error(err instanceof Error ? err.message : t("common.error"))
    },
  })

  const handleImageInput = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0]
    if (!file) return
    if (!file.type.startsWith("image/")) {
      toast.error("Please select an image file (JPG, PNG, or WebP)")
      return
    }
    if (file.size > 5 * 1024 * 1024) {
      toast.error("Image must be smaller than 5 MB")
      return
    }
    setCoverImageFile(file)
    setCoverImagePreview(URL.createObjectURL(file))
    setCoverImageDialog(false)
  }

  const handleRemoveCover = () => {
    setCoverImageFile(null)
    setCoverImagePreview(null)
    setCoverImageUrl("")
    setForm((prev) => ({ ...prev, cover_image: "" }))
  }

  const canGoNext = () => {
    switch (currentStep) {
      case 1:
        return (
          form.title.length >= 2 &&
          form.slug.length >= 2 &&
          form.description.length >= MIN_DESCRIPTION_LENGTH &&
          form.description.length <= MAX_DESCRIPTION_LENGTH
        )
      case 2:
        return (
          form.venue.length >= 2 &&
          form.start_at &&
          form.end_at &&
          new Date(form.end_at) > new Date(form.start_at)
        )
      case 3:
        return true
      default:
        return false
    }
  }

  const handleNext = () => {
    if (canGoNext() && currentStep < 3) {
      setCurrentStep(currentStep + 1)
    } else if (currentStep === 3) {
      handleSubmit()
    }
  }

  const handleSubmit = (e?: React.FormEvent) => {
    e?.preventDefault()
    if (!canGoNext()) return
    setSubmitting(true)
    createMutation.mutate(form)
  }

  if (!isOrganizer) {
    return (
      <div className="pb-16">
        <section className="container pt-10 md:pt-14">
          <div className="relative overflow-hidden rounded-3xl border border-white/10 bg-[#14171F] p-8 text-white shadow-2xl md:p-14">
            <div className="grid items-center gap-10 lg:grid-cols-12">
              <div className="space-y-5 lg:col-span-7">
                <Badge className="rounded-full bg-primary/15 px-3.5 py-1 text-xs font-semibold text-primary border border-primary/30">
                  For organizers, by organizers
                </Badge>
                <h1 className="font-display text-4xl font-bold tracking-tight sm:text-5xl">
                  Run events{" "}
                  <span className="text-primary underline decoration-primary/60 underline-offset-4">
                    that sell out.
                  </span>
                </h1>
                <p className="max-w-xl text-base text-zinc-300">
                  Ticketing, POS gate sales, QR check-in, and real-time payouts
                  in one clean workspace — built for everything from intimate
                  sessions to city-wide festivals.
                </p>

                <div className="flex flex-wrap gap-3 pt-2">
                  {user ? (
                    <Button
                      asChild
                      size="lg"
                      className="rounded-full px-6 font-semibold"
                    >
                      <Link to="/dashboard">
                        Go to Dashboard
                        <ArrowRight className="h-4 w-4" />
                      </Link>
                    </Button>
                  ) : (
                    <>
                      <Button
                        asChild
                        size="lg"
                        className="rounded-full px-6 font-semibold"
                      >
                        <Link to="/register">
                          Register as Organizer
                          <ArrowRight className="h-4 w-4" />
                        </Link>
                      </Button>
                      <Button
                        asChild
                        size="lg"
                        variant="outline"
                        className="rounded-full border-white/20 bg-white/[0.05] text-white hover:bg-white/15 hover:text-white"
                      >
                        <Link to="/login">Organizer Sign In</Link>
                      </Button>
                    </>
                  )}
                </div>

                {user ? (
                  <p className="text-xs text-zinc-400">
                    Signed in as <strong className="text-white">{user.role}</strong>.
                    Create an organizer account to publish events and manage
                    ticket tiers.
                  </p>
                ) : null}
              </div>

              {/* Ticket Preview Card */}
              <div className="lg:col-span-5">
                <div className="relative mx-auto max-w-sm rounded-2xl border border-white/15 bg-[#0B0D12] p-6 shadow-2xl">
                  <span className="absolute -right-2 -top-3 rotate-3 rounded-full bg-primary px-3 py-1 text-[11px] font-bold uppercase tracking-wider text-primary-foreground shadow">
                    Selling Fast
                  </span>
                  <p className="text-xs font-semibold uppercase tracking-widest text-emerald-400">
                    ● Live Now
                  </p>
                  <h2 className="font-display mt-2 text-2xl font-bold text-white">
                    Addis Rooftop Session
                  </h2>
                  <p className="mt-1 text-xs text-zinc-400">
                    Sat · 7:00 PM • Addis Ababa
                  </p>
                  <div className="mt-6 flex items-end justify-between border-t border-dashed border-white/15 pt-4">
                    <div>
                      <p className="text-[11px] uppercase tracking-wider text-zinc-400">
                        Sold
                      </p>
                      <p className="font-display text-3xl font-bold text-white">
                        1,284
                      </p>
                    </div>
                    <Badge
                      variant="secondary"
                      className="rounded-full bg-emerald-500/15 text-emerald-300"
                    >
                      +127 today
                    </Badge>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </section>
      </div>
    )
  }

  if (isOrganizer && organizer && organizer.approval_status !== "approved") {
    return (
      <div className="mx-auto max-w-2xl py-8">
        <Card className="rounded-2xl border-amber-500/40 bg-amber-500/10">
          <CardContent className="space-y-4 p-6">
            <div className="flex items-center gap-2.5 text-amber-700 dark:text-amber-300">
              <AlertTriangle className="h-5 w-5 shrink-0" />
              <h1 className="font-display text-xl font-bold">
                Organizer verification required
              </h1>
            </div>
            <p className="text-sm text-muted-foreground">
              Your organization status is{" "}
              <strong className="capitalize">{organizer.approval_status}</strong>
              . You can create and publish events once an administrator approves
              your organizer profile.
            </p>
            <div className="flex flex-wrap gap-2">
              <Button asChild variant="outline" className="rounded-full">
                <Link to="/organizer">Back to Overview</Link>
              </Button>
              <Button asChild className="rounded-full">
                <Link to="/organizer/my-account">Manage Business Profile</Link>
              </Button>
            </div>
          </CardContent>
        </Card>
      </div>
    )
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-col justify-between gap-3 sm:flex-row sm:items-center">
        <div>
          <p className="text-xs font-bold uppercase tracking-widest text-primary">
            Event Builder
          </p>
          <h1 className="font-display text-3xl font-bold tracking-tight">
            {t("events.eventCreate")}
          </h1>
          <p className="text-sm text-muted-foreground">
            {t("events.eventCreateDesc")}
          </p>
        </div>
        <Button asChild variant="outline" className="w-fit rounded-full">
          <Link to="/dashboard">Back to Workspace</Link>
        </Button>
      </div>

      {/* Functional Stepper */}
      <div className="grid gap-3 rounded-2xl border bg-card p-4 sm:grid-cols-3">
        {EVENT_STEPS.map((step) => {
          const active = currentStep === step.step
          const completed = currentStep > step.step
          return (
            <div
              key={step.step}
              className={`flex items-center gap-3 rounded-xl px-3 py-2 transition-all ${active
                ? "bg-primary/10 text-foreground border border-primary/50"
                : completed
                  ? "bg-emerald-50/50 text-emerald-600 border border-emerald-100"
                  : "text-muted-foreground"
                }`}
            >
              <div className={`grid h-8 w-8 place-items-center rounded-full text-xs font-bold ${active
                ? "bg-primary text-primary-foreground"
                : completed
                  ? "bg-emerald-600 text-white"
                  : "bg-muted text-muted-foreground"
                }`}>
                {step.step}
              </div>
              <div className="min-w-0">
                <p className="text-[10px] font-bold uppercase tracking-wider text-primary">
                  {`STEP ${step.step}`}
                </p>
                <p className="text-sm font-semibold truncate">{step.label}</p>
              </div>
            </div>
          )
        })}
      </div>

      <div className="grid gap-8 lg:grid-cols-12">
        {/* Form */}
        <Card className="rounded-2xl lg:col-span-8">
          <CardContent className="pt-6">
            <form className="space-y-6" onSubmit={handleSubmit}>
              {/* Step 1: Event Basics */}
              {currentStep === 1 && (
                <>
                  <div className="space-y-4">
                    <p className="text-xs font-bold uppercase tracking-widest text-primary">
                      01 · Event Basics
                    </p>
                    <div className="grid gap-4 sm:grid-cols-2">
                      <div className="space-y-2">
                        <Label htmlFor="title">{t("events.eventTitle")}</Label>
                        <Input
                          id="title"
                          value={form.title}
                          onChange={(e) => {
                            const nextTitle = e.target.value
                            setForm((prev) => ({
                              ...prev,
                              title: nextTitle,
                              slug: slugTouched ? prev.slug : slugify(nextTitle),
                            }))
                          }}
                          placeholder={t("events.titlePlaceholder")}
                          required
                          maxLength={TITLE_MAX_LENGTH}
                        />
                        <p className="text-xs text-muted-foreground">
                          {form.title.length}/{TITLE_MAX_LENGTH} characters
                        </p>
                      </div>
                      <div className="space-y-2">
                        <Label htmlFor="slug">{t("events.slug")}</Label>
                        <Input
                          id="slug"
                          value={form.slug}
                          onChange={(e) => {
                            setSlugTouched(true)
                            setForm({ ...form, slug: e.target.value })
                          }}
                          placeholder="summer-concert-2026"
                          required
                          maxLength={SLUG_MAX_LENGTH}
                        />
                        <p className="text-xs text-muted-foreground">
                          {t("events.slugHelper")}
                        </p>
                      </div>
                    </div>

                    <div className="space-y-2">
                      <Label htmlFor="category">{t("events.category")}</Label>
                      <Select
                        value={form.category}
                        onValueChange={(value: string) =>
                          setForm({ ...form, category: value as EventCategory })
                        }
                      >
                        <SelectTrigger>
                          <SelectValue />
                        </SelectTrigger>
                        <SelectContent>
                          {EVENT_CATEGORIES.map((cat) => (
                            <SelectItem key={cat.value} value={cat.value}>
                              <span className="flex items-center gap-2">
                                <span
                                  className={`rounded-full px-2 py-0.5 text-[10px] font-bold ${cat.badgeClass}`}
                                >
                                  {getCategoryLabel(cat.value)}
                                </span>
                                <span className="ml-auto">{cat.label}</span>
                              </span>
                            </SelectItem>
                          ))}
                        </SelectContent>
                      </Select>
                    </div>

                    <div className="space-y-2">
                      <Label htmlFor="description">{t("events.description")}</Label>
                      <Textarea
                        id="description"
                        rows={5}
                        className="flex w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
                        value={form.description}
                        onChange={(e) =>
                          setForm({ ...form, description: e.target.value })
                        }
                        placeholder={t("events.descriptionPlaceholder")}
                        required
                        minLength={MIN_DESCRIPTION_LENGTH}
                        maxLength={MAX_DESCRIPTION_LENGTH}
                      />
                      <p className="text-xs text-muted-foreground">
                        {form.description.length}/{MAX_DESCRIPTION_LENGTH} characters
                      </p>
                    </div>
                  </div>
                </>
              )}

              {/* Step 2: Venue & Schedule */}
              {currentStep === 2 && (
                <>
                  <div className="space-y-4">
                    <p className="text-xs font-bold uppercase tracking-widest text-primary">
                      02 · Venue &amp; Schedule
                    </p>
                    <div className="grid gap-4 sm:grid-cols-3">
                      <div className="space-y-2">
                        <Label htmlFor="venue">{t("events.venue")}</Label>
                        <Input
                          id="venue"
                          value={form.venue}
                          onChange={(e) =>
                            setForm({ ...form, venue: e.target.value })
                          }
                          placeholder={t("events.venuePlaceholder")}
                          required
                        />
                      </div>
                      <div className="space-y-2">
                        <Label htmlFor="timezone">{t("events.timezone")}</Label>
                        <Input
                          id="timezone"
                          value={form.timezone}
                          onChange={(e) =>
                            setForm({ ...form, timezone: e.target.value })
                          }
                        />
                      </div>
                      <div className="space-y-2">
                        <Label htmlFor="currency">{t("events.currency")}</Label>
                        <Select
                          value={form.currency}
                          onValueChange={(value: string) =>
                            setForm({ ...form, currency: value as string })
                          }
                        >
                          <SelectTrigger>
                            <SelectValue placeholder={form.currency} />
                          </SelectTrigger>
                          <SelectContent>
                            {CURRENCY_OPTIONS.map((c) => (
                              <SelectItem key={c.value} value={c.value}>
                                {c.label}
                              </SelectItem>
                            ))}
                          </SelectContent>
                        </Select>
                      </div>
                    </div>

                    <div className="grid gap-4 sm:grid-cols-2">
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
                          onChange={(e) =>
                            setForm({ ...form, end_at: e.target.value })
                          }
                          required
                        />
                      </div>
                    </div>
                  </div>
                </>
              )}

              {/* Step 3: Cover & Publish */}
              {currentStep === 3 && (
                <>
                  <div className="space-y-4">
                    <p className="text-xs font-bold uppercase tracking-widest text-primary">
                      03 · Cover &amp; Publish
                    </p>

                    {/* Cover Image Upload */}
                    <div className="space-y-2">
                      <Label htmlFor="cover_image">{t("events.uploadCover")}</Label>
                      <div className="flex items-center gap-3">
                        <Button
                          variant="outline"
                          size="sm"
                          onClick={() => {
                            setCoverImageDialog(true)
                          }}
                        >
                          <Upload className="h-4 w-4 mr-2" />
                          {t("events.uploadCover")}
                        </Button>
                        {coverImageFile && (
                          <Button
                            variant="destructive"
                            size="sm"
                            onClick={handleRemoveCover}
                          >
                            Remove
                          </Button>
                        )}
                      </div>
                      <p className="text-xs text-muted-foreground">
                        {t("events.coverImageDesc")}
                      </p>
                    </div>

                    {/* Cover Preview */}
                    {coverImagePreview || coverImageUrl ? (
                      <div className="relative aspect-[3/4] overflow-hidden rounded-2xl border bg-zinc-900 shadow-lg">
                        {coverImagePreview ? (
                          <img
                            src={coverImagePreview}
                            alt="Cover preview"
                            className="h-full w-full object-cover"
                          />
                        ) : coverImageUrl ? (
                          <img
                            src={coverImageUrl}
                            alt="Cover preview"
                            className="h-full w-full object-cover"
                          />
                        ) : null}
                        <div className="absolute inset-0 bg-gradient-to-t from-black/80 via-black/40 to-transparent" />
                        <div className="absolute left-3 top-3">
                          <span className="rounded-full bg-primary px-3 py-1 text-xs font-semibold text-primary-foreground">
                            {getCategoryLabel(form.category)}
                          </span>
                        </div>
                        <div className="absolute inset-x-0 bottom-0 space-y-1 p-4 text-white">
                          <h3 className="font-display text-lg font-bold line-clamp-2">
                            {form.title || "Your Event Title"}
                          </h3>
                          <div className="flex flex-wrap gap-x-3 gap-y-1 text-xs text-white/80">
                            <span className="inline-flex items-center gap-1">
                              <CalendarDays className="h-3.5 w-3.5 text-primary" />
                              {form.start_at
                                ? new Date(form.start_at).toLocaleDateString(
                                  "en-US",
                                  { month: "short", day: "numeric" },
                                )
                                : "Date"}
                            </span>
                            <span className="inline-flex items-center gap-1 truncate">
                              <MapPin className="h-3.5 w-3.5 text-primary" />
                              {form.venue || "Venue"}
                            </span>
                          </div>
                        </div>
                      </div>
                    ) : (
                      <div className="relative aspect-[3/4] overflow-hidden rounded-2xl border bg-zinc-900 shadow-lg flex flex-col items-center justify-center p-8 text-center text-zinc-400">
                        <ImagePlus className="mb-2 h-10 w-10 text-primary/70" />
                        <p className="text-xs">Add a cover image to preview</p>
                      </div>
                    )}

                    {/* Publish Options */}
                    <div className="grid gap-4 sm:grid-cols-2">
                      <Card>
                        <CardHeader>
                          <CardTitle className="text-base">
                            {t("events.publishNow")}
                          </CardTitle>
                        </CardHeader>
                        <CardContent>
                          <p className="text-sm text-muted-foreground">
                            {t("events.publishNowDesc")}
                          </p>
                        </CardContent>
                      </Card>
                      <Card>
                        <CardHeader>
                          <CardTitle className="text-base">
                            {t("events.saveAsDraft")}
                          </CardTitle>
                        </CardHeader>
                        <CardContent>
                          <p className="text-sm text-muted-foreground">
                            {t("events.saveAsDraftDesc")}
                          </p>
                        </CardContent>
                      </Card>
                    </div>
                  </div>
                </>
              )}

              {/* Navigation Buttons */}
              <div className="flex justify-between pt-6 border-t">
                <div className="flex gap-2">
                  {currentStep > 1 && (
                    <Button
                      type="button"
                      variant="outline"
                      onClick={() => setCurrentStep(currentStep - 1)}
                    >
                      <ArrowLeft className="h-4 w-4 mr-2" />
                      {t("events.back")}
                    </Button>
                  )}
                </div>
                <div className="flex gap-2">
                  {currentStep < 3 ? (
                    <Button
                      type="button"
                      onClick={handleNext}
                      disabled={!canGoNext()}
                    >
                      {t("events.next")}
                      <ArrowRight className="h-4 w-4 ml-2" />
                    </Button>
                  ) : (
                    <Button
                      type="submit"
                      disabled={submitting || !canGoNext()}
                      className="bg-primary text-primary-foreground"
                    >
                      {submitting ? (
                        <Loader2 className="h-4 w-4 animate-spin" />
                      ) : (
                        <Ticket className="h-4 w-4" />
                      )}
                      {t("events.createEvent")}
                    </Button>
                  )}
                </div>
              </div>
            </form>
          </CardContent>
        </Card>

        {/* Live Card Preview */}
        <div className="space-y-3 lg:col-span-4">
          <p className="text-xs font-bold uppercase tracking-widest text-muted-foreground">
            Live Card Preview
          </p>
          <div className="relative aspect-[3/4] overflow-hidden rounded-2xl border bg-zinc-900 shadow-xl">
            {coverImagePreview || coverImageUrl ? (
              <img
                src={coverImagePreview || coverImageUrl}
                alt="Preview"
                className="h-full w-full object-cover"
              />
            ) : (
              <div className="flex h-full w-full flex-col items-center justify-center bg-gradient-to-br from-zinc-800 via-zinc-900 to-black p-6 text-center text-zinc-400">
                <ImagePlus className="mb-2 h-10 w-10 text-primary/70" />
                <p className="text-xs">Add a cover image URL to preview</p>
              </div>
            )}
            <div className="absolute inset-0 bg-gradient-to-t from-black/90 via-black/30 to-transparent" />
            <div className="absolute left-3 top-3">
              <span className="rounded-full bg-primary px-3 py-1 text-xs font-semibold text-primary-foreground">
                {getCategoryLabel(form.category)}
              </span>
            </div>
            <div className="absolute inset-x-0 bottom-0 space-y-1 p-4 text-white">
              <h3 className="font-display text-lg font-bold line-clamp-2">
                {form.title || "Your Event Title"}
              </h3>
              <div className="flex flex-wrap gap-x-3 gap-y-1 text-xs text-white/80">
                <span className="inline-flex items-center gap-1">
                  <CalendarDays className="h-3.5 w-3.5 text-primary" />
                  {form.start_at
                    ? new Date(form.start_at).toLocaleDateString("en-US", {
                      month: "short",
                      day: "numeric",
                    })
                    : "Date"}
                </span>
                <span className="inline-flex items-center gap-1 truncate">
                  <MapPin className="h-3.5 w-3.5 text-primary" />
                  {form.venue || "Venue"}
                </span>
              </div>
            </div>
          </div>
        </div>
      </div>

      {/* Cover Image Upload Dialog */}
      <Dialog
        open={coverImageDialog}
        onOpenChange={setCoverImageDialog}
      >
        <DialogContent>
          <DialogHeader>
            <DialogTitle>{t("events.uploadCover")}</DialogTitle>
            <DialogDescription>{t("events.coverImageDesc")}</DialogDescription>
          </DialogHeader>
          <input
            id="cover-image-input"
            type="file"
            accept="image/jpeg,image/png,image/webp"
            className="sr-only"
            onChange={handleImageInput}
          />
          <DialogFooter>
            <Button variant="outline" onClick={() => setCoverImageDialog(false)}>
              Cancel
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}
