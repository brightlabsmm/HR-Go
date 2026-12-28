import { describe, expect, it } from "vitest"

import enCommon from "@/locales/en/common.json"
import myCommon from "@/locales/my/common.json"
import thCommon from "@/locales/th/common.json"
import zhCommon from "@/locales/zh/common.json"
import { KNOWN_STATUSES, resolveStatusBadge } from "@/util/status-badge"

describe("resolveStatusBadge", () => {
  it.each([
    ["APPROVED", "approved", "success"],
    ["REJECTED", "rejected", "danger"],
    ["CANCELLED", "cancelled", "neutral"],
    ["COMPLETED", "completed", "success"],
    ["PROBATION", "probation", "info"],
    ["TERMINATED", "terminated", "neutral"],
    ["PENDING", "pending", "warning"],
    ["active", "active", "success"],
    ["INACTIVE", "inactive", "neutral"],
  ])("resolves %s", (status, known, tone) => {
    expect(resolveStatusBadge(status)).toMatchObject({ known, tone })
  })

  it("shows an unknown status under its own name, never as inactive", () => {
    expect(resolveStatusBadge("ON_LEAVE")).toEqual({
      known: null,
      tone: "neutral",
      fallbackLabel: "On leave",
    })
  })

  it("handles a missing status", () => {
    expect(resolveStatusBadge(undefined).fallbackLabel).toBe("—")
  })

  it("has a label in every locale for each known status", () => {
    for (const common of [enCommon, myCommon, thCommon, zhCommon]) {
      const labels: Record<string, string> = common.status
      for (const status of KNOWN_STATUSES) {
        expect(labels[status]).toBeTruthy()
      }
    }
  })
})
