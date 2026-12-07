// Copyright (c) 2026, vertex-qui contributors.
// SPDX-License-Identifier: GPL-2.0-or-later

package brush

import (
	"context"
	"strings"
	"time"

	"github.com/autobrr/qui/internal/brush/store"
)

// maxProtectHours keeps a site's protection within feedMemory, the reach of the
// record of which feed added a torrent, so a protected torrent's site stays known.
const maxProtectHours = int(feedMemory / time.Hour)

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
	hours := make(map[int64]int, len(sites))
	for _, st := range sites {
		if st.ProtectHours > 0 {
			hours[st.ID] = st.ProtectHours
		}
	}
	p := protection{byFeed: make(map[int64]int64)}
	for _, f := range feeds {
		if h, ok := hours[f.SiteID]; ok {
			p.byFeed[f.ID] = int64(h) * int64(time.Hour/time.Second)
		}
	}
	if len(p.byFeed) == 0 {
		return p, true
	}
	if p.added, err = s.store.AddedFeeds(ctx, now.Add(-feedMemory)); err != nil {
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
