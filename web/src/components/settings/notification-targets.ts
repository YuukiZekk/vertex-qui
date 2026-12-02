/*
 * Copyright (c) 2025-2026, s0up and the autobrr contributors.
 * SPDX-License-Identifier: GPL-2.0-or-later
 */

import type { NotificationEventDefinition } from "@/types"

export type NotificationEventGroupId = "torrent" | "maintenance" | "crossSeed" | "automations" | "brush" | "other"

export interface NotificationEventGroup {
  id: NotificationEventGroupId
  events: NotificationEventDefinition[]
}

const GROUP_ORDER: readonly NotificationEventGroupId[] = ["torrent", "maintenance", "crossSeed", "automations", "brush", "other"]

const MAINTENANCE_EVENTS = new Set([
  "backup_succeeded",
  "backup_failed",
  "dir_scan_completed",
  "dir_scan_failed",
  "orphan_scan_completed",
  "orphan_scan_failed",
])

function groupOf(type: string): NotificationEventGroupId {
  if (type.startsWith("torrent_")) return "torrent"
  if (MAINTENANCE_EVENTS.has(type)) return "maintenance"
  if (type.startsWith("cross_seed_")) return "crossSeed"
  if (type.startsWith("automations_")) return "automations"
  if (type.startsWith("brush_")) return "brush"
  return "other"
}

export function groupNotificationEvents(definitions: readonly NotificationEventDefinition[]): NotificationEventGroup[] {
  const groups = new Map<NotificationEventGroupId, NotificationEventDefinition[]>()
  for (const event of definitions) {
    const id = groupOf(event.type)
    groups.set(id, [...groups.get(id) ?? [], event])
  }
  return GROUP_ORDER.flatMap((id) => {
    const events = groups.get(id)
    return events ? [{ id, events }] : []
  })
}

const REDACTED = "••••"

export function maskNotificationUrl(rawUrl: string): string {
  const trimmed = rawUrl.trim()
  if (!trimmed) return ""
  try {
    const parsed = new URL(trimmed)
    const scheme = parsed.protocol.replace(":", "")
    if (!scheme) return REDACTED
    if (scheme === "notifiarr" || scheme === "notifiarrapi") return `${scheme}://${REDACTED}`
    const telegram = parseTelegramUrl(trimmed)
    if (telegram) return `telegram://${REDACTED}@telegram?chats=${telegram.chats}`

    const hasUserInfo = parsed.username !== "" || parsed.password !== ""
    const path = parsed.pathname && parsed.pathname !== "/" ? `/${REDACTED}` : ""
    if (hasUserInfo) return `${scheme}://${REDACTED}@${parsed.host}${path}`
    if (parsed.host) return `${scheme}://${parsed.host}${path}`
    return `${scheme}://${REDACTED}`
  } catch {
    return REDACTED
  }
}

const DISCORD_HOSTS = ["discord.com", "discordapp.com"]

function convertDiscordWebhookUrl(rawUrl: string): string | null {
  let parsed: URL
  try {
    parsed = new URL(rawUrl)
  } catch {
    return null
  }

  const protocol = parsed.protocol.toLowerCase()
  if (protocol !== "https:" && protocol !== "http:") return null

  const host = parsed.hostname.toLowerCase()
  if (!DISCORD_HOSTS.some((domain) => host === domain || host.endsWith(`.${domain}`))) return null

  const parts = parsed.pathname.split("/").filter(Boolean)
  const [apiPrefix, webhookPrefix, webhookId, token] = parts
  if (parts.length < 4 || apiPrefix !== "api" || webhookPrefix !== "webhooks" || !webhookId || !token) return null

  const threadId = parsed.searchParams.get("thread_id")
  const suffix = threadId ? `?thread_id=${encodeURIComponent(threadId)}` : ""
  return `discord://${token}@${webhookId}${suffix}`
}

export function normalizeNotificationUrl(rawUrl: string): string {
  const trimmed = rawUrl.trim()
  if (!trimmed || trimmed.startsWith("discord://")) return rawUrl
  return convertDiscordWebhookUrl(trimmed) ?? rawUrl
}

export interface TelegramTarget {
  token: string
  chats: string
}

export const TELEGRAM_TOKEN = /^\d+:[\w-]+$/

export function telegramChats(chats: string): string[] {
  return chats.split(/[,，\s]+/).filter(Boolean)
}

export const TELEGRAM_CHAT = /^(-?\d+|@\w{4,})$/

export function telegramUrl({ token, chats }: TelegramTarget): string {
  const ids = telegramChats(chats).join(",")
  return `telegram://${token.trim()}@telegram?chats=${encodeURIComponent(ids).replaceAll("%2C", ",")}`
}

export function parseTelegramUrl(rawUrl: string): TelegramTarget | null {
  const match = /^telegram:\/\/([^@/?#]+)@telegram\/?\?chats=([^&#]*)$/i.exec(rawUrl.trim())
  if (!match) return null
  try {
    return { token: decodeURIComponent(match[1]), chats: decodeURIComponent(match[2]) }
  } catch {
    return null
  }
}
