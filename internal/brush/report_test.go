// Copyright (c) 2026, vertex-qui contributors.
// SPDX-License-Identifier: GPL-2.0-or-later

package brush

import (
	"testing"
	"time"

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

	svc.now = func() time.Time { return day(2, 8) }
	n.wants = true
	svc.reportYesterday(ctx)
	require.Empty(t, n.reports, "before the hour")

	svc.now = func() time.Time { return day(2, 9) }
	n.wants = false
	svc.reportYesterday(ctx)
	require.Empty(t, n.reports, "nobody receives it")

	n.wants = true
	svc.reportYesterday(ctx)
	svc.reportYesterday(ctx)
	require.Len(t, n.reports, 1)
	require.Contains(t, n.reports[0], "上传日报 2026-12-01")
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
