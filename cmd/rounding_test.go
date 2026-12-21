// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package cmd

import (
	"testing"
	"time"

	"github.com/djlauk/punchcard/data"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func at(hour, minute, second int) time.Time {
	return time.Date(2020, 3, 24, hour, minute, second, 0, time.Local)
}

func TestRoundingStep(t *testing.T) {
	defer viper.Set("report.roundTo", nil)
	valid := map[string]time.Duration{"": 0, "15m": 15 * time.Minute, "6m": 6 * time.Minute, "0s": 0}
	for s, expected := range valid {
		viper.Set("report.roundTo", s)
		step, err := roundingStep()
		if err != nil {
			t.Errorf("roundingStep(%q): unexpected error: %v", s, err)
		}
		if step != expected {
			t.Errorf("roundingStep(%q) incorrect, expected %v, got %v", s, expected, step)
		}
	}
	for _, s := range []string{"15", "quarter", "-15m"} {
		viper.Set("report.roundTo", s)
		if _, err := roundingStep(); err == nil {
			t.Errorf("roundingStep(%q): expected error", s)
		}
	}
}

func TestReportEntriesHonorsExactFlag(t *testing.T) {
	viper.Set("report.roundTo", "15m")
	defer viper.Set("report.roundTo", nil)
	entries := data.WorkLog{{Project: "a", Start: at(9, 2, 0), End: at(10, 7, 0)}}

	for _, exact := range []bool{false, true} {
		cmd := &cobra.Command{}
		cmd.Flags().Bool("exact", exact, "")
		result, err := reportEntries(cmd, entries)
		if err != nil {
			t.Fatal(err)
		}
		expected := at(9, 0, 0)
		if exact {
			expected = at(9, 2, 0)
		}
		if !result[0].Start.Equal(expected) {
			t.Errorf("exact=%v: expected start %v, got %v", exact, expected, result[0].Start)
		}
	}
}
