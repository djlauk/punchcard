// SPDX-FileCopyrightText: 2020 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var examplesText = `These are common example commands for use with punchcard:

# add a project so you can track time on it
punchcard project add --name 'skynet' --description 'ultimately powerful AI, what could go wrong?!'
punchcard project add --name 'email' --description 'non-project-related email'

# working on stuff
punchcard work start --project skynet --message 'Design app architecture'
# start again to change to a different thing
punchcard work start --project email --message 'Sift through inbox'
punchcard work status
punchcard work stop
# pick up where you left (using the same project and message)
# just like: punchcard work start --project email --message 'Sift through inbox'
punchcard work resume
# go back to work on the last task of project skynet
# just like: punchcard work start --project skynet --message 'Design app architecture'
punchcard work resume --project skynet
# forgot to stop yesterday? stop it at the right time, then carry on
punchcard work stop --time 2020-03-23T18:00
# short forms: 815 is 08:15 today, "-1 1800" is 18:00 yesterday
punchcard work start --project email --message 'Sift through inbox' --time 815
punchcard work stop --time "-1 1800"

# report a list of recorded times
punchcard report list --start 2020-03-01 --end 2020-03-02
punchcard report list --start 2020-03-01 --end 2020-04-01
punchcard report list --last 10

# report a summary: hours per project and total
punchcard report summary --start 2020-03-01 --end 2020-04-01

# reports for a period: today, yesterday, this-week, last-week, this-month, last-month
punchcard report summary --period last-month
punchcard report daily-totals --period this-week

# fill in recurring work from a template in the config file
punchcard template list
punchcard template apply workweek --date today --dry-run
punchcard template apply workweek --period last-week

# find time that was recorded more than once
punchcard report overlaps`

// examplesCmd represents the examples command
var examplesCmd = &cobra.Command{
	Use:   "examples",
	Short: "Show common examples of how to use punchcard",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println(examplesText)
	},
}

func init() {
	rootCmd.AddCommand(examplesCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// examplesCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// examplesCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
