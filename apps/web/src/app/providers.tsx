import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { useEffect, useState, type ReactNode } from "react"

import { Toaster } from "@/components/ui/sonner"
import { AuthProvider } from "@/app/auth-provider"
import { applyTheme, type ThemePresetName } from "@/config/theme"
import { appConfig, type ThemeMode } from "@/config/app"
import "@/i18n"

type ProvidersProps = { children: ReactNode }

function createQueryClient() {
  return new QueryClient({
    defaultOptions: {
      queries: {
        retry: 1,
        refetchOnWindowFocus: false,
        staleTime: 30_000,
      },
    },
  })
}

export function Providers({ children }: ProvidersProps) {
  const [queryClient] = useState(createQueryClient)

  useEffect(() => {
    const storedTheme = window.localStorage.getItem(appConfig.themeStorageKey)
    const mode = (storedTheme as ThemeMode | null) ?? appConfig.defaultTheme
    applyTheme("emerald" as ThemePresetName, mode)
  }, [])

  return (
    <QueryClientProvider client={queryClient}>
      <AuthProvider>{children}</AuthProvider>
      <Toaster richColors position="bottom-right" />
    </QueryClientProvider>
  )
}
