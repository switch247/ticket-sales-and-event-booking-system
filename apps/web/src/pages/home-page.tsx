import { Link } from "@tanstack/react-router"
import { useTranslation } from "react-i18next"
import { useQuery } from "@tanstack/react-query"
import {
  ArrowRight,
  CalendarDays,
  ChevronLeft,
  ChevronRight,
  Cpu,
  MapPin,
  Music,
  Palette,
  QrCode,
  ShieldCheck,
  Sparkles,
  Ticket,
  Trophy,
} from "lucide-react"
import { useEffect, useMemo, useState } from "react"

import { EventCard } from "@/components/events/event-card"
import { getCategoryLabel } from "@/lib/constants"
import { Button } from "@/components/ui/button"
import { Skeleton } from "@/components/ui/skeleton"
import { catalogApi, type EventCategory } from "@/lib/catalog-api"

const CATEGORIES: Array<{
  key?: EventCategory
  label: string
  icon: typeof Music
  bg: string
}> = [
  {
    key: "concert",
    label: "Music",
    icon: Music,
    bg: "bg-indigo-100 text-indigo-900 dark:bg-indigo-500/20 dark:text-indigo-200",
  },
  {
    key: "other",
    label: "Festivals",
    icon: Sparkles,
    bg: "bg-rose-100 text-rose-900 dark:bg-rose-500/20 dark:text-rose-200",
  },
  {
    key: "workshop",
    label: "Arts",
    icon: Palette,
    bg: "bg-emerald-100 text-emerald-900 dark:bg-emerald-500/20 dark:text-emerald-200",
  },
  {
    key: "conference",
    label: "Tech",
    icon: Cpu,
    bg: "bg-sky-100 text-sky-900 dark:bg-sky-500/20 dark:text-sky-200",
  },
  {
    key: "sports",
    label: "Sports",
    icon: Trophy,
    bg: "bg-lime-100 text-lime-900 dark:bg-lime-500/20 dark:text-lime-200",
  },
]

const FEATURES = [
  {
    icon: CalendarDays,
    title: "Organizer publishing",
    description:
      "Draft events, configure ticket tiers, and publish live in minutes.",
  },
  {
    icon: QrCode,
    title: "QR gate validation",
    description:
      "Every ticket gets a signed opaque token, validated once at entry.",
  },
  {
    icon: ShieldCheck,
    title: "Ledger-backed payouts",
    description:
      "Sales and platform fees post to an append-only ledger before payout.",
  },
]

