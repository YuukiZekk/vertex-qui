// Copyright (c) 2026, vertex-qui contributors.
// SPDX-License-Identifier: GPL-2.0-or-later

package brush

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"

	"github.com/autobrr/qui/internal/models"
	"github.com/autobrr/qui/internal/testutil/testdb"
)

// The report covers the day before, waits for the hour and for someone to receive
// it, and is sent once even across a restart.
func TestDailyReport(t *testing.T) {
	ctx := t.Context()
	db := testdb.NewMigratedSQLite(t, t.Name())
	cipher, err := models.NewCredentialCipher(make([]byte, 32))
	require.NoError(t, err)
	qb := &fakeQB{free: map[int]int64{1: 100 * gib}}
	svc, err := New(ctx, db, cipher, qb)
	require.NoError(t, err)
	n := &fakeNotifier{}
	svc.SetNotifier(n)

	day := func(d, hour int) time.Time { return time.Date(2026, 12, d, hour, 0, 0, 0, time.Local) }
	require.NoError(t, svc.store.RecordTransfer(ctx, 1, day(1, 10), 5*gib, 7*gib))
	require.NoError(t, svc.store.RecordTransfer(ctx, 1, day(1, 11), 6*gib, 10*gib))
	require.NoError(t, svc.store.RecordTransfer(ctx, 1, day(2, 8), 6*gib, 11*gib))

	svc.now = func() time.Time { return day(2, 0).Add(30 * time.Second) }
	n.wants = true
	svc.reportYesterday(ctx)
	require.Empty(t, n.reports, "the last site totals may still be missing")

	svc.now = func() time.Time { return day(2, 0).Add(reportGrace) }
	n.wants = false
	svc.reportYesterday(ctx)
	require.Empty(t, n.reports, "nobody receives it")

	n.wants = true
	svc.reportYesterday(ctx)
	svc.reportYesterday(ctx)
	require.Len(t, n.reports, 1)
	require.Contains(t, n.reports[0], "每日统计 2026-12-01")
	require.Regexp(t, `上传 3(\.0+)? GiB，下载 1(\.0+)? GiB`, n.reports[0])
	require.Regexp(t, `vps-1：3(\.0+)? GiB`, n.reports[0])

	again, err := New(ctx, db, cipher, qb)
	require.NoError(t, err)
	again.SetNotifier(n)
	again.now = svc.now
	again.reportYesterday(ctx)
	require.Len(t, n.reports, 1, "sent again after a restart")

	again.now = func() time.Time { return day(3, 9) }
	again.reportYesterday(ctx)
	require.Len(t, n.reports, 2)
}

// The time, the contents and the switch come from the settings, and a bad time is refused.
func TestDailyReportSettings(t *testing.T) {
	ctx := t.Context()
	db := testdb.NewMigratedSQLite(t, t.Name())
	cipher, err := models.NewCredentialCipher(make([]byte, 32))
	require.NoError(t, err)
	svc, err := New(ctx, db, cipher, &fakeQB{free: map[int]int64{1: 100 * gib}})
	require.NoError(t, err)
	n := &fakeNotifier{wants: true}
	svc.SetNotifier(n)
	require.NoError(t, svc.store.RecordTransfer(ctx, 1, time.Date(2026, 12, 1, 10, 0, 0, 0, time.Local), 0, gib))

	r := chi.NewRouter()
	svc.Routes(r)
	put := func(body string) int {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/report", strings.NewReader(body)))
		return rec.Code
	}
	get := func() string {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/report", http.NoBody))
		return rec.Body.String()
	}
	require.JSONEq(t, `{"enabled":true,"time":"00:00","previous":true,"counts":true,"instances":true,"sites":true,"receiving":true}`, get())
	for _, bad := range []string{"", "24:00", "8:5", "midnight"} {
		require.Equal(t, http.StatusBadRequest, put(`{"enabled":true,"time":"`+bad+`"}`), bad)
	}

	at := func(hour, minute int) {
		svc.now = func() time.Time { return time.Date(2026, 12, 2, hour, minute, 0, 0, time.Local) }
		svc.reportYesterday(ctx)
	}
	require.Equal(t, http.StatusNoContent, put(`{"enabled":false,"time":"08:30"}`))
	at(9, 0)
	require.Empty(t, n.reports, "switched off")

	require.Equal(t, http.StatusNoContent, put(`{"enabled":true,"time":"08:30","counts":true}`))
	at(8, 29)
	require.Empty(t, n.reports, "before its time")
	at(8, 30)
	require.Len(t, n.reports, 1)
	require.Contains(t, n.reports[0], "新增 0 个种子")
	require.NotContains(t, n.reports[0], "各下载器上传")
	require.NotContains(t, n.reports[0], "各站点上传")
	require.Contains(t, get(), `"time":"08:30"`)
}

func TestReportComparison(t *testing.T) {
	require.Equal(t, "比再前一天多 1.00 GiB（+50.0%）", reportComparison(3*gib, 2*gib))
	require.Equal(t, "比再前一天少 1.00 GiB（-50.0%）", reportComparison(gib, 2*gib))
	require.Equal(t, "和再前一天持平", reportComparison(gib, gib))
	require.Equal(t, "比再前一天多 1.00 GiB", reportComparison(gib, 0))
}
