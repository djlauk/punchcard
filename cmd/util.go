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
	"github.com/djlauk/punchcard/report"
	"github.com/djlauk/punchcard/timeinput"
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

// timeFlagHelp describes the times parseTime accepts, for the help of flags.
const timeFlagHelp = `now, a time like 8:15 or 0815 (today), a day and a time like "-1 815" (yesterday) or 2026-11-02T08:15, or relative like -15m`

// parseTime reads a time given on the command line, see
// timeinput.ParseTime. Times are stored exactly (to the second); rounding
// is applied when reporting, see report.Round.
func parseTime(s string) (time.Time, error) {
	return timeinput.ParseTime(s, time.Now().Local())
}

// parseDate reads a day given on the command line, see timeinput.ParseDate.
func parseDate(s string) (time.Time, error) {
	return timeinput.ParseDate(s, time.Now().Local())
}

// roundingStep returns the duration configured in report.roundTo,
// or 0 if rounding is not configured.
func roundingStep() (time.Duration, error) {
	return report.ParseRoundTo(viper.GetString("report.roundTo"))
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
	return report.Round(entries, step), nil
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
