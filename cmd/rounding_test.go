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
	"testing"
	"time"

	"github.com/djlauk/punchcard/data"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func at(hour, minute, second int) time.Time {
	return time.Date(2020, 3, 24, hour, minute, second, 0, time.Local)
}

func TestRoundEntriesRoundsBoundaries(t *testing.T) {
	entries := data.WorkLog{
		{Project: "a", Start: at(9, 2, 0), End: at(10, 7, 0)},
		{Project: "b", Start: at(10, 7, 0), End: at(10, 8, 0)},
		{Project: "c", Start: at(10, 8, 0), End: at(11, 53, 0)},
	}
	rounded := roundEntries(entries, 15*time.Minute)

	expected := [][2]time.Time{
		{at(9, 0, 0), at(10, 0, 0)},
		{at(10, 0, 0), at(10, 15, 0)},
		{at(10, 15, 0), at(12, 0, 0)},
	}
	for i, e := range rounded {
		if !e.Start.Equal(expected[i][0]) || !e.End.Equal(expected[i][1]) {
			t.Errorf("entry %d incorrect, expected %v - %v, got %v - %v", i, expected[i][0], expected[i][1], e.Start, e.End)
		}
	}
	// Adjacent entries stay adjacent, so no time is counted twice.
	for i := 1; i < len(rounded); i++ {
		if !rounded[i-1].End.Equal(rounded[i].Start) {
			t.Errorf("entries %d and %d are no longer adjacent", i-1, i)
		}
	}
	// The stored entries are not modified.
	if !entries[0].Start.Equal(at(9, 2, 0)) {
		t.Errorf("roundEntries modified its input")
	}
}

func TestRoundEntriesWithoutStep(t *testing.T) {
	entries := data.WorkLog{{Project: "a", Start: at(9, 2, 3), End: at(10, 7, 8)}}
	rounded := roundEntries(entries, 0)
	if rounded[0] != entries[0] {
		t.Errorf("expected entries unchanged, got %v", rounded[0])
	}
}

func TestRoundingStep(t *testing.T) {
	defer viper.Set("roundTimestampsTo", nil)
	valid := map[string]time.Duration{"": 0, "15m": 15 * time.Minute, "6m": 6 * time.Minute, "0s": 0}
	for s, expected := range valid {
		viper.Set("roundTimestampsTo", s)
		step, err := roundingStep()
		if err != nil {
			t.Errorf("roundingStep(%q): unexpected error: %v", s, err)
		}
		if step != expected {
			t.Errorf("roundingStep(%q) incorrect, expected %v, got %v", s, expected, step)
		}
	}
	for _, s := range []string{"15", "quarter", "-15m"} {
		viper.Set("roundTimestampsTo", s)
		if _, err := roundingStep(); err == nil {
			t.Errorf("roundingStep(%q): expected error", s)
		}
	}
}

func TestReportEntriesHonorsExactFlag(t *testing.T) {
	viper.Set("roundTimestampsTo", "15m")
	defer viper.Set("roundTimestampsTo", nil)
	entries := data.WorkLog{{Project: "a", Start: at(9, 2, 0), End: at(10, 7, 0)}}

	for _, exact := range []bool{false, true} {
		cmd := &cobra.Command{}
		cmd.Flags().Bool("exact", exact, "")
		result, err := reportEntries(cmd, entries)
		if err != nil {
			t.Fatal(err)
		}
		expected := at(9, 0, 0)
		if exact {
			expected = at(9, 2, 0)
		}
		if !result[0].Start.Equal(expected) {
			t.Errorf("exact=%v: expected start %v, got %v", exact, expected, result[0].Start)
		}
	}
}
