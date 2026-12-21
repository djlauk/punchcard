// SPDX-FileCopyrightText: 2020 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package cmd

import (
	"fmt"
	"os"
	"time"

	"github.com/djlauk/punchcard/data"
	"github.com/djlauk/punchcard/report"
	"github.com/spf13/cobra"
)

// workStatusCmd represents the status command
var workStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Display what you are working on right now",
	Long:  `Displays what project you are working on, and what note you left.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		pcd, err := readData()
		if err != nil {
			return err
		}
		PrintStatus(pcd.Current, true)
		if pcd.Current != nil && startedOnEarlierDay(pcd.Current.Start, time.Now()) {
			fmt.Fprintf(os.Stderr, `
Warning: this started on an earlier day. If you forgot to stop it, stop it
at the right time: punchcard work stop -t %sTHH:MM
`, formatDate(&pcd.Current.Start))
		}
		return nil
	},
}

// startedOnEarlierDay reports whether start is on an earlier (local) day
// than now.
func startedOnEarlierDay(start, now time.Time) bool {
	return report.StartOfDay(start).Before(report.StartOfDay(now))
}

// PrintStatus will print the currently (incomplete)
func PrintStatus(e *data.WorkLogEntry, verbose bool) {
	//loc := time.Local
	if e == nil {
		if verbose {
			fmt.Println("Not working on anything right now")
		}
		return
	}
	fmt.Printf(`Started on:         %s (%s ago)
Project:            %s
Message:            %s
Reference:          %s
`, e.Start.Local().Format(DateTimeFormat), time.Since(e.Start.Local()).Round(time.Second), e.Project, e.Message, e.Reference)
}

func init() {
	workCmd.AddCommand(workStatusCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// workStatusCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// workStatusCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
