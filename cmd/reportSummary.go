// SPDX-FileCopyrightText: 2020 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package cmd

import (
	"fmt"
	"sort"
	"time"

	"github.com/djlauk/punchcard/data"
	"github.com/spf13/cobra"
)

type summaryEntry struct {
	Project *data.Project
	Hours   float64
}

// reportSummaryCmd represents the reportSummary command
var reportSummaryCmd = &cobra.Command{
	Use:   "summary",
	Short: "Print sum of hours per project and grand total",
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
			summaryEntries := make(map[string]summaryEntry, 0)
			for name := range pcd.Projects {
				p := pcd.Projects[name]
				summaryEntries[name] = summaryEntry{
					Project: &p,
					Hours:   0,
				}
			}
			for _, entry := range entries {
				if entry.Start.Before(start) || entry.Start.Equal(end) || entry.Start.After(end) {
					continue
				}
				s, ok := summaryEntries[entry.Project]
				if !ok {
					return fmt.Errorf("inconsistent data: work log refers to unknown project %s", entry.Project)
				}
				s.Hours += entry.End.Local().Sub(entry.Start.Local()).Hours()
				summaryEntries[entry.Project] = s
			}
			printSummary(&start, &end, summaryEntries)
		}
		return nil
	},
}

func printSummary(start *time.Time, end *time.Time, entries map[string]summaryEntry) {
	fmt.Printf("SUMMARY FOR %s - %s\n\n", formatDate(start), formatDate(end))
	fmt.Println(`"Project";"Reference";"Hours";"% total"`)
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
		fmt.Println(csvRow(
			entry.Project.Name,
			entry.Project.Reference,
			fmt.Sprintf("%.2f", entry.Hours),
			fmt.Sprintf("%.1f", percentOf(entry.Hours, grandTotal)),
		))
	}
	fmt.Printf("\nTOTAL: %.2fh\n", grandTotal)
}

// percentOf returns part as a percentage of total, or 0 if total is 0.
func percentOf(part float64, total float64) float64 {
	if total == 0 {
		return 0
	}
	return part * 100.0 / total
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
}
