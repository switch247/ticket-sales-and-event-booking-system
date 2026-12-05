import { apiFetch, apiFetchWithMeta } from "@/lib/api"

export type EventCategory = "concert" | "conference" | "workshop" | "sports" | "festival" | "other"
export type EventStatus = "draft" | "published" | "cancelled"

export type Event = {
  id: string
  organizer_id: string
  title: string
  slug: string
  description: string
  category: EventCategory
  venue: string
  city?: string
  country?: string
  location_url?: string
  start_at: string
  end_at: string
  timezone: string
  currency: string
  cover_image_url?: string
  is_featured?: boolean
  featured_until?: string
  is_trending?: boolean
  is_expired?: boolean
  min_age?: number
  tags?: string[]
  short_code?: string
  status: EventStatus
  published_at?: string
  cancelled_at?: string
  created_by: string
  created_at: string
  updated_at: string
}

export type EventListResponse = {
  items: Event[]
  total: number
  page: number
  limit: number
}

export type EventSortOption =
  | "date"
  | "newest"
  | "trending"
  | "popular"
  | "featured"
  | "availability"
  | "price_asc"
  | "price_desc"

export type EventFilterRequest = {
  search?: string
  category?: EventCategory
  from?: string
  to?: string
  min_price?: number
  max_price?: number
  age_limit?: number
  sort?: EventSortOption
  include_expired?: boolean
  page?: number
  limit?: number
}

export type CreateEventRequest = {
  title: string
  slug: string
  description: string
  category: EventCategory
  venue: string
  start_at: string
  end_at: string
  timezone?: string
  currency?: string
  cover_image?: string
}

export type UpdateEventRequest = {
  title?: string
  description?: string
  category?: EventCategory
  venue?: string
  start_at?: string
  end_at?: string
  timezone?: string
  cover_image?: string
}

export type TicketType = {
  id: string
  event_id: string
  name: string
  description?: string
  price_minor: number
  currency: string
  quantity_total: number
  quantity_sold: number
  remaining: number
  sale_start: string
  sale_end: string
  max_per_order: number
  status: "active" | "inactive"
  sort_order: number
  created_at: string
  updated_at: string
}

export type TicketTypeListResponse = {
  items: TicketType[]
  total: number
}

export type CreateTicketTypeRequest = {
  name: string
  description?: string
  price_minor: number
  currency?: string
  quantity_total: number
  sale_start: string
  sale_end: string
  max_per_order?: number
  sort_order?: number
}

export type UpdateTicketTypeRequest = {
  name?: string
  description?: string
  price_minor?: number
  currency?: string
  quantity_total?: number
  sale_start?: string
  sale_end?: string
  max_per_order?: number
  status?: "active" | "inactive"
  sort_order?: number
}

export type StaffUser = {
  id: string
  name: string
  email: string
  role: "pos" | "scanner"
  status: string
  organizer_id?: string
  must_change_password: boolean
  created_at: string
}

export type CreateStaffRequest = {
  name: string
  email: string
  password: string
  role: "pos" | "scanner"
  organizer_id?: string
}

export type EventAssignment = {
  id: string
  event_id: string
  user_id: string
  assignment_role: "pos" | "scanner"
  assigned_by: string
  created_at: string
}

export type AssignStaffRequest = {
  staff_user_id: string
}

function normalizeEventList(res: {
  data: Event[] | EventListResponse
  meta?: { page?: number; limit?: number; total?: number }
}): { data: Event[]; meta?: { page?: number; limit?: number; total?: number } } {
  if (Array.isArray(res.data)) {
    return { data: res.data, meta: res.meta }
  }
  const items = res.data?.items ?? []
  return {
    data: items,
    meta: {
      page: res.data?.page ?? res.meta?.page,
      limit: res.data?.limit ?? res.meta?.limit,
      total: res.data?.total ?? res.meta?.total ?? items.length,
    },
  }
}

