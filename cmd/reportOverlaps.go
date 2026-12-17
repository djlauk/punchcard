/*
Copyright © 2020 Daniel J. Lauk <daniel.lauk@gmail.com>

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU General Public License as published by
the Free Software Foundation, either version 3 of the License, or
(at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
GNU General Public License for more details.

You should have received a copy of the GNU General Public License
along with this program. If not, see <http://www.gnu.org/licenses/>.
*/

package cmd

import (
	"fmt"
	"sort"
	"strings"

	"github.com/djlauk/punchcard/data"
	"github.com/spf13/cobra"
)

// reportOverlapsCmd represents the reportOverlaps command
var reportOverlapsCmd = &cobra.Command{
	Use:   "overlaps",
	Short: "List work log entries that overlap each other",
	Long: `List work log entries that overlap each other, i.e. time that was
recorded more than once. New entries are checked when they are added;
this finds overlaps recorded before that check existed.

Always uses the exact recorded times.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		pcd, err := readData()
		if err != nil {
			return err
		}
		overlaps := data.FindOverlaps(pcd.Entries)
		if len(overlaps) == 0 {
			fmt.Println("No overlapping entries found.")
			return nil
		}
		printOverlaps(pcd.Entries, overlaps)
		return nil
	},
}

// printOverlaps prints every entry involved in an overlap, sorted by start,
// with the ids of the entries it overlaps.
func printOverlaps(entries data.WorkLog, overlaps []data.Overlap) {
	others := make(map[int][]int)
	for _, o := range overlaps {
		others[o.First] = append(others[o.First], o.Second)
		others[o.Second] = append(others[o.Second], o.First)
	}
	ids := make([]int, 0, len(others))
	for id := range others {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(a, b int) bool {
		return entries[ids[a]].Start.Before(entries[ids[b]].Start)
	})

	fmt.Println(csvRow("Id", "Start", "End", "Project", "Message", "Overlaps with"))
	for _, id := range ids {
		e := entries[id]
		sort.Ints(others[id])
		with := make([]string, len(others[id]))
		for i, other := range others[id] {
			with[i] = fmt.Sprint(other)
		}
		fmt.Println(csvRow(
			fmt.Sprint(id),
			formatDateTime(&e.Start),
			formatDateTime(&e.End),
			e.Project,
			e.Message,
			strings.Join(with, ","),
		))
	}
}

func init() {
	reportCmd.AddCommand(reportOverlapsCmd)
}
