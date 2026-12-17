// SPDX-FileCopyrightText: 2020 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package cmd

import (
	"github.com/spf13/cobra"
)

// workStopCmd represents the workStop command
var workStopCmd = &cobra.Command{
	Use:   "stop",
	Short: "Finish working",
	Long:  `Finish what you're currently working at. Commits the temporary entry to the log of work entries.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		str, err := cmd.Flags().GetString("time")
		if err != nil {
			return err
		}
		t, err := parseTime(str)
		if err != nil {
			return err
		}
		pcd, err := readData()
		if err != nil {
			return err
		}
		if err := pcd.FinishCurrent(t); err != nil {
			return err
		}
		return writeData(pcd)
	},
}

func init() {
	workCmd.AddCommand(workStopCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// workStopCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// workStopCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
	workStopCmd.Flags().StringP("time", "t", "now", "Time when work stopped: now, HH:MM[:SS] (today), YYYY-MM-DDTHH:MM[:SS] or relative like -15m")
}
