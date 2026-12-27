// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package data

import (
	"errors"
	"testing"
	"time"
)

func runningData() (*PunchcardData, WorkLogEntry) {
	at := func(hour int) time.Time { return time.Date(2026, 12, 21, hour, 0, 0, 0, time.UTC) }
	running := WorkLogEntry{Start: at(11), Project: "a", Message: "z"}
	pcd := &PunchcardData{
		Projects: ProjectMap{"a": {Name: "a"}, "b": {Name: "b"}, "old": {Name: "old", Closed: true}},
		Entries:  WorkLog{{ID: 1, Start: at(8), End: at(9), Project: "a", Message: "x"}},
	}
	current := running
	pcd.Current = &current
	return pcd, running
}

func TestUpdateCurrent(t *testing.T) {
	pcd, old := runningData()
	updated := WorkLogEntry{Start: old.Start.Add(-time.Hour), Project: "b", Message: "corrected", Reference: "R"}
	if err := pcd.UpdateCurrent(&old, &updated); err != nil {
		t.Fatal(err)
	}
	if c := pcd.Current; c == nil || c.Project != "b" || c.Message != "corrected" || c.Reference != "R" || !c.Start.Equal(updated.Start) || !c.End.IsZero() {
		t.Errorf("expected the running entry corrected, still running, got %+v", c)
	}
	if len(pcd.Entries) != 1 {
		t.Errorf("expected the finished entries unchanged, got %+v", pcd.Entries)
	}
}

func TestUpdateCurrentKeepsAClosedProject(t *testing.T) {
	pcd, old := runningData()
	pcd.Current.Project = "old"
	old.Project = "old"
	updated := old
	updated.Message = "still closed"
	if err := pcd.UpdateCurrent(&old, &updated); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	updated.Project = "a"
	moved := *pcd.Current
	if err := pcd.UpdateCurrent(&moved, &updated); err != nil {
		t.Errorf("unexpected error moving to an open project: %v", err)
	}
	back := *pcd.Current
	updated.Project = "old"
	if err := pcd.UpdateCurrent(&back, &updated); err == nil {
		t.Error("expected an error moving to a closed project")
	}
}

func TestUpdateCurrentRefuses(t *testing.T) {
	pcd, old := runningData()
	outdated := old
	outdated.Message = "as it was before"
	valid := WorkLogEntry{Start: old.Start, Project: "a", Message: "m"}
	early := WorkLogEntry{Start: old.Start.Add(-150 * time.Minute), Project: "a", Message: "m"}
	empty := WorkLogEntry{Start: old.Start, Project: "a", Message: ""}

	if err := pcd.UpdateCurrent(&outdated, &valid); !errors.Is(err, ErrEntryChanged) {
		t.Errorf("outdated: expected ErrEntryChanged, got %v", err)
	}
	var overlap *OverlapError
	if err := pcd.UpdateCurrent(&old, &early); !errors.As(err, &overlap) || overlap.Entry.ID != 1 {
		t.Errorf("starting during entry 1: expected an overlap with it, got %v", err)
	}
	if err := pcd.UpdateCurrent(&old, &empty); err == nil {
		t.Error("expected an error for an empty description")
	}
	if pcd.Current.Message != "z" {
		t.Errorf("expected the running entry unchanged, got %+v", pcd.Current)
	}
	pcd.Current = nil
	if err := pcd.UpdateCurrent(&old, &valid); !errors.Is(err, ErrNotRunning) {
		t.Errorf("nothing running: expected ErrNotRunning, got %v", err)
	}
}
