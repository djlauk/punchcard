// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package cmd

import (
	"testing"
	"time"

	"github.com/spf13/cobra"
)

// 2020-01-06 is a Monday.
func monday(hour, minute int) time.Time {
	return time.Date(2020, 1, 6, hour, minute, 0, 0, time.Local)
}

func TestTemplateRange(t *testing.T) {
	newCmd := func(date, period string) *cobra.Command {
		cmd := &cobra.Command{}
		cmd.Flags().String("date", date, "")
		cmd.Flags().String("period", period, "")
		return cmd
	}
	start, end, err := templateRange(newCmd("2020-01-06", ""))
	if err != nil || !start.Equal(monday(0, 0)) || !end.Equal(monday(0, 0).AddDate(0, 0, 1)) {
		t.Errorf("--date: got %v - %v, %v", start, end, err)
	}
	if _, _, err := templateRange(newCmd("", "this-week")); err != nil {
		t.Errorf("--period: unexpected error %v", err)
	}
	if _, _, err := templateRange(newCmd("today", "this-week")); err == nil {
		t.Error("--date and --period: expected error")
	}
	if _, _, err := templateRange(newCmd("", "")); err == nil {
		t.Error("neither --date nor --period: expected error")
	}
}
