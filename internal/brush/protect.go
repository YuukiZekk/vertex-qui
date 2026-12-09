// Copyright (c) 2026, vertex-qui contributors.
// SPDX-License-Identifier: GPL-2.0-or-later

package brush

import (
	"context"
	"math"
	"strings"
	"time"

	"github.com/autobrr/qui/internal/brush/store"
)

// maxProtectHours is the longest protection a site can set: 100 days.
const maxProtectHours = 100 * 24

// neverDelete as a site's protect hours keeps its torrents from deletion for good.
const neverDelete = -1

// protection says how long after it is added each feed's torrents are kept: the
// protect hours of the feed's site. Feeds whose site protects nothing are left out.
type protection struct {
	added  map[store.AddedTorrent]int64
	byFeed map[int64]int64
}

// loadProtection reads the sites' protect hours and which feed added each torrent.
// It returns false when they cannot be read, and then nothing may be deleted, since
// a protected torrent could not be told apart.
func (s *Service) loadProtection(ctx context.Context, now time.Time, feeds []store.Feed) (protection, bool) {
	sites, err := s.store.ListSites(ctx)
	if err != nil {
		s.log.Error().Err(err).Msg("read brush sites' protection")
		return protection{}, false
	}
	keep := make(map[int64]int64, len(sites))
	for _, st := range sites {
		switch {
		case st.ProtectHours == neverDelete:
			keep[st.ID] = math.MaxInt64
		case st.ProtectHours > 0:
			keep[st.ID] = int64(st.ProtectHours) * int64(time.Hour/time.Second)
		}
	}
	p := protection{byFeed: make(map[int64]int64)}
	var longest int64
	for _, f := range feeds {
		if k, ok := keep[f.SiteID]; ok {
			p.byFeed[f.ID] = k
			longest = max(longest, k)
		}
	}
	if len(p.byFeed) == 0 {
		return p, true
	}
	// Brush keeps which feed added a torrent for good, so the lookup reaches as far
	// back as the longest protection, and to the start for a site that never deletes.
	since := time.Unix(0, 0)
	if longest != math.MaxInt64 {
		since = now.Add(-time.Duration(longest) * time.Second)
	}
	if p.added, err = s.store.AddedFeeds(ctx, since); err != nil {
		s.log.Error().Err(err).Msg("read brush torrents' feeds for protection")
		return protection{}, false
	}
	return p, true
}

// protects reports whether the torrent is still within its site's protection.
func (p protection) protects(instanceID int, tv torrentValue) bool {
	if len(p.byFeed) == 0 {
		return false
	}
	feedID, ok := p.added[store.AddedTorrent{InstanceID: instanceID, Hash: strings.ToLower(tv.Hash)}]
	if !ok {
		return false
	}
	keep, ok := p.byFeed[feedID]
	return ok && tv.AgeSeconds < keep
}
