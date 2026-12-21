// SPDX-FileCopyrightText: 2020 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package cmd

import (
	"fmt"
	"time"

	"github.com/djlauk/punchcard/report"
	"github.com/spf13/cobra"
)

var reportSummaryCmd = &cobra.Command{
	Use:   "summary",
	Short: "Print sum of hours per project and grand total",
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
		summary, err := report.Summarize(pcd.Projects, report.InRange(entries, start, end))
		if err != nil {
			return err
		}
		printSummary(&start, &end, summary)
		return nil
	},
}

func printSummary(start *time.Time, end *time.Time, summary report.Summary) {
	fmt.Printf("SUMMARY FOR %s - %s\n\n", formatDate(start), formatDate(end))
	fmt.Println(`"Project";"Reference";"Hours";"% total"`)
	for _, p := range summary.Projects {
		fmt.Println(csvRow(
			p.Project.Name,
			p.Project.Reference,
			fmt.Sprintf("%.2f", p.Hours),
			fmt.Sprintf("%.1f", p.Percent),
		))
	}
	fmt.Printf("\nTOTAL: %.2fh\n", summary.Total)
}

func init() {
	reportCmd.AddCommand(reportSummaryCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// reportSummaryCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// reportSummaryCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
	reportSummaryCmd.Flags().String("start", "today", "Start date of summary (inclusive)")
	reportSummaryCmd.Flags().String("end", "tomorrow", "End date of summary (exclusive)")
	addPeriodFlag(reportSummaryCmd)
}
