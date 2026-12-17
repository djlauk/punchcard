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

package data

import (
	"errors"
	"testing"
	"time"
)

func at(hour, minute int) time.Time {
	return time.Date(2020, 3, 24, hour, minute, 0, 0, time.Local)
}

// overlapTestData has entries 09:00-10:00 and 11:00-12:00.
func overlapTestData() *PunchcardData {
	pcd := newPunchcardData()
	pcd.Projects["a"] = Project{Name: "a"}
	pcd.Entries = WorkLog{
		{Project: "a", Message: "first", Start: at(9, 0), End: at(10, 0)},
		{Project: "a", Message: "second", Start: at(11, 0), End: at(12, 0)},
	}
	return pcd
}

func entry(start, end time.Time) *WorkLogEntry {
	return &WorkLogEntry{Project: "a", Message: "new", Start: start, End: end}
}

func TestAddEntryRejectsOverlaps(t *testing.T) {
	cases := map[string]*WorkLogEntry{
		"overlaps start": entry(at(8, 30), at(9, 30)),
		"overlaps end":   entry(at(9, 30), at(10, 30)),
		"contained":      entry(at(9, 15), at(9, 45)),
		"containing":     entry(at(8, 0), at(10, 30)),
		"identical":      entry(at(9, 0), at(10, 0)),
		"spans both":     entry(at(9, 30), at(11, 30)),
	}
	for name, e := range cases {
		pcd := overlapTestData()
		err := pcd.AddEntry(e)
		var overlap *OverlapError
		if !errors.As(err, &overlap) {
			t.Errorf("%s: expected OverlapError, got %v", name, err)
			continue
		}
		if overlap.Index != 0 {
			t.Errorf("%s: expected overlap with entry 0, got %d", name, overlap.Index)
		}
		if len(pcd.Entries) != 2 {
			t.Errorf("%s: entry was added despite the overlap", name)
		}
	}
}

func TestAddEntryAcceptsAdjacentAndGaps(t *testing.T) {
	cases := map[string]*WorkLogEntry{
		"right before": entry(at(8, 0), at(9, 0)),
		"right after":  entry(at(10, 0), at(11, 0)),
		"in the gap":   entry(at(10, 15), at(10, 45)),
		"later":        entry(at(13, 0), at(14, 0)),
	}
	for name, e := range cases {
		pcd := overlapTestData()
		if err := pcd.AddEntry(e); err != nil {
			t.Errorf("%s: unexpected error: %v", name, err)
		}
	}
}

func TestAddEntryRejectsOverlapWithRunningEntry(t *testing.T) {
	pcd := overlapTestData()
	pcd.Current = entry(at(13, 0), time.Time{})
	err := pcd.AddEntry(entry(at(14, 0), at(15, 0)))
	var overlap *OverlapError
	if !errors.As(err, &overlap) || overlap.Index != -1 {
		t.Errorf("expected OverlapError with the running entry, got %v", err)
	}
	if err := pcd.AddEntry(entry(at(12, 0), at(13, 0))); err != nil {
		t.Errorf("entry ending when the running entry started: unexpected error: %v", err)
	}
}

func TestSetCurrentRejectsOverlaps(t *testing.T) {
	pcd := overlapTestData()
	// A running entry is open-ended, so starting before an existing entry
	// ends overlaps it.
	if err := pcd.SetCurrent(entry(at(10, 30), time.Time{})); err == nil {
		t.Error("expected error when starting before an existing entry ends")
	}
	if pcd.Current != nil {
		t.Error("Current was set despite the overlap")
	}
	if err := pcd.SetCurrent(entry(at(12, 0), time.Time{})); err != nil {
		t.Errorf("starting right after the last entry: unexpected error: %v", err)
	}
}

func TestFinishCurrentRejectsOverlapAndKeepsCurrent(t *testing.T) {
	pcd := overlapTestData()
	// Started in the gap, but finished after the next entry began.
	pcd.Current = entry(at(10, 30), time.Time{})
	if err := pcd.FinishCurrent(at(11, 30)); err == nil {
		t.Error("expected error")
	}
	if pcd.Current == nil || !pcd.Current.End.IsZero() {
		t.Errorf("Current was modified despite the error: %v", pcd.Current)
	}
	if len(pcd.Entries) != 2 {
		t.Error("entry was added despite the overlap")
	}
	if err := pcd.FinishCurrent(at(11, 0)); err != nil {
		t.Errorf("finishing when the next entry starts: unexpected error: %v", err)
	}
}

func TestFindOverlaps(t *testing.T) {
	entries := WorkLog{
		{Start: at(9, 0), End: at(10, 0)},    // 0
		{Start: at(10, 0), End: at(11, 0)},   // 1: adjacent to 0, fine
		{Start: at(8, 0), End: at(12, 0)},    // 2: contains 0 and 1
		{Start: at(13, 0), End: at(14, 0)},   // 3: fine
		{Start: at(13, 30), End: at(13, 45)}, // 4: inside 3
	}
	expected := []Overlap{{2, 0}, {2, 1}, {3, 4}}
	val := FindOverlaps(entries)
	if len(val) != len(expected) {
		t.Fatalf("FindOverlaps incorrect, expected %v, got %v", expected, val)
	}
	for i := range val {
		if val[i] != expected[i] {
			t.Errorf("FindOverlaps incorrect, expected %v, got %v", expected, val)
		}
	}
	if val := FindOverlaps(overlapTestData().Entries); len(val) != 0 {
		t.Errorf("expected no overlaps, got %v", val)
	}
}
