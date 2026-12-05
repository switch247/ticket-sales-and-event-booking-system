import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { cleanup, render, screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"

import { AuthContext, type AuthContextValue } from "@/app/auth-context"
import { catalogApi } from "@/lib/catalog-api"
import { financeApi } from "@/lib/finance-api"
import { salesApi } from "@/lib/sales-api"
import { BookingDetailPage } from "@/pages/booking-detail-page"
import { OrganizerFinancePage } from "@/pages/organizer-finance-page"
import { POSPage } from "@/pages/pos-page"
import { ScanPage } from "@/pages/scan-page"

vi.mock("@tanstack/react-router", () => ({
  Link: ({
    children,
    to,
  }: {
    children: React.ReactNode
    to: string
  }) => <a href={to}>{children}</a>,
  useParams: () => ({ bookingId: "bk-1", eventId: "ev-1" }),
  useNavigate: () => vi.fn(),
}))

function renderWithRole(
  ui: React.ReactNode,
  role: "attendee" | "organizer" | "pos" | "scanner" | "admin",
) {
  const authValue: AuthContextValue = {
    status: "authenticated",
    user: {
      id: "user-1",
      name: "Test User",
      email: "user@ticketflow.local",
      role,
      status: "active",
      must_change_password: false,
      created_at: new Date().toISOString(),
    },
    organizer: null,
    login: vi.fn(),
    register: vi.fn(),
    logout: vi.fn(),
    refreshUser: vi.fn(),
  }
  const queryClient = new QueryClient({
    defaultOptions: {
      queries: { retry: false },
    },
  })
  return render(
    <QueryClientProvider client={queryClient}>
      <AuthContext.Provider value={authValue}>{ui}</AuthContext.Provider>
    </QueryClientProvider>,
  )
}

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
})

