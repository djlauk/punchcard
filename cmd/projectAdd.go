// SPDX-FileCopyrightText: 2020 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package cmd

import (
	"github.com/djlauk/punchcard/data"
	"github.com/spf13/cobra"
)

func projectFromFlags(cmd *cobra.Command) (*data.Project, error) {
	ref, err := cmd.Flags().GetString("reference")
	if err != nil {
		return nil, err
	}
	desc, err := cmd.Flags().GetString("description")
	if err != nil {
		return nil, err
	}
	name, err := cmd.Flags().GetString("name")
	if err != nil {
		return nil, err
	}
	p := data.Project{
		Name:        name,
		Description: desc,
		Reference:   ref,
		Closed:      false,
	}
	return &p, nil
}

// projectAddCmd represents the projectAdd command
var projectAddCmd = &cobra.Command{
	Use:   "add",
	Short: "Add another project",
	RunE: func(cmd *cobra.Command, args []string) error {
		p, err := projectFromFlags(cmd)
		if err != nil {
			return err
		}
		pcd, err := readData()
		if err != nil {
			return err
		}
		if err := pcd.AddProject(p); err != nil {
			return err
		}
		return writeData(pcd)
	},
}

func init() {
	projectCmd.AddCommand(projectAddCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// projectAddCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// projectAddCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
	projectAddCmd.Flags().String("name", "", "Name of the project")
	projectAddCmd.Flags().String("description", "", "Description of the project")
	projectAddCmd.Flags().String("reference", "", "External reference of the project")

	projectAddCmd.MarkFlagRequired("name")
}