export function HomePage() {
  const { t } = useTranslation()
  const [heroIndex, setHeroIndex] = useState(0)

  const eventsQuery = useQuery({
    queryKey: ["home-events"],
    queryFn: () => catalogApi.listPublished({ page: 1, limit: 12 }),
  })

  const events = useMemo(() => {
    const items = eventsQuery.data?.data ?? []
    return [...items].sort((a, b) => {
      const aHasImg = a.cover_image_url ? 1 : 0
      const bHasImg = b.cover_image_url ? 1 : 0
      return bHasImg - aHasImg
    })
  }, [eventsQuery.data])

  const featured = useMemo(() => events.slice(0, 5), [events])
  const activeHero = featured[heroIndex] ?? featured[0]

  useEffect(() => {
    if (featured.length <= 1) return
    const timer = window.setInterval(() => {
      setHeroIndex((prev) => (prev + 1) % featured.length)
    }, 6500)
    return () => window.clearInterval(timer)
  }, [featured.length])

  return (
    <div className="pb-16">
      {/* Hero Showcase */}
      <section className="container pt-6 md:pt-8">
        {eventsQuery.isLoading ? (
          <Skeleton className="h-[420px] w-full rounded-3xl" />
        ) : activeHero ? (
          <div className="relative overflow-hidden rounded-3xl border border-white/10 bg-[#14171F] text-white shadow-2xl">
            {activeHero.cover_image_url ? (
              <img
                src={activeHero.cover_image_url}
                alt=""
                aria-hidden="true"
                className="pointer-events-none absolute inset-0 h-full w-full scale-110 object-cover opacity-35 blur-xl"
              />
            ) : null}
            <div className="pointer-events-none absolute inset-0 bg-gradient-to-r from-[#0B0D12] via-[#14171F]/90 to-[#14171F]/65" />

            <div className="relative grid items-center gap-8 p-6 sm:p-10 md:grid-cols-12 md:p-12">
              <div className="space-y-5 md:col-span-7">
                <div className="inline-flex items-center gap-2 rounded-full border border-primary/30 bg-primary/15 px-3.5 py-1 text-xs font-semibold uppercase tracking-wider text-primary">
                  <Sparkles className="h-3.5 w-3.5" />
                  Featured · {getCategoryLabel(activeHero.category)}
                </div>

                <h1 className="font-display text-3xl font-bold uppercase tracking-tight text-white sm:text-5xl">
                  {activeHero.title}
                </h1>

                <p className="max-w-xl text-sm leading-relaxed text-zinc-300 line-clamp-3 sm:text-base">
                  {activeHero.description}
                </p>

                <div className="flex flex-wrap gap-3 text-xs sm:text-sm">
                  <div className="inline-flex items-center gap-2 rounded-xl border border-white/10 bg-white/[0.06] px-3.5 py-2 backdrop-blur-md">
                    <CalendarDays className="h-4 w-4 text-primary" />
                    <span>
                      {new Date(activeHero.start_at).toLocaleDateString("en-US", {
                        weekday: "short",
                        month: "short",
                        day: "numeric",
                        year: "numeric",
                      })}
                    </span>
                  </div>
                  <div className="inline-flex items-center gap-2 rounded-xl border border-white/10 bg-white/[0.06] px-3.5 py-2 backdrop-blur-md">
                    <MapPin className="h-4 w-4 text-primary" />
                    <span>{activeHero.venue}</span>
                  </div>
                </div>

                <div className="flex flex-wrap items-center gap-3 pt-1">
                  <Button
                    asChild
                    size="lg"
                    className="rounded-full px-6 font-semibold shadow-lg"
                  >
                    <Link
                      to="/events/$eventId"
                      params={{ eventId: activeHero.id }}
                    >
                      <Ticket className="h-4 w-4" />
                      Get Tickets
                    </Link>
                  </Button>
                  <Button
                    asChild
                    size="lg"
                    variant="outline"
                    className="rounded-full border-white/20 bg-white/[0.05] text-white hover:bg-white/15 hover:text-white"
                  >
                    <Link to="/events">
                      {t("home.browse")}
                      <ArrowRight className="h-4 w-4" />
                    </Link>
                  </Button>
                </div>
              </div>

              <div className="hidden md:col-span-5 md:flex md:justify-end">
                <Link
                  to="/events/$eventId"
                  params={{ eventId: activeHero.id }}
                  className="group relative aspect-[3/4] w-72 overflow-hidden rounded-2xl border border-white/15 bg-zinc-900 shadow-2xl transition-transform duration-300 hover:-translate-y-1"
                >
                  {activeHero.cover_image_url ? (
                    <img
                      src={activeHero.cover_image_url}
                      alt={activeHero.title}
                      className="h-full w-full object-cover transition-transform duration-500 group-hover:scale-105"
                    />
                  ) : (
                    <div className="flex h-full w-full items-center justify-center bg-gradient-to-br from-primary/20 to-zinc-900">
                      <CalendarDays className="h-14 w-14 text-primary" />
                    </div>
                  )}
                </Link>
              </div>
            </div>

            {featured.length > 1 ? (
              <div className="relative flex items-center justify-between border-t border-white/10 px-6 py-3 sm:px-12">
                <div className="flex items-center gap-2">
                  {featured.map((item, idx) => (
                    <button
                      key={item.id}
                      type="button"
                      aria-label={`Show featured event ${idx + 1}`}
                      onClick={() => setHeroIndex(idx)}
                      className={`h-2 rounded-full transition-all ${
                        idx === heroIndex
                          ? "w-7 bg-primary"
                          : "w-2 bg-white/30 hover:bg-white/60"
                      }`}
                    />
                  ))}
                </div>
                <div className="flex items-center gap-2">
                  <button
                    type="button"
                    aria-label="Previous featured event"
                    onClick={() =>
                      setHeroIndex(
                        (prev) => (prev - 1 + featured.length) % featured.length,
                      )
                    }
                    className="grid h-8 w-8 place-items-center rounded-full border border-white/15 bg-white/[0.06] text-white transition-colors hover:bg-white/15"
                  >
                    <ChevronLeft className="h-4 w-4" />
                  </button>
                  <button
                    type="button"
                    aria-label="Next featured event"
                    onClick={() =>
                      setHeroIndex((prev) => (prev + 1) % featured.length)
                    }
                    className="grid h-8 w-8 place-items-center rounded-full border border-white/15 bg-white/[0.06] text-white transition-colors hover:bg-white/15"
                  >
                    <ChevronRight className="h-4 w-4" />
                  </button>
                </div>
              </div>
            ) : null}
          </div>
        ) : (
          <div className="rounded-3xl border bg-card p-10 text-center">
            <h1 className="font-display text-4xl font-bold tracking-tight">
              {t("home.title")}
            </h1>
            <p className="mx-auto mt-3 max-w-xl text-muted-foreground">
              {t("home.subtitle")}
            </p>
            <div className="mt-6 flex justify-center gap-3">
              <Button asChild size="lg" className="rounded-full">
                <Link to="/events">{t("home.browse")}</Link>
              </Button>
            </div>
          </div>
        )}
      </section>

      {/* Category Strip */}
      <section className="container mt-12">
        <div className="flex flex-wrap items-center justify-center gap-5 sm:gap-8">
          {CATEGORIES.map((cat) => (
            <Link
              key={cat.label}
              to="/events"
              search={cat.key ? { category: cat.key } : undefined}
              className="group flex flex-col items-center gap-2 text-center"
            >
              <span
                className={`grid h-16 w-16 place-items-center rounded-full border border-border/40 shadow-sm transition-transform duration-200 group-hover:-translate-y-1 group-hover:shadow-md ${cat.bg}`}
              >
                <cat.icon className="h-7 w-7" />
              </span>
              <span className="text-xs font-semibold text-muted-foreground transition-colors group-hover:text-foreground">
                {cat.label}
              </span>
            </Link>
          ))}
        </div>
      </section>

      {/* Upcoming Events Grid */}
      <section className="container mt-14">
        <div className="mb-6 flex items-end justify-between gap-4">
          <div>
            <p className="text-xs font-bold uppercase tracking-widest text-primary">
              Featured
            </p>
            <h2 className="font-display mt-1 text-2xl font-bold tracking-tight sm:text-3xl">
              Don&apos;t Miss Out
            </h2>
          </div>
          <Button asChild variant="ghost" className="gap-1.5 rounded-full">
            <Link to="/events">
              View All
              <ArrowRight className="h-4 w-4" />
            </Link>
          </Button>
        </div>

        {eventsQuery.isLoading ? (
          <div className="grid gap-6 sm:grid-cols-2 lg:grid-cols-4">
            {[1, 2, 3, 4, 5, 6, 7, 8].map((i) => (
              <Skeleton key={i} className="aspect-[3/4] rounded-2xl" />
            ))}
          </div>
        ) : events.length === 0 ? (
          <div className="rounded-2xl border border-dashed p-10 text-center text-sm text-muted-foreground">
            {t("events.empty")}
          </div>
        ) : (
          <div className="grid gap-6 sm:grid-cols-2 lg:grid-cols-4">
            {events.slice(0, 8).map((ev) => (
              <EventCard key={ev.id} event={ev} />
            ))}
          </div>
        )}
      </section>

      {/* Organizer / Platform Value Strip */}
      <section className="container mt-16">
        <div className="rounded-3xl border bg-card p-8 md:p-10">
          <div className="flex flex-col justify-between gap-4 border-b pb-6 md:flex-row md:items-center">
            <div>
              <p className="text-xs font-bold uppercase tracking-widest text-primary">
                For Organizers
              </p>
              <h2 className="font-display mt-1 text-2xl font-bold tracking-tight">
                Built for Ethiopian live events
              </h2>
            </div>
            <Button asChild className="w-fit rounded-full px-6 font-semibold">
              <Link to="/register">
                {t("home.createAccount")}
                <ArrowRight className="h-4 w-4" />
              </Link>
            </Button>
          </div>

          <div className="mt-6 grid gap-6 md:grid-cols-3">
            {FEATURES.map((feature) => (
              <div key={feature.title} className="space-y-2">
                <span className="inline-flex h-10 w-10 items-center justify-center rounded-xl bg-primary/15 text-primary">
                  <feature.icon className="h-5 w-5" />
                </span>
                <h3 className="font-display text-base font-bold">
                  {feature.title}
                </h3>
                <p className="text-sm text-muted-foreground">
                  {feature.description}
                </p>
              </div>
            ))}
          </div>
        </div>
      </section>
    </div>
  )
}
