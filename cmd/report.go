// SPDX-FileCopyrightText: 2020 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package cmd

import (
	"fmt"
	"strings"
	"time"

	"github.com/djlauk/punchcard/report"
	"github.com/spf13/cobra"
)

// reportCmd represents the report command
var reportCmd = &cobra.Command{
	Use:     "report",
	Aliases: []string{"r"},
	Short:   "Reporting related commands",
}

func init() {
	rootCmd.AddCommand(reportCmd)
	reportCmd.PersistentFlags().Bool("exact", false, "Report exact times, ignoring report.roundTo")

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// reportCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// reportCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}

// addPeriodFlag adds the --period flag to a report command.
func addPeriodFlag(cmd *cobra.Command) {
	cmd.Flags().String("period", "", "Report a period instead of --start and --end: "+strings.Join(report.Periods, ", "))
}

// reportRange returns the start (inclusive) and end (exclusive) of the
// report, from --period or from --start and --end.
func reportRange(cmd *cobra.Command) (time.Time, time.Time, error) {
	period, err := cmd.Flags().GetString("period")
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	if period != "" {
		if cmd.Flags().Changed("start") || cmd.Flags().Changed("end") {
			return time.Time{}, time.Time{}, fmt.Errorf("use either --period or --start and --end, not both")
		}
		return report.Period(period, time.Now())
	}
	strStart, err := cmd.Flags().GetString("start")
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	strEnd, err := cmd.Flags().GetString("end")
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	start, err := parseDate(strStart)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	end, err := parseDate(strEnd)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	return start, end, nil
}