describe("Frontend core flows (P11-P12)", () => {
  it("handles simulated payment failure and successful retry with QR ticket rendering", async () => {
    const user = userEvent.setup()

    vi.spyOn(salesApi, "getBooking").mockResolvedValue({
      id: "bk-1",
      reference: "TF998877",
      event_id: "ev-1",
      channel: "online",
      status: "pending",
      subtotal_minor: 75000,
      platform_fee_minor: 3750,
      total_minor: 75000,
      currency: "ETB",
      created_at: new Date().toISOString(),
      items: [
        {
          ticket_type_id: "tt-1",
          quantity: 1,
          unit_price_minor: 75000,
          line_total_minor: 75000,
        },
      ],
      tickets: [],
      payments: [],
    })

    const paySpy = vi
      .spyOn(salesApi, "payBooking")
      .mockRejectedValueOnce(new Error("Insufficient balance in TELEBIRR account"))
      .mockResolvedValueOnce({
        id: "bk-1",
        reference: "TF998877",
        event_id: "ev-1",
        channel: "online",
        status: "paid",
        subtotal_minor: 75000,
        platform_fee_minor: 3750,
        total_minor: 75000,
        currency: "ETB",
        created_at: new Date().toISOString(),
        paid_at: new Date().toISOString(),
        items: [],
        tickets: [
          {
            id: "tk-1",
            ticket_number: "TKT-ABC123",
            qr_token: "opaque-qr-token-001",
            status: "valid",
            issued_at: new Date().toISOString(),
          },
        ],
        payments: [],
      })

    renderWithRole(<BookingDetailPage />, "attendee")

    await screen.findByText("#TF998877")

    await user.selectOptions(
      screen.getByLabelText("Sandbox Outcome"),
      "insufficient_funds",
    )
    await user.click(screen.getByRole("button", { name: /Pay/i }))

    expect(await screen.findByRole("alert")).toHaveTextContent(
      "Insufficient balance in TELEBIRR account",
    )

    await user.selectOptions(
      screen.getByLabelText("Sandbox Outcome"),
      "succeed",
    )
    await user.click(screen.getByRole("button", { name: /Pay/i }))

    await screen.findByText("TKT-ABC123")
    expect(paySpy).toHaveBeenCalledTimes(2)
  })

  it("completes a POS cash sale and displays issued receipt", async () => {
    const user = userEvent.setup()

    const sampleEvents = [
      {
        id: "ev-1",
        organizer_id: "org-1",
        title: "Addis Music Festival",
        slug: "addis-music",
        description: "Live music",
        category: "concert" as const,
        venue: "Millennium Hall",
        start_at: new Date().toISOString(),
        end_at: new Date().toISOString(),
        timezone: "Africa/Addis_Ababa",
        currency: "ETB",
        status: "published" as const,
        created_by: "u1",
        created_at: new Date().toISOString(),
        updated_at: new Date().toISOString(),
      },
    ]
    vi.spyOn(catalogApi, "listPublished").mockResolvedValue({
      data: sampleEvents,
    })
    vi.spyOn(catalogApi, "listMyStaffEventDetails").mockResolvedValue(
      sampleEvents,
    )
    vi.spyOn(catalogApi, "listByEvent").mockResolvedValue([
      {
        id: "tt-1",
        event_id: "ev-1",
        name: "Regular",
        price_minor: 50000,
        currency: "ETB",
        quantity_total: 100,
        quantity_sold: 10,
        remaining: 90,
        sale_start: new Date().toISOString(),
        sale_end: new Date().toISOString(),
        max_per_order: 6,
        status: "active",
        sort_order: 0,
        created_at: new Date().toISOString(),
        updated_at: new Date().toISOString(),
      },
    ])
    vi.spyOn(salesApi, "listPOSSales").mockResolvedValue({ data: [] })
    const posSpy = vi.spyOn(salesApi, "createPOSSale").mockResolvedValue({
      id: "pos-bk-1",
      reference: "TFPOS001",
      event_id: "ev-1",
      channel: "pos",
      status: "paid",
      subtotal_minor: 50000,
      platform_fee_minor: 2500,
      total_minor: 50000,
      currency: "ETB",
      created_at: new Date().toISOString(),
      tickets: [
        {
          id: "tk-pos-1",
          ticket_number: "TKT-POS99",
          qr_token: "pos-qr-token-xyz",
          status: "valid",
          issued_at: new Date().toISOString(),
        },
      ],
    })

    renderWithRole(<POSPage />, "pos")

    await user.click(await screen.findByText("Addis Music Festival"))
    await user.click(await screen.findByText("Regular"))
    await user.click(screen.getByRole("button", { name: /Complete Sale/i }))

    await screen.findByText(/Issued POS Receipt #TFPOS001/i)
    expect(posSpy).toHaveBeenCalledWith(
      expect.objectContaining({
        event_id: "ev-1",
        ticket_type_id: "tt-1",
        quantity: 1,
      }),
    )
  })

  it("validates and checks in a ticket on the scanner page", async () => {
    const user = userEvent.setup()

    vi.spyOn(salesApi, "validateTicket").mockResolvedValue({
      valid: true,
      event_title: "Addis Music Festival",
      event_start_at: new Date().toISOString(),
      booking: {
        id: "bk-1",
        reference: "TF555",
        event_id: "ev-1",
        channel: "online",
        status: "paid",
        subtotal_minor: 75000,
        platform_fee_minor: 3750,
        total_minor: 75000,
        currency: "ETB",
        created_at: new Date().toISOString(),
      },
      ticket: {
        id: "tk-1",
        ticket_number: "TKT-SCAN1",
        qr_token: "scan-token-12345678",
        status: "valid",
        issued_at: new Date().toISOString(),
      },
    })
    vi.spyOn(salesApi, "listEventAttendance").mockResolvedValue({ data: [] })
    const checkInSpy = vi.spyOn(salesApi, "checkInTicket").mockResolvedValue({
      ticket: {
        id: "tk-1",
        ticket_number: "TKT-SCAN1",
        qr_token: "scan-token-12345678",
        status: "used",
        issued_at: new Date().toISOString(),
      },
      checked_in_at: new Date().toISOString(),
    })

    renderWithRole(<ScanPage />, "scanner")

    await user.type(
      screen.getByPlaceholderText(/QR token/i),
      "scan-token-12345678",
    )
    await user.click(screen.getByRole("button", { name: /Validate Ticket/i }))

    await screen.findByText("TKT-SCAN1")
    await user.click(screen.getByRole("button", { name: /Check In/i }))

    await waitFor(() => {
      expect(checkInSpy).toHaveBeenCalledWith("scan-token-12345678")
    })
    expect(await screen.findByText(/already checked in/i)).toBeInTheDocument()
  })

  it("submits an organizer payout request with minor-unit conversion", async () => {
    const user = userEvent.setup()

    vi.spyOn(financeApi, "getOrganizerBalance").mockResolvedValue({
      organizer_id: "org-1",
      currency: "ETB",
      balance_minor: 500000,
      reserved_minor: 0,
      available_minor: 500000,
      lifetime_gross_minor: 526315,
      lifetime_fees_minor: 26315,
      lifetime_payouts_minor: 0,
      updated_at: new Date().toISOString(),
    })
    vi.spyOn(financeApi, "getPayoutSchema").mockResolvedValue({
      default_currency: "ETB",
      platform_fee_bps: 500,
      payout_fee_bps: 0,
      payout_account_schema: {
        banks: [{ code: "cbe", name: "Commercial Bank of Ethiopia" }],
        wallets: [{ code: "telebirr", name: "Telebirr" }],
      },
    })
    vi.spyOn(financeApi, "listPayoutAccounts").mockResolvedValue([
      {
        id: "acc-1",
        organizer_id: "org-1",
        account_type: "bank",
        label: "Primary CBE",
        account_name: "Abebe Events PLC",
        account_number_last4: "4321",
        bank_code: "cbe",
        bank_name: "Commercial Bank of Ethiopia",
        details: {},
        is_default: true,
        status: "active",
        created_at: new Date().toISOString(),
      },
    ])
    vi.spyOn(financeApi, "listOrganizerPayouts").mockResolvedValue({ data: [] })
    vi.spyOn(financeApi, "listOrganizerLedger").mockResolvedValue({ data: [] })
    const payoutSpy = vi
      .spyOn(financeApi, "createPayoutRequest")
      .mockResolvedValue({
        id: "pr-1",
        organizer_id: "org-1",
        payout_account_id: "acc-1",
        amount_minor: 150000,
        currency: "ETB",
        status: "pending",
        requested_at: new Date().toISOString(),
        created_at: new Date().toISOString(),
      })

    renderWithRole(<OrganizerFinancePage />, "organizer")

    await screen.findByText("Organizer Finance & Payouts")
    await user.click(screen.getByRole("button", { name: /Request Payout/i }))
    await user.type(screen.getByLabelText(/Amount/i), "1500")
    await user.click(
      screen.getByRole("button", { name: /Submit Payout Request/i }),
    )

    await waitFor(() => {
      expect(payoutSpy).toHaveBeenCalledWith(
        expect.objectContaining({
          payout_account_id: "acc-1",
          amount_minor: 150000,
        }),
      )
    })
  })
})

