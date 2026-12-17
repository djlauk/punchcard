// SPDX-FileCopyrightText: 2020 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package cmd

import (
	"fmt"
	"sort"
	"time"

	"github.com/spf13/cobra"
)

type dailyTotalEntry struct {
	Date  string
	Hours float64
}

// reportDailyTotals represents the reportDailyTotals command
var reportDailyTotalsCmd = &cobra.Command{
	Use:   "daily-totals",
	Short: "Print daily totals for a sequence of days and a grand total of all days together",
	RunE: func(cmd *cobra.Command, args []string) error {
		strStart, err := cmd.Flags().GetString("start")
		if err != nil {
			return err
		}
		strEnd, err := cmd.Flags().GetString("end")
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
		if strStart != "" && strEnd != "" {
			start, err := parseDate(strStart)
			if err != nil {
				return err
			}
			end, err := parseDate(strEnd)
			if err != nil {
				return err
			}
			reportEntries := make(map[string]dailyTotalEntry, 0)

			for _, entry := range entries {
				if entry.Start.Before(start) || entry.Start.Equal(end) || entry.Start.After(end) {
					continue
				}
				for _, day := range splitByDay(entry.Start, entry.End) {
					addToDailyTotal(reportEntries, day.Date, day.Hours)
				}
			}
			printDailyTotals(&start, &end, reportEntries)
		}
		return nil
	},
}

// splitByDay splits the time from start to end at every local midnight
// and returns the hours on each day.
func splitByDay(start, end time.Time) []dailyTotalEntry {
	var days []dailyTotalEntry
	for t := start.Local(); t.Before(end); {
		next := startOfDay(t).AddDate(0, 0, 1)
		if next.After(end) {
			next = end.Local()
		}
		days = append(days, dailyTotalEntry{Date: formatDate(&t), Hours: next.Sub(t).Hours()})
		t = next
	}
	return days
}

func addToDailyTotal(entries map[string]dailyTotalEntry, date string, hours float64) {
	entry, ok := entries[date]
	if !ok {
		entry = dailyTotalEntry{
			Date:  date,
			Hours: 0,
		}
	}
	entry.Hours += hours
	entries[date] = entry
}

func printDailyTotals(start *time.Time, end *time.Time, entries map[string]dailyTotalEntry) {
	fmt.Printf("DAILY TOTALS FOR %s - %s\n\n", formatDate(start), formatDate(end))
	fmt.Println(`"Date";"Hours"`)
	grandTotal := 0.0
	for _, entry := range entries {
		grandTotal += entry.Hours
	}
	keys := make([]string, 0, len(entries))
	for k := range entries {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		entry := entries[k]
		fmt.Println(csvRow(entry.Date, fmt.Sprintf("%.2f", entry.Hours)))
	}
	fmt.Printf("\nTOTAL: %.2fh\n", grandTotal)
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
}
