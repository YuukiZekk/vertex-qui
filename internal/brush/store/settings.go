// Copyright (c) 2026, vertex-qui contributors.
// SPDX-License-Identifier: GPL-2.0-or-later

package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/autobrr/qui/internal/dbinterface"
	"github.com/autobrr/qui/internal/models"
)

const (
	keyEnabled     = "enabled"
	keyReportedDay = "reported_day"
	keyReport      = "report"
)

// AAD values bind each sealed column to its purpose, so a cookie cannot be
// copied into the feed URL column and still decrypt.
var (
	aadSiteCookie = []byte("brush_sites.cookie")
	aadFeedURL    = []byte("brush_feeds.url")
)

type Store struct {
	db     dbinterface.Querier
	cipher *models.CredentialCipher
}

func New(db dbinterface.Querier, cipher *models.CredentialCipher) *Store {
	return &Store{db: db, cipher: cipher}
}

// Enabled reports the brush master switch. A fresh install has no row, so brushing
// stays off until the user turns it on.
func (s *Store) Enabled(ctx context.Context) (bool, error) {
	var value string
	err := s.db.QueryRowContext(ctx, "SELECT value FROM brush_settings WHERE key = ?", keyEnabled).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("read brush enabled setting: %w", err)
	}
	return value == "true", nil
}

func (s *Store) SetEnabled(ctx context.Context, enabled bool) error {
	value := "false"
	if enabled {
		value = "true"
	}
	_, err := s.db.ExecContext(ctx,
		"INSERT INTO brush_settings (key, value) VALUES (?, ?) ON CONFLICT (key) DO UPDATE SET value = excluded.value",
		keyEnabled, value)
	if err != nil {
		return fmt.Errorf("write brush enabled setting: %w", err)
	}
	return nil
}

// ReportConfig is when the daily report is sent and what it lists.
type ReportConfig struct {
	Enabled bool `json:"enabled"`
	// Time is HH:MM in the server's time zone.
	Time      string `json:"time"`
	Previous  bool   `json:"previous"`
	Counts    bool   `json:"counts"`
	Instances bool   `json:"instances"`
	Sites     bool   `json:"sites"`
}

// ReportConfig reads the report settings; until they are saved it lists everything at midnight.
func (s *Store) ReportConfig(ctx context.Context) (ReportConfig, error) {
	cfg := ReportConfig{Enabled: true, Time: "00:00", Previous: true, Counts: true, Instances: true, Sites: true}
	var value string
	err := s.db.QueryRowContext(ctx, "SELECT value FROM brush_settings WHERE key = ?", keyReport).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return cfg, nil
	}
	if err != nil {
		return cfg, fmt.Errorf("read brush report settings: %w", err)
	}
	if err := json.Unmarshal([]byte(value), &cfg); err != nil {
		return cfg, fmt.Errorf("parse brush report settings: %w", err)
	}
	return cfg, nil
}

func (s *Store) SetReportConfig(ctx context.Context, cfg ReportConfig) error {
	value, err := json.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("encode brush report settings: %w", err)
	}
	if _, err := s.db.ExecContext(ctx,
		"INSERT INTO brush_settings (key, value) VALUES (?, ?) ON CONFLICT (key) DO UPDATE SET value = excluded.value",
		keyReport, string(value)); err != nil {
		return fmt.Errorf("write brush report settings: %w", err)
	}
	return nil
}

// ReportedDay is the day of the last daily report sent, empty before the first.
func (s *Store) ReportedDay(ctx context.Context) (string, error) {
	var value string
	err := s.db.QueryRowContext(ctx, "SELECT value FROM brush_settings WHERE key = ?", keyReportedDay).Scan(&value)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("read brush reported day: %w", err)
	}
	return value, nil
}

func (s *Store) SetReportedDay(ctx context.Context, day string) error {
	_, err := s.db.ExecContext(ctx,
		"INSERT INTO brush_settings (key, value) VALUES (?, ?) ON CONFLICT (key) DO UPDATE SET value = excluded.value",
		keyReportedDay, day)
	if err != nil {
		return fmt.Errorf("write brush reported day: %w", err)
	}
	return nil
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
