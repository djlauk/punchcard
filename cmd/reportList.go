/*
Copyright © 2020 Daniel J. Lauk <daniel.lauk@gmail.com>

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU General Public License as published by
the Free Software Foundation, either version 3 of the License, or
(at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
GNU General Public License for more details.

You should have received a copy of the GNU General Public License
along with this program. If not, see <http://www.gnu.org/licenses/>.
*/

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
