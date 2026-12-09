/*
 * Copyright (c) 2026, vertex-qui contributors.
 * SPDX-License-Identifier: GPL-2.0-or-later
 */

export interface BrushInstanceStatus {
  id: number
  name: string
  active: boolean
  torrents: number
  freeSpace: number
  left: number
  reserved: number
  committed: number
  floorBytes: number | null
  // Bytes per second; 0 when not set.
  uploadCapacity: number
  // Average upload over the last minute in bytes per second, null until measured.
  uploadRate: number | null
  error?: string
  // Where the instance runs, as a lower-case ISO code for its flag; empty when not set.
  countryCode: string
  // The groups the instance is in.
  groupIds: number[]
}

// A named set of instances; an instance may be in any number of them.
export interface BrushGroup {
  id: number
  name: string
  // 0 reads the group's instances at the default interval.
  readIntervalSeconds: number
  instanceIds: number[]
}

export interface BrushStatus {
  enabled: boolean
  instances: BrushInstanceStatus[]
  // Since midnight in the server's time zone.
  today: { added: number, deleted: number, missedSpace: number, missedWindow: number }
}

export interface BrushSite {
  id: number
  name: string
  baseUrl: string
  hasCookie: boolean
  // Per-torrent upload limit in bytes per second, 0 for none.
  torrentUploadLimit: number
  // Per-torrent download limit in bytes per second, 0 for none.
  torrentDownloadLimit: number
  // Hours after it is added that a torrent of the site is never deleted: 0 for none, -1 to never delete it.
  protectHours: number
  // How brush reads the site's torrents, from its address: a site rule, "nexusphp" or "m-team".
  rule: string
  feeds: number
  // Today's totals over every instance, written once a minute; the rest is live.
  todayUploaded: number
  todayDownloaded: number
  uploadSpeed: number
  downloadSpeed: number
  torrents: number
  sizeBytes: number
  // Tracker hosts its torrents announce to, most used first; qui keeps icons by tracker host.
  trackerHosts: string[]
}

export interface BrushSiteTest {
  ok: boolean
  rule: string
  error?: string
}

export interface BrushSiteInput {
  name: string
  baseUrl: string
  // Empty keeps the stored cookie on update.
  cookie: string
  torrentUploadLimit: number
  // Per-torrent download limit in bytes per second, 0 for none.
  torrentDownloadLimit: number
  protectHours: number
}

export interface BrushFeed {
  id: number
  siteId: number
  name: string
  intervalSeconds: number
  minSizeBytes: number
  maxSizeBytes: number
  freeOnly: boolean
  skipHr: boolean
  windowSeconds: number
  // Count age from when the feed first listed the torrent, for revival feeds of old torrents.
  ageFromFirstSeen: boolean
  // qBittorrent category the feed's torrents are added with; empty for none.
  category: string
  // Where qBittorrent saves the feed's torrents; empty for its default path.
  savePath: string
  // When not zero, a torrent of this feed that has uploaded less than
  // earlyMinRatio of its size by this age is deleted. Zero turns it off.
  earlyCheckSeconds: number
  earlyMinRatio: number
  // Brush puts each torrent on the least busy of these. Empty, only on feeds saved
  // before instances could be picked one by one, means every instance with a floor.
  instanceIds: number[]
  // Brush also places on the instances these groups have at the time.
  groupIds: number[]
  enabled: boolean
  // "HH:MM" in the server's time zone; the feed is read from activeFrom up to
  // activeTo, past midnight when activeTo is not later. Both empty means all day.
  activeFrom: string
  activeTo: string
  // The feed is on but not read now, being outside its hours.
  outsideHours: boolean
  lastFetchAt: number
  lastError: string
}

export interface BrushFeedInput extends Omit<BrushFeed, "id" | "lastFetchAt" | "lastError" | "outsideHours"> {
  // Empty keeps the stored URL on update; the URL carries the passkey and is never returned.
  url: string
}

export interface BrushEntry {
  id: number
  feedId: number
  feedName: string
  title: string
  sizeBytes: number
  link: string
  publishedAt: number
  firstSeenAt: number
  status: string
  reason: string
  infoHash: string
  instanceId: number
  decidedAt: number
  placement?: BrushPlacement
}

// How each candidate instance scored for one torrent; chosen is 0 when none could take it.
export interface BrushPlacement {
  chosen: number
  candidates: BrushPlacementCandidate[]
}

export interface BrushPlacementCandidate {
  instanceId: number
  name: string
  reason?: string
  detail?: string
  committed: number
  floor: number
  upload: number
  uploadKnown: boolean
  fresh: number
  capacity: number
  spaceCost: number
  uploadCost: number
  cost: number
}

