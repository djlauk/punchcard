// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package cmd

import (
	"fmt"
	"strings"
	"time"

	"github.com/djlauk/punchcard/report"
	"github.com/djlauk/punchcard/templates"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// templateApplyCmd represents the template apply command
var templateApplyCmd = &cobra.Command{
	Use:   "apply TEMPLATE",
	Short: "Add the entries of a template for a day or a period",
	Long: `Add the entries of a template for one day (--date) or a period
(--period). All entries are checked first, as if added by hand: projects
must exist and be open, and entries must not overlap existing ones. If any
check fails, nothing is added.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		start, end, err := templateRange(cmd)
		if err != nil {
			return err
		}
		dryRun, err := cmd.Flags().GetBool("dry-run")
		if err != nil {
			return err
		}
		template, err := templates.Find(viper.GetViper(), args[0])
		if err != nil {
			return err
		}
		entries, err := templates.Expand(template, start, end)
		if err != nil {
			return fmt.Errorf("template %s: %w", args[0], err)
		}
		if len(entries) == 0 {
			if end.Equal(start.AddDate(0, 0, 1)) {
				return fmt.Errorf("template %s has no entries for %s (%s)", args[0], formatDate(&start), strings.ToLower(start.Weekday().String()))
			}
			last := end.AddDate(0, 0, -1)
			return fmt.Errorf("template %s has no entries from %s to %s", args[0], formatDate(&start), formatDate(&last))
		}

		pcd, err := readData()
		if err != nil {
			return err
		}
		if err := templates.Add(pcd, entries); err != nil {
			return err
		}
		printEntryHeader()
		for _, e := range entries {
			printEntry(&e)
		}
		if dryRun {
			fmt.Println("\nDry run: nothing was saved.")
			return nil
		}
		return writeData(pcd)
	},
}

// templateRange returns the days to apply a template to, from --date or
// --period: start (inclusive) and end (exclusive).
func templateRange(cmd *cobra.Command) (time.Time, time.Time, error) {
	date, err := cmd.Flags().GetString("date")
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	period, err := cmd.Flags().GetString("period")
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	switch {
	case date != "" && period != "":
		return time.Time{}, time.Time{}, fmt.Errorf("use either --date or --period, not both")
	case date != "":
		day, err := parseDate(date)
		if err != nil {
			return time.Time{}, time.Time{}, err
		}
		day = report.StartOfDay(day)
		return day, day.AddDate(0, 0, 1), nil
	case period != "":
		return report.Period(period, time.Now())
	}
	return time.Time{}, time.Time{}, fmt.Errorf("give the day with --date, or the period with --period")
}

func init() {
	templateCmd.AddCommand(templateApplyCmd)
	templateApplyCmd.Flags().String("date", "", "Day to fill in: today (or .), yesterday, tomorrow, -1 or +1 (days from today), 7 (day of this month), 1102 or 11-02 (month and day), 20261102 or 2026-11-02")
	templateApplyCmd.Flags().String("period", "", "Period to fill in: "+strings.Join(report.Periods, ", "))
	templateApplyCmd.Flags().Bool("dry-run", false, "Show the entries that would be added, without saving them")
}
