import { useTranslation } from "react-i18next"

import { AccountSettings } from "@/components/account/account-settings"

export function AdminMyAccountPage() {
  const { t } = useTranslation()
  return (
    <div className="max-w-3xl space-y-2">
      <span className="sr-only">{t("myAccount.title")}</span>
      <AccountSettings />
    </div>
  )
}
