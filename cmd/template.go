// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package cmd

import (
	"fmt"
	"sort"
	"strings"

	"github.com/djlauk/punchcard/templates"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// templateCmd represents the template command
var templateCmd = &cobra.Command{
	Use:     "template",
	Aliases: []string{"t"},
	Short:   "Fill in recurring work from templates in the config file",
	Long: `Templates are named lists of weekly recurring entries, defined in the
config file, e.g.

templates:
  workweek:
    - weekday: monday
      start: "07:15"
      end: "07:30"
      project: work.teaching
      message: setup classroom
      reference: room 12      # optional`,
}

// templateListCmd represents the template list command
var templateListCmd = &cobra.Command{
	Use:   "list",
	Short: "List the templates from the config file",
	RunE: func(cmd *cobra.Command, args []string) error {
		all, err := templates.Load(viper.GetViper())
		if err != nil {
			return err
		}
		names := make([]string, 0, len(all))
		for name := range all {
			names = append(names, name)
		}
		sort.Strings(names)
		fmt.Println(csvRow("Name", "Entries", "Weekdays"))
		for _, name := range names {
			var weekdays []string
			seen := make(map[string]bool)
			for _, te := range all[name] {
				day := strings.ToLower(te.Weekday)
				if !seen[day] {
					seen[day] = true
					weekdays = append(weekdays, day)
				}
			}
			fmt.Println(csvRow(name, fmt.Sprint(len(all[name])), strings.Join(weekdays, ",")))
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(templateCmd)
	templateCmd.AddCommand(templateListCmd)
}
