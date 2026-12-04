import { useMutation } from "@tanstack/react-query"
import {
  BadgeCheck,
  Loader2,
  Mail,
  Pencil,
  ShieldCheck,
  Trash2,
  User as UserIcon,
} from "lucide-react"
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
import { appConfig } from "@/config/app"
import { authApi } from "@/lib/auth-api"

export function AccountSettings() {
  const { t } = useTranslation()
  const { user, refreshUser, logout } = useAuth()

  const [editingProfile, setEditingProfile] = useState(false)
  const [name, setName] = useState(user?.name ?? "")
  const [email, setEmail] = useState(user?.email ?? "")
  const [phone, setPhone] = useState(user?.phone ?? "")

  const [editingPassword, setEditingPassword] = useState(false)
  const [currentPassword, setCurrentPassword] = useState("")
  const [newPassword, setNewPassword] = useState("")
  const [confirmPassword, setConfirmPassword] = useState("")

  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false)

  const isStaff = user?.role === "pos" || user?.role === "scanner"

  const updateProfileMutation = useMutation({
    mutationFn: () =>
      authApi.updateMe({
        name: name.trim(),
        ...(isStaff ? {} : { email: email.trim(), phone: phone.trim() || undefined }),
      }),
    onSuccess: async () => {
      await refreshUser()
      setEditingProfile(false)
      toast.success(
        t("account.profileUpdated", { defaultValue: "Profile updated." }),
      )
    },
    onError: (err) => {
      toast.error(err instanceof Error ? err.message : t("common.error"))
    },
  })

  const changePasswordMutation = useMutation({
    mutationFn: () =>
      authApi.changePassword({
        current_password: currentPassword,
        new_password: newPassword,
      }),
    onSuccess: () => {
      setEditingPassword(false)
      setCurrentPassword("")
      setNewPassword("")
      setConfirmPassword("")
      toast.success(
        t("account.passwordUpdated", {
          defaultValue: "Password updated successfully.",
        }),
      )
    },
    onError: (err) => {
      toast.error(err instanceof Error ? err.message : t("common.error"))
    },
  })

  const deleteAccountMutation = useMutation({
    mutationFn: () => authApi.deleteAccount(),
    onSuccess: async () => {
      setDeleteDialogOpen(false)
      toast.success(
        t("account.accountDeleted", { defaultValue: "Account deleted." }),
      )
      await logout()
    },
    onError: (err) => {
      toast.error(err instanceof Error ? err.message : t("common.error"))
    },
  })

  if (!user) return null

  const memberSince = new Date(user.created_at).toLocaleDateString(undefined, {
    month: "long",
    year: "numeric",
  })

  function startEditProfile() {
    if (!user) return
    setName(user.name)
    setEmail(user.email)
    setPhone(user.phone ?? "")
    setEditingProfile(true)
  }

  function handleProfileSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    updateProfileMutation.mutate()
  }

  function handlePasswordSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    if (newPassword !== confirmPassword) {
      toast.error(
        t("account.passwordMismatch", {
          defaultValue: "New passwords do not match.",
        }),
      )
      return
    }
    changePasswordMutation.mutate()
  }

  return (
    <div className="space-y-6">
      <div>
        <h1 className="font-display text-3xl font-bold tracking-tight">
          {t("myAccount.title", { defaultValue: "Account" })}
        </h1>
        <p className="mt-1 text-sm text-muted-foreground">
          {t("myAccount.subtitle", {
            defaultValue: "Your profile, sign-in, and security settings.",
          })}
        </p>
      </div>

      {/* Profile Summary */}
      <Card className="rounded-2xl">
        <CardContent className="flex flex-col justify-between gap-4 p-6 sm:flex-row sm:items-center">
          <div className="flex items-center gap-4">
            <span className="grid h-14 w-14 shrink-0 place-items-center rounded-full bg-primary text-lg font-bold text-primary-foreground">
              {user.name.slice(0, 1).toUpperCase()}
            </span>
            <div>
              <h2 className="font-display text-xl font-bold">{user.name}</h2>
              <p className="text-xs text-muted-foreground">
                {user.email} ·{" "}
                {t("account.memberSince", {
                  date: memberSince,
                  defaultValue: `Member since ${memberSince}`,
                })}
              </p>
            </div>
          </div>
          <div className="flex items-center gap-2">
            <Badge className="rounded-full capitalize">{user.role}</Badge>
            <Badge variant="outline" className="rounded-full capitalize">
              {user.status}
            </Badge>
          </div>
        </CardContent>
      </Card>

      {/* Personal Details */}
      <Card className="rounded-2xl">
        <CardHeader className="flex flex-row items-start justify-between gap-4">
          <div className="flex items-center gap-2.5">
            <span className="grid h-9 w-9 place-items-center rounded-xl bg-primary/15 text-primary">
              <UserIcon className="h-4 w-4" />
            </span>
            <div>
              <CardTitle className="font-display text-lg">
                {t("myAccount.personalDetails", {
                  defaultValue: "Personal details",
                })}
              </CardTitle>
              <CardDescription>
                {t("account.personalDetailsDesc", {
                  defaultValue: "Used on your tickets, receipts, and workspace.",
                })}
              </CardDescription>
            </div>
          </div>

          {!editingProfile ? (
            <Button
              type="button"
              variant="outline"
              size="sm"
              className="rounded-full"
              onClick={startEditProfile}
            >
              <Pencil className="h-3.5 w-3.5" />
              {t("common.edit", { defaultValue: "Edit" })}
            </Button>
          ) : null}
        </CardHeader>

        <CardContent>
          {editingProfile ? (
            <form className="space-y-4" onSubmit={handleProfileSubmit}>
              <div className="space-y-2">
                <Label htmlFor="account-name">
                  {t("myAccount.name", { defaultValue: "Name" })}
                </Label>
                <Input
                  id="account-name"
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                  minLength={2}
                  maxLength={150}
                  required
                />
              </div>

              {!isStaff ? (
                <>
                  <div className="space-y-2">
                    <Label htmlFor="account-email">
                      {t("myAccount.email", { defaultValue: "Email" })}
                    </Label>
                    <Input
                      id="account-email"
                      type="email"
                      value={email}
                      onChange={(e) => setEmail(e.target.value)}
                      required
                    />
                  </div>
                  <div className="space-y-2">
                    <Label htmlFor="account-phone">
                      {t("account.phone", { defaultValue: "Phone number" })}
                    </Label>
                    <Input
                      id="account-phone"
                      value={phone}
                      onChange={(e) => setPhone(e.target.value)}
                      placeholder="+251 ..."
                    />
                  </div>
                </>
              ) : (
                <div className="space-y-2">
                  <Label htmlFor="account-email-readonly">
                    {t("myAccount.email", { defaultValue: "Email" })}
                  </Label>
                  <Input
                    id="account-email-readonly"
                    value={user.email}
                    disabled
                  />
                </div>
              )}

              <div className="flex justify-end gap-2">
                <Button
                  type="button"
                  variant="ghost"
                  onClick={() => setEditingProfile(false)}
                >
                  {t("common.cancel", { defaultValue: "Cancel" })}
                </Button>
                <Button
                  type="submit"
                  disabled={updateProfileMutation.isPending}
                >
                  {updateProfileMutation.isPending ? (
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
                  {t("myAccount.name", { defaultValue: "Name" })}
                </span>
                <span className="font-medium">{user.name}</span>
              </div>
              <div className="flex flex-col justify-between gap-1 py-3 sm:flex-row sm:items-center">
                <span className="text-muted-foreground">
                  {t("myAccount.email", { defaultValue: "Email" })}
                </span>
                <span className="font-medium">{user.email}</span>
              </div>
              {user.phone ? (
                <div className="flex flex-col justify-between gap-1 py-3 sm:flex-row sm:items-center">
                  <span className="text-muted-foreground">
                    {t("account.phone", { defaultValue: "Phone number" })}
                  </span>
                  <span className="font-medium">{user.phone}</span>
                </div>
              ) : null}
              <div className="flex flex-col justify-between gap-1 py-3 sm:flex-row sm:items-center">
                <span className="text-muted-foreground">
                  {t("myAccount.accountRole", { defaultValue: "Account Role" })}
                </span>
                <span className="font-medium capitalize">{user.role}</span>
              </div>
            </div>
          )}
        </CardContent>
      </Card>

      {/* Security */}
      <Card className="rounded-2xl">
        <CardHeader className="flex flex-row items-start justify-between gap-4">
          <div className="flex items-center gap-2.5">
            <span className="grid h-9 w-9 place-items-center rounded-xl bg-primary/15 text-primary">
              <ShieldCheck className="h-4 w-4" />
            </span>
            <div>
              <CardTitle className="font-display text-lg">
                {t("myAccount.security", { defaultValue: "Security" })}
              </CardTitle>
              <CardDescription>
                {t("myAccount.securityDesc", {
                  defaultValue: "Keep your tickets and account private.",
                })}
              </CardDescription>
            </div>
          </div>
          {!editingPassword ? (
            <Button
              type="button"
              variant="outline"
              size="sm"
              className="rounded-full"
              onClick={() => setEditingPassword(true)}
            >
              {t("account.changePassword", { defaultValue: "Change password" })}
            </Button>
          ) : null}
        </CardHeader>

        <CardContent>
          {editingPassword ? (
            <form className="space-y-4" onSubmit={handlePasswordSubmit}>
              <div className="space-y-2">
                <Label htmlFor="current-password">
                  {t("account.currentPassword", {
                    defaultValue: "Current password",
                  })}
                </Label>
                <Input
                  id="current-password"
                  type="password"
                  value={currentPassword}
                  onChange={(e) => setCurrentPassword(e.target.value)}
                  required
                />
              </div>
              <div className="grid gap-4 sm:grid-cols-2">
                <div className="space-y-2">
                  <Label htmlFor="new-password">
                    {t("account.newPassword", { defaultValue: "New password" })}
                  </Label>
                  <Input
                    id="new-password"
                    type="password"
                    value={newPassword}
                    onChange={(e) => setNewPassword(e.target.value)}
                    minLength={8}
                    required
                  />
                </div>
                <div className="space-y-2">
                  <Label htmlFor="confirm-password">
                    {t("account.confirmPassword", {
                      defaultValue: "Confirm new password",
                    })}
                  </Label>
                  <Input
                    id="confirm-password"
                    type="password"
                    value={confirmPassword}
                    onChange={(e) => setConfirmPassword(e.target.value)}
                    minLength={8}
                    required
                  />
                </div>
              </div>
              <div className="flex justify-end gap-2">
                <Button
                  type="button"
                  variant="ghost"
                  onClick={() => setEditingPassword(false)}
                >
                  {t("common.cancel", { defaultValue: "Cancel" })}
                </Button>
                <Button
                  type="submit"
                  disabled={changePasswordMutation.isPending}
                >
                  {changePasswordMutation.isPending ? (
                    <Loader2 className="h-4 w-4 animate-spin" />
                  ) : null}
                  {t("account.updatePassword", {
                    defaultValue: "Update password",
                  })}
                </Button>
              </div>
            </form>
          ) : (
            <div className="divide-y text-sm">
              <div className="flex items-center justify-between py-3">
                <span className="text-muted-foreground">
                  {t("account.accountStatus", { defaultValue: "Account status" })}
                </span>
                <Badge
                  variant="secondary"
                  className="rounded-full bg-emerald-500/15 text-emerald-500 capitalize"
                >
                  <BadgeCheck className="mr-1 h-3.5 w-3.5" />
                  {user.status}
                </Badge>
              </div>
              <div className="flex items-center justify-between py-3">
                <span className="text-muted-foreground">
                  {t("myAccount.password", { defaultValue: "Password" })}
                </span>
                <span className="font-mono text-muted-foreground">••••••••</span>
              </div>
            </div>
          )}
        </CardContent>
      </Card>

      {/* Delete Account (Attendee only) */}
      {user.role === "attendee" ? (
        <Card className="rounded-2xl border-destructive/30">
          <CardHeader>
            <div className="flex items-center gap-2.5">
              <span className="grid h-9 w-9 place-items-center rounded-xl bg-destructive/15 text-destructive">
                <Trash2 className="h-4 w-4" />
              </span>
              <div>
                <CardTitle className="font-display text-lg text-destructive">
                  {t("account.deleteAccount", {
                    defaultValue: "Delete account",
                  })}
                </CardTitle>
                <CardDescription>
                  {t("account.deleteAccountDesc", {
                    defaultValue:
                      "Permanently remove your profile and anonymize your account. This cannot be undone.",
                  })}
                </CardDescription>
              </div>
            </div>
          </CardHeader>
          <CardContent>
            <Button
              type="button"
              variant="destructive"
              size="sm"
              className="rounded-full"
              onClick={() => setDeleteDialogOpen(true)}
            >
              <Trash2 className="h-4 w-4" />
              {t("account.deleteAccount", { defaultValue: "Delete account" })}
            </Button>
          </CardContent>
        </Card>
      ) : null}

      <p className="flex items-center gap-1.5 text-xs text-muted-foreground">
        <Mail className="h-3.5 w-3.5" />
        {t("account.needHelp", { defaultValue: "Need help?" })}{" "}
        <a
          href={`mailto:${appConfig.supportEmail}`}
          className="underline hover:text-foreground"
        >
          {appConfig.supportEmail}
        </a>
      </p>

      <Dialog open={deleteDialogOpen} onOpenChange={setDeleteDialogOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>
              {t("account.deleteConfirmTitle", {
                defaultValue: "Delete your account?",
              })}
            </DialogTitle>
            <DialogDescription>
              {t("account.deleteConfirmDesc", {
                defaultValue:
                  "This action permanently anonymizes your profile and signs you out. Active tickets will remain inaccessible from this account.",
              })}
            </DialogDescription>
          </DialogHeader>
          <DialogFooter>
            <Button
              type="button"
              variant="ghost"
              onClick={() => setDeleteDialogOpen(false)}
            >
              {t("common.cancel", { defaultValue: "Cancel" })}
            </Button>
            <Button
              type="button"
              variant="destructive"
              disabled={deleteAccountMutation.isPending}
              onClick={() => deleteAccountMutation.mutate()}
            >
              {deleteAccountMutation.isPending ? (
                <Loader2 className="h-4 w-4 animate-spin" />
              ) : null}
              {t("account.confirmDelete", {
                defaultValue: "Confirm delete",
              })}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}
