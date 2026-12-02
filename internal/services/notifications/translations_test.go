// Copyright (c) 2026, vertex-qui contributors.
// SPDX-License-Identifier: GPL-2.0-or-later

package notifications

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// The notification settings show each event by its name in the page's language, from
// notificationEvents in the brush locale files. A new event needs a name there too.
func TestEventsAreTranslated(t *testing.T) {
	for _, locale := range []string{"en", "zh-CN"} {
		raw, err := os.ReadFile(filepath.Join("..", "..", "..", "web", "src", "i18n", "locales", locale, "brush.json"))
		require.NoError(t, err)
		var file struct {
			NotificationEvents map[string]struct {
				Label       string `json:"label"`
				Description string `json:"description"`
			} `json:"notificationEvents"`
		}
		require.NoError(t, json.Unmarshal(raw, &file))
		for _, def := range eventDefinitions {
			names, ok := file.NotificationEvents[string(def.Type)]
			require.True(t, ok, "add notificationEvents.%s to web/src/i18n/locales/%s/brush.json", def.Type, locale)
			require.NotEmpty(t, names.Label, "%s %s label", locale, def.Type)
			require.NotEmpty(t, names.Description, "%s %s description", locale, def.Type)
		}
		require.Len(t, file.NotificationEvents, len(eventDefinitions), "%s lists an event qui no longer has", locale)
	}
}
