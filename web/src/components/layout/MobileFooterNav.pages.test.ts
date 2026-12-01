/*
 * Copyright (c) 2026, vertex-qui contributors.
 * SPDX-License-Identifier: GPL-2.0-or-later
 */

import { readFileSync } from "node:fs"
import { resolve } from "node:path"
import { describe, expect, it } from "vitest"
import { BRUSH_NAV_ITEMS, NAV_ITEMS } from "./navigation"

// The phone menu is written by hand, so a page added to the sidebar can be missing there.
describe("phone menu", () => {
  const source = readFileSync(resolve("src/components/layout/MobileFooterNav.tsx"), "utf8")

  it.each(NAV_ITEMS.map(item => [item.href, item] as const))("links to %s", (href, item) => {
    const linked = BRUSH_NAV_ITEMS.includes(item) ? source.includes("BRUSH_NAV_ITEMS.map(") : source.includes(`to="${href}"`)
    expect(linked, `add ${href} to MobileFooterNav.tsx, the sidebar has it`).toBe(true)
  })
})
