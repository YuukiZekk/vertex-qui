/*
 * Copyright (c) 2026, s0up and the autobrr contributors.
 * SPDX-License-Identifier: GPL-2.0-or-later
 */

import { describe, expect, it } from "vitest"

import {
  groupNotificationEvents,
  normalizeNotificationUrl,
  parseTelegramUrl,
  TELEGRAM_TOKEN,
  telegramUrl
} from "@/components/settings/notification-targets"

describe("normalizeNotificationUrl", () => {
  it.each([
    ["https://discord.com/api/webhooks/123/token", "discord://token@123"],
    ["https://canary.discord.com/api/webhooks/123/token?thread_id=9", "discord://token@123?thread_id=9"],
    ["https://discordapp.com/api/webhooks/123/token", "discord://token@123"],
    ["https://notdiscord.com/api/webhooks/123/token", "https://notdiscord.com/api/webhooks/123/token"],
    ["https://hooks.notdiscordapp.com/api/webhooks/123/token", "https://hooks.notdiscordapp.com/api/webhooks/123/token"],
  ])("turns %s into %s", (input, expected) => {
    expect(normalizeNotificationUrl(input)).toBe(expected)
  })
})

describe("Telegram targets", () => {
  it("writes the bot token and chats as a Shoutrrr address and reads it back", () => {
    const url = telegramUrl({ token: " 123456:AA-bb_c ", chats: "-1001, @news，42" })
    expect(url).toBe("telegram://123456:AA-bb_c@telegram?chats=-1001,%40news,42")
    expect(parseTelegramUrl(url)).toEqual({ token: "123456:AA-bb_c", chats: "-1001,@news,42" })
  })

  it("leaves other addresses to the URL field", () => {
    expect(parseTelegramUrl("telegram://123:abc@telegram?chats=1&parsemode=HTML")).toBeNull()
    expect(parseTelegramUrl("discord://token@id")).toBeNull()
  })

  it("checks the token's shape", () => {
    expect(TELEGRAM_TOKEN.test("123456:AA-bb_c")).toBe(true)
    expect(TELEGRAM_TOKEN.test("AA-bb_c")).toBe(false)
  })
})

describe("groupNotificationEvents", () => {
  it("puts the brush events in their own group", () => {
    const groups = groupNotificationEvents([
      { type: "brush_alert", label: "", description: "" },
      { type: "brush_daily_report", label: "", description: "" },
      { type: "system_notice", label: "", description: "" },
    ])
    expect(groups.map((g) => [g.id, g.events.length])).toEqual([["brush", 2], ["other", 1]])
  })
})
