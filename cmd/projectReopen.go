// SPDX-FileCopyrightText: 2020 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// projectReopenCmd represents the projectReopen command
var projectReopenCmd = &cobra.Command{
	Use:   "reopen",
	Short: "Reopen a project to allow recording of time",
	Long: `You can reopen a closed project in order to allow recording
of further work logs.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		pcd, err := readData()
		if err != nil {
			return err
		}
		name, err := cmd.Flags().GetString("name")
		if err != nil {
			return err
		}
		p, ok := pcd.Projects[name]
		if !ok {
			return fmt.Errorf("project not found: %s", name)
		}
		p.Closed = false
		pcd.Projects[name] = p
		return writeData(pcd)
	},
}

func init() {
	projectCmd.AddCommand(projectReopenCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// projectReopenCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// projectReopenCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
	projectReopenCmd.Flags().StringP("name", "n", "", "Name of the project")

	projectReopenCmd.MarkFlagRequired("name")
}
