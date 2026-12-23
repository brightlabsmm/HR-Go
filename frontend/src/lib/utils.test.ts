import { readFileSync } from "node:fs"
import { describe, expect, it } from "vitest"

import { cn } from "@/lib/utils"

describe("cn", () => {
  it("keeps a font-size token next to a text color, in either order", () => {
    expect(cn("text-small-1", "text-primary-foreground")).toBe(
      "text-small-1 text-primary-foreground"
    )
    expect(cn("text-primary-foreground", "text-small-1")).toBe(
      "text-primary-foreground text-small-1"
    )
  })

  it("lets the last font size win", () => {
    expect(cn("text-small-1", "text-lg")).toBe("text-lg")
    expect(cn("text-sm", "text-body-2")).toBe("text-body-2")
  })

  it("knows every font-size token declared in globals.css", () => {
    const css = readFileSync("src/styles/globals.css", "utf8")
    const tokens = new Set(
      [...css.matchAll(/--text-([a-z]+-\d)(?=:)/g)].map((match) => match[1])
    )

    expect(tokens.size).toBeGreaterThan(0)
    for (const token of tokens) {
      expect(cn(`text-${token}`, "text-foreground")).toBe(
        `text-${token} text-foreground`
      )
    }
  })
})
