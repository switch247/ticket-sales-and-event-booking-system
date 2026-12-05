import { apiFetch, apiFetchWithMeta } from "@/lib/api"

export type BookingChannel = "online" | "pos"
export type BookingStatus = "pending" | "paid" | "cancelled" | "expired" | "refunded"
export type TicketStatus = "valid" | "used" | "cancelled" | "refunded"
export type PaymentMethod = "online" | "cash"
export type PaymentStatus = "pending" | "succeeded" | "failed" | "refunded"
export type PaymentProvider =
  | "simulated"
  | "telebirr"
  | "cbebirr"
  | "chapa"
  | "amole"
  | "mpesa"
  | "card"
  | "cash"
export type SimulatedPaymentOutcome =
  | "succeed"
  | "declined"
  | "insufficient_funds"
  | "timeout"
  | "network_error"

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

export type PaymentAttempt = {
  id: string
  method: PaymentMethod
  status: PaymentStatus
  amount_minor: number
  currency: string
  provider: string
  failure_reason?: string
  paid_at?: string
  created_at: string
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
  items?: BookingItem[]
  tickets?: Ticket[]
  payments?: PaymentAttempt[]
  tickets_total?: number
  tickets_checked_in?: number
  checkout_url?: string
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
  provider?: PaymentProvider
  payer_phone?: string
  simulate_outcome?: SimulatedPaymentOutcome
}

export type CreatePOSSaleRequest = {
  event_id: string
  ticket_type_id: string
  quantity: number
  idempotency_key?: string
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

export type AttendanceRecord = {
  check_in_id: string
  ticket_id: string
  ticket_number: string
  event_id: string
  booking_ref: string
  customer_name?: string
  customer_phone?: string
  scanner_id: string
  scanner_name?: string
  scanner_email?: string
  method: "qr" | "manual"
  checked_in_at: string
}

export type CheckInConflictRecord = {
  id: string
  ticket_id: string
  ticket_number: string
  event_id: string
  scanner_id: string
  scanner_name?: string
  scanner_email?: string
  attempted_at: string
  existing_checked_in_at?: string
  existing_scanner_id?: string
  existing_scanner_name?: string
  reason: string
  created_at: string
}

export type RefundRequestResponse = {
  id: string
  booking_id: string
  user_id: string
  organizer_id: string
  amount_minor: number
  currency: string
  platform_fee_kept_minor: number
  refund_to_attendee_minor: number
  status: "pending" | "approved" | "rejected"
  admin_notes?: string
  requested_at: string
  reviewed_by?: string
  reviewed_at?: string
  created_at: string
}

export type RefundReviewRequest = {
  admin_notes?: string
}

export const salesApi = {
  createBooking(input: CreateBookingRequest) {
    return apiFetch<Booking>("/bookings", {
      method: "POST",
      body: JSON.stringify(input),
    })
  },

  getBooking(id: string) {
    return apiFetch<Booking>(`/bookings/${id}`)
  },

  async listBookings(page = 1, limit = 20): Promise<BookingListResponse> {
    const res = await apiFetch<BookingListResponse | Booking[]>(
      `/bookings?page=${page}&limit=${limit}`,
    )
    if (Array.isArray(res)) {
      return { items: res, total: res.length, page, limit }
    }
    return {
      items: res?.items ?? [],
      total: res?.total ?? 0,
      page: res?.page ?? page,
      limit: res?.limit ?? limit,
    }
  },

  payBooking(id: string, input: PayBookingRequest) {
    return apiFetch<Booking>(`/bookings/${id}/pay`, {
      method: "POST",
      body: JSON.stringify(input),
    })
  },

  createPOSSale(input: CreatePOSSaleRequest) {
    return apiFetch<Booking>("/bookings/pos", {
      method: "POST",
      body: JSON.stringify(input),
    })
  },

  listPOSSales(eventId?: string, page = 1, limit = 20) {
    const qs = new URLSearchParams({ page: String(page), limit: String(limit) })
    if (eventId) qs.set("event_id", eventId)
    return apiFetchWithMeta<Booking[]>(`/bookings/pos?${qs.toString()}`)
  },

  listTickets(page = 1, limit = 50) {
    return apiFetchWithMeta<Ticket[]>(`/bookings/tickets?page=${page}&limit=${limit}`)
  },

  validateTicket(qrToken: string) {
    return apiFetch<ValidateTicketResponse>(
      `/tickets/${encodeURIComponent(qrToken.trim())}/validate`,
    )
  },

  checkInTicket(qrToken: string) {
    return apiFetch<CheckInResponse>(
      `/tickets/${encodeURIComponent(qrToken.trim())}/checkin`,
      { method: "POST" },
    )
  },

  listEventAttendance(eventId: string, page = 1, limit = 50) {
    return apiFetchWithMeta<AttendanceRecord[]>(
      `/events/${eventId}/attendance?page=${page}&limit=${limit}`,
    )
  },

  listEventCheckInConflicts(eventId: string, page = 1, limit = 25) {
    return apiFetchWithMeta<CheckInConflictRecord[]>(
      `/events/${eventId}/attendance/conflicts?page=${page}&limit=${limit}`,
    )
  },

  refundBooking(id: string) {
    return apiFetch<Booking>(`/bookings/${id}/refund`, {
      method: "POST",
    })
  },

  requestRefund(id: string) {
    return apiFetch<RefundRequestResponse>(`/bookings/${id}/refund-request`, {
      method: "POST",
    })
  },

  listRefundRequests(page = 1, limit = 50) {
    return apiFetchWithMeta<RefundRequestResponse[]>(`/organizer/refund-requests?page=${page}&limit=${limit}`)
  },

  approveRefundRequest(id: string, notes?: string) {
    return apiFetch<RefundRequestResponse>(`/organizer/refund-requests/${id}/approve`, {
      method: "POST",
      body: JSON.stringify({ admin_notes: notes }),
    })
  },

  rejectRefundRequest(id: string, notes?: string) {
    return apiFetch<RefundRequestResponse>(`/organizer/refund-requests/${id}/reject`, {
      method: "POST",
      body: JSON.stringify({ admin_notes: notes }),
    })
  },
}
