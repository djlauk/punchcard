// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package report

import (
	"testing"
	"time"
	_ "time/tzdata" // time zone data, independent of the machine

	"github.com/djlauk/punchcard/data"
)

func TestStartOfDay(t *testing.T) {
	val := StartOfDay(time.Date(2020, 3, 24, 9, 10, 11, 12, time.Local))
	expected := time.Date(2020, 3, 24, 0, 0, 0, 0, time.Local)
	if !val.Equal(expected) {
		t.Errorf("val incorrect, expected %v, got %v", expected, val)
	}
}

func TestPeriod(t *testing.T) {
	zurich, err := time.LoadLocation("Europe/Zurich")
	if err != nil {
		t.Fatal(err)
	}
	// StartOfDay works in time.Local.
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
		start, end, err := Period(c.period, c.now)
		if err != nil {
			t.Errorf("%s at %v: unexpected error: %v", c.period, c.now, err)
			continue
		}
		if !start.Equal(c.start) || !end.Equal(c.end) {
			t.Errorf("%s at %v: expected %v - %v, got %v - %v", c.period, c.now, c.start, c.end, start, end)
		}
	}
	if _, _, err := Period("next-week", at(2026, 12, 16, 15)); err == nil {
		t.Error("expected error for an unknown period")
	}
}

func TestPeriodOf(t *testing.T) {
	zurich, err := time.LoadLocation("Europe/Zurich")
	if err != nil {
		t.Fatal(err)
	}
	saved := time.Local
	time.Local = zurich
	defer func() { time.Local = saved }()

	day := func(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, zurich) }
	cases := []struct {
		kind       string
		t          time.Time
		start, end time.Time
	}{
		{Day, time.Date(2026, 12, 21, 23, 59, 0, 0, zurich), day(2026, 12, 21), day(2026, 12, 22)},
		// The day with the daylight saving time change: 25 hours.
		{Day, time.Date(2026, 10, 25, 12, 0, 0, 0, zurich), day(2026, 10, 25), day(2026, 10, 26)},
		// Thursday, 31 December: the week runs into the next year.
		{Week, day(2026, 12, 31), day(2026, 12, 28), day(2027, 1, 4)},
		{Week, day(2026, 12, 28), day(2026, 12, 28), day(2027, 1, 4)},
		{Week, day(2027, 1, 3), day(2026, 12, 28), day(2027, 1, 4)},
		{Month, day(2026, 2, 28), day(2026, 2, 1), day(2026, 3, 1)},
		{Month, day(2026, 12, 1), day(2026, 12, 1), day(2027, 1, 1)},
	}
	for _, c := range cases {
		start, end, err := PeriodOf(c.kind, c.t)
		if err != nil {
			t.Errorf("%s of %v: unexpected error: %v", c.kind, c.t, err)
			continue
		}
		if !start.Equal(c.start) || !end.Equal(c.end) {
			t.Errorf("%s of %v: expected %v - %v, got %v - %v", c.kind, c.t, c.start, c.end, start, end)
		}
	}
	if _, _, err := PeriodOf("year", day(2026, 12, 1)); err == nil {
		t.Error("expected error for an unknown kind")
	}
}

func at(hour, minute, second int) time.Time {
	return time.Date(2020, 3, 24, hour, minute, second, 0, time.Local)
}

func TestRoundRoundsBoundaries(t *testing.T) {
	entries := data.WorkLog{
		{Project: "a", Start: at(9, 2, 0), End: at(10, 7, 0)},
		{Project: "b", Start: at(10, 7, 0), End: at(10, 8, 0)},
		{Project: "c", Start: at(10, 8, 0), End: at(11, 53, 0)},
	}
	rounded := Round(entries, 15*time.Minute)

	expected := [][2]time.Time{
		{at(9, 0, 0), at(10, 0, 0)},
		{at(10, 0, 0), at(10, 15, 0)},
		{at(10, 15, 0), at(12, 0, 0)},
	}
	for i, e := range rounded {
		if !e.Start.Equal(expected[i][0]) || !e.End.Equal(expected[i][1]) {
			t.Errorf("entry %d incorrect, expected %v - %v, got %v - %v", i, expected[i][0], expected[i][1], e.Start, e.End)
		}
	}
	// Adjacent entries stay adjacent, so no time is counted twice.
	for i := 1; i < len(rounded); i++ {
		if !rounded[i-1].End.Equal(rounded[i].Start) {
			t.Errorf("entries %d and %d are no longer adjacent", i-1, i)
		}
	}
	// The stored entries are not modified.
	if !entries[0].Start.Equal(at(9, 2, 0)) {
		t.Errorf("Round modified its input")
	}
}

func TestRoundWithoutStep(t *testing.T) {
	entries := data.WorkLog{{Project: "a", Start: at(9, 2, 3), End: at(10, 7, 8)}}
	rounded := Round(entries, 0)
	if rounded[0] != entries[0] {
		t.Errorf("expected entries unchanged, got %v", rounded[0])
	}
}

