// Copyright (c) 2026, vertex-qui contributors.
// SPDX-License-Identifier: GPL-2.0-or-later

package update

import (
	"errors"

	"github.com/autobrr/qui/pkg/version"
)

// vertex-qui is released as vertex-v1.2.3 tags on its own repository, and only as a
// Docker image. Upstream's releases are autobrr/qui without brush, so the update
// check reads vertex-qui's releases and self-update, which would install upstream's
// binary, stays off.
const (
	vertexOwner     = "YuukiZekk"
	vertexRepo      = "vertex-qui"
	vertexTagPrefix = "vertex-"
)

// ErrVertexSelfUpdate is what "qui update" says instead of installing upstream.
var ErrVertexSelfUpdate = errors.New("vertex-qui updates by pulling a newer Docker image (docker compose pull && docker compose up -d), not by self-update")

func vertexChecker(userAgent string) *version.Checker {
	c := version.NewChecker(vertexOwner, vertexRepo, userAgent)
	c.APIBase = "https://api.github.com"
	c.TagPrefix = vertexTagPrefix
	return c
}
