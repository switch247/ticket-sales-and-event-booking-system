import { useEffect, useState } from "react"
import { Moon, Sun } from "lucide-react"
import { useTranslation } from "react-i18next"

import { Button } from "@/components/ui/button"
import { appConfig, type ThemeMode } from "@/config/app"
import { applyTheme, resolveThemeMode } from "@/config/theme"

function readMode(): ThemeMode {
  const stored = window.localStorage.getItem(appConfig.themeStorageKey)
  if (stored === "light" || stored === "dark" || stored === "system") {
    return stored
  }
  return appConfig.defaultTheme
}

export function ThemeToggle() {
  const { t } = useTranslation()
  const [mode, setMode] = useState<ThemeMode>(() => readMode())

  useEffect(() => {
    applyTheme("emerald", mode)
    window.localStorage.setItem(appConfig.themeStorageKey, mode)
  }, [mode])

  const isDark = resolveThemeMode(mode) === "dark"

  return (
    <Button
      variant="ghost"
      size="icon"
      aria-label={t("common.toggleTheme", { defaultValue: "Toggle theme" })}
      onClick={() => setMode(isDark ? "light" : "dark")}
    >
      {isDark ? (
        <Sun className="h-4 w-4" />
      ) : (
        <Moon className="h-4 w-4" />
      )}
    </Button>
  )
}
