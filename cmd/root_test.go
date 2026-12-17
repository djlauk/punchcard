// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package cmd

import (
	"strings"
	"testing"
)

func TestNeedsConfig(t *testing.T) {
	cases := map[string]bool{
		"work status":     true,
		"report list":     true,
		"project add":     true,
		"examples":        false,
		"completion bash": false,
	}
	rootCmd.InitDefaultCompletionCmd()
	for path, expected := range cases {
		cmd, _, err := rootCmd.Find(strings.Fields(path))
		if err != nil {
			t.Fatalf("command %q not found: %v", path, err)
		}
		if val := needsConfig(cmd); val != expected {
			t.Errorf("needsConfig(%q) incorrect, expected %v, got %v", path, expected, val)
		}
	}
}
