import i18n from "i18next"
import { initReactI18next } from "react-i18next"

import { appConfig, type AppLocale } from "@/config/app"
import am from "./am"
import en from "./en"

function initialLocale(): AppLocale {
  if (typeof window === "undefined") return appConfig.defaultLocale

  const stored = window.localStorage.getItem(appConfig.localeStorageKey)
  if (stored === "en" || stored === "am") return stored
  return appConfig.defaultLocale
}

void i18n.use(initReactI18next).init({
  resources: { en, am },
  lng: initialLocale(),
  fallbackLng: "en",
  interpolation: { escapeValue: false },
  returnNull: false,
})

export function changeLocale(locale: AppLocale) {
  window.localStorage.setItem(appConfig.localeStorageKey, locale)
  void i18n.changeLanguage(locale)
  document.documentElement.lang = locale
}

export default i18n
