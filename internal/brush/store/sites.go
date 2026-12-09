// Copyright (c) 2026, vertex-qui contributors.
// SPDX-License-Identifier: GPL-2.0-or-later

package store

import (
	"context"
	"fmt"
	"time"
)

type Site struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	BaseURL string `json:"baseUrl"`
	Cookie  string `json:"-"`
	// TorrentUploadLimit is the site's per-torrent upload speed limit in bytes per
	// second, zero when the site has none. Brush sets it on every torrent it adds.
	TorrentUploadLimit int64 `json:"torrentUploadLimit"`
	// TorrentDownloadLimit is the per-torrent download speed limit brush sets on the
	// site's torrents, in bytes per second; zero for none.
	TorrentDownloadLimit int64 `json:"torrentDownloadLimit"`
	// ProtectHours is how many hours after it is added a site's torrent is never
	// deleted by brush; zero for none, -1 to never delete it.
	ProtectHours int `json:"protectHours"`
}

func (s *Store) ListSites(ctx context.Context) ([]Site, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id, name, base_url, cookie_encrypted, torrent_upload_limit_bytes, torrent_download_limit_bytes, protect_hours FROM brush_sites ORDER BY id")
	if err != nil {
		return nil, fmt.Errorf("list brush sites: %w", err)
	}
	defer rows.Close()

	var sites []Site
	for rows.Next() {
		var site Site
		var sealed string
		if err := rows.Scan(&site.ID, &site.Name, &site.BaseURL, &sealed, &site.TorrentUploadLimit, &site.TorrentDownloadLimit, &site.ProtectHours); err != nil {
			return nil, fmt.Errorf("scan brush site: %w", err)
		}
		if site.Cookie, err = s.open(sealed, aadSiteCookie); err != nil {
			return nil, fmt.Errorf("decrypt cookie of brush site %d: %w", site.ID, err)
		}
		sites = append(sites, site)
	}
	return sites, rows.Err()
}

func (s *Store) GetSite(ctx context.Context, id int64) (Site, error) {
	sites, err := s.ListSites(ctx)
	if err != nil {
		return Site{}, err
	}
	for _, site := range sites {
		if site.ID == id {
			return site, nil
		}
	}
	return Site{}, fmt.Errorf("brush site %d: %w", id, ErrNotFound)
}

func (s *Store) CreateSite(ctx context.Context, site Site) (int64, error) {
	sealed, err := s.seal(site.Cookie, aadSiteCookie)
	if err != nil {
		return 0, err
	}
	var id int64
	err = s.db.QueryRowContext(ctx,
		"INSERT INTO brush_sites (name, base_url, cookie_encrypted, torrent_upload_limit_bytes, torrent_download_limit_bytes, protect_hours, created_at) VALUES (?, ?, ?, ?, ?, ?, ?) RETURNING id",
		site.Name, site.BaseURL, sealed, site.TorrentUploadLimit, site.TorrentDownloadLimit, site.ProtectHours, time.Now().Unix()).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("create brush site: %w", err)
	}
	return id, nil
}

// UpdateSite keeps the stored cookie when site.Cookie is empty, because the API
// never sends the cookie back to the browser.
func (s *Store) UpdateSite(ctx context.Context, site Site) error {
	query := "UPDATE brush_sites SET name = ?, base_url = ?, torrent_upload_limit_bytes = ?, torrent_download_limit_bytes = ?, protect_hours = ? WHERE id = ?"
	args := []any{site.Name, site.BaseURL, site.TorrentUploadLimit, site.TorrentDownloadLimit, site.ProtectHours, site.ID}
	if site.Cookie != "" {
		sealed, err := s.seal(site.Cookie, aadSiteCookie)
		if err != nil {
			return err
		}
		query = "UPDATE brush_sites SET name = ?, base_url = ?, torrent_upload_limit_bytes = ?, torrent_download_limit_bytes = ?, protect_hours = ?, cookie_encrypted = ? WHERE id = ?"
		args = []any{site.Name, site.BaseURL, site.TorrentUploadLimit, site.TorrentDownloadLimit, site.ProtectHours, sealed, site.ID}
	}
	return s.execOne(ctx, "update brush site", query, args...)
}

func (s *Store) DeleteSite(ctx context.Context, id int64) error {
	return s.execOne(ctx, "delete brush site", "DELETE FROM brush_sites WHERE id = ?", id)
}

func (s *Store) seal(plaintext string, aad []byte) (string, error) {
	if plaintext == "" {
		return "", nil
	}
	sealed, err := s.cipher.Encrypt(plaintext, aad)
	if err != nil {
		return "", fmt.Errorf("encrypt brush secret: %w", err)
	}
	return sealed, nil
}

func (s *Store) open(sealed string, aad []byte) (string, error) {
	if sealed == "" {
		return "", nil
	}
	return s.cipher.Decrypt(sealed, aad)
}

func (s *Store) execOne(ctx context.Context, what, query string, args ...any) error {
	res, err := s.db.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%s: %w", what, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("%s: %w", what, err)
	}
	if n == 0 {
		return fmt.Errorf("%s: %w", what, ErrNotFound)
	}
	return nil
}
