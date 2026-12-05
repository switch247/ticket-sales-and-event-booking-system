import "@testing-library/jest-dom/vitest"
import "@/i18n"

import { cleanup } from "@testing-library/react"
import { afterEach, beforeAll, beforeEach, vi } from "vitest"

import { clearAccessToken } from "@/lib/auth-token"

beforeAll(() => {
  if (typeof globalThis.ResizeObserver === "undefined") {
    globalThis.ResizeObserver = class ResizeObserver {
      observe() {}
      unobserve() {}
      disconnect() {}
    }
  }
})

beforeEach(() => {
  clearAccessToken()
  localStorage.clear()
  sessionStorage.clear()
})

afterEach(() => {
  cleanup()
  clearAccessToken()
  vi.restoreAllMocks()
})
