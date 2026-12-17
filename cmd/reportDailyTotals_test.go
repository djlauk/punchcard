// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package cmd

import (
	"testing"
	"time"
)

func TestSplitByDay(t *testing.T) {
	day := func(d, hour, minute int) time.Time {
		return time.Date(2020, 1, d, hour, minute, 0, 0, time.Local)
	}
	cases := []struct {
		name       string
		start, end time.Time
		expected   []dailyTotalEntry
	}{
		{"same day", day(2, 9, 0), day(2, 11, 30), []dailyTotalEntry{{"2020-01-02", 2.5}}},
		{"one midnight", day(2, 22, 0), day(3, 1, 0), []dailyTotalEntry{{"2020-01-02", 2}, {"2020-01-03", 1}}},
		{"forgotten over a weekend", day(6, 17, 0), day(9, 8, 0), []dailyTotalEntry{
			{"2020-01-06", 7}, {"2020-01-07", 24}, {"2020-01-08", 24}, {"2020-01-09", 8},
		}},
		{"ends at midnight", day(2, 22, 0), day(3, 0, 0), []dailyTotalEntry{{"2020-01-02", 2}}},
		{"starts at midnight", day(3, 0, 0), day(3, 2, 0), []dailyTotalEntry{{"2020-01-03", 2}}},
		{"empty", day(2, 9, 0), day(2, 9, 0), nil},
	}
	for _, c := range cases {
		val := splitByDay(c.start, c.end)
		if len(val) != len(c.expected) {
			t.Errorf("%s: expected %v, got %v", c.name, c.expected, val)
			continue
		}
		for i := range val {
			if val[i] != c.expected[i] {
				t.Errorf("%s: expected %v, got %v", c.name, c.expected, val)
				break
			}
		}
	}
}
