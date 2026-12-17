// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package cmd

import (
	"testing"
	"time"
)

func TestStartedOnEarlierDay(t *testing.T) {
	now := time.Date(2020, 1, 6, 8, 0, 0, 0, time.Local)
	cases := map[string]struct {
		start    time.Time
		expected bool
	}{
		"earlier today":        {time.Date(2020, 1, 6, 0, 0, 0, 0, time.Local), false},
		"just before midnight": {time.Date(2020, 1, 5, 23, 59, 0, 0, time.Local), true},
		"days ago":             {time.Date(2020, 1, 3, 17, 0, 0, 0, time.Local), true},
		"later today (clock)":  {time.Date(2020, 1, 6, 9, 0, 0, 0, time.Local), false},
	}
	for name, c := range cases {
		if val := startedOnEarlierDay(c.start, now); val != c.expected {
			t.Errorf("%s: expected %v, got %v", name, c.expected, val)
		}
	}
}
