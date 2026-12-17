// SPDX-FileCopyrightText: 2020 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package cmd

import (
	"fmt"
	"time"

	"github.com/djlauk/punchcard/data"
	"github.com/spf13/cobra"
)

var project string
var message string
var reference string

func entryFromFlags(cmd *cobra.Command) (*data.WorkLogEntry, error) {
	entry := data.WorkLogEntry{}
	var err error
	if entry.Reference, err = cmd.Flags().GetString("reference"); err != nil {
		return nil, err
	}
	if entry.Message, err = cmd.Flags().GetString("message"); err != nil {
		return nil, err
	}
	if entry.Project, err = cmd.Flags().GetString("project"); err != nil {
		return nil, err
	}
	str, err := cmd.Flags().GetString("time")
	if err != nil {
		return nil, err
	}
	if entry.Start, err = parseTime(str); err != nil {
		return nil, err
	}
	return &entry, nil
}

// forgottenStopAfter is how long a running entry may get when it is
// finished implicitly, by starting or resuming other work. Anything longer
// is most likely a forgotten `work stop`.
const forgottenStopAfter = 12 * time.Hour

// checkForgottenStop returns an error if finishing the running entry at end
// would make it longer than forgottenStopAfter. `work stop` doesn't check
// this: there, the end time is given deliberately.
func checkForgottenStop(current *data.WorkLogEntry, end time.Time) error {
	if end.Sub(current.Start) <= forgottenStopAfter {
		return nil
	}
	return fmt.Errorf("still working on %q since %s (%dh ago); forgot to stop?",
		current.Project, current.Start.Local().Format(DateTimeFmtHHMM), int(time.Since(current.Start).Hours()))
}

// workStartCmd represents the workStart command
var workStartCmd = &cobra.Command{
	Use:   "start",
	Short: "Start recording work on a project",
	RunE: func(cmd *cobra.Command, args []string) error {
		entry, err := entryFromFlags(cmd)
		if err != nil {
			return err
		}
		pcd, err := readData()
		if err != nil {
			return err
		}
		if pcd.Current != nil {
			if err := checkForgottenStop(pcd.Current, entry.Start); err != nil {
				return err
			}
			if err := pcd.FinishCurrent(entry.Start); err != nil {
				return err
			}
		}
		if err := pcd.SetCurrent(entry); err != nil {
			return err
		}
		return writeData(pcd)
	},
}

func init() {
	workCmd.AddCommand(workStartCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// workStartCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// workStartCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
	workStartCmd.Flags().StringP("project", "p", "", "Name of the project")
	workStartCmd.Flags().StringP("message", "m", "", "Log message")
	workStartCmd.Flags().StringP("reference", "r", "", "External reference (e.g. URL, bug id, ...)")
	workStartCmd.Flags().StringP("time", "t", "now", "Time when work started: now, HH:MM[:SS] (today), YYYY-MM-DDTHH:MM[:SS] or relative like -15m")

	workStartCmd.MarkFlagRequired("project")
	workStartCmd.MarkFlagRequired("message")

}
