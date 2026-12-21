// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

// Package templates reads templates of weekly recurring entries from the
// config, and turns them into work log entries.
package templates

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/djlauk/punchcard/data"
	"github.com/djlauk/punchcard/report"
	"github.com/go-viper/mapstructure/v2"
	"github.com/spf13/viper"
)

// Entry is one entry of a template in the config file, e.g.
//
//	templates:
//	  workweek:
//	    - weekday: monday
//	      start: "07:15"
//	      end: "07:30"
//	      project: work.teaching
//	      message: setup classroom
type Entry struct {
	Weekday   string `mapstructure:"weekday"`
	Start     string `mapstructure:"start"`
	End       string `mapstructure:"end"`
	Project   string `mapstructure:"project"`
	Message   string `mapstructure:"message"`
	Reference string `mapstructure:"reference"`
}

// Load reads the templates from the config. Unknown fields are an error, so
// a typo doesn't silently drop a value.
func Load(v *viper.Viper) (map[string][]Entry, error) {
	templates := make(map[string][]Entry)
	err := v.UnmarshalKey("templates", &templates, func(c *mapstructure.DecoderConfig) {
		c.ErrorUnused = true
	})
	if err != nil {
		return nil, fmt.Errorf("reading templates from config: %w", err)
	}
	return templates, nil
}

// Find returns the template with the given name. Names are not case
// sensitive, as the config keys aren't.
func Find(v *viper.Viper, name string) ([]Entry, error) {
	templates, err := Load(v)
	if err != nil {
		return nil, err
	}
	template, ok := templates[strings.ToLower(name)]
	if !ok {
		return nil, fmt.Errorf("template not found: %s", name)
	}
	return template, nil
}

// parseWeekday parses an English weekday name, e.g. "monday".
func parseWeekday(s string) (time.Weekday, error) {
	for d := time.Sunday; d <= time.Saturday; d++ {
		if strings.EqualFold(s, d.String()) {
			return d, nil
		}
	}
	return 0, fmt.Errorf("invalid weekday %q: use monday, tuesday, ..., sunday", s)
}

// parseClock parses a time of day, HH:MM or HH:MM:SS, and returns it on day.
func parseClock(s string, day time.Time) (time.Time, error) {
	for _, layout := range []string{"15:04:05", "15:04"} {
		if len(s) == len(layout) {
			if t, err := time.Parse(layout, s); err == nil {
				hour, minute, second := t.Clock()
				return time.Date(day.Year(), day.Month(), day.Day(), hour, minute, second, 0, time.Local), nil
			}
		}
	}
	return time.Time{}, fmt.Errorf("invalid time %q: use HH:MM or HH:MM:SS", s)
}

// Expand returns the work log entries a template gives for the days from
// start (inclusive) to end (exclusive), sorted by start.
func Expand(template []Entry, start, end time.Time) ([]data.WorkLogEntry, error) {
	var entries []data.WorkLogEntry
	for day := report.StartOfDay(start); day.Before(end); day = day.AddDate(0, 0, 1) {
		for i, te := range template {
			weekday, err := parseWeekday(te.Weekday)
			if err != nil {
				return nil, fmt.Errorf("template entry %d: %w", i+1, err)
			}
			if weekday != day.Weekday() {
				continue
			}
			s, err := parseClock(te.Start, day)
			if err != nil {
				return nil, fmt.Errorf("template entry %d: start: %w", i+1, err)
			}
			e, err := parseClock(te.End, day)
			if err != nil {
				return nil, fmt.Errorf("template entry %d: end: %w", i+1, err)
			}
			entries = append(entries, data.WorkLogEntry{
				Start:     s,
				End:       e,
				Project:   te.Project,
				Message:   te.Message,
				Reference: te.Reference,
			})
		}
	}
	sort.SliceStable(entries, func(i, j int) bool { return entries[i].Start.Before(entries[j].Start) })
	return entries, nil
}

// Add adds entries to pcd, with the same checks as entries added by hand,
// and sets their ids. Errors name the entry that failed.
//
// All entries are checked before any is added, so nothing is added if one
// fails.
func Add(pcd *data.PunchcardData, entries []data.WorkLogEntry) error {
	describe := func(e data.WorkLogEntry) string {
		return fmt.Sprintf("%s %q", e.Start.Local().Format("2006-01-02T15:04"), e.Message)
	}
	if overlaps := data.FindOverlaps(entries); len(overlaps) > 0 {
		o := overlaps[0]
		return fmt.Errorf("template entries overlap each other: %s and %s", describe(entries[o.First]), describe(entries[o.Second]))
	}
	for _, e := range entries {
		if err := data.CheckEntry(&e, pcd.Projects); err != nil {
			return fmt.Errorf("%s: %w", describe(e), err)
		}
		if err := pcd.CheckOverlap(&e); err != nil {
			return fmt.Errorf("%s: %w", describe(e), err)
		}
	}
	for i := range entries {
		if err := pcd.AddEntry(&entries[i]); err != nil {
			return fmt.Errorf("%s: %w", describe(entries[i]), err)
		}
	}
	return nil
}
