import { Link, useNavigate } from "@tanstack/react-router"
import { useEffect, useState, type FormEvent } from "react"
import { useTranslation } from "react-i18next"
import { Loader2, Ticket } from "lucide-react"
import { toast } from "sonner"

import { useAuth } from "@/app/auth-context"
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

export function LoginPage() {
  const { t } = useTranslation()
  const { login, status, user } = useAuth()
  const navigate = useNavigate()
  const [email, setEmail] = useState("")
  const [password, setPassword] = useState("")
  const [submitting, setSubmitting] = useState(false)

  useEffect(() => {
    if (status === "authenticated" && user) {
      const target =
        user.role === "admin"
          ? "/admin"
          : user.role === "attendee"
            ? "/my-account"
            : "/organizer"
      void navigate({ to: target })
    }
  }, [status, user, navigate])

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setSubmitting(true)
    try {
      const signedIn = await login({ email, password })
      toast.success(t("auth.welcomeBack"))
      const target =
        signedIn.role === "admin"
          ? "/admin"
          : signedIn.role === "attendee"
            ? "/my-account"
            : "/organizer"
      void navigate({ to: target })
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Unable to sign in right now.")
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div className="container flex min-h-[70vh] items-center justify-center py-12">
      <Card className="w-full max-w-md">
        <CardHeader className="text-center">
          <div className="mx-auto mb-3 grid h-11 w-11 place-items-center rounded-xl bg-primary text-primary-foreground">
            <Ticket className="h-5 w-5" />
          </div>
          <CardTitle className="text-2xl">{t("auth.title")}</CardTitle>
          <CardDescription>{t("auth.subtitle")}</CardDescription>
        </CardHeader>
        <CardContent>
          <form className="space-y-4" onSubmit={handleSubmit}>
            <div className="space-y-2">
              <Label htmlFor="email">{t("auth.email")}</Label>
              <Input
                id="email"
                type="email"
                autoComplete="email"
                placeholder="you@example.com"
                value={email}
                onChange={(event) => setEmail(event.target.value)}
                required
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="password">{t("auth.password")}</Label>
              <Input
                id="password"
                type="password"
                autoComplete="current-password"
                placeholder="••••••••"
                value={password}
                onChange={(event) => setPassword(event.target.value)}
                required
              />
            </div>

            <Button type="submit" className="w-full" disabled={submitting}>
              {submitting ? <Loader2 className="h-4 w-4 animate-spin" /> : null}
              {t("auth.submit")}
            </Button>
          </form>

          <p className="mt-6 text-center text-sm text-muted-foreground">
            {t("auth.noAccount")}{" "}
            <Link to="/register" className="font-medium text-primary">
              {t("auth.register")}
            </Link>
          </p>
          <p className="mt-2 text-center text-xs text-muted-foreground">
            Demo: organizer@ticketflow.local / Password123!
          </p>
        </CardContent>
      </Card>
    </div>
  )
}
