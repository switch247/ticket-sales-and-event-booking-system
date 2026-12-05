import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { cleanup, render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, beforeAll, describe, expect, it, vi } from "vitest"

beforeAll(() => {
  if (typeof globalThis.ResizeObserver === "undefined") {
    globalThis.ResizeObserver = class ResizeObserver {
      observe() {}
      unobserve() {}
      disconnect() {}
    }
  }
})

import { AuthContext, type AuthContextValue } from "@/app/auth-context"
import { AccountSettings } from "@/components/account/account-settings"
import { authApi } from "@/lib/auth-api"
import { catalogApi } from "@/lib/catalog-api"
import { financeApi } from "@/lib/finance-api"
import { salesApi } from "@/lib/sales-api"
import { AdminOrganizersPage } from "@/pages/admin-organizers-page"
import { AdminSalesPage } from "@/pages/admin-sales-page"
import { AdminSettingsPage } from "@/pages/admin-settings-page"
import { DashboardPage } from "@/pages/dashboard-page"
import { OrganizerEventDetailPage } from "@/pages/organizer-event-detail-page"
import { StaffPage } from "@/pages/staff-page"

vi.mock("@tanstack/react-router", () => ({
  Link: ({
    children,
    to,
  }: {
    children: React.ReactNode
    to: string
  }) => <a href={to}>{children}</a>,
  useParams: () => ({ eventId: "ev-1" }),
  useNavigate: () => vi.fn(),
}))

function renderWithRole(
  ui: React.ReactNode,
  role: "attendee" | "organizer" | "pos" | "scanner" | "admin",
  organizer: AuthContextValue["organizer"] = null,
) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  const auth: AuthContextValue = {
    status: "authenticated",
    user: {
      id: `user-${role}`,
      email: `${role}@example.com`,
      name: `Test ${role}`,
      role,
      status: "active",
      must_change_password: false,
      created_at: new Date().toISOString(),
    },
    organizer,
    login: vi.fn(),
    register: vi.fn(),
    logout: vi.fn(),
    refreshUser: vi.fn().mockResolvedValue(undefined),
  }
  return render(
    <QueryClientProvider client={queryClient}>
      <AuthContext.Provider value={auth}>{ui}</AuthContext.Provider>
    </QueryClientProvider>,
  )
}

