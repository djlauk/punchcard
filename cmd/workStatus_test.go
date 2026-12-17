// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package cmd

import (
	"testing"
	"time"

	"github.com/djlauk/punchcard/data"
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

func TestCheckForgottenStop(t *testing.T) {
	start := time.Date(2020, 1, 3, 17, 0, 0, 0, time.Local)
	current := &data.WorkLogEntry{Project: "a", Message: "x", Start: start}
	cases := map[string]struct {
		end       time.Time
		forgotten bool
	}{
		"late evening switch": {time.Date(2020, 1, 3, 23, 0, 0, 0, time.Local), false},
		"past midnight":       {time.Date(2020, 1, 4, 1, 0, 0, 0, time.Local), false},
		"exactly 12 hours":    {start.Add(12 * time.Hour), false},
		"just over 12 hours":  {start.Add(12*time.Hour + time.Second), true},
		"next morning":        {time.Date(2020, 1, 4, 8, 0, 0, 0, time.Local), true},
		"after a weekend":     {time.Date(2020, 1, 6, 8, 0, 0, 0, time.Local), true},
	}
	for name, c := range cases {
		err := checkForgottenStop(current, c.end)
		if (err != nil) != c.forgotten {
			t.Errorf("%s: expected forgotten=%v, got error %v", name, c.forgotten, err)
		}
	}
}
