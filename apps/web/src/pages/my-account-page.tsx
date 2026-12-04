import { useQuery } from "@tanstack/react-query"
import { Link } from "@tanstack/react-router"
import { ArrowRight, Ticket } from "lucide-react"
import { useTranslation } from "react-i18next"

import { useAuth } from "@/app/auth-context"
import { AccountSettings } from "@/components/account/account-settings"
import { Button } from "@/components/ui/button"
import { Card, CardContent } from "@/components/ui/card"
import { salesApi } from "@/lib/sales-api"

export function MyAccountPage() {
  const { t } = useTranslation()
  const { user } = useAuth()

  const bookingsQuery = useQuery({
    queryKey: ["my-bookings", "summary"],
    queryFn: () => salesApi.listBookings(),
    enabled: user?.role === "attendee",
  })

  if (!user) return null

  const bookingCount = bookingsQuery.data?.items?.length ?? 0

  return (
    <div className="container max-w-3xl space-y-6 py-10">
      <AccountSettings />

      {user.role === "attendee" ? (
        <Card className="rounded-2xl border-primary/30 bg-primary/5">
          <CardContent className="flex flex-col justify-between gap-4 p-6 sm:flex-row sm:items-center">
            <div className="flex items-center gap-3">
              <Ticket className="h-5 w-5 text-primary" />
              <div>
                <p className="font-display font-semibold">
                  {t("bookings.yourTickets", {
                    defaultValue: "Your QR tickets & bookings",
                  })}
                  {bookingCount > 0 ? ` (${bookingCount})` : ""}
                </p>
                <p className="text-xs text-muted-foreground">
                  {t("bookings.ticketAccessDesc", {
                    defaultValue:
                      "View active passes, payment status, and gate QR codes.",
                  })}
                </p>
              </div>
            </div>
            <Button asChild className="rounded-full">
              <Link to="/bookings">
                {t("bookings.myTickets", { defaultValue: "My Tickets" })}
                <ArrowRight className="h-4 w-4" />
              </Link>
            </Button>
          </CardContent>
        </Card>
      ) : null}
    </div>
  )
}
