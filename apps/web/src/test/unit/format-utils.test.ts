import { describe, expect, it } from "vitest"

import { formatCount, formatCurrency } from "@/lib/format"

describe("format utilities", () => {
  it("formats minor units into ETB and USD currency strings", () => {
    expect(formatCurrency(150000, "ETB")).toContain("1,500")
    expect(formatCurrency(2500, "USD")).toContain("25.00")
  })

  it("formats integer counts cleanly", () => {
    expect(formatCount(12345)).toBe(12345)
    expect(formatCount(null)).toBe(0)
  })
})
