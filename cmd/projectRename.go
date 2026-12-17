// SPDX-FileCopyrightText: 2020 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package cmd

import (
	"github.com/spf13/cobra"
)

// projectRenameCmd represents the projectRename command
var projectRenameCmd = &cobra.Command{
	Use:   "rename",
	Short: "Rename a project",
	RunE: func(cmd *cobra.Command, args []string) error {
		project, err := cmd.Flags().GetString("project")
		if err != nil {
			return err
		}
		newName, err := cmd.Flags().GetString("new-name")
		if err != nil {
			return err
		}
		pcd, err := readData()
		if err != nil {
			return err
		}
		if err := pcd.RenameProject(project, newName); err != nil {
			return err
		}
		return writeData(pcd)
	},
}

func init() {
	projectCmd.AddCommand(projectRenameCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// projectRenameCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// projectRenameCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
	projectRenameCmd.Flags().String("project", "", "Name of the project to rename")
	projectRenameCmd.Flags().String("new-name", "", "New name of the project")

	projectRenameCmd.MarkFlagRequired("project")
	projectRenameCmd.MarkFlagRequired("new-name")
}
