import { apiFetch, apiFetchWithMeta } from "@/lib/api"

export type BookingChannel = "online" | "pos"
export type BookingStatus = "pending" | "paid" | "cancelled" | "expired" | "refunded"
export type TicketStatus = "valid" | "used" | "cancelled" | "refunded"
export type PaymentMethod = "online" | "cash"
export type SalesChannel = "online" | "pos"

export type BookingItem = {
  ticket_type_id: string
  quantity: number
  unit_price_minor: number
  line_total_minor: number
}

export type Ticket = {
  id: string
  ticket_number: string
  qr_token: string
  status: TicketStatus
  issued_at: string
  used_at?: string
}

export type Booking = {
  id: string
  reference: string
  event_id: string
  channel: BookingChannel
  status: BookingStatus
  subtotal_minor: number
  platform_fee_minor: number
  total_minor: number
  currency: string
  customer_name?: string
  customer_phone?: string
  expires_at?: string
  paid_at?: string
  created_at: string
  items: BookingItem[]
  tickets: Ticket[]
}

export type BookingListResponse = {
  items: Booking[]
  total: number
  page: number
  limit: number
}

export type CreateBookingRequest = {
  event_id: string
  ticket_type_id: string
  quantity: number
  idempotency_key?: string
  customer_name?: string
  customer_phone?: string
}

export type PayBookingRequest = {
  method: PaymentMethod
  idempotency_key?: string
  provider?: string
}

export type CreatePOSSaleRequest = {
  event_id: string
  ticket_type_id: string
  quantity: number
  customer_name?: string
  customer_phone?: string
}

export type ValidateTicketResponse = {
  ticket: Ticket
  booking: Booking
  event_title: string
  event_start_at: string
  valid: boolean
  reason?: string
}

export type CheckInResponse = {
  ticket: Ticket
  checked_in_at: string
}

export const salesApi = {
  // Bookings
  createBooking(input: CreateBookingRequest) {
    return apiFetch<Booking>("/bookings", {
      method: "POST",
      body: JSON.stringify(input),
    })
  },

  getBooking(id: string) {
    return apiFetch<Booking>(`/bookings/${id}`)
  },

  listBookings() {
    return apiFetchWithMeta<Booking[]>(`/bookings`)
  },

  payBooking(id: string, input: PayBookingRequest) {
    return apiFetch<Booking>(`/bookings/${id}/pay`, {
      method: "POST",
      body: JSON.stringify(input),
    })
  },

  // POS sales
  createPOSSale(input: CreatePOSSaleRequest) {
    return apiFetch<Booking>("/bookings/pos", {
      method: "POST",
      body: JSON.stringify(input),
    })
  },

  // Tickets
  listTickets() {
    return apiFetchWithMeta<Ticket[]>(`/bookings/tickets`)
  },

  // Scanner
  validateTicket(qrToken: string) {
    return apiFetch<ValidateTicketResponse>(
      `/tickets/${encodeURIComponent(qrToken)}/validate`,
    )
  },

  checkInTicket(qrToken: string) {
    return apiFetch<CheckInResponse>(
      `/tickets/${encodeURIComponent(qrToken)}/checkin`,
      { method: "POST" },
    )
  },
}
