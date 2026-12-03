import { appConfig } from "@/config/app"

export async function apiFetch<T>(
  path: string,
  init: RequestInit = {},
): Promise<T> {
  const response = await fetch(`${appConfig.apiBaseUrl}${path}`, {
    ...init,
    credentials: "include",
    headers: {
      "Content-Type": "application/json",
      ...init.headers,
    },
  })

  if (!response.ok) {
    const body = (await response.json().catch(() => null)) as {
      error?: { message?: string }
    } | null
    throw new Error(
      body?.error?.message ?? `Request failed with status ${response.status}`,
    )
  }

  if (response.status === 204) return undefined as T
  return (await response.json()) as T
}

/** Health endpoints live outside the /api/v1 prefix. */
export async function fetchHealth(): Promise<{ status: string }> {
  const response = await fetch("/healthz")
  if (!response.ok) throw new Error("API is not reachable")
  return (await response.json()) as { status: string }
}
