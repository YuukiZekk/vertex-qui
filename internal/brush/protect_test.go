// Copyright (c) 2026, vertex-qui contributors.
// SPDX-License-Identifier: GPL-2.0-or-later

package brush

import (
	"testing"
	"time"

	qbt "github.com/autobrr/go-qbittorrent"
	"github.com/stretchr/testify/require"

	"github.com/autobrr/qui/internal/brush/store"
	"github.com/autobrr/qui/internal/models"
	"github.com/autobrr/qui/internal/testutil/testdb"
)

// A torrent within its site's protect hours, or from a site that never deletes, is
// not deleted, even below the floor; once older, or from a site without protection,
// it is.
func TestSiteProtectionKeepsYoungTorrents(t *testing.T) {
	ctx := t.Context()
	db := testdb.NewMigratedSQLite(t, t.Name())
	cipher, err := models.NewCredentialCipher(make([]byte, 32))
	require.NoError(t, err)
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	young := brushTorrent("young", 0, now.Add(-2*time.Hour))
	old := brushTorrent("old", 0, now.Add(-4*time.Hour))
	other := brushTorrent("other", 0, now.Add(-time.Hour))
	kept := brushTorrent("kept", 0, now.Add(-90*24*time.Hour))
	qb := &fakeQB{free: map[int]int64{1: 5 * gib}, listed: map[int][]qbt.Torrent{1: {young, old, other, kept}}}
	svc, err := New(ctx, db, cipher, qb)
	require.NoError(t, err)
	svc.now = func() time.Time { return now }
	require.NoError(t, svc.store.SetFloor(ctx, 1, 20*gib))
	require.NoError(t, svc.store.SetEnabled(ctx, true))

	hr, err := svc.store.CreateSite(ctx, store.Site{Name: "hr", BaseURL: "https://hr.example", ProtectHours: 3})
	require.NoError(t, err)
	site, err := svc.store.GetSite(ctx, hr)
	require.NoError(t, err)
	require.Equal(t, 3, site.ProtectHours)
	free, err := svc.store.CreateSite(ctx, store.Site{Name: "free", BaseURL: "https://free.example"})
	require.NoError(t, err)
	feed := func(siteID int64, name string) int64 {
		id, err := svc.store.CreateFeed(ctx, store.Feed{SiteID: siteID, Name: name, URL: "https://x.example/" + name, IntervalSeconds: 60,
			WindowSeconds: 300, InstanceIDs: []int{1}, Enabled: true})
		require.NoError(t, err)
		return id
	}
	forever, err := svc.store.CreateSite(ctx, store.Site{Name: "forever", BaseURL: "https://forever.example", ProtectHours: neverDelete})
	require.NoError(t, err)
	hrFeed, freeFeed, foreverFeed := feed(hr, "hr"), feed(free, "free"), feed(forever, "forever")
	for i, e := range []struct {
		hash string
		feed int64
	}{{"young", hrFeed}, {"old", hrFeed}, {"other", freeFeed}, {"kept", foreverFeed}} {
		id, _, err := svc.store.InsertEntry(ctx, store.Entry{FeedID: e.feed, GUID: e.hash, Title: e.hash, Status: store.StatusPending, FirstSeenAt: int64(i)})
		require.NoError(t, err)
		require.NoError(t, svc.store.Claim(ctx, id, e.hash, 4<<30, 1))
		require.NoError(t, svc.store.MarkAdded(ctx, id))
	}

	listed, _ := qb.Torrents(ctx, 1)
	svc.values.observe(1, now, listed)
	svc.reap(ctx)
	var deleted []string
	for _, d := range qb.deleted {
		deleted = append(deleted, d.hash)
	}
	require.ElementsMatch(t, []string{"old", "other"}, deleted)
}

func TestProtectionWithoutSitesProtectsNothing(t *testing.T) {
	var p protection
	require.False(t, p.protects(1, torrentValue{Hash: "a", AgeSeconds: 1}))
	require.Equal(t, 2400, maxProtectHours)
}
