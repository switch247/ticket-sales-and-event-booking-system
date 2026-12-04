import { useTranslation } from "react-i18next"
import { Languages } from "lucide-react"

import { useAuth } from "@/app/auth-context"
import { appConfig, type AppLocale } from "@/config/app"
import { changeLocale } from "@/i18n"
import { authApi } from "@/lib/auth-api"
import { Button } from "@/components/ui/button"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"

export function LanguageSwitcher() {
  const { i18n } = useTranslation()
  const { user } = useAuth()
  const current = appConfig.locales.find(
    (locale) => locale.code === i18n.language,
  )

  function selectLocale(locale: AppLocale) {
    changeLocale(locale)
    if (user) {
      void authApi.updateMe({ preferred_locale: locale }).catch(() => {
        // local preference already applied
      })
    }
  }

  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button variant="ghost" size="sm" className="gap-2">
          <Languages className="h-4 w-4" />
          <span className="hidden sm:inline">
            {current?.nativeLabel ?? "English"}
          </span>
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end">
        {appConfig.locales.map((locale) => (
          <DropdownMenuItem
            key={locale.code}
            onClick={() => selectLocale(locale.code)}
          >
            {locale.nativeLabel}
          </DropdownMenuItem>
        ))}
      </DropdownMenuContent>
    </DropdownMenu>
  )
}
