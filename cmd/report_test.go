// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package cmd

import (
	"testing"
	"time"
	_ "time/tzdata" // time zone data, independent of the machine

	"github.com/spf13/cobra"
)

func TestPeriodRange(t *testing.T) {
	zurich, err := time.LoadLocation("Europe/Zurich")
	if err != nil {
		t.Fatal(err)
	}
	// startOfDay works in time.Local.
	saved := time.Local
	time.Local = zurich
	defer func() { time.Local = saved }()

	at := func(y int, m time.Month, d, hour int) time.Time {
		return time.Date(y, m, d, hour, 0, 0, 0, zurich)
	}
	day := func(y int, m time.Month, d int) time.Time { return at(y, m, d, 0) }

	cases := []struct {
		now        time.Time
		period     string
		start, end time.Time
	}{
		// Wednesday
		{at(2026, 12, 16, 15), "today", day(2026, 12, 16), day(2026, 12, 17)},
		{at(2026, 12, 16, 15), "yesterday", day(2026, 12, 15), day(2026, 12, 16)},
		{at(2026, 12, 16, 15), "this-week", day(2026, 12, 14), day(2026, 12, 21)},
		{at(2026, 12, 16, 15), "last-week", day(2026, 12, 7), day(2026, 12, 14)},
		{at(2026, 12, 16, 15), "this-month", day(2026, 12, 1), day(2027, 1, 1)},
		{at(2026, 12, 16, 15), "last-month", day(2026, 11, 1), day(2026, 12, 1)},
		// Sunday and Monday: weeks start on Monday
		{at(2026, 12, 20, 23), "this-week", day(2026, 12, 14), day(2026, 12, 21)},
		{at(2026, 12, 14, 0), "this-week", day(2026, 12, 14), day(2026, 12, 21)},
		// New Year's Day, a Friday: week and month across the year boundary
		{at(2027, 1, 1, 10), "yesterday", day(2026, 12, 31), day(2027, 1, 1)},
		{at(2027, 1, 1, 10), "this-week", day(2026, 12, 28), day(2027, 1, 4)},
		{at(2027, 1, 1, 10), "last-month", day(2026, 12, 1), day(2027, 1, 1)},
		// March 31: last month is February
		{at(2026, 3, 31, 10), "last-month", day(2026, 2, 1), day(2026, 3, 1)},
		// The week with the daylight saving time change on Sunday, 2026-10-25
		{at(2026, 10, 25, 23), "this-week", day(2026, 10, 19), day(2026, 10, 26)},
	}
	for _, c := range cases {
		start, end, err := periodRange(c.period, c.now)
		if err != nil {
			t.Errorf("%s at %v: unexpected error: %v", c.period, c.now, err)
			continue
		}
		if !start.Equal(c.start) || !end.Equal(c.end) {
			t.Errorf("%s at %v: expected %v - %v, got %v - %v", c.period, c.now, c.start, c.end, start, end)
		}
	}
	if _, _, err := periodRange("next-week", at(2026, 12, 16, 15)); err == nil {
		t.Error("expected error for an unknown period")
	}
}

func TestReportRangeRejectsPeriodWithStartOrEnd(t *testing.T) {
	for _, flag := range []string{"start", "end"} {
		cmd := &cobra.Command{}
		cmd.Flags().String("start", "today", "")
		cmd.Flags().String("end", "tomorrow", "")
		addPeriodFlag(cmd)
		cmd.Flags().Set("period", "this-week")
		cmd.Flags().Set(flag, "2020-01-01")
		if _, _, err := reportRange(cmd); err == nil {
			t.Errorf("--period with --%s: expected error", flag)
		}
	}
}
