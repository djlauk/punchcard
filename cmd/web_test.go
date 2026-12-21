// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package cmd

import (
	"testing"

	"github.com/spf13/cobra"
)

func TestWebPort(t *testing.T) {
	cases := []struct {
		name     string
		flag     string // empty: not given
		env      string
		expected int
		invalid  bool
	}{
		{"default", "", "", 6006, false},
		{"PORT", "", "7001", 7001, false},
		{"--port wins over PORT", "7002", "7001", 7002, false},
		{"invalid PORT", "", "web", 0, true},
		{"PORT out of range", "", "70000", 0, true},
		{"--port out of range", "0", "", 0, true},
	}
	for _, c := range cases {
		t.Setenv("PORT", c.env)
		cmd := &cobra.Command{}
		cmd.Flags().Int("port", 0, "")
		if c.flag != "" {
			if err := cmd.Flags().Set("port", c.flag); err != nil {
				t.Fatal(err)
			}
		}
		port, err := webPort(cmd)
		if c.invalid {
			if err == nil {
				t.Errorf("%s: expected error, got port %d", c.name, port)
			}
			continue
		}
		if err != nil || port != c.expected {
			t.Errorf("%s: expected %d, got %d, %v", c.name, c.expected, port, err)
		}
	}
}
