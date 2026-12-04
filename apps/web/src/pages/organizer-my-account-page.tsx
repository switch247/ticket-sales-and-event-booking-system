import { useTranslation } from "react-i18next"

import { useAuth } from "@/app/auth-context"
import { AccountSettings } from "@/components/account/account-settings"
import { OrganizerProfileCard } from "@/components/account/organizer-profile-card"

export function OrganizerMyAccountPage() {
  const { t } = useTranslation()
  const { user } = useAuth()
  if (!user) return null

  return (
    <div className="max-w-3xl space-y-6">
      <span className="sr-only">{t("myAccount.title")}</span>
      <AccountSettings />
      {user.role === "organizer" ? <OrganizerProfileCard /> : null}
    </div>
  )
}
