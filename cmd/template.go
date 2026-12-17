// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package cmd

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/djlauk/punchcard/data"
	"github.com/go-viper/mapstructure/v2"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// templateEntry is one entry of a template in the config file, e.g.
//
//	templates:
//	  workweek:
//	    - weekday: monday
//	      start: "07:15"
//	      end: "07:30"
//	      project: work.teaching
//	      message: setup classroom
type templateEntry struct {
	Weekday   string `mapstructure:"weekday"`
	Start     string `mapstructure:"start"`
	End       string `mapstructure:"end"`
	Project   string `mapstructure:"project"`
	Message   string `mapstructure:"message"`
	Reference string `mapstructure:"reference"`
}

// loadTemplates reads the templates from the config. Unknown fields are an
// error, so a typo doesn't silently drop a value.
func loadTemplates(v *viper.Viper) (map[string][]templateEntry, error) {
	templates := make(map[string][]templateEntry)
	err := v.UnmarshalKey("templates", &templates, func(c *mapstructure.DecoderConfig) {
		c.ErrorUnused = true
	})
	if err != nil {
		return nil, fmt.Errorf("reading templates from config: %w", err)
	}
	return templates, nil
}

// findTemplate returns the template with the given name. Names are not case
// sensitive, as the config keys aren't.
func findTemplate(v *viper.Viper, name string) ([]templateEntry, error) {
	templates, err := loadTemplates(v)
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
	for _, layout := range []string{TimeFormat, TimeFmtHHMM} {
		if len(s) == len(layout) {
			if t, err := time.Parse(layout, s); err == nil {
				hour, minute, second := t.Clock()
				return time.Date(day.Year(), day.Month(), day.Day(), hour, minute, second, 0, time.Local), nil
			}
		}
	}
	return time.Time{}, fmt.Errorf("invalid time %q: use HH:MM or HH:MM:SS", s)
}

// templateEntries returns the work log entries a template gives for the days
// from start (inclusive) to end (exclusive), sorted by start.
func templateEntries(template []templateEntry, start, end time.Time) ([]data.WorkLogEntry, error) {
	var entries []data.WorkLogEntry
	for day := startOfDay(start); day.Before(end); day = day.AddDate(0, 0, 1) {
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

// templateCmd represents the template command
var templateCmd = &cobra.Command{
	Use:     "template",
	Aliases: []string{"t"},
	Short:   "Fill in recurring work from templates in the config file",
	Long: `Templates are named lists of weekly recurring entries, defined in the
config file, e.g.

templates:
  workweek:
    - weekday: monday
      start: "07:15"
      end: "07:30"
      project: work.teaching
      message: setup classroom
      reference: room 12      # optional`,
}

// templateListCmd represents the template list command
var templateListCmd = &cobra.Command{
	Use:   "list",
	Short: "List the templates from the config file",
	RunE: func(cmd *cobra.Command, args []string) error {
		templates, err := loadTemplates(viper.GetViper())
		if err != nil {
			return err
		}
		names := make([]string, 0, len(templates))
		for name := range templates {
			names = append(names, name)
		}
		sort.Strings(names)
		fmt.Println(csvRow("Name", "Entries", "Weekdays"))
		for _, name := range names {
			var weekdays []string
			seen := make(map[string]bool)
			for _, te := range templates[name] {
				day := strings.ToLower(te.Weekday)
				if !seen[day] {
					seen[day] = true
					weekdays = append(weekdays, day)
				}
			}
			fmt.Println(csvRow(name, fmt.Sprint(len(templates[name])), strings.Join(weekdays, ",")))
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(templateCmd)
	templateCmd.AddCommand(templateListCmd)
}
