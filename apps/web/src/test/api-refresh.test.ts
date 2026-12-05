import { afterEach, describe, expect, it, vi } from "vitest"

import { apiFetch } from "@/lib/api"
import { clearAccessToken, getAccessToken, setAccessToken } from "@/lib/auth-token"

describe("apiFetch 401 refresh and retry queue", () => {
  afterEach(() => {
    clearAccessToken()
    vi.restoreAllMocks()
  })

  it("refreshes access token once on concurrent 401s and replays queued requests", async () => {
    setAccessToken("expired-token")
    let refreshCalls = 0

    const fetchMock = vi.spyOn(globalThis, "fetch").mockImplementation(async (input, init) => {
      const url = typeof input === "string" ? input : input.toString()
      const auth =
        init?.headers instanceof Headers
          ? init.headers.get("Authorization")
          : undefined

      if (url.endsWith("/auth/refresh")) {
        refreshCalls++
        return new Response(
          JSON.stringify({ data: { access_token: "fresh-token" } }),
          { status: 200, headers: { "Content-Type": "application/json" } },
        )
      }

      if (auth === "Bearer expired-token") {
        return new Response(
          JSON.stringify({
            error: { code: "UNAUTHORIZED", message: "invalid or expired access token" },
          }),
          { status: 401, headers: { "Content-Type": "application/json" } },
        )
      }

      if (auth === "Bearer fresh-token") {
        return new Response(
          JSON.stringify({ data: { ok: url } }),
          { status: 200, headers: { "Content-Type": "application/json" } },
        )
      }

      return new Response(null, { status: 500 })
    })

    const [resA, resB] = await Promise.all([
      apiFetch<{ ok: string }>("/organizer/dashboard"),
      apiFetch<{ ok: string }>("/events/my"),
    ])

    expect(refreshCalls).toBe(1)
    expect(getAccessToken()).toBe("fresh-token")
    expect(resA.ok).toContain("/organizer/dashboard")
    expect(resB.ok).toContain("/events/my")
    expect(fetchMock).toHaveBeenCalledTimes(5)
  })
})
