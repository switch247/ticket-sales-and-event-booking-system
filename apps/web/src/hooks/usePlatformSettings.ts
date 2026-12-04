import { useQuery } from "@tanstack/react-query"
import { financeApi } from "@/lib/finance-api"

export type PlatformSettings = {
  default_currency: string
  platform_fee_bps: number
  support_email?: string
  payout_account_schema: Record<string, unknown>
}

export function usePlatformSettings() {
  return useQuery({
    queryKey: ["platform-settings"],
    queryFn: () => financeApi.getPublicSettings(),
    staleTime: 1000 * 60 * 5, // 5 minutes
  })
}

export function usePlatformFee() {
  const { data } = usePlatformSettings()
  return {
    platformFeeBps: data?.platform_fee_bps ?? 500,
    platformFeePercent: (data?.platform_fee_bps ?? 500) / 100,
    defaultCurrency: data?.default_currency ?? "ETB",
    supportEmail: data?.support_email,
  }
}
