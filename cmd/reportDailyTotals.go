// SPDX-FileCopyrightText: 2020 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package cmd

import (
	"fmt"
	"time"

	"github.com/djlauk/punchcard/report"
	"github.com/spf13/cobra"
)

// reportDailyTotals represents the reportDailyTotals command
var reportDailyTotalsCmd = &cobra.Command{
	Use:   "daily-totals",
	Short: "Print daily totals for a sequence of days and a grand total of all days together",
	RunE: func(cmd *cobra.Command, args []string) error {
		start, end, err := reportRange(cmd)
		if err != nil {
			return err
		}

		pcd, err := readData()
		if err != nil {
			return err
		}
		entries, err := reportEntries(cmd, pcd.Entries)
		if err != nil {
			return err
		}
		printDailyTotals(&start, &end, report.Daily(report.InRange(entries, start, end)))
		return nil
	},
}

func printDailyTotals(start *time.Time, end *time.Time, totals report.DailyTotals) {
	fmt.Printf("DAILY TOTALS FOR %s - %s\n\n", formatDate(start), formatDate(end))
	fmt.Println(`"Date";"Hours"`)
	for _, day := range totals.Days {
		fmt.Println(csvRow(day.Date, fmt.Sprintf("%.2f", day.Hours)))
	}
	fmt.Printf("\nTOTAL: %.2fh\n", totals.Total)
}

func init() {
	reportCmd.AddCommand(reportDailyTotalsCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// reportSummaryCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// reportSummaryCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
	reportDailyTotalsCmd.Flags().String("start", "today", "Start date of report (inclusive)")
	reportDailyTotalsCmd.Flags().String("end", "tomorrow", "End date of report (exclusive)")
	addPeriodFlag(reportDailyTotalsCmd)
}
