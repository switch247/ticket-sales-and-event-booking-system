import { appConfig } from "@/config/app"
import {
  clearAccessToken,
  getAccessToken,
  setAccessToken,
} from "@/lib/auth-token"

export const AUTH_EXPIRED_EVENT = "ticketflow:auth-expired"

const AUTH_NO_REFRESH_PATHS = [
  "/auth/login",
  "/auth/signup",
  "/auth/refresh",
  "/auth/logout",
  "/auth/forgot-password",
  "/auth/reset-password",
]

let refreshPromise: Promise<string | null> | null = null

function shouldAttemptRefresh(path: string): boolean {
  return !AUTH_NO_REFRESH_PATHS.some((prefix) => path.startsWith(prefix))
}

async function refreshAccessToken(): Promise<string | null> {
  if (refreshPromise) return refreshPromise

  refreshPromise = (async () => {
    try {
      const response = await fetch(`${appConfig.apiBaseUrl}/auth/refresh`, {
        method: "POST",
        credentials: "include",
        headers: { Accept: "application/json" },
      })
      if (!response.ok) return null
      const body = (await response.json()) as ApiEnvelope<{
        access_token?: string
      }> & { access_token?: string }
      const nextToken =
        body?.data?.access_token ?? body?.access_token ?? null
      if (!nextToken) return null
      setAccessToken(nextToken)
      return nextToken
    } catch {
      return null
    } finally {
      refreshPromise = null
    }
  })()

  return refreshPromise
}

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
  hasRetried = false,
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

  if (response.status === 401 && !hasRetried && shouldAttemptRefresh(path)) {
    const newToken = await refreshAccessToken()
    if (newToken) {
      return request<T>(path, init, true)
    }
    clearAccessToken()
    if (typeof window !== "undefined") {
      window.dispatchEvent(new CustomEvent(AUTH_EXPIRED_EVENT))
    }
  }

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
