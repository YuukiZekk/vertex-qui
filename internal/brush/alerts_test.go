// Copyright (c) 2026, vertex-qui contributors.
// SPDX-License-Identifier: GPL-2.0-or-later

package brush

import (
	"context"
	"testing"
	"time"

	qbt "github.com/autobrr/go-qbittorrent"
	"github.com/stretchr/testify/require"

	"github.com/autobrr/qui/internal/brush/store"
	"github.com/autobrr/qui/internal/models"
	"github.com/autobrr/qui/internal/testutil/testdb"
)

type fakeNotifier struct {
	titles  []string
	wants   bool
	reports []string
}

func (f *fakeNotifier) WantsReport(context.Context) bool { return f.wants }

func (f *fakeNotifier) Report(_ context.Context, title, message string) {
	f.reports = append(f.reports, title+"\n"+message)
}

func (f *fakeNotifier) Alert(_ context.Context, _ int, title, _ string) {
	f.titles = append(f.titles, title)
}

// One problem is sent once per alertEvery while it lasts; another is sent at once.
func TestAlertThrottles(t *testing.T) {
	now := time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)
	svc := &Service{alerts: &alerter{sent: make(map[string]time.Time)}, now: func() time.Time { return now }}
	n := &fakeNotifier{}
	svc.SetNotifier(n)
	ctx := t.Context()

	svc.alert(ctx, "feed:1", 0, "a", "")
	svc.alert(ctx, "feed:1", 0, "a", "")
	svc.alert(ctx, "feed:2", 0, "b", "")
	now = now.Add(alertEvery)
	svc.alert(ctx, "feed:1", 0, "a", "")
	require.Equal(t, []string{"a", "b", "a"}, n.titles)
}

// Instances no enabled feed sends to and holding no brush torrents, filled by other
// tools, raise no brush alerts.
func TestBrushedInstances(t *testing.T) {
	configs := map[int]store.InstanceConfig{1: {}, 2: {}, 3: {}, 4: {}}
	feeds := []store.Feed{{Enabled: true, InstanceIDs: []int{1}}, {Enabled: false, InstanceIDs: []int{2}}}
	got := brushedInstances(feeds, configs, []torrentValue{{InstanceID: 3}})
	require.Equal(t, map[int]bool{1: true, 3: true}, got)
	got = brushedInstances([]store.Feed{{Enabled: true}}, configs, nil)
	require.Equal(t, map[int]bool{1: true, 2: true, 3: true, 4: true}, got)
}

func TestNoEmergencyAlertWhereBrushIsNotUsed(t *testing.T) {
	ctx := t.Context()
	db := testdb.NewMigratedSQLite(t, t.Name())
	cipher, err := models.NewCredentialCipher(make([]byte, 32))
	require.NoError(t, err)
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	qb := &fakeQB{free: map[int]int64{1: 5 * gib, 2: 5 * gib}, listed: map[int][]qbt.Torrent{1: {}, 2: {}}}
	svc, err := New(ctx, db, cipher, qb)
	require.NoError(t, err)
	svc.now = func() time.Time { return now }
	n := &fakeNotifier{}
	svc.SetNotifier(n)
	require.NoError(t, svc.store.SetFloor(ctx, 1, 20*gib))
	require.NoError(t, svc.store.SetFloor(ctx, 2, 20*gib))
	require.NoError(t, svc.store.SetEnabled(ctx, true))
	siteID, err := svc.store.CreateSite(ctx, store.Site{Name: "pt", BaseURL: "https://pt.example"})
	require.NoError(t, err)
	_, err = svc.store.CreateFeed(ctx, store.Feed{SiteID: siteID, Name: "a", URL: "https://pt.example/a", IntervalSeconds: 60,
		WindowSeconds: 300, InstanceIDs: []int{1}, Enabled: true})
	require.NoError(t, err)
	svc.values.observe(1, now, nil)
	svc.values.observe(2, now, nil)
	svc.reap(ctx)
	require.Equal(t, []string{"低于安全底线"}, n.titles)
}
