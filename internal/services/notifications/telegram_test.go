// Copyright (c) 2026, vertex-qui contributors.
// SPDX-License-Identifier: GPL-2.0-or-later

package notifications

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// The settings page writes a Telegram target from its bot token and chats in this
// form (see telegramUrl in notification-targets.ts); Shoutrrr must accept it.
func TestTelegramAddressFromSettings(t *testing.T) {
	require.NoError(t, ValidateURL("telegram://123456789:AAbb-cc_dd@telegram?chats=-1001234567890,%40news,42"))
	require.Error(t, ValidateURL("telegram://not-a-token@telegram?chats=42"))
}
