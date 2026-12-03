import { Link } from "@tanstack/react-router"
import { useTranslation } from "react-i18next"
import { useQuery } from "@tanstack/react-query"
import {
  ArrowRight,
  BadgeCheck,
  CalendarDays,
  QrCode,
  ShieldCheck,
} from "lucide-react"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { fetchHealth } from "@/lib/api"

const features = [
  {
    icon: CalendarDays,
    title: "Organizer publishing",
    description:
      "Draft events, configure ticket types, and publish when ready.",
  },
  {
    icon: QrCode,
    title: "QR ticketing",
    description:
      "Every ticket gets an opaque token, validated once at the gate.",
  },
  {
    icon: ShieldCheck,
    title: "Ledger-backed payouts",
    description:
      "Sales and fees are posted to an append-only ledger before payout.",
  },
]

export function HomePage() {
  const { t } = useTranslation()
  const health = useQuery({
    queryKey: ["health"],
    queryFn: fetchHealth,
    retry: false,
  })

  return (
    <div className="container py-12 md:py-20">
      <section className="mx-auto max-w-3xl text-center">
        <Badge variant="secondary" className="mb-5 gap-1.5">
          <BadgeCheck className="h-3.5 w-3.5" />
          {t("home.eyebrow")}
        </Badge>
        <h1 className="text-4xl font-bold tracking-tight md:text-6xl">
          {t("home.title")}
        </h1>
        <p className="mx-auto mt-5 max-w-2xl text-lg text-muted-foreground">
          {t("home.subtitle")}
        </p>
        <div className="mt-8 flex flex-wrap items-center justify-center gap-3">
          <Button asChild size="lg">
            <Link to="/events">
              {t("home.browse")}
              <ArrowRight className="h-4 w-4" />
            </Link>
          </Button>
          <Button asChild size="lg" variant="outline">
            <Link to="/register">{t("home.createAccount")}</Link>
          </Button>
        </div>
        <p className="mt-4 text-xs text-muted-foreground">
          API:{" "}
          {health.isSuccess
            ? "online"
            : health.isError
              ? "unreachable (start the API to connect)"
              : "checking..."}
        </p>
      </section>

      <section className="mt-16 grid gap-5 md:grid-cols-3">
        {features.map((feature) => (
          <Card key={feature.title}>
            <CardHeader>
              <feature.icon className="mb-2 h-7 w-7 text-primary" />
              <CardTitle>{feature.title}</CardTitle>
              <CardDescription>{feature.description}</CardDescription>
            </CardHeader>
          </Card>
        ))}
      </section>

      <section className="mt-16">
        <Card className="bg-muted/40">
          <CardContent className="flex flex-col items-start justify-between gap-4 p-8 md:flex-row md:items-center">
            <div>
              <h2 className="text-xl font-semibold">
                Backend and database foundation is ready
              </h2>
              <p className="mt-1 text-sm text-muted-foreground">
                Auth, roles, migrations, admin CLI, and the full sales/finance
                schema are in place. Event and booking APIs arrive next.
              </p>
            </div>
            <Button asChild variant="secondary">
              <Link to="/events">{t("nav.events")}</Link>
            </Button>
          </CardContent>
        </Card>
      </section>
    </div>
  )
}
