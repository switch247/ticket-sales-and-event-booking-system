import { apiFetch, apiFetchWithMeta } from "@/lib/api"
import type { Role, UserStatus } from "@/lib/auth-api"
import type { Event } from "@/lib/catalog-api"
import type { Booking } from "@/lib/sales-api"

export type PayoutAccountType = "bank" | "wallet"
export type PayoutStatus =
  | "pending"
  | "processing"
  | "approved"
  | "rejected"
  | "cancelled"
  | "failed"

export type InstitutionOption = {
  code: string
  name: string
}

export type PayoutAccountSchema = {
  version?: number
  banks?: InstitutionOption[]
  wallets?: InstitutionOption[]
  types?: Array<{
    value: PayoutAccountType
    label: string
    institution_source: "banks" | "wallets"
    fields: Array<{ key: string; label: string; type: string; required: boolean }>
  }>
}

export type PayoutSchemaResponse = {
  default_currency: string
  platform_fee_bps: number
  payout_fee_bps: number
  payout_account_schema: PayoutAccountSchema
}

export type PlatformSettings = {
  default_currency: string
  platform_fee_bps: number
  payout_fee_bps: number
  timezone: string
  support_email?: string
  payout_account_schema: PayoutAccountSchema
  refund_enabled_for_online: boolean
  refund_enabled_for_pos: boolean
  refund_min_take_percent_bps: number
  pos_can_scan: boolean
  exchange_rates?: Record<string, number>
  updated_at: string
}

export type CurrencyBalanceSummary = {
  currency: string
  balance_minor: number
  reserved_minor: number
  available_minor: number
  lifetime_gross_minor: number
  lifetime_fees_minor: number
  lifetime_payouts_minor: number
}

export type PayoutAccount = {
  id: string
  organizer_id: string
  account_type: PayoutAccountType
  label: string
  account_name: string
  account_number_last4: string
  bank_code?: string
  bank_name?: string
  details: Record<string, unknown>
  is_default: boolean
  status: "active" | "inactive"
  created_at: string
}

export type PayoutRequest = {
  id: string
  organizer_id: string
  payout_account_id: string
  amount_minor: number
  currency: string
  status: PayoutStatus
  admin_notes?: string
  disbursement_ref?: string
  failure_reason?: string
  requested_at: string
  reviewed_by?: string
  reviewed_at?: string
  created_at: string
}

export type OrganizerBalance = {
  organizer_id: string
  currency: string
  balance_minor: number
  reserved_minor: number
  available_minor: number
  lifetime_gross_minor: number
  lifetime_fees_minor: number
  lifetime_payouts_minor: number
  updated_at: string
}

export type LedgerEntry = {
  id: string
  transaction_id: string
  transaction_kind: "sale" | "payout" | "refund" | "adjustment"
  source_type: string
  source_id: string
  description: string
  account_type:
    | "organizer_payable"
    | "platform_revenue"
    | "online_clearing"
    | "cash_clearing"
    | "payout_clearing"
  organizer_id?: string
  amount_minor: number
  currency: string
  created_at: string
}

export type EventSalesSummary = {
  event_id: string
  title: string
  status: "draft" | "published" | "cancelled"
  start_at: string
  tickets_total: number
  tickets_sold: number
  tickets_checked_in: number
  online_sales_count: number
  pos_sales_count: number
  gross_minor: number
  fees_minor: number
  net_minor: number
}

export type OrganizerDashboard = {
  organizer_id: string
  currency: string
  balance_minor: number
  reserved_minor: number
  available_minor: number
  lifetime_gross_minor: number
  lifetime_fees_minor: number
  net_payable_minor: number
  lifetime_payouts_minor: number
  events_total: number
  events_published: number
  tickets_sold: number
  tickets_checked_in: number
  online_bookings_count: number
  pos_bookings_count: number
  pending_payouts_count: number
  pending_payouts_minor: number
  approved_payouts_count: number
  approved_payouts_minor: number
  currency_balances?: CurrencyBalanceSummary[]
  events: EventSalesSummary[]
}

