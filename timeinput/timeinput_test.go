// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package timeinput

import (
	"strings"
	"testing"
	"time"
	_ "time/tzdata" // time zone data, independent of the machine
)

func zurich(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("Europe/Zurich")
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

func TestParseDate(t *testing.T) {
	loc := zurich(t)
	now := time.Date(2026, 12, 24, 15, 30, 45, 0, loc)
	date := func(year int, month time.Month, day int) time.Time {
		return time.Date(year, month, day, 0, 0, 0, 0, loc)
	}
	cases := map[string]time.Time{
		"now":        now,
		"today":      date(2026, 12, 24),
		".":          date(2026, 12, 24),
		" . ":        date(2026, 12, 24),
		"yesterday":  date(2026, 12, 23),
		"tomorrow":   date(2026, 12, 25),
		"-1":         date(2026, 12, 23),
		"+1":         date(2026, 12, 25),
		"-30":        date(2026, 11, 24),
		"+8":         date(2027, 1, 1),
		"7":          date(2026, 12, 7),
		"07":         date(2026, 12, 7),
		"1102":       date(2026, 11, 2),
		"11-02":      date(2026, 11, 2),
		"20271202":   date(2027, 12, 2),
		"2027-12-02": date(2027, 12, 2),
	}
	for s, expected := range cases {
		val, err := ParseDate(s, now)
		if err != nil {
			t.Errorf("ParseDate(%q): %v", s, err)
		} else if !val.Equal(expected) {
			t.Errorf("ParseDate(%q): expected %v, got %v", s, expected, val)
		}
	}
}

func TestParseDateRejectsInvalidInput(t *testing.T) {
	now := time.Date(2026, 11, 24, 15, 0, 0, 0, zurich(t))
	for _, s := range []string{
		"", "someday", "07.04.2020", "2020-13-01", "2020-02-30", "20200230",
		"31", "0", "1302", "13-02", "02-30", "123", "1-1", "--1", "-1d",
	} {
		if val, err := ParseDate(s, now); err == nil {
			t.Errorf("ParseDate(%q): expected an error, got %v", s, val)
		}
	}
}

func TestParseTime(t *testing.T) {
	loc := zurich(t)
	now := time.Date(2026, 12, 24, 15, 30, 45, 500, loc)
	at := func(month time.Month, day, hour, minute, second int) time.Time {
		return time.Date(2026, month, day, hour, minute, second, 0, loc)
	}
	cases := map[string]time.Time{
		"now":                 at(12, 24, 15, 30, 45),
		"-15m":                at(12, 24, 15, 15, 45),
		"+1h30m":              at(12, 24, 17, 0, 45),
		"8:15":                at(12, 24, 8, 15, 0),
		"08:15":               at(12, 24, 8, 15, 0),
		"17:05:30":            at(12, 24, 17, 5, 30),
		"815":                 at(12, 24, 8, 15, 0),
		"0815":                at(12, 24, 8, 15, 0),
		"2359":                at(12, 24, 23, 59, 0),
		" 815 ":               at(12, 24, 8, 15, 0),
		". 815":               at(12, 24, 8, 15, 0),
		"-1 0815":             at(12, 23, 8, 15, 0),
		"+1 9:00":             at(12, 25, 9, 0, 0),
		"yesterday 17:00":     at(12, 23, 17, 0, 0),
		"7 1400":              at(12, 7, 14, 0, 0),
		"1102 815":            at(11, 2, 8, 15, 0),
		"11-02 08:15":         at(11, 2, 8, 15, 0),
		"20261102 0815":       at(11, 2, 8, 15, 0),
		"2026-11-02 08:15":    at(11, 2, 8, 15, 0),
		"2026-11-02T08:15":    at(11, 2, 8, 15, 0),
		"2026-11-02T08:15:30": at(11, 2, 8, 15, 30),
	}
	for s, expected := range cases {
		val, err := ParseTime(s, now)
		if err != nil {
			t.Errorf("ParseTime(%q): %v", s, err)
		} else if !val.Equal(expected) {
			t.Errorf("ParseTime(%q): expected %v, got %v", s, expected, val)
		}
	}
}

func TestParseTimeRejectsInvalidInput(t *testing.T) {
	now := time.Date(2026, 11, 24, 15, 0, 0, 0, zurich(t))
	for _, s := range []string{
		"", "noon", "8", "08", "0", "-0", "25:00", "08:61", "2400", "0860", "08:00:00:00", "-15x",
		"2026-11-24", ".", "-1", "11-02",
		"2026-02-30T08:00", "2026-11-24T25:00", "2026-11-24T17", "31 815", ". 8", "-1 8:15 extra",
	} {
		if val, err := ParseTime(s, now); err == nil {
			t.Errorf("ParseTime(%q): expected an error, got %v", s, val)
		}
	}
}

func TestParseTimeAsksForTheTimeOfDay(t *testing.T) {
	now := time.Date(2026, 11, 24, 15, 0, 0, 0, zurich(t))
	_, err := ParseTime("-1", now)
	if err == nil || err.Error() != `invalid time "-1": add the time of day, e.g. "-1 8:15"` {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestParseTimeAcrossDaylightSavingChanges(t *testing.T) {
	loc := zurich(t)
	// On 29 March the clocks jump from 01:59:59 to 03:00:00.
	now := time.Date(2026, 3, 29, 1, 30, 0, 0, loc)
	for _, s := range []string{"02:00", "2:30", "0215", "2026-03-29T02:59:59"} {
		if val, err := ParseTime(s, now); err == nil || !strings.Contains(err.Error(), "does not exist") {
			t.Errorf("ParseTime(%q): expected a nonexistent time error, got %v, %v", s, val, err)
		}
	}
	// A relative hour still means an hour of elapsed time.
	if val, err := ParseTime("+1h", now); err != nil || !val.Equal(now.Add(time.Hour)) {
		t.Errorf("ParseTime(+1h): got %v, %v", val, err)
	}
	// The repeated hour in October is a valid time of day.
	const repeated = "2026-10-25T02:30"
	if val, err := ParseTime(repeated, now); err != nil || val.Format("2006-01-02T15:04") != repeated {
		t.Errorf("ParseTime during the repeated hour: got %v, %v", val, err)
	}
}

func TestParseTimeWhenMidnightIsSkipped(t *testing.T) {
	loc, err := time.LoadLocation("America/Santiago")
	if err != nil {
		t.Fatal(err)
	}
	// 6 September starts at 01:00. Using midnight as the date can
	// move even a valid time such as 08:15 to the previous day.
	now := time.Date(2026, 9, 6, 23, 30, 0, 0, loc) // already 7 September in UTC
	for _, s := range []string{"0:30", ". 0:30", "today 0:30", "2026-09-06T00:30"} {
		if val, err := ParseTime(s, now); err == nil {
			t.Errorf("ParseTime(%q): expected an error, got %v", s, val)
		}
	}
	cases := map[string]int{
		"815":            6,
		"today 815":      6,
		"2026-09-06 815": 6,
		"-1 815":         5,
		"tomorrow 815":   7,
	}
	for s, day := range cases {
		expected := time.Date(2026, 9, day, 8, 15, 0, 0, loc)
		if val, err := ParseTime(s, now); err != nil || !val.Equal(expected) {
			t.Errorf("ParseTime(%q): expected %v, got %v, %v", s, expected, val, err)
		}
	}
}

func TestParseTimeWhenWholeDayIsSkipped(t *testing.T) {
	loc, err := time.LoadLocation("Pacific/Apia")
	if err != nil {
		t.Fatal(err)
	}
	// The day after 29 December 2011 was 31 December.
	now := time.Date(2011, 12, 29, 12, 0, 0, 0, loc)
	for _, s := range []string{"2011-12-30 08:15", "+1 815"} {
		if val, err := ParseTime(s, now); err == nil {
			t.Errorf("ParseTime(%q): expected an error, got %v", s, val)
		}
	}
}

func TestRelativeDayAcrossDaylightSavingChanges(t *testing.T) {
	loc := zurich(t)
	cases := []struct {
		name     string
		now      time.Time
		days     int
		expected time.Time
	}{
		// 2026-10-25 has 25 hours: 24 hours before 23:30 is still that day.
		{"yesterday, late on a 25-hour day",
			time.Date(2026, 10, 25, 23, 30, 0, 0, loc), -1,
			time.Date(2026, 10, 24, 0, 0, 0, 0, loc)},
		// 2026-03-29 has 23 hours: 24 hours after 23:30 the day before is
		// already the day after.
		{"tomorrow, late before a 23-hour day",
			time.Date(2026, 3, 28, 23, 30, 0, 0, loc), 1,
			time.Date(2026, 3, 29, 0, 0, 0, 0, loc)},
		{"tomorrow, on an ordinary day",
			time.Date(2026, 1, 6, 12, 0, 0, 0, loc), 1,
			time.Date(2026, 1, 7, 0, 0, 0, 0, loc)},
	}
	for _, c := range cases {
		if val := RelativeDay(c.now, c.days); !val.Equal(c.expected) {
			t.Errorf("%s: expected %v, got %v", c.name, c.expected, val)
		}
	}
}