export interface BrushTransferInstance {
  id: number
  name: string
  uploaded: number
  downloaded: number
  // Current speeds in bytes per second; null when the instance cannot be read now.
  uploadSpeed: number | null
  downloadSpeed: number | null
}

// One torrent brush deleted to make room, with the numbers it decided on.
export interface BrushDeletion {
  id: number
  instanceId: number
  infoHash: string
  name: string
  sizeBytes: number
  reason: "need_space" | "emergency" | "make_room" | "early"
  deletedAt: number
  ageSeconds: number
  // Null when the torrent's value was still unknown, which only an emergency deletes.
  predicted: number | null
  density: number | null
  replacement: number | null
  committed: number
  need: number
  floorBytes: number
  uploaded: number
  ratio: number
  // Another torrent, like a cross-seed, shared its files, so they were kept.
  filesKept: boolean
}

export interface BrushTransferToday {
  day: string
  // Seconds since midnight in the server's time zone, for today's averages.
  elapsedSeconds: number
  instances: BrushTransferInstance[]
}

export interface BrushTestItem {
  title: string
  sizeBytes: number
  publishedAt: number
  ageSeconds: number
  inWindow: boolean
  sizeOk: boolean
  free: boolean | null
  hr: boolean | null
  // The site rule that read the details page, like "nexusphp" or "m-team".
  rule?: string
  error?: string
}

// How fast brush got torrents in; delays are in seconds, null without samples.
export interface BrushPerfStats {
  added: number
  failed: number
  pending: number
  discoveryP50: number | null
  discoveryP95: number | null
  processingP50: number | null
  processingP95: number | null
  entryP95: number | null
  fastStart: number
  fastStartJudged: number
}

export interface BrushPerfGroup {
  key: "site" | "instance"
  id: number
  name: string
  stats: BrushPerfStats
  buckets: Array<{ start: number, added: number, entryP95: number | null }>
  // Buckets whose entry P95 was over slowSeconds.
  slow: number
}

export interface BrushPerformance {
  since: number
  bucketSeconds: number
  slowSeconds: number
  overall: BrushPerfStats
  groups: BrushPerfGroup[]
}

// One torrent behind a group of the performance overview; times are unix seconds, 0 when unknown.
export interface BrushPerfDetail {
  id: number
  title: string
  sizeBytes: number
  feedName: string
  reason: string
  feedId: number
  siteId: number
  instanceId: number
  status: string
  publishedAt: number
  firstSeenAt: number
  inspectedAt: number
  fetchedAt: number
  addedAt: number
  firstUploadAt: number
}

// A connection moving data now, from the latest read of the busiest torrents' peers.
export interface BrushFlowPeer {
  instanceId: number
  hash: string
  torrent: string
  // 0 when the torrent belongs to no known site.
  siteId: number
  ip: string
  port: number
  client: string
  // Lower-case ISO code, empty when qBittorrent named no country.
  country: string
  uploadSpeed: number
  downloadSpeed: number
  progress: number
}

export interface BrushFlowInstance {
  id: number
  name: string
  country: string
  // The groups the instance is in.
  groups: number[]
  // The whole instance's speeds, in bytes per second.
  uploadSpeed: number
  downloadSpeed: number
  connections: number
}

export interface BrushFlows {
  // Unix seconds of the read; 0 before the first one.
  sampledAt: number
  instances: BrushFlowInstance[]
  peers: BrushFlowPeer[]
  // What each instance moved with each country's peers for each site today, in bytes.
  today: BrushFlowCountry[]
}

export interface BrushFlowCountry {
  instanceId: number
  // 0 for torrents of no known site.
  siteId: number
  // Lower-case ISO code, empty when qBittorrent named no country.
  country: string
  uploaded: number
  downloaded: number
}

export type BrushSiteTransferRange = "today" | "yesterday" | "week"

// What every site moved over a range of local days on the server, most uploaded first.
export interface BrushSiteTransfer {
  // The days summed, both included, as YYYY-MM-DD.
  first: string
  last: string
  // How long the range has run so far, for average speeds.
  seconds: number
  sites: Array<{ siteId: number, name: string, uploaded: number, downloaded: number }>
}

// When the daily upload report is sent and what it lists.
export interface BrushReportInput {
  enabled: boolean
  // HH:MM in the server's time zone.
  time: string
  previous: boolean
  counts: boolean
  instances: boolean
  sites: boolean
}

export interface BrushReport extends BrushReportInput {
  // Whether any notification target receives it.
  receiving: boolean
}
