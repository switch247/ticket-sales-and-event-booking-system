import { apiFetch, apiFetchWithMeta } from "@/lib/api"

export type Role = "admin" | "organizer" | "attendee" | "pos" | "scanner"
export type UserStatus = "active" | "suspended" | "pending"
export type OrganizerApprovalStatus =
  | "pending"
  | "approved"
  | "rejected"
  | "suspended"

export type User = {
  id: string
  name: string
  email: string
  phone?: string
  role: Role
  status: UserStatus
  organizer_id?: string
  must_change_password: boolean
  created_at: string
}

export type OrganizerProfile = {
  id: string
  user_id: string
  business_name: string
  business_phone?: string
  tax_id?: string
  description?: string
  verification_doc_url?: string
  approval_status: OrganizerApprovalStatus
  rejection_reason?: string
  approved_by?: string
  approved_at?: string
  created_at: string
}

export type AuthResponse = {
  user: User
  access_token: string
  expires_in: number
}

export type LoginInput = {
  email: string
  password: string
}

export type RegisterInput = {
  name: string
  email: string
  password: string
  role: "attendee" | "organizer"
  business_name?: string
  business_phone?: string
  tax_id?: string
  description?: string
  verification_doc_url?: string
}

export const authApi = {
  login(input: LoginInput) {
    return apiFetch<AuthResponse>("/auth/login", {
      method: "POST",
      body: JSON.stringify(input),
    })
  },

  register(input: RegisterInput) {
    return apiFetch<AuthResponse>("/auth/signup", {
      method: "POST",
      body: JSON.stringify(input),
    })
  },

  refresh() {
    return apiFetch<AuthResponse>("/auth/refresh", { method: "POST" })
  },

  logout() {
    return apiFetch<void>("/auth/logout", { method: "POST" })
  },

  me() {
    return apiFetch<User>("/auth/me")
  },

  updateMe(input: {
    name?: string
    email?: string
    phone?: string
    preferred_locale?: "en" | "am"
  }) {
    return apiFetch<User>("/auth/me", {
      method: "PUT",
      body: JSON.stringify(input),
    })
  },

  changePassword(input: { current_password: string; new_password: string }) {
    return apiFetch<{ message: string }>("/auth/password", {
      method: "PUT",
      body: JSON.stringify(input),
    })
  },

  deleteAccount() {
    return apiFetch<void>("/auth/me", { method: "DELETE" })
  },

  organizerMe() {
    return apiFetch<OrganizerProfile>("/organizers/me")
  },

  updateOrganizerMe(input: {
    business_name: string
    business_phone?: string
    tax_id?: string
    description?: string
  }) {
    return apiFetch<OrganizerProfile>("/organizers/me", {
      method: "PUT",
      body: JSON.stringify(input),
    })
  },

  listOrganizers(
    status: OrganizerApprovalStatus | "all" = "all",
    page = 1,
    limit = 12,
  ) {
    const params = new URLSearchParams({
      status,
      page: String(page),
      limit: String(limit),
    })
    return apiFetchWithMeta<OrganizerProfile[]>(
      `/admin/organizers?${params.toString()}`,
    )
  },

  getOrganizer(id: string) {
    return apiFetch<OrganizerProfile>(`/admin/organizers/${id}`)
  },

  approveOrganizer(id: string) {
    return apiFetch<OrganizerProfile>(`/admin/organizers/${id}/approve`, {
      method: "POST",
    })
  },

  rejectOrganizer(id: string, reason: string) {
    return apiFetch<OrganizerProfile>(`/admin/organizers/${id}/reject`, {
      method: "POST",
      body: JSON.stringify({ reason }),
    })
  },
}
