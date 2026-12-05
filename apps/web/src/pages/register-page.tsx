import { Link, useNavigate } from "@tanstack/react-router"
import { useState, type FormEvent } from "react"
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

type PublicRole = "attendee" | "organizer"

export function RegisterPage() {
  const { t } = useTranslation()
  const { register } = useAuth()
  const navigate = useNavigate()
  const [role, setRole] = useState<PublicRole>("attendee")
  const [name, setName] = useState("")
  const [email, setEmail] = useState("")
  const [password, setPassword] = useState("")
  const [businessName, setBusinessName] = useState("")
  const [businessPhone, setBusinessPhone] = useState("")
  const [taxId, setTaxId] = useState("")
  const [verificationDocUrl, setVerificationDocUrl] = useState("")
  const [description, setDescription] = useState("")
  const [submitting, setSubmitting] = useState(false)

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setSubmitting(true)
    try {
      const signedUp = await register({
        name,
        email,
        password,
        role,
        business_name: role === "organizer" ? businessName : undefined,
        business_phone:
          role === "organizer" && businessPhone.trim()
            ? businessPhone.trim()
            : undefined,
        tax_id:
          role === "organizer" && taxId.trim() ? taxId.trim() : undefined,
        verification_doc_url:
          role === "organizer" && verificationDocUrl.trim()
            ? verificationDocUrl.trim()
            : undefined,
        description:
          role === "organizer" && description.trim()
            ? description.trim()
            : undefined,
      })
      toast.success(t("auth.accountCreated"))
      void navigate({
        to: signedUp.role === "attendee" ? "/bookings" : "/organizer",
      })
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Unable to create your account right now.")
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div className="container flex min-h-[70vh] items-center justify-center py-12">
      <Card className={role === "organizer" ? "w-full max-w-2xl" : "w-full max-w-lg"}>
        <CardHeader className="text-center">
          <div className="mx-auto mb-3 grid h-11 w-11 place-items-center rounded-xl bg-primary text-primary-foreground">
            <Ticket className="h-5 w-5" />
          </div>
          <CardTitle className="text-2xl">{t("auth.registerTitle")}</CardTitle>
          <CardDescription>{t("auth.registerSubtitle")}</CardDescription>
        </CardHeader>
        <CardContent>
          <div className="mb-5 grid grid-cols-2 gap-2 rounded-lg bg-muted p-1">
            <Button
              type="button"
              variant={role === "attendee" ? "default" : "ghost"}
              onClick={() => setRole("attendee")}
            >
              {t("auth.roleAttendee")}
            </Button>
            <Button
              type="button"
              variant={role === "organizer" ? "default" : "ghost"}
              onClick={() => setRole("organizer")}
            >
              {t("auth.roleOrganizer")}
            </Button>
          </div>

          <form className="space-y-4" onSubmit={handleSubmit}>
            <div className={role === "organizer" ? "grid gap-4 sm:grid-cols-2" : "space-y-4"}>
              <div className="space-y-2">
                <Label htmlFor="name">{t("auth.name")}</Label>
                <Input
                  id="name"
                  autoComplete="name"
                  value={name}
                  onChange={(event) => setName(event.target.value)}
                  required
                  minLength={2}
                />
              </div>
              <div className="space-y-2">
                <Label htmlFor="register-email">{t("auth.email")}</Label>
                <Input
                  id="register-email"
                  type="email"
                  autoComplete="email"
                  value={email}
                  onChange={(event) => setEmail(event.target.value)}
                  required
                />
              </div>
              <div className={role === "organizer" ? "space-y-2 sm:col-span-2" : "space-y-2"}>
                <Label htmlFor="register-password">{t("auth.password")}</Label>
                <Input
                  id="register-password"
                  type="password"
                  autoComplete="new-password"
                  value={password}
                  onChange={(event) => setPassword(event.target.value)}
                  required
                  minLength={8}
                />
                <p className="text-xs text-muted-foreground">
                  {t("auth.passwordHint")}
                </p>
              </div>
              {role === "organizer" ? (
                <>
                  <div className="space-y-2">
                    <Label htmlFor="businessName">{t("auth.businessName")}</Label>
                    <Input
                      id="businessName"
                      value={businessName}
                      onChange={(event) => setBusinessName(event.target.value)}
                      placeholder={t("auth.businessNamePlaceholder")}
                      required
                      minLength={2}
                    />
                  </div>
                  <div className="space-y-2">
                    <Label htmlFor="businessPhone">
                      {t("auth.businessPhone", { defaultValue: "Business Phone" })}
                    </Label>
                    <Input
                      id="businessPhone"
                      type="tel"
                      value={businessPhone}
                      onChange={(event) => setBusinessPhone(event.target.value)}
                      placeholder="+251 911 234 567"
                    />
                  </div>
                  <div className="space-y-2">
                    <Label htmlFor="taxId">
                      {t("auth.taxId", { defaultValue: "TIN / Business License #" })}
                    </Label>
                    <Input
                      id="taxId"
                      value={taxId}
                      onChange={(event) => setTaxId(event.target.value)}
                      placeholder="TIN-001234567"
                    />
                  </div>
                  <div className="space-y-2">
                    <Label htmlFor="verificationDocUrl">
                      {t("auth.verificationDocUrl", {
                        defaultValue: "Verification Document URL (optional)",
                      })}
                    </Label>
                    <Input
                      id="verificationDocUrl"
                      type="url"
                      value={verificationDocUrl}
                      onChange={(event) =>
                        setVerificationDocUrl(event.target.value)
                      }
                      placeholder="https://drive.google.com/..."
                    />
                  </div>
                  <div className="space-y-2 sm:col-span-2">
                    <Label htmlFor="orgDescription">
                      {t("auth.orgDescription", {
                        defaultValue: "Organization Description",
                      })}
                    </Label>
                    <textarea
                      id="orgDescription"
                      rows={3}
                      value={description}
                      onChange={(event) => setDescription(event.target.value)}
                      placeholder="Tell reviewers about your organization and the events you host..."
                      className="w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
                    />
                  </div>
                </>
              ) : null}
            </div>

            {role === "organizer" ? (
              <p className="rounded-md bg-muted px-3 py-2 text-xs text-muted-foreground">
                {t("auth.organizerPendingNote")}
              </p>
            ) : null}

            <Button type="submit" className="w-full" disabled={submitting}>
              {submitting ? <Loader2 className="h-4 w-4 animate-spin" /> : null}
              {t("auth.createAccount")}
            </Button>
          </form>

          <p className="mt-6 text-center text-sm text-muted-foreground">
            {t("auth.haveAccount")}{" "}
            <Link to="/login" className="font-medium text-primary">
              {t("auth.submit")}
            </Link>
          </p>
        </CardContent>
      </Card>
    </div>
  )
}