describe("Core workspace pages", () => {
  afterEach(() => {
    cleanup()
    vi.restoreAllMocks()
  })

  it("allows POS staff to edit name while keeping email read-only on AccountSettings", async () => {
    const user = userEvent.setup()
    const updateSpy = vi.spyOn(authApi, "updateMe").mockResolvedValue({
      id: "user-pos",
      email: "pos@example.com",
      name: "Updated POS",
      role: "pos",
      status: "active",
      must_change_password: false,
      created_at: new Date().toISOString(),
    })

    renderWithRole(<AccountSettings />, "pos")

    await user.click(screen.getByRole("button", { name: /^Edit$/i }))
    const emailInput = screen.getByLabelText(/Email/i) as HTMLInputElement
    expect(emailInput.disabled).toBe(true)

    const nameInput = screen.getByLabelText(/Name/i)
    await user.clear(nameInput)
    await user.type(nameInput, "Updated POS")
    await user.click(screen.getByRole("button", { name: /Save/i }))

    expect(updateSpy).toHaveBeenCalledWith({ name: "Updated POS" })
  })

  it("renders OrganizerEventDetailPage tabs and event details via TanStack Query", async () => {
    vi.spyOn(catalogApi, "get").mockResolvedValue({
      id: "ev-1",
      organizer_id: "org-1",
      title: "Addis Jazz Night",
      slug: "addis-jazz-night",
      description: "Smooth jazz evening",
      category: "concert",
      venue: "Ghion Hotel",
      start_at: new Date().toISOString(),
      end_at: new Date().toISOString(),
      timezone: "Africa/Addis_Ababa",
      currency: "ETB",
      status: "published",
      created_by: "u1",
      created_at: new Date().toISOString(),
      updated_at: new Date().toISOString(),
    })
    vi.spyOn(catalogApi, "listByEvent").mockResolvedValue([
      {
        id: "tt-1",
        event_id: "ev-1",
        name: "VIP",
        price_minor: 150000,
        currency: "ETB",
        quantity_total: 50,
        quantity_sold: 10,
        remaining: 40,
        sale_start: new Date().toISOString(),
        sale_end: new Date().toISOString(),
        max_per_order: 4,
        status: "active",
        sort_order: 0,
        created_at: new Date().toISOString(),
        updated_at: new Date().toISOString(),
      },
    ])
    vi.spyOn(financeApi, "listOrganizerEventSales").mockResolvedValue({
      data: [],
      meta: { total: 0, page: 1, limit: 15 },
    })
    vi.spyOn(salesApi, "listEventAttendance").mockResolvedValue({
      data: [],
      meta: { total: 0, page: 1, limit: 15 },
    })
    vi.spyOn(catalogApi, "listStaff").mockResolvedValue([])
    vi.spyOn(catalogApi, "listEventStaff").mockResolvedValue([])

    renderWithRole(<OrganizerEventDetailPage />, "organizer")

    await screen.findByText("Addis Jazz Night")
    expect(screen.getByText("VIP")).toBeInTheDocument()
  })

  it("renders StaffPage and lists organizer staff via TanStack Query", async () => {
    vi.spyOn(catalogApi, "listStaff").mockResolvedValue([
      {
        id: "st-1",
        name: "Abebe POS",
        email: "abebe@example.com",
        role: "pos",
        status: "active",
        organizer_id: "org-1",
        must_change_password: false,
        created_at: new Date().toISOString(),
      },
    ])
    vi.spyOn(catalogApi, "listByOrganizer").mockResolvedValue({
      data: [],
      meta: { total: 0, page: 1, limit: 100 },
    })

    renderWithRole(<StaffPage />, "organizer")

    await screen.findByText("Abebe POS")
    expect(screen.getByText("abebe@example.com")).toBeInTheDocument()
  })

  it("renders AdminSalesPage sales rows", async () => {
    vi.spyOn(financeApi, "listAdminSales").mockResolvedValue({
      data: [
        {
          id: "bk-99",
          reference: "TF99001",
          event_id: "ev-1",
          channel: "online",
          status: "paid",
          subtotal_minor: 50000,
          platform_fee_minor: 2500,
          total_minor: 50000,
          currency: "ETB",
          created_at: new Date().toISOString(),
        },
      ],
      meta: { total: 1, page: 1, limit: 20 },
    })

    renderWithRole(<AdminSalesPage />, "admin")

    await screen.findByText("#TF99001")
  })

  it("renders AdminOrganizersPage with All filter and links to organizer detail", async () => {
    const listSpy = vi.spyOn(authApi, "listOrganizers").mockResolvedValue({
      data: [
        {
          id: "org-1",
          user_id: "u-org-1",
          business_name: "Ethio Live Events",
          approval_status: "approved",
          created_at: new Date().toISOString(),
        },
      ],
      meta: { total: 1, page: 1, limit: 12 },
    })

    renderWithRole(<AdminOrganizersPage />, "admin")

    await screen.findByText("Ethio Live Events")
    expect(listSpy).toHaveBeenCalledWith("all", 1, 12)
  })

  it("shows Edit Settings toggle on AdminSettingsPage before unlocking inputs", async () => {
    const user = userEvent.setup()
    vi.spyOn(financeApi, "getSettings").mockResolvedValue({
      default_currency: "ETB",
      platform_fee_bps: 500,
      payout_fee_bps: 0,
      timezone: "Africa/Addis_Ababa",
      support_email: "support@ticketflow.local",
      payout_account_schema: {},
      refund_enabled_for_online: true,
      refund_enabled_for_pos: false,
      refund_min_take_percent_bps: 0,
      pos_can_scan: true,
      updated_at: new Date().toISOString(),
    })

    renderWithRole(<AdminSettingsPage />, "admin")

    const editBtn = await screen.findByRole("button", { name: /Edit Settings/i })
    expect(screen.queryByLabelText(/Default Currency/i)).not.toBeInTheDocument()
    await user.click(editBtn)
    expect(screen.getByLabelText(/Default Currency/i)).toBeInTheDocument()
  })

  it("shows unverified status banner on organizer dashboard when pending", async () => {
    vi.spyOn(financeApi, "getOrganizerDashboard").mockResolvedValue({
      organizer_id: "org-pending",
      balance_minor: 0,
      available_minor: 0,
      reserved_minor: 0,
      currency: "ETB",
      lifetime_gross_minor: 0,
      lifetime_fees_minor: 0,
      lifetime_payouts_minor: 0,
      pending_payouts_count: 0,
      pending_payouts_minor: 0,
      approved_payouts_count: 0,
      approved_payouts_minor: 0,
      net_payable_minor: 0,
      events_total: 0,
      events_published: 0,
      tickets_sold: 0,
      tickets_checked_in: 0,
      online_bookings_count: 0,
      pos_bookings_count: 0,
      events: [],
    })

    renderWithRole(<DashboardPage />, "organizer", {
      id: "org-pending",
      user_id: "user-organizer",
      business_name: "Pending Org",
      approval_status: "pending",
      created_at: new Date().toISOString(),
    })

    await screen.findByText(/Account verification pending/i)
  })
})