func TestSplitByDay(t *testing.T) {
	day := func(d, hour, minute int) time.Time {
		return time.Date(2020, 1, d, hour, minute, 0, 0, time.Local)
	}
	cases := []struct {
		name       string
		start, end time.Time
		expected   []DayHours
	}{
		{"same day", day(2, 9, 0), day(2, 11, 30), []DayHours{{"2020-01-02", 2.5}}},
		{"one midnight", day(2, 22, 0), day(3, 1, 0), []DayHours{{"2020-01-02", 2}, {"2020-01-03", 1}}},
		{"forgotten over a weekend", day(6, 17, 0), day(9, 8, 0), []DayHours{
			{"2020-01-06", 7}, {"2020-01-07", 24}, {"2020-01-08", 24}, {"2020-01-09", 8},
		}},
		{"ends at midnight", day(2, 22, 0), day(3, 0, 0), []DayHours{{"2020-01-02", 2}}},
		{"starts at midnight", day(3, 0, 0), day(3, 2, 0), []DayHours{{"2020-01-03", 2}}},
		{"empty", day(2, 9, 0), day(2, 9, 0), nil},
	}
	for _, c := range cases {
		val := SplitByDay(c.start, c.end)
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

func TestPercentOf(t *testing.T) {
	cases := []struct {
		part, total, expected float64
	}{
		{1, 4, 25},
		{0, 4, 0},
		{0, 0, 0},
	}
	for _, c := range cases {
		val := percentOf(c.part, c.total)
		if val != c.expected {
			t.Errorf("percentOf(%v, %v) incorrect, expected %v, got %v", c.part, c.total, c.expected, val)
		}
	}
}

func TestParseRoundTo(t *testing.T) {
	valid := map[string]time.Duration{"": 0, "15m": 15 * time.Minute, "0s": 0}
	for s, expected := range valid {
		if step, err := ParseRoundTo(s); err != nil || step != expected {
			t.Errorf("ParseRoundTo(%q): expected %v, got %v, %v", s, expected, step, err)
		}
	}
	for _, s := range []string{"15", "quarter", "-15m"} {
		if _, err := ParseRoundTo(s); err == nil {
			t.Errorf("ParseRoundTo(%q): expected error", s)
		}
	}
}

// reportTestEntries are entries on 2020-01-02 and 2020-01-03, one of them
// spanning midnight.
func reportTestEntries() data.WorkLog {
	day := func(d, hour int) time.Time { return time.Date(2020, 1, d, hour, 0, 0, 0, time.Local) }
	return data.WorkLog{
		{ID: 1, Project: "a", Start: day(2, 9), End: day(2, 12)},
		{ID: 2, Project: "b", Start: day(2, 22), End: day(3, 1)},
		{ID: 3, Project: "a", Start: day(3, 9), End: day(3, 11)},
	}
}

func TestInRange(t *testing.T) {
	entries := reportTestEntries()
	jan := func(d int) time.Time { return time.Date(2020, 1, d, 0, 0, 0, 0, time.Local) }
	// an entry counts by its start: the one spanning midnight is in Jan 2
	if val := InRange(entries, jan(2), jan(3)); len(val) != 2 || val[0].ID != 1 || val[1].ID != 2 {
		t.Errorf("Jan 2: expected entries 1 and 2, got %v", val)
	}
	// start inclusive, end exclusive
	if val := InRange(entries, entries[2].Start, entries[2].Start.Add(time.Hour)); len(val) != 1 || val[0].ID != 3 {
		t.Errorf("from the start of entry 3: expected entry 3, got %v", val)
	}
	if val := InRange(entries, jan(1), entries[0].Start); len(val) != 0 {
		t.Errorf("until the start of entry 1: expected no entries, got %v", val)
	}
}

func TestSummarize(t *testing.T) {
	projects := data.ProjectMap{"b": {Name: "b"}, "a": {Name: "a"}, "c": {Name: "c"}}
	summary, err := Summarize(projects, reportTestEntries())
	if err != nil {
		t.Fatal(err)
	}
	expected := []ProjectHours{
		{Project: projects["a"], Hours: 5, Percent: 62.5},
		{Project: projects["b"], Hours: 3, Percent: 37.5},
		{Project: projects["c"], Hours: 0, Percent: 0},
	}
	if summary.Total != 8 || len(summary.Projects) != len(expected) {
		t.Fatalf("expected total 8 and %d projects, got %+v", len(expected), summary)
	}
	for i := range expected {
		if summary.Projects[i] != expected[i] {
			t.Errorf("project %d: expected %+v, got %+v", i, expected[i], summary.Projects[i])
		}
	}
	if _, err := Summarize(data.ProjectMap{"a": {Name: "a"}}, reportTestEntries()); err == nil {
		t.Error("unknown project: expected error")
	}
}

func TestDaily(t *testing.T) {
	totals := Daily(reportTestEntries())
	expected := []DayHours{{"2020-01-02", 5}, {"2020-01-03", 3}}
	if totals.Total != 8 || len(totals.Days) != len(expected) {
		t.Fatalf("expected total 8 and %d days, got %+v", len(expected), totals)
	}
	for i := range expected {
		if totals.Days[i] != expected[i] {
			t.Errorf("day %d: expected %v, got %v", i, expected[i], totals.Days[i])
		}
	}
}
