// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

// Package timeinput reads the days and times people type, on the command
// line and in the web view, including short forms that are quick to type:
// "815" for 08:15, "-1" for yesterday, "1102" for 2 November.
//
// All results are in the location of now, the current time passed in.
package timeinput

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
)

var (
	relativeDayRE = regexp.MustCompile(`^[+-][0-9]+$`)
	dayRE         = regexp.MustCompile(`^[0-9]{1,2}$`)
	monthDayRE    = regexp.MustCompile(`^([0-9]{2})-?([0-9]{2})$`)
	compactDateRE = regexp.MustCompile(`^([0-9]{4})([0-9]{2})([0-9]{2})$`)
	dateRE        = regexp.MustCompile(`^([0-9]{4})-([0-9]{2})-([0-9]{2})$`)
	clockRE       = regexp.MustCompile(`^([0-9]{1,2}):([0-9]{2})(?::([0-9]{2}))?$`)
	compactTimeRE = regexp.MustCompile(`^([0-9]{1,2})([0-9]{2})$`)
)

const dateHelp = `use YYYY-MM-DD, "today" or ".", "yesterday", "tomorrow", "now", ` +
	`-1 or +1 (days from today), 7 (day of this month), 1102 or 11-02 (month and day) or 20261102`

const timeHelp = `use "now", a time like 8:15 or 0815 (today), a day and a time like "-1 8:15" ` +
	`or 2026-11-02T08:15, or a relative time like -15m`

// StartOfDay returns midnight at the start of t's day.
func StartOfDay(t time.Time) time.Time {
	year, month, day := t.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, t.Location())
}

// RelativeDay returns the start of the day that is days calendar days away
// from now. Adding multiples of 24 hours instead would go wrong near
// midnight on days with a daylight saving time change (23 or 25 hours).
func RelativeDay(now time.Time, days int) time.Time {
	return StartOfDay(now).AddDate(0, 0, days)
}

// ParseDate reads a day, and returns its start; "now" gives now itself.
//
//	today, .            today
//	yesterday, tomorrow
//	-1, +2              days from today
//	7                   the 7th of this month
//	1102, 11-02         2 November of this year
//	20261102            2026-11-02
//	2026-11-02
func ParseDate(s string, now time.Time) (time.Time, error) {
	t, ok := parseDate(strings.TrimSpace(s), now)
	if !ok {
		return time.Time{}, fmt.Errorf("invalid date %q: %s", s, dateHelp)
	}
	return t, nil
}

func parseDate(s string, now time.Time) (time.Time, bool) {
	switch s {
	case "now":
		return now, true
	case "today", ".":
		return StartOfDay(now), true
	case "yesterday":
		return RelativeDay(now, -1), true
	case "tomorrow":
		return RelativeDay(now, 1), true
	}
	if relativeDayRE.MatchString(s) {
		days, err := strconv.Atoi(s)
		return RelativeDay(now, days), err == nil
	}
	if dayRE.MatchString(s) {
		return day(now.Year(), int(now.Month()), atoi(s), now.Location())
	}
	if m := monthDayRE.FindStringSubmatch(s); m != nil {
		return day(now.Year(), atoi(m[1]), atoi(m[2]), now.Location())
	}
	if m := compactDateRE.FindStringSubmatch(s); m != nil {
		return day(atoi(m[1]), atoi(m[2]), atoi(m[3]), now.Location())
	}
	if m := dateRE.FindStringSubmatch(s); m != nil {
		return day(atoi(m[1]), atoi(m[2]), atoi(m[3]), now.Location())
	}
	return time.Time{}, false
}

// ParseTime reads a time.
//
//	now
//	-15m, +1h30m        relative to now
//	8:15, 08:15:30      today
//	815, 0815           08:15 today
//	<day> <time>        a day as for ParseDate, a space or T, and a time,
//	                    e.g. "-1 815", ". 8:15", 2026-11-02T08:15
func ParseTime(s string, now time.Time) (time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "now" {
		return now.Truncate(time.Second), nil
	}
	// A duration has a unit, e.g. -15m. A number alone is a day or a time
	// (time.ParseDuration would take "0" and "-0").
	if d, err := time.ParseDuration(s); err == nil && strings.ContainsFunc(s, unicode.IsLetter) {
		return now.Add(d).Truncate(time.Second), nil
	}
	dayPart, clockPart, found := cut(s)
	// Do calendar arithmetic in UTC using today's local date. Local
	// midnight may not exist, even when the requested time does.
	year, month, d := now.Date()
	today := time.Date(year, month, d, 0, 0, 0, 0, time.UTC)
	date := today
	if found {
		var ok bool
		date, ok = parseDate(dayPart, today)
		if !ok {
			return time.Time{}, fmt.Errorf("invalid time %q: invalid day %q: %s", s, dayPart, dateHelp)
		}
	} else {
		clockPart = s
	}
	hour, minute, second, ok := clock(clockPart)
	if !ok {
		if found {
			return time.Time{}, fmt.Errorf("invalid time %q: invalid time of day %q: use e.g. 8:15, 08:15:30 or 0815", s, clockPart)
		}
		if _, ok := parseDate(s, today); ok {
			return time.Time{}, fmt.Errorf("invalid time %q: add the time of day, e.g. %q", s, s+" 8:15")
		}
		return time.Time{}, fmt.Errorf("invalid time %q: %s", s, timeHelp)
	}
	year, month, d = date.Date()
	t := time.Date(year, month, d, hour, minute, second, 0, now.Location())
	// time.Date silently shifts skipped times, sometimes by a whole day.
	y, mo, day := t.Date()
	h, min, sec := t.Clock()
	if y != year || mo != month || day != d || h != hour || min != minute || sec != second {
		return time.Time{}, fmt.Errorf("invalid time %q: this local time does not exist on %s", s, date.Format(time.DateOnly))
	}
	return t, nil
}

// cut splits s into a day and a time of day, at a space or a T.
func cut(s string) (dayPart, clockPart string, found bool) {
	if fields := strings.Fields(s); len(fields) == 2 {
		return fields[0], fields[1], true
	}
	return strings.Cut(s, "T")
}

// clock reads a time of day, without a date or time zone.
func clock(s string) (hour, minute, second int, ok bool) {
	if m := clockRE.FindStringSubmatch(s); m != nil {
		hour, minute = atoi(m[1]), atoi(m[2])
		if m[3] != "" {
			second = atoi(m[3])
		}
	} else if m := compactTimeRE.FindStringSubmatch(s); m != nil {
		hour, minute = atoi(m[1]), atoi(m[2])
	} else {
		return 0, 0, 0, false
	}
	return hour, minute, second, hour < 24 && minute < 60 && second < 60
}

// day returns the start of the given day, if it exists: 30 February
// doesn't become 2 March.
func day(year, month, d int, loc *time.Location) (time.Time, bool) {
	t := time.Date(year, time.Month(month), d, 0, 0, 0, 0, loc)
	return t, t.Year() == year && int(t.Month()) == month && t.Day() == d
}

// atoi converts digits that a regular expression has already checked.
func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}
