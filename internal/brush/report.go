// Copyright (c) 2026, vertex-qui contributors.
// SPDX-License-Identifier: GPL-2.0-or-later

package brush

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/autobrr/qui/internal/brush/store"
)

const reportTimeLayout = "15:04"

const (
	reportEvery = time.Minute
	// reportGrace is how long after midnight the report waits for the day's last
	// site totals, which are stored shortly after the day ends.
	reportGrace = time.Minute
)

func (s *Service) runReporter(ctx context.Context) {
	ticker := time.NewTicker(reportEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.reportYesterday(ctx)
		}
	}
}

// reportYesterday sends the report of the day before once. The day is stored, so a
// restart does not send it again, and it stays unsent while nothing receives it.
func (s *Service) reportYesterday(ctx context.Context) {
	now := s.now().Local()
	cfg, err := s.store.ReportConfig(ctx)
	if err != nil {
		s.log.Error().Err(err).Msg("read the daily report settings")
		return
	}
	if !cfg.Enabled {
		return
	}
	at, err := time.Parse(reportTimeLayout, cfg.Time)
	if err != nil {
		s.log.Error().Err(err).Msg("read the daily report time")
		return
	}
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	due := time.Date(now.Year(), now.Month(), now.Day(), at.Hour(), at.Minute(), 0, 0, now.Location())
	if now.Before(due) || now.Sub(today) < reportGrace {
		return
	}
	s.alerts.mu.Lock()
	to := s.alerts.to
	s.alerts.mu.Unlock()
	if to == nil || !to.WantsReport(ctx) {
		return
	}
	yesterday := today.AddDate(0, 0, -1)
	day := yesterday.Format(time.DateOnly)
	sent, err := s.store.ReportedDay(ctx)
	if err != nil {
		s.log.Error().Err(err).Msg("read the last daily report")
		return
	}
	if sent == day {
		return
	}
	message, err := s.reportFor(ctx, cfg, yesterday, today)
	if err != nil {
		s.log.Error().Err(err).Msg("compose the daily report")
		return
	}
	if err := s.store.SetReportedDay(ctx, day); err != nil {
		s.log.Error().Err(err).Msg("store the last daily report")
		return
	}
	to.Report(ctx, "上传日报 "+day, message)
}

type reportResponse struct {
	store.ReportConfig
	// Receiving is whether any notification target receives the report.
	Receiving bool `json:"receiving"`
}

func (s *Service) handleGetReport(w http.ResponseWriter, r *http.Request) {
	cfg, err := s.store.ReportConfig(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	s.alerts.mu.Lock()
	to := s.alerts.to
	s.alerts.mu.Unlock()
	writeJSON(w, http.StatusOK, reportResponse{ReportConfig: cfg, Receiving: to != nil && to.WantsReport(r.Context())})
}

func (s *Service) handleSetReport(w http.ResponseWriter, r *http.Request) {
	var cfg store.ReportConfig
	if !decode(w, r, &cfg) {
		return
	}
	if at, err := time.Parse(reportTimeLayout, cfg.Time); err != nil || at.Format(reportTimeLayout) != cfg.Time {
		writeError(w, http.StatusBadRequest, errors.New("time must be HH:MM"))
		return
	}
	if err := s.store.SetReportConfig(r.Context(), cfg); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type reportLine struct {
	name     string
	uploaded int64
}

func (s *Service) reportFor(ctx context.Context, cfg store.ReportConfig, from, to time.Time) (string, error) {
	day := from.Format(time.DateOnly)
	totals, err := s.store.TransfersOn(ctx, day)
	if err != nil {
		return "", err
	}
	before, err := s.store.TransfersOn(ctx, from.AddDate(0, 0, -1).Format(time.DateOnly))
	if err != nil {
		return "", err
	}
	instances, err := s.qui.Instances(ctx)
	if err != nil {
		return "", err
	}
	bySite, err := s.store.SiteTransfersOn(ctx, day)
	if err != nil {
		return "", err
	}
	sites, err := s.store.ListSites(ctx)
	if err != nil {
		return "", err
	}
	counts, err := s.store.CountsSince(ctx, from)
	if err != nil {
		return "", err
	}
	after, err := s.store.CountsSince(ctx, to)
	if err != nil {
		return "", err
	}

	names := make(map[int]string, len(instances))
	for _, inst := range instances {
		names[inst.ID] = inst.Name
	}
	var up, down, upBefore int64
	machines := make([]reportLine, 0, len(totals))
	for _, t := range totals {
		up += t.Uploaded
		down += t.Downloaded
		name, ok := names[t.InstanceID]
		if !ok {
			name = fmt.Sprintf("已删除的下载器 %d", t.InstanceID)
		}
		machines = append(machines, reportLine{name: name, uploaded: t.Uploaded})
	}
	for _, t := range before {
		upBefore += t.Uploaded
	}
	var siteLines []reportLine
	for _, st := range sites {
		if t := bySite[st.ID]; t.Uploaded > 0 {
			siteLines = append(siteLines, reportLine{name: st.Name, uploaded: t.Uploaded})
		}
	}

	lines := []string{fmt.Sprintf("上传 %s，下载 %s", reportBytes(up), reportBytes(down))}
	if cfg.Previous && len(before) > 0 {
		lines = append(lines, reportComparison(up, upBefore))
	}
	if cfg.Counts {
		lines = append(lines, fmt.Sprintf("新增 %d 个种子，删除 %d 个", max(0, counts.Added-after.Added), max(0, counts.Deleted-after.Deleted)))
	}
	if cfg.Instances {
		lines = append(lines, reportSection("各下载器上传", machines)...)
	}
	if cfg.Sites {
		lines = append(lines, reportSection("各站点上传", siteLines)...)
	}
	return strings.Join(lines, "\n"), nil
}

func reportComparison(up, before int64) string {
	diff := up - before
	sign, size := "多", diff
	if diff < 0 {
		sign, size = "少", -diff
	}
	if diff == 0 {
		return "和再前一天持平"
	}
	text := fmt.Sprintf("比再前一天%s %s", sign, reportBytes(size))
	if before > 0 {
		text += fmt.Sprintf("（%+.1f%%）", float64(diff)/float64(before)*100)
	}
	return text
}

func reportSection(title string, lines []reportLine) []string {
	if len(lines) == 0 {
		return nil
	}
	sort.SliceStable(lines, func(i, j int) bool { return lines[i].uploaded > lines[j].uploaded })
	out := []string{"", title}
	for _, l := range lines {
		out = append(out, l.name+"："+reportBytes(l.uploaded))
	}
	return out
}

// reportBytes writes a size in the units qui's pages use.
func reportBytes(n int64) string {
	units := []string{"B", "KiB", "MiB", "GiB", "TiB", "PiB"}
	v, i := float64(max(n, 0)), 0
	for v >= 1024 && i < len(units)-1 {
		v /= 1024
		i++
	}
	return fmt.Sprintf("%.2f %s", v, units[i])
}
