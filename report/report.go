// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

// Package report computes reports from the work log: periods, rounding,
// summaries and daily totals. Formatting the results is up to the caller.
package report

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/djlauk/punchcard/data"
)

// DateFormat is the format of the dates in DayHours.
const DateFormat = "2006-01-02"

// Periods are the names of the periods known to Period.
var Periods = []string{"today", "yesterday", "this-week", "last-week", "this-month", "last-month"}

// StartOfDay returns the local midnight at the start of t's day.
func StartOfDay(t time.Time) time.Time {
	y, m, d := t.Local().Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.Local)
}

// Period returns the start (inclusive) and end (exclusive) of a named
// period relative to now. Weeks start on Monday.
func Period(name string, now time.Time) (time.Time, time.Time, error) {
	today := StartOfDay(now)
	switch name {
	case "today":
		return PeriodOf(Day, today)
	case "yesterday":
		return PeriodOf(Day, today.AddDate(0, 0, -1))
	case "this-week":
		return PeriodOf(Week, today)
	case "last-week":
		return PeriodOf(Week, today.AddDate(0, 0, -7))
	case "this-month":
		return PeriodOf(Month, today)
	case "last-month":
		start, _, _ := PeriodOf(Month, today)
		return PeriodOf(Month, start.AddDate(0, -1, 0))
	}
	return time.Time{}, time.Time{}, fmt.Errorf("invalid period %q: use one of %s", name, strings.Join(Periods, ", "))
}

// The kinds of periods known to PeriodOf.
const (
	Day   = "day"
	Week  = "week"
	Month = "month"
)

// PeriodOf returns the start (inclusive) and end (exclusive) of the day,
// week or month that contains t. Weeks start on Monday.
func PeriodOf(kind string, t time.Time) (time.Time, time.Time, error) {
	day := StartOfDay(t)
	switch kind {
	case Day:
		return day, day.AddDate(0, 0, 1), nil
	case Week:
		monday := day.AddDate(0, 0, -((int(day.Weekday()) + 6) % 7))
		return monday, monday.AddDate(0, 0, 7), nil
	case Month:
		first := time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, time.Local)
		return first, first.AddDate(0, 1, 0), nil
	}
	return time.Time{}, time.Time{}, fmt.Errorf("invalid period %q: use %s, %s or %s", kind, Day, Week, Month)
}

// ParseRoundTo parses the report.roundTo setting: a duration like 15m, or
// empty for no rounding (0).
func ParseRoundTo(s string) (time.Duration, error) {
	if s == "" {
		return 0, nil
	}
	step, err := time.ParseDuration(s)
	if err != nil || step < 0 {
		return 0, fmt.Errorf("invalid report.roundTo %q in config: use a duration like 15m", s)
	}
	return step, nil
}

// Round returns a copy of entries with start and end rounded to the nearest
// multiple of step. Rounding the boundaries (not the durations) keeps
// adjacent entries adjacent, so no time is counted twice. A step of 0
// returns the entries unchanged.
func Round(entries data.WorkLog, step time.Duration) data.WorkLog {
	if step <= 0 {
		return entries
	}
	rounded := make(data.WorkLog, len(entries))
	for i, e := range entries {
		e.Start = e.Start.Round(step)
		e.End = e.End.Round(step)
		rounded[i] = e
	}
	return rounded
}

// InRange returns the entries starting from start (inclusive) to end
// (exclusive).
func InRange(entries data.WorkLog, start, end time.Time) data.WorkLog {
	var result data.WorkLog
	for _, e := range entries {
		if !e.Start.Before(start) && e.Start.Before(end) {
			result = append(result, e)
		}
	}
	return result
}

// Hours returns the duration of an entry in hours.
func Hours(e *data.WorkLogEntry) float64 {
	return e.End.Sub(e.Start).Hours()
}

// ProjectHours is a line of a Summary.
type ProjectHours struct {
	Project data.Project
	Hours   float64
	// Percent is the share of the Summary's Total.
	Percent float64
}

// Summary is the time spent per project.
type Summary struct {
	// Projects holds all projects, sorted by name, including those without
	// time.
	Projects []ProjectHours
	Total    float64
}

// Summarize sums up the hours per project of entries.
func Summarize(projects data.ProjectMap, entries data.WorkLog) (Summary, error) {
	hours := make(map[string]float64, len(projects))
	var summary Summary
	for i := range entries {
		e := &entries[i]
		if _, ok := projects[e.Project]; !ok {
			return Summary{}, fmt.Errorf("inconsistent data: work log refers to unknown project %s", e.Project)
		}
		hours[e.Project] += Hours(e)
		summary.Total += Hours(e)
	}
	names := make([]string, 0, len(projects))
	for name := range projects {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		summary.Projects = append(summary.Projects, ProjectHours{
			Project: projects[name],
			Hours:   hours[name],
			Percent: percentOf(hours[name], summary.Total),
		})
	}
	return summary, nil
}

// percentOf returns part as a percentage of total, or 0 if total is 0.
func percentOf(part float64, total float64) float64 {
	if total == 0 {
		return 0
	}
	return part * 100.0 / total
}

// DayHours is the time spent on one day.
type DayHours struct {
	// Date in DateFormat.
	Date  string
	Hours float64
}

// DailyTotals is the time spent per day.
type DailyTotals struct {
	// Days holds the days with time, sorted by date.
	Days  []DayHours
	Total float64
}

// Daily sums up the hours per day of entries. Entries spanning midnight
// count on each day.
func Daily(entries data.WorkLog) DailyTotals {
	hours := make(map[string]float64)
	var totals DailyTotals
	for _, e := range entries {
		for _, day := range SplitByDay(e.Start, e.End) {
			hours[day.Date] += day.Hours
			totals.Total += day.Hours
		}
	}
	dates := make([]string, 0, len(hours))
	for date := range hours {
		dates = append(dates, date)
	}
	sort.Strings(dates)
	for _, date := range dates {
		totals.Days = append(totals.Days, DayHours{Date: date, Hours: hours[date]})
	}
	return totals
}

// SplitByDay splits the time from start to end at every local midnight
// and returns the hours on each day.
func SplitByDay(start, end time.Time) []DayHours {
	var days []DayHours
	for t := start.Local(); t.Before(end); {
		next := StartOfDay(t).AddDate(0, 0, 1)
		if next.After(end) {
			next = end.Local()
		}
		days = append(days, DayHours{Date: t.Format(DateFormat), Hours: next.Sub(t).Hours()})
		t = next
	}
	return days
}
