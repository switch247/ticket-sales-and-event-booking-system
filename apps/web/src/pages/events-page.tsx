import { useTranslation } from "react-i18next"
import { CalendarDays, MapPin, Search } from "lucide-react"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Skeleton } from "@/components/ui/skeleton"

const placeholderEvents = [
  {
    title: "Addis Music Festival 2026",
    venue: "Millennium Hall, Addis Ababa",
    category: "Concert",
    date: "Coming soon",
  },
  {
    title: "East Africa Tech Conference",
    venue: "Skylight Hotel, Addis Ababa",
    category: "Conference",
    date: "Coming soon",
  },
  {
    title: "Street Photography Workshop",
    venue: "Meskel Square, Addis Ababa",
    category: "Workshop",
    date: "Coming soon",
  },
]

export function EventsPage() {
  const { t } = useTranslation()

  return (
    <div className="container py-10">
      <div className="flex flex-col justify-between gap-4 md:flex-row md:items-end">
        <div>
          <h1 className="text-3xl font-bold tracking-tight">
            {t("events.title")}
          </h1>
          <p className="mt-2 text-muted-foreground">
            {t("events.subtitle")}
          </p>
        </div>
        <div className="flex w-full gap-2 md:w-auto">
          <div className="relative flex-1 md:w-72">
            <Search className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
            <Input
              className="pl-9"
              placeholder={t("events.searchPlaceholder")}
              disabled
            />
          </div>
          <Button variant="outline" disabled>
            {t("events.filter")}
          </Button>
        </div>
      </div>

      <div className="mt-8 grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
        {placeholderEvents.map((event) => (
          <Card key={event.title} className="overflow-hidden">
            <div className="flex h-36 items-center justify-center bg-gradient-to-br from-primary/20 via-primary/5 to-background">
              <CalendarDays className="h-10 w-10 text-primary/70" />
            </div>
            <CardHeader>
              <Badge variant="outline" className="w-fit">
                {event.category}
              </Badge>
              <CardTitle className="text-lg">{event.title}</CardTitle>
              <CardDescription className="flex items-center gap-1.5">
                <MapPin className="h-3.5 w-3.5" />
                {event.venue}
              </CardDescription>
            </CardHeader>
            <CardContent>
              <p className="text-sm text-muted-foreground">{event.date}</p>
            </CardContent>
          </Card>
        ))}
      </div>

      <div className="mt-10 rounded-xl border border-dashed p-8 text-center text-sm text-muted-foreground">
        <p>{t("events.empty")}</p>
        <p className="mt-1">{t("common.comingSoon")}</p>
        <Skeleton className="mx-auto mt-4 h-2 w-40" />
      </div>
    </div>
  )
}
