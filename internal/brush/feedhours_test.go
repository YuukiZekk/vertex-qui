// Copyright (c) 2026, vertex-qui contributors.
// SPDX-License-Identifier: GPL-2.0-or-later

package brush

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"

	"github.com/autobrr/qui/internal/brush/store"
	"github.com/autobrr/qui/internal/models"
	"github.com/autobrr/qui/internal/testutil/testdb"
)

func TestFeedRunning(t *testing.T) {
	at := func(hour, minute int) time.Time { return time.Date(2026, 12, 2, hour, minute, 0, 0, time.Local) }
	day := store.Feed{Enabled: true, ActiveFrom: "06:00", ActiveTo: "00:00"}
	night := store.Feed{Enabled: true, ActiveFrom: "22:00", ActiveTo: "06:00"}
	morning := store.Feed{Enabled: true, ActiveFrom: "08:00", ActiveTo: "12:30"}
	for _, c := range []struct {
		feed store.Feed
		at   time.Time
		want bool
	}{
		{store.Feed{Enabled: true}, at(3, 0), true},
		{store.Feed{}, at(12, 0), false},
		{day, at(5, 59), false},
		{day, at(6, 0), true},
		{day, at(23, 59), true},
		{day, at(0, 0), false},
		{night, at(23, 0), true},
		{night, at(5, 59), true},
		{night, at(6, 0), false},
		{night, at(12, 0), false},
		{morning, at(7, 59), false},
		{morning, at(12, 29), true},
		{morning, at(12, 30), false},
	} {
		require.Equal(t, c.want, c.feed.Running(c.at), "%s-%s at %s", c.feed.ActiveFrom, c.feed.ActiveTo, c.at.Format("15:04"))
	}
}

// The hours are saved, refused when they make no sense, shown as outside the hours,
// and a feed outside them is not read.
func TestFeedHours(t *testing.T) {
	ctx := t.Context()
	db := testdb.NewMigratedSQLite(t, t.Name())
	cipher, err := models.NewCredentialCipher(make([]byte, 32))
	require.NoError(t, err)
	svc, err := New(ctx, db, cipher, &fakeQB{free: map[int]int64{1: 100 * gib}})
	require.NoError(t, err)
	srv := httptest.NewServer(&fakeSite{files: map[int][]byte{}})
	t.Cleanup(srv.Close)
	siteID, err := svc.store.CreateSite(ctx, store.Site{Name: "pt", BaseURL: srv.URL, Cookie: "c=1"})
	require.NoError(t, err)
	require.NoError(t, svc.store.SetEnabled(ctx, true))

	r := chi.NewRouter()
	svc.Routes(r)
	save := func(hours string) int {
		body := `{"siteId":` + jsonInt(siteID) + `,"name":"day","url":"` + srv.URL + `/rss.php","intervalSeconds":15,
			"windowSeconds":300,"instanceIds":[1],"enabled":true` + hours + `}`
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/feeds", strings.NewReader(body)))
		return rec.Code
	}
	for _, bad := range []string{
		`,"activeFrom":"06:00"`,
		`,"activeFrom":"06:00","activeTo":"24:00"`,
		`,"activeFrom":"6:00","activeTo":"12:00"`,
		`,"activeFrom":"06:00","activeTo":"06:00"`,
	} {
		require.Equal(t, http.StatusBadRequest, save(bad), bad)
	}
	require.Equal(t, http.StatusOK, save(`,"activeFrom":"06:00","activeTo":"00:00"`))

	list := func() []feedView {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/feeds", http.NoBody))
		var views []feedView
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &views))
		return views
	}
	svc.now = func() time.Time { return time.Date(2026, 12, 2, 3, 0, 0, 0, time.Local) }
	views := list()
	require.Len(t, views, 1)
	require.Equal(t, "06:00", views[0].ActiveFrom)
	require.Equal(t, "00:00", views[0].ActiveTo)
	require.True(t, views[0].OutsideHours)

	svc.tick(ctx)
	time.Sleep(200 * time.Millisecond)
	f, err := svc.store.GetFeed(ctx, views[0].ID)
	require.NoError(t, err)
	require.Zero(t, f.LastFetchAt, "read outside its hours")

	svc.now = func() time.Time { return time.Date(2026, 12, 2, 6, 0, 0, 0, time.Local) }
	require.False(t, list()[0].OutsideHours)
	svc.tick(ctx)
	require.Eventually(t, func() bool {
		f, err := svc.store.GetFeed(ctx, views[0].ID)
		require.NoError(t, err)
		return f.LastFetchAt != 0
	}, 5*time.Second, 50*time.Millisecond, "not read within its hours")

	f.ActiveFrom, f.ActiveTo = "", ""
	require.NoError(t, svc.store.UpdateFeed(ctx, f))
	f, err = svc.store.GetFeed(ctx, f.ID)
	require.NoError(t, err)
	require.Empty(t, f.ActiveFrom+f.ActiveTo, "all day again")
}

func jsonInt(v int64) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func TestFeedSavePathMustBeAbsolute(t *testing.T) {
	base := store.Feed{Name: "a", SiteID: 1, URL: "https://pt.example/rss", IntervalSeconds: 60, WindowSeconds: 300, InstanceIDs: []int{1}}
	for path, ok := range map[string]bool{
		"": true, "/downloads/brush": true, `D:\brush`: true, "D:/brush": true,
		"downloads": false, "./x": false, "/a\nb": false,
	} {
		f := base
		f.SavePath = path
		require.Equal(t, ok, validateFeed(f, true) == "", path)
	}
}
