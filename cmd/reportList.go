// SPDX-FileCopyrightText: 2020 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package cmd

import (
	"fmt"

	"github.com/djlauk/punchcard/data"
	"github.com/spf13/cobra"
)

// reportListCmd represents the reportList command
var reportListCmd = &cobra.Command{
	Use:   "list",
	Short: "List entries from the work log",
	RunE: func(cmd *cobra.Command, args []string) error {
		strStart, err := cmd.Flags().GetString("start")
		if err != nil {
			return err
		}
		strEnd, err := cmd.Flags().GetString("end")
		if err != nil {
			return err
		}
		showAll, err := cmd.Flags().GetBool("all")
		if err != nil {
			return err
		}
		last, err := cmd.Flags().GetInt("last")
		if err != nil {
			return err
		}

		start, err := parseDate(strStart)
		if err != nil {
			return err
		}
		end, err := parseDate(strEnd)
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
		printEntryHeader()
		if showAll {
			last = len(entries)
		}
		if last > 0 {
			if last > len(entries) {
				last = len(entries)
			}
			for i := last; i > 0; i-- {
				idx := len(entries) - i
				entry := entries[idx]
				printEntry(idx, &entry)
			}
		} else {
			for idx, entry := range entries {
				if entry.Start.Before(start) || entry.Start.Equal(end) || entry.Start.After(end) {
					continue
				}
				printEntry(idx, &entry)
			}
		}
		return nil
	},
}

func printEntryHeader() {
	fmt.Println(`"Id";"Start";"End";"Hours";"Project";"Message";"Reference"`)
}

func printEntry(id int, entry *data.WorkLogEntry) {
	fmt.Println(csvRow(
		fmt.Sprint(id),
		formatDateTime(&entry.Start),
		formatDateTime(&entry.End),
		fmt.Sprintf("%.2f", entry.End.Local().Sub(entry.Start.Local()).Hours()),
		entry.Project,
		entry.Message,
		entry.Reference,
	))
}

func init() {
	reportCmd.AddCommand(reportListCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// reportListCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// reportListCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
	reportListCmd.Flags().String("start", "today", "Start of list (inclusive)")
	reportListCmd.Flags().String("end", "tomorrow", "End of list (exclusive)")
	reportListCmd.Flags().Int("last", 0, "Show last NUM entries")
	reportListCmd.Flags().BoolP("all", "a", false, "Show ALL entries")
}
