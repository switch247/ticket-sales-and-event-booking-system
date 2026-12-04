import { useMutation } from "@tanstack/react-query"
import { Building2, Loader2, Pencil } from "lucide-react"
import { useState, type FormEvent } from "react"
import { useTranslation } from "react-i18next"
import { toast } from "sonner"

import { useAuth } from "@/app/auth-context"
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
import { Label } from "@/components/ui/label"
import { authApi } from "@/lib/auth-api"

export function OrganizerProfileCard() {
  const { t } = useTranslation()
  const { organizer, refreshUser } = useAuth()
  const [editing, setEditing] = useState(false)
  const [businessName, setBusinessName] = useState(organizer?.business_name ?? "")
  const [businessPhone, setBusinessPhone] = useState(
    organizer?.business_phone ?? "",
  )
  const [taxId, setTaxId] = useState(organizer?.tax_id ?? "")
  const [description, setDescription] = useState(organizer?.description ?? "")

  const mutation = useMutation({
    mutationFn: () =>
      authApi.updateOrganizerMe({
        business_name: businessName.trim(),
        business_phone: businessPhone.trim() || undefined,
        tax_id: taxId.trim() || undefined,
        description: description.trim() || undefined,
      }),
    onSuccess: async () => {
      await refreshUser()
      setEditing(false)
      toast.success(
        t("account.organizerUpdated", {
          defaultValue: "Organizer profile updated.",
        }),
      )
    },
    onError: (err) => {
      toast.error(err instanceof Error ? err.message : t("common.error"))
    },
  })

  if (!organizer) return null

  function startEdit() {
    if (!organizer) return
    setBusinessName(organizer.business_name)
    setBusinessPhone(organizer.business_phone ?? "")
    setTaxId(organizer.tax_id ?? "")
    setDescription(organizer.description ?? "")
    setEditing(true)
  }

  function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    mutation.mutate()
  }

  return (
    <Card className="rounded-2xl">
      <CardHeader className="flex flex-row items-start justify-between gap-4">
        <div className="flex items-center gap-2.5">
          <span className="grid h-9 w-9 place-items-center rounded-xl bg-primary/15 text-primary">
            <Building2 className="h-4 w-4" />
          </span>
          <div>
            <CardTitle className="font-display text-lg">
              {t("account.organizerProfile", {
                defaultValue: "Organizer business profile",
              })}
            </CardTitle>
            <CardDescription>
              {t("account.organizerProfileDesc", {
                defaultValue:
                  "Public organizer identity and verification details.",
              })}
            </CardDescription>
          </div>
        </div>
        {!editing ? (
          <Button
            type="button"
            variant="outline"
            size="sm"
            className="rounded-full"
            onClick={startEdit}
          >
            <Pencil className="h-3.5 w-3.5" />
            {t("common.edit", { defaultValue: "Edit" })}
          </Button>
        ) : null}
      </CardHeader>

      <CardContent>
        {editing ? (
          <form className="space-y-4" onSubmit={handleSubmit}>
            <div className="grid gap-4 sm:grid-cols-2">
              <div className="space-y-2">
                <Label htmlFor="org-business-name">
                  {t("account.businessName", {
                    defaultValue: "Business / Brand name",
                  })}
                </Label>
                <Input
                  id="org-business-name"
                  value={businessName}
                  onChange={(e) => setBusinessName(e.target.value)}
                  minLength={2}
                  maxLength={200}
                  required
                />
              </div>
              <div className="space-y-2">
                <Label htmlFor="org-business-phone">
                  {t("account.businessPhone", {
                    defaultValue: "Business phone",
                  })}
                </Label>
                <Input
                  id="org-business-phone"
                  value={businessPhone}
                  onChange={(e) => setBusinessPhone(e.target.value)}
                  placeholder="+251 ..."
                />
              </div>
            </div>

            <div className="space-y-2">
              <Label htmlFor="org-tax-id">
                {t("account.taxId", { defaultValue: "Tax / TIN ID" })}
              </Label>
              <Input
                id="org-tax-id"
                value={taxId}
                onChange={(e) => setTaxId(e.target.value)}
              />
            </div>

            <div className="space-y-2">
              <Label htmlFor="org-description">
                {t("events.description", { defaultValue: "Description" })}
              </Label>
              <textarea
                id="org-description"
                rows={3}
                className="flex w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
                value={description}
                onChange={(e) => setDescription(e.target.value)}
              />
            </div>

            <div className="flex justify-end gap-2">
              <Button
                type="button"
                variant="ghost"
                onClick={() => setEditing(false)}
              >
                {t("common.cancel", { defaultValue: "Cancel" })}
              </Button>
              <Button type="submit" disabled={mutation.isPending}>
                {mutation.isPending ? (
                  <Loader2 className="h-4 w-4 animate-spin" />
                ) : null}
                {t("common.saveChanges", { defaultValue: "Save changes" })}
              </Button>
            </div>
          </form>
        ) : (
          <div className="divide-y text-sm">
            <div className="flex flex-col justify-between gap-1 py-3 sm:flex-row sm:items-center">
              <span className="text-muted-foreground">
                {t("account.businessName", {
                  defaultValue: "Business / Brand name",
                })}
              </span>
              <span className="font-medium">{organizer.business_name}</span>
            </div>
            <div className="flex flex-col justify-between gap-1 py-3 sm:flex-row sm:items-center">
              <span className="text-muted-foreground">
                {t("account.approvalStatus", {
                  defaultValue: "Approval status",
                })}
              </span>
              <Badge
                variant={
                  organizer.approval_status === "approved"
                    ? "default"
                    : organizer.approval_status === "rejected"
                      ? "destructive"
                      : "secondary"
                }
                className="w-fit rounded-full capitalize"
              >
                {organizer.approval_status}
              </Badge>
            </div>
            {organizer.business_phone ? (
              <div className="flex flex-col justify-between gap-1 py-3 sm:flex-row sm:items-center">
                <span className="text-muted-foreground">
                  {t("account.businessPhone", {
                    defaultValue: "Business phone",
                  })}
                </span>
                <span className="font-medium">{organizer.business_phone}</span>
              </div>
            ) : null}
            {organizer.tax_id ? (
              <div className="flex flex-col justify-between gap-1 py-3 sm:flex-row sm:items-center">
                <span className="text-muted-foreground">
                  {t("account.taxId", { defaultValue: "Tax / TIN ID" })}
                </span>
                <span className="font-medium">{organizer.tax_id}</span>
              </div>
            ) : null}
            {organizer.description ? (
              <div className="space-y-1 py-3">
                <span className="text-muted-foreground">
                  {t("events.description", { defaultValue: "Description" })}
                </span>
                <p className="text-foreground">{organizer.description}</p>
              </div>
            ) : null}
            {organizer.rejection_reason ? (
              <div className="space-y-1 py-3">
                <span className="text-destructive">
                  {t("account.rejectionReason", {
                    defaultValue: "Rejection reason",
                  })}
                </span>
                <p className="text-sm text-destructive">
                  {organizer.rejection_reason}
                </p>
              </div>
            ) : null}
          </div>
        )}
      </CardContent>
    </Card>
  )
}
