// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package data

import (
	"errors"
	"testing"
	"time"
)

func TestCheckForgottenStop(t *testing.T) {
	start := time.Date(2020, 1, 3, 17, 0, 0, 0, time.Local)
	current := &WorkLogEntry{Project: "a", Message: "x", Start: start}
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
		err := CheckForgottenStop(current, c.end)
		var forgotten *ForgottenStopError
		if errors.As(err, &forgotten) != c.forgotten {
			t.Errorf("%s: expected forgotten=%v, got error %v", name, c.forgotten, err)
		}
		if c.forgotten && forgotten.Entry.Project != "a" {
			t.Errorf("%s: expected the running entry in the error, got %v", name, forgotten.Entry)
		}
	}
}
