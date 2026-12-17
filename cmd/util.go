// SPDX-FileCopyrightText: 2020 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/djlauk/punchcard/data"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// DateTimeFormat is a ISO8601 conforming date time string
const DateTimeFormat = "2006-01-02T15:04:05"

// DateFormat is a ISO8601 conforming date string
const DateFormat = "2006-01-02"

// TimeFormat is a ISO8601 conforming time string
const TimeFormat = "15:04:05"

// TimeFmtHHMM is a time format with hours and minutes only
const TimeFmtHHMM = "15:04"

// DateTimeFmtHHMM is a date time format with hours and minutes only
const DateTimeFmtHHMM = "2006-01-02T15:04"

// expandHome replaces a leading "~" in path with the user's home directory.
func expandHome(path string) (string, error) {
	if path != "~" && !strings.HasPrefix(path, "~/") && !strings.HasPrefix(path, `~`+string(filepath.Separator)) {
		return path, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, path[1:]), nil
}

// csvRow formats fields as a row of semicolon separated values.
// Every field is quoted, quotes within fields are doubled (RFC 4180).
func csvRow(fields ...string) string {
	quoted := make([]string, len(fields))
	for i, f := range fields {
		quoted[i] = `"` + strings.ReplaceAll(f, `"`, `""`) + `"`
	}
	return strings.Join(quoted, ";")
}

func dataFilePath() (string, error) {
	path := viper.GetString("storage.data")
	if path == "" {
		return "", fmt.Errorf("no data file configured: set storage.data in the config file")
	}
	return expandHome(path)
}

// readData reads the data file. A data file that does not exist yet is not
// an error; empty data is returned instead.
func readData() (*data.PunchcardData, error) {
	dataFile, err := dataFilePath()
	if err != nil {
		return nil, err
	}
	if verbose {
		fmt.Printf("Reading data from %s\n", dataFile)
	}
	pcd, err := data.ReadData(dataFile)
	if err != nil {
		if !os.IsNotExist(err) {
			return nil, fmt.Errorf("reading data file %s: %w", dataFile, err)
		}
		if verbose {
			fmt.Println("Data file does not exist yet")
		}
	}
	return pcd, nil
}

func writeData(pcd *data.PunchcardData) error {
	dataFile, err := dataFilePath()
	if err != nil {
		return err
	}
	if verbose {
		fmt.Printf("Writing data to %s\n", dataFile)
	}
	if err = data.WriteData(dataFile, pcd); err != nil {
		return fmt.Errorf("writing data file %s: %w", dataFile, err)
	}
	return nil
}

func startOfDay(t time.Time) time.Time {
	y, m, d := t.Local().Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.Local)
}

func parseTime(s string) (time.Time, error) {
	// Times are stored exactly (to the second). Rounding is applied when
	// reporting, see roundEntries.
	if s == "now" {
		return time.Now().Local().Truncate(time.Second), nil
	}
	// maybe it's a duration (for a relative time stamp)
	d, err := time.ParseDuration(s)
	if err == nil {
		return time.Now().Local().Add(d).Truncate(time.Second), nil
	}
	// not a duration: a date and time, e.g. 2020-03-24T17:00
	for _, layout := range []string{DateTimeFormat, DateTimeFmtHHMM} {
		if len(s) == len(layout) {
			if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
				return t, nil
			}
		}
	}
	// or a time today, e.g. 17:00
	for _, layout := range []string{TimeFormat, TimeFmtHHMM} {
		if len(s) == len(layout) {
			if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
				hour, minute, second := t.Clock()
				year, month, day := time.Now().Date()
				return time.Date(year, month, day, hour, minute, second, 0, time.Local), nil
			}
		}
	}
	return time.Time{}, fmt.Errorf("invalid time %q: use \"now\", HH:MM[:SS] (today), YYYY-MM-DDTHH:MM[:SS] or a relative time like -15m", s)
}

// relativeDay returns the start of the day that is days calendar days
// away from now. Adding multiples of 24 hours instead would go wrong near
// midnight on days with a daylight saving time change (23 or 25 hours).
func relativeDay(now time.Time, days int) time.Time {
	return startOfDay(now).AddDate(0, 0, days)
}

func parseDate(s string) (time.Time, error) {
	if s == "now" {
		return time.Now().Local(), nil
	}
	if s == "today" {
		return startOfDay(time.Now().Local()), nil
	}
	if s == "tomorrow" {
		return relativeDay(time.Now(), 1), nil
	}
	if s == "yesterday" {
		return relativeDay(time.Now(), -1), nil
	}
	t, err := time.ParseInLocation(DateFormat, s, time.Local)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid date %q: use YYYY-MM-DD, \"today\", \"yesterday\", \"tomorrow\" or \"now\"", s)
	}
	return t, nil
}

// roundingStep returns the duration configured in report.roundTo,
// or 0 if rounding is not configured.
func roundingStep() (time.Duration, error) {
	s := viper.GetString("report.roundTo")
	if s == "" {
		return 0, nil
	}
	step, err := time.ParseDuration(s)
	if err != nil || step < 0 {
		return 0, fmt.Errorf("invalid report.roundTo %q in config: use a duration like 15m", s)
	}
	return step, nil
}

// roundEntries returns a copy of entries with start and end rounded to the
// nearest multiple of step. Rounding the boundaries (not the durations)
// keeps adjacent entries adjacent, so no time is counted twice.
// A step of 0 returns the entries unchanged.
func roundEntries(entries data.WorkLog, step time.Duration) data.WorkLog {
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

// reportEntries returns the entries to report on: rounded as configured,
// unless the --exact flag is given.
func reportEntries(cmd *cobra.Command, entries data.WorkLog) (data.WorkLog, error) {
	exact, err := cmd.Flags().GetBool("exact")
	if err != nil {
		return nil, err
	}
	if exact {
		return entries, nil
	}
	step, err := roundingStep()
	if err != nil {
		return nil, err
	}
	return roundEntries(entries, step), nil
}

func formatDate(t *time.Time) string {
	return t.Local().Format(DateFormat)
}

func formatDateTime(t *time.Time) string {
	return t.Local().Format(DateTimeFormat)
}

func zeroTime() time.Time {
	var t time.Time
	return t
}
