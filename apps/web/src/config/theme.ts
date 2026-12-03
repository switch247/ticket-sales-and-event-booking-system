import type { ThemeMode } from "@/config/app"

export type ThemePresetName = "emerald" | "indigo" | "amber" | "rose"

type ThemePreset = {
  label: string
  light: { primary: string; ring: string }
  dark: { primary: string; ring: string }
}

/**
 * Theme presets are intentionally config-driven. Add a preset here and it is
 * immediately available to the theme switcher and future admin settings UI.
 */
export const themePresets: Record<ThemePresetName, ThemePreset> = {
  emerald: {
    label: "Emerald",
    light: { primary: "160 84% 31%", ring: "160 84% 31%" },
    dark: { primary: "160 70% 45%", ring: "160 70% 45%" },
  },
  indigo: {
    label: "Indigo",
    light: { primary: "243 75% 59%", ring: "243 75% 59%" },
    dark: { primary: "239 84% 67%", ring: "239 84% 67%" },
  },
  amber: {
    label: "Amber",
    light: { primary: "32 95% 44%", ring: "32 95% 44%" },
    dark: { primary: "38 92% 50%", ring: "38 92% 50%" },
  },
  rose: {
    label: "Rose",
    light: { primary: "346 77% 50%", ring: "346 77% 50%" },
    dark: { primary: "350 89% 60%", ring: "350 89% 60%" },
  },
}

export function resolveThemeMode(mode: ThemeMode): "light" | "dark" {
  if (mode !== "system") return mode
  if (typeof window === "undefined") return "light"
  return window.matchMedia("(prefers-color-scheme: dark)").matches
    ? "dark"
    : "light"
}

export function applyTheme(preset: ThemePresetName, mode: ThemeMode) {
  const root = document.documentElement
  const resolved = resolveThemeMode(mode)
  const palette = themePresets[preset][resolved]

  root.classList.toggle("dark", resolved === "dark")
  root.style.setProperty("--primary", palette.primary)
  root.style.setProperty("--ring", palette.ring)
  root.dataset.theme = preset
}
