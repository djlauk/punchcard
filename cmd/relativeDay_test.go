// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package cmd

import (
	"testing"
	"time"
	_ "time/tzdata" // time zone data, independent of the machine
)

func TestRelativeDayAcrossDaylightSavingChanges(t *testing.T) {
	zurich, err := time.LoadLocation("Europe/Zurich")
	if err != nil {
		t.Fatal(err)
	}
	// report.StartOfDay works in time.Local.
	saved := time.Local
	time.Local = zurich
	defer func() { time.Local = saved }()

	cases := []struct {
		name     string
		now      time.Time
		days     int
		expected time.Time
	}{
		// 2026-10-25 has 25 hours: 24 hours before 23:30 is still that day.
		{"yesterday, late on a 25-hour day",
			time.Date(2026, 10, 25, 23, 30, 0, 0, zurich), -1,
			time.Date(2026, 10, 24, 0, 0, 0, 0, zurich)},
		// 2026-03-29 has 23 hours: 24 hours after 23:30 the day before is
		// already the day after.
		{"tomorrow, late before a 23-hour day",
			time.Date(2026, 3, 28, 23, 30, 0, 0, zurich), 1,
			time.Date(2026, 3, 29, 0, 0, 0, 0, zurich)},
		{"tomorrow, on an ordinary day",
			time.Date(2026, 1, 6, 12, 0, 0, 0, zurich), 1,
			time.Date(2026, 1, 7, 0, 0, 0, 0, zurich)},
	}
	for _, c := range cases {
		if val := relativeDay(c.now, c.days); !val.Equal(c.expected) {
			t.Errorf("%s: expected %v, got %v", c.name, c.expected, val)
		}
	}
}
