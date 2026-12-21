// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package data

import (
	"errors"
	"slices"
	"testing"
	"time"
)

// updateTestData is overlapTestData (entry 1 09:00-10:00, entry 2
// 11:00-12:00) with a closed project.
func updateTestData() *PunchcardData {
	pcd := overlapTestData()
	pcd.Projects["old"] = Project{Name: "old", Closed: true}
	return pcd
}

func TestUpdateEntry(t *testing.T) {
	pcd := updateTestData()
	old := pcd.Entries[0]
	updated := old
	updated.Message = "changed"
	updated.ID = 99 // ignored: the id stays the same
	if err := pcd.UpdateEntry(&old, &updated); err != nil {
		t.Fatal(err)
	}
	if e := pcd.GetEntry(1); e == nil || e.Message != "changed" || !e.Start.Equal(old.Start) {
		t.Errorf("expected entry 1 with the new message, got %v", e)
	}
	if len(pcd.Entries) != 2 {
		t.Errorf("expected 2 entries, got %v", pcd.Entries)
	}
}

func TestUpdateEntryKeepsEntriesSorted(t *testing.T) {
	pcd := updateTestData()
	old := pcd.Entries[0]
	updated := old
	updated.Start, updated.End = at(13, 0), at(14, 0) // after entry 2
	if err := pcd.UpdateEntry(&old, &updated); err != nil {
		t.Fatal(err)
	}
	if val := ids(pcd.Entries); !slices.Equal(val, []int{2, 1}) {
		t.Errorf("expected ids [2 1], got %v", val)
	}
}

func TestUpdateEntryMayOverlapItself(t *testing.T) {
	pcd := updateTestData()
	old := pcd.Entries[0]
	updated := old
	updated.Start, updated.End = at(9, 30), at(10, 30) // overlaps only its old time
	if err := pcd.UpdateEntry(&old, &updated); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestUpdateEntryRejectsInvalidChanges(t *testing.T) {
	cases := map[string]func(e *WorkLogEntry){
		"overlaps another":    func(e *WorkLogEntry) { e.End = at(11, 30) },
		"overlaps running":    func(e *WorkLogEntry) { e.Start, e.End = at(12, 30), at(13, 30) },
		"into closed project": func(e *WorkLogEntry) { e.Project = "old" },
		"unknown project":     func(e *WorkLogEntry) { e.Project = "nope" },
		"empty message":       func(e *WorkLogEntry) { e.Message = "" },
		"empty end":           func(e *WorkLogEntry) { e.End = time.Time{} },
		"end before start":    func(e *WorkLogEntry) { e.End = at(8, 0) },
	}
	for name, change := range cases {
		pcd := updateTestData()
		pcd.Current = entry(at(13, 0), time.Time{})
		old := pcd.Entries[0]
		updated := old
		change(&updated)
		err := pcd.UpdateEntry(&old, &updated)
		if err == nil {
			t.Errorf("%s: expected error", name)
		}
		var overlap *OverlapError
		if name == "overlaps running" && (!errors.As(err, &overlap) || !overlap.Running) {
			t.Errorf("%s: expected an overlap with the running entry, got %v", name, err)
		}
		if !sameEntry(&pcd.Entries[0], &old) || len(pcd.Entries) != 2 {
			t.Errorf("%s: entries were changed despite the error: %v", name, pcd.Entries)
		}
	}
}

func TestUpdateEntryOfClosedProject(t *testing.T) {
	pcd := updateTestData()
	pcd.Entries[0].Project = "old"
	old := pcd.Entries[0]
	updated := old
	updated.Message = "corrected"
	if err := pcd.UpdateEntry(&old, &updated); err != nil {
		t.Errorf("same closed project: unexpected error: %v", err)
	}
	old = pcd.Entries[0]
	updated = old
	updated.Project = "a"
	if err := pcd.UpdateEntry(&old, &updated); err != nil {
		t.Errorf("from a closed to an open project: unexpected error: %v", err)
	}
}

func TestUpdateAndDeleteRejectStaleOrUnknownEntries(t *testing.T) {
	pcd := updateTestData()
	stale := pcd.Entries[0]
	stale.Message = "as seen before someone changed it"
	unknown := pcd.Entries[0]
	unknown.ID = 42

	updated := pcd.Entries[0]
	updated.Message = "changed"
	if err := pcd.UpdateEntry(&stale, &updated); !errors.Is(err, ErrEntryChanged) {
		t.Errorf("update stale: expected ErrEntryChanged, got %v", err)
	}
	if err := pcd.UpdateEntry(&unknown, &updated); !errors.Is(err, ErrEntryNotFound) {
		t.Errorf("update unknown: expected ErrEntryNotFound, got %v", err)
	}
	if err := pcd.DeleteEntry(&stale); !errors.Is(err, ErrEntryChanged) {
		t.Errorf("delete stale: expected ErrEntryChanged, got %v", err)
	}
	if err := pcd.DeleteEntry(&unknown); !errors.Is(err, ErrEntryNotFound) {
		t.Errorf("delete unknown: expected ErrEntryNotFound, got %v", err)
	}
	if pcd.Entries[0].Message != "first" || len(pcd.Entries) != 2 {
		t.Errorf("entries were changed despite the errors: %v", pcd.Entries)
	}
}

func TestDeleteEntry(t *testing.T) {
	pcd := updateTestData()
	old := pcd.Entries[0]
	if err := pcd.DeleteEntry(&old); err != nil {
		t.Fatal(err)
	}
	if val := ids(pcd.Entries); !slices.Equal(val, []int{2}) {
		t.Errorf("expected ids [2], got %v", val)
	}
}

func TestAddEntryRequiresEnd(t *testing.T) {
	pcd := updateTestData()
	if err := pcd.AddEntry(entry(at(13, 0), time.Time{})); err == nil {
		t.Error("expected error for an entry without end")
	}
}
