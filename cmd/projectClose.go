// SPDX-FileCopyrightText: 2020 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// projectCloseCmd represents the projectClose command
var projectCloseCmd = &cobra.Command{
	Use:   "close",
	Short: "Close a project to stop accidental recording of time",
	Long: `You can close a project in order to prevent accidental
recording of further work logs.`,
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
		if pcd.Current != nil && pcd.Current.Project == name {
			return fmt.Errorf("cannot close project; it's currently being worked on")
		}
		p.Closed = true
		pcd.Projects[name] = p
		return writeData(pcd)
	},
}

func init() {
	projectCmd.AddCommand(projectCloseCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// projectCloseCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// projectCloseCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
	projectCloseCmd.Flags().StringP("name", "n", "", "Name of the project")

	projectCloseCmd.MarkFlagRequired("name")
}