export const catalogApi = {
  // Events
  async listPublished(filter: EventFilterRequest) {
    const params = new URLSearchParams()
    if (filter.search) params.set("search", filter.search)
    if (filter.category) params.set("category", filter.category)
    if (filter.from) params.set("from", filter.from)
    if (filter.to) params.set("to", filter.to)
    if (filter.min_price !== undefined) params.set("min_price", String(filter.min_price))
    if (filter.max_price !== undefined) params.set("max_price", String(filter.max_price))
    if (filter.age_limit !== undefined) params.set("age_limit", String(filter.age_limit))
    if (filter.sort) params.set("sort", filter.sort)
    if (filter.include_expired) params.set("include_expired", "true")
    if (filter.page) params.set("page", String(filter.page))
    if (filter.limit) params.set("limit", String(filter.limit))
    const res = await apiFetchWithMeta<Event[] | EventListResponse>(
      `/events?${params.toString()}`,
    )
    return normalizeEventList(res)
  },

  get(id: string) {
    return apiFetch<Event>(`/events/${id}`)
  },

  getBySlug(slug: string) {
    return apiFetch<Event>(`/events/slug/${slug}`)
  },

  create(input: CreateEventRequest) {
    return apiFetch<Event>("/events", {
      method: "POST",
      body: JSON.stringify(input),
    })
  },

  update(id: string, input: UpdateEventRequest) {
    return apiFetch<Event>(`/events/${id}`, {
      method: "PUT",
      body: JSON.stringify(input),
    })
  },

  publish(id: string) {
    return apiFetch<Event>(`/events/${id}/publish`, { method: "POST" })
  },

  cancel(id: string) {
    return apiFetch<Event>(`/events/${id}/cancel`, { method: "POST" })
  },

  deleteDraft(id: string) {
    return apiFetch<{ deleted: boolean }>(`/events/${id}`, { method: "DELETE" })
  },

  adminCancelEvent(id: string) {
    return apiFetch<Event>(`/admin/events/${id}/cancel`, { method: "POST" })
  },

  adminSetFeatured(id: string, isFeatured: boolean, durationHours = 168) {
    return apiFetch<Event>(`/admin/events/${id}/feature`, {
      method: "POST",
      body: JSON.stringify({
        is_featured: isFeatured,
        duration_hours: durationHours,
      }),
    })
  },

  async listByOrganizer(filter: EventFilterRequest = {}) {
    const params = new URLSearchParams()
    if (filter.search) params.set("search", filter.search)
    if (filter.category) params.set("category", filter.category)
    if (filter.from) params.set("from", filter.from)
    if (filter.to) params.set("to", filter.to)
    if (filter.min_price !== undefined) params.set("min_price", String(filter.min_price))
    if (filter.max_price !== undefined) params.set("max_price", String(filter.max_price))
    if (filter.age_limit !== undefined) params.set("age_limit", String(filter.age_limit))
    if (filter.sort) params.set("sort", filter.sort)
    if (filter.include_expired) params.set("include_expired", "true")
    if (filter.page) params.set("page", String(filter.page))
    if (filter.limit) params.set("limit", String(filter.limit))
    const res = await apiFetchWithMeta<Event[] | EventListResponse>(
      `/events/my?${params.toString()}`,
    )
    return normalizeEventList(res)
  },

  async listOrganizerEvents(organizerId: string) {
    const res = await apiFetchWithMeta<Event[] | EventListResponse>(
      `/admin/organizers/${organizerId}/events`,
    )
    return normalizeEventList(res)
  },

  // Ticket types
  async listByEvent(eventId: string) {
    const res = await apiFetch<TicketType[] | TicketTypeListResponse>(
      `/events/${eventId}/ticket-types`,
    )
    return Array.isArray(res) ? res : (res?.items ?? [])
  },

  createTicketType(eventId: string, input: CreateTicketTypeRequest) {
    return apiFetch<TicketType>(`/events/${eventId}/ticket-types`, {
      method: "POST",
      body: JSON.stringify(input),
    })
  },

  getTicketType(id: string) {
    return apiFetch<TicketType>(`/ticket-types/${id}`)
  },

  updateTicketType(id: string, input: UpdateTicketTypeRequest) {
    return apiFetch<TicketType>(`/ticket-types/${id}`, {
      method: "PUT",
      body: JSON.stringify(input),
    })
  },

  // Staff
  createStaff(input: CreateStaffRequest) {
    return apiFetch<StaffUser>("/staff", {
      method: "POST",
      body: JSON.stringify(input),
    })
  },

  listEventStaff(eventId: string) {
    return apiFetch<EventAssignment[]>(`/events/${eventId}/staff`)
  },

  assignStaffToEvent(eventId: string, input: AssignStaffRequest) {
    return apiFetch<EventAssignment>(`/events/${eventId}/staff`, {
      method: "POST",
      body: JSON.stringify(input),
    })
  },

  async listStaff() {
    return apiFetch<StaffUser[]>(`/staff`)
  },

  updateStaff(
    userId: string,
    input: { name?: string; status?: "active" | "suspended"; password?: string },
  ) {
    return apiFetch<StaffUser>(`/staff/${userId}`, {
      method: "PUT",
      body: JSON.stringify(input),
    })
  },

  unassignStaffFromEvent(eventId: string, staffUserId: string) {
    return apiFetch<void>(`/events/${eventId}/staff/${staffUserId}`, {
      method: "DELETE",
    })
  },

  async listStaffEvents(staffUserId: string) {
    const res = await apiFetch<string[]>(`/staff/${staffUserId}/events`)
    return res ?? []
  },

  async listMyStaffEvents() {
    const res = await apiFetch<string[]>(`/staff/me/events`)
    return res ?? []
  },

  async listMyStaffEventDetails() {
    return apiFetch<Event[]>(`/staff/me/events/details`)
  },
}
