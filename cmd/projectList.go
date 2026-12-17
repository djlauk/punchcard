// SPDX-FileCopyrightText: 2020 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package cmd

import (
	"fmt"
	"sort"

	"github.com/spf13/cobra"
)

// projectListCmd represents the projectList command
var projectListCmd = &cobra.Command{
	Use:   "list",
	Short: "List projects",
	RunE: func(cmd *cobra.Command, args []string) error {
		withClosed, err := cmd.Flags().GetBool("with-closed")
		if err != nil {
			return err
		}
		pcd, err := readData()
		if err != nil {
			return err
		}
		keys := make([]string, 0, len(pcd.Projects))
		for k := range pcd.Projects {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		fmt.Printf("\"Name\";\"Description\";\"Reference\";\"Closed\"\n")
		for _, k := range keys {
			p := pcd.Projects[k]
			if p.Closed {
				if withClosed {
					fmt.Println(csvRow(p.Name, p.Description, p.Reference, fmt.Sprint(p.Closed)))
				}
				continue
			}
			fmt.Println(csvRow(p.Name, p.Description, p.Reference, fmt.Sprint(p.Closed)))
		}
		return nil
	},
}

func init() {
	projectCmd.AddCommand(projectListCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// projectListCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// projectListCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
	projectListCmd.Flags().Bool("with-closed", false, "Also list closed projects")
}
