// Copyright (c) 2026, vertex-qui contributors.
// SPDX-License-Identifier: GPL-2.0-or-later

package update

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/autobrr/qui/pkg/version"
)

// The update check reads vertex-qui's own releases and their vertex-v tags.
func TestVertexCheckerReadsVertexReleases(t *testing.T) {
	var path string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		_ = json.NewEncoder(w).Encode(version.Release{TagName: "vertex-v1.0.1"})
	}))
	t.Cleanup(srv.Close)
	c := vertexChecker("test")
	require.Equal(t, "https://api.github.com", c.APIBase)
	c.APIBase = srv.URL

	newer, release, err := c.CheckNewVersion(t.Context(), "1.0.0")
	require.NoError(t, err)
	require.True(t, newer)
	require.Equal(t, "vertex-v1.0.1", release.TagName)
	require.Equal(t, "/repos/YuukiZekk/vertex-qui/releases/latest", path)

	newer, _, err = c.CheckNewVersion(t.Context(), "1.0.1")
	require.NoError(t, err)
	require.False(t, newer)

	newer, _, err = c.CheckNewVersion(t.Context(), "main")
	require.NoError(t, err)
	require.False(t, newer)
}
