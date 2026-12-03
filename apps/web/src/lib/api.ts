import { appConfig } from "@/config/app"
import { getAccessToken } from "@/lib/auth-token"

export class ApiError extends Error {
  readonly status: number
  readonly code?: string

  constructor(message: string, status: number, code?: string) {
    super(message)
    this.name = "ApiError"
    this.status = status
    this.code = code
  }
}

type ApiEnvelope<T> = {
  data?: T
  meta?: { total: number; page?: number; limit?: number }
  error?: { code?: string; message?: string }
}

export type ApiResult<T> = {
  data: T
  meta?: { total: number; page?: number; limit?: number }
}

async function request<T>(
  path: string,
  init: RequestInit = {},
): Promise<ApiResult<T>> {
  const headers = new Headers(init.headers)
  const token = getAccessToken()
  if (token) headers.set("Authorization", `Bearer ${token}`)
  if (!headers.has("Accept")) headers.set("Accept", "application/json")
  if (init.body && !(init.body instanceof FormData) && !headers.has("Content-Type")) {
    headers.set("Content-Type", "application/json")
  }

  const response = await fetch(`${appConfig.apiBaseUrl}${path}`, {
    ...init,
    credentials: "include",
    headers,
  })

  if (!response.ok) {
    const body = (await response.json().catch(() => null)) as ApiEnvelope<never> | null
    throw new ApiError(
      body?.error?.message ?? `Request failed with status ${response.status}`,
      response.status,
      body?.error?.code,
    )
  }

  if (response.status === 204) return { data: undefined as T }

  const body = (await response.json()) as ApiEnvelope<T> | T
  if (body && typeof body === "object" && "data" in body) {
    const envelope = body as ApiEnvelope<T>
    return { data: envelope.data as T, meta: envelope.meta }
  }
  return { data: body as T }
}

export async function apiFetch<T>(
  path: string,
  init: RequestInit = {},
): Promise<T> {
  const result = await request<T>(path, init)
  return result.data
}

export async function apiFetchWithMeta<T>(
  path: string,
  init: RequestInit = {},
): Promise<ApiResult<T>> {
  return request<T>(path, init)
}

/** Health endpoints live outside the /api/v1 prefix. */
export async function fetchHealth(): Promise<{ status: string }> {
  const response = await fetch("/healthz")
  if (!response.ok) throw new Error("API is not reachable")
  return (await response.json()) as { status: string }
}