export type AdminDashboard = {
  currency: string
  currency_balances?: CurrencyBalanceSummary[]
  total_users: number
  total_organizers: number
  pending_organizers: number
  approved_organizers: number
  total_events: number
  published_events: number
  total_paid_bookings: number
  online_bookings_count: number
  pos_bookings_count: number
  tickets_issued: number
  tickets_sold: number
  tickets_checked_in: number
  gross_sales_minor: number
  platform_revenue_minor: number
  organizer_payable_minor: number
  pending_payouts_count: number
  pending_payouts_minor: number
  approved_payouts_count: number
  rejected_payouts_count: number
  approved_payouts_total_minor: number
  ledger_reconciled: boolean
}

export type AdminUser = {
  id: string
  name: string
  email: string
  phone?: string
  role: Role
  status: UserStatus
  organizer_id?: string
  created_at: string
}

export type ReconciliationReport = {
  all_transactions_balanced: boolean
  imbalanced_transaction_count: number
  organizer_ledger_payable_minor: number
  organizer_snapshot_balance_minor: number
  total_platform_revenue_minor: number
  is_reconciled: boolean
}

export const financeApi = {
  getPayoutSchema() {
    return apiFetch<PayoutSchemaResponse>("/payout-schema")
  },

  // Organizer finance
  getOrganizerDashboard() {
    return apiFetch<OrganizerDashboard>("/organizer/dashboard")
  },

  getOrganizerBalance() {
    return apiFetch<OrganizerBalance>("/organizer/balance")
  },

  listOrganizerBalances() {
    return apiFetch<OrganizerBalance[]>("/organizer/balances")
  },

  listOrganizerLedger(page = 1, limit = 25) {
    return apiFetchWithMeta<LedgerEntry[]>(
      `/organizer/ledger?page=${page}&limit=${limit}`,
    )
  },

  listPayoutAccounts() {
    return apiFetch<PayoutAccount[]>("/organizer/payout-accounts")
  },

  createPayoutAccount(input: {
    account_type: PayoutAccountType
    label: string
    account_name: string
    account_number: string
    institution_code: string
    is_default?: boolean
  }) {
    return apiFetch<PayoutAccount>("/organizer/payout-accounts", {
      method: "POST",
      body: JSON.stringify(input),
    })
  },

  deactivatePayoutAccount(id: string) {
    return apiFetch<{ deactivated: boolean }>(`/organizer/payout-accounts/${id}`, {
      method: "DELETE",
    })
  },

  createPayoutRequest(input: {
    payout_account_id: string
    amount_minor: number
    currency?: string
    idempotency_key?: string
  }) {
    return apiFetch<PayoutRequest>("/organizer/payouts", {
      method: "POST",
      body: JSON.stringify(input),
    })
  },

  listOrganizerPayouts(page = 1, limit = 20) {
    return apiFetchWithMeta<PayoutRequest[]>(
      `/organizer/payouts?page=${page}&limit=${limit}`,
    )
  },

  cancelPayoutRequest(id: string) {
    return apiFetch<PayoutRequest>(`/organizer/payouts/${id}/cancel`, {
      method: "POST",
    })
  },

  // Public settings (no auth required)
  getPublicSettings() {
    return apiFetch<{
      default_currency: string
      platform_fee_bps: number
      support_email?: string
      payout_account_schema: PayoutAccountSchema
      pos_can_scan: boolean
      exchange_rates?: Record<string, number>
      categories?: Array<{ value: string; label: string }>
    }>("/settings/public")
  },

  // Organizer event sales
  listOrganizerEventSales(
    eventId: string,
    params?: { channel?: string; page?: number; limit?: number },
  ) {
    const qs = new URLSearchParams({
      page: String(params?.page ?? 1),
      limit: String(params?.limit ?? 25),
    })
    if (params?.channel) qs.set("channel", params.channel)
    return apiFetchWithMeta<Booking[]>(
      `/organizer/events/${eventId}/sales?${qs.toString()}`,
    )
  },

  listOrganizerSales(params?: {
    channel?: string
    status?: string
    event_id?: string
    page?: number
    limit?: number
  }) {
    const qs = new URLSearchParams({
      page: String(params?.page ?? 1),
      limit: String(params?.limit ?? 25),
    })
    if (params?.channel) qs.set("channel", params.channel)
    if (params?.status) qs.set("status", params.status)
    if (params?.event_id) qs.set("event_id", params.event_id)
    return apiFetchWithMeta<Booking[]>(`/organizer/sales?${qs.toString()}`)
  },

  // Admin finance & management
  getAdminDashboard() {
    return apiFetch<AdminDashboard>("/admin/dashboard")
  },

  getAdminOrganizerDashboard(profileId: string) {
    return apiFetch<OrganizerDashboard>(`/admin/organizers/${profileId}/dashboard`)
  },

  listAdminOrganizerPayouts(profileId: string, page = 1, limit = 20) {
    return apiFetchWithMeta<PayoutRequest[]>(
      `/admin/organizers/${profileId}/payouts?page=${page}&limit=${limit}`,
    )
  },

  getSettings() {
    return apiFetch<PlatformSettings>("/admin/settings")
  },

  updateSettings(input: Partial<{
    default_currency: string
    platform_fee_bps: number
    payout_fee_bps: number
    timezone: string
    support_email: string
    payout_account_schema: PayoutAccountSchema
    refund_enabled_for_online: boolean
    refund_enabled_for_pos: boolean
    refund_min_take_percent_bps: number
    pos_can_scan: boolean
    exchange_rates: Record<string, number>
  }>) {
    return apiFetch<PlatformSettings>("/admin/settings", {
      method: "PUT",
      body: JSON.stringify(input),
    })
  },

  listAdminPayouts(status?: string, page = 1, limit = 25) {
    const qs = new URLSearchParams({ page: String(page), limit: String(limit) })
    if (status) qs.set("status", status)
    return apiFetchWithMeta<PayoutRequest[]>(`/admin/payouts?${qs.toString()}`)
  },

  approvePayout(
    id: string,
    admin_notes?: string,
    simulate_outcome?: "succeed" | "bank_timeout" | "account_mismatch",
    asyncMode?: boolean,
  ) {
    return apiFetch<PayoutRequest>(`/admin/payouts/${id}/approve`, {
      method: "POST",
      body: JSON.stringify({
        admin_notes,
        simulate_outcome,
        async: asyncMode,
      }),
    })
  },

  rejectPayout(id: string, admin_notes?: string) {
    return apiFetch<PayoutRequest>(`/admin/payouts/${id}/reject`, {
      method: "POST",
      body: JSON.stringify({ admin_notes }),
    })
  },

  listAdminLedger(page = 1, limit = 30) {
    return apiFetchWithMeta<LedgerEntry[]>(
      `/admin/ledger?page=${page}&limit=${limit}`,
    )
  },

  reconcilePlatform() {
    return apiFetch<ReconciliationReport>("/admin/ledger/reconcile")
  },

  listAdminSales(params?: { channel?: string; status?: string; page?: number; limit?: number }) {
    const qs = new URLSearchParams({
      page: String(params?.page ?? 1),
      limit: String(params?.limit ?? 25),
    })
    if (params?.channel) qs.set("channel", params.channel)
    if (params?.status) qs.set("status", params.status)
    return apiFetchWithMeta<Booking[]>(`/admin/sales?${qs.toString()}`)
  },

  listAdminEvents(status?: string, page = 1, limit = 25) {
    const qs = new URLSearchParams({ page: String(page), limit: String(limit) })
    if (status) qs.set("status", status)
    return apiFetchWithMeta<Event[]>(`/admin/events?${qs.toString()}`)
  },

  listAdminUsers(role?: string, page = 1, limit = 25) {
    const qs = new URLSearchParams({ page: String(page), limit: String(limit) })
    if (role) qs.set("role", role)
    return apiFetchWithMeta<AdminUser[]>(`/admin/users?${qs.toString()}`)
  },

  updateAdminUser(id: string, input: { role?: Role; status?: UserStatus }) {
    return apiFetch<AdminUser>(`/admin/users/${id}`, {
      method: "PUT",
      body: JSON.stringify(input),
    })
  },
}

