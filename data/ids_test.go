// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package data

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func ids(entries WorkLog) []int {
	var result []int
	for _, e := range entries {
		result = append(result, e.ID)
	}
	return result
}

func TestAddEntryAssignsNextID(t *testing.T) {
	pcd := overlapTestData() // ids 1 and 2
	pcd.Entries[0].ID = 7    // the highest id counts, not the number of entries
	e := entry(at(8, 0), at(9, 0))
	e.ID = 1 // ignored: new entries always get a new id
	if err := pcd.AddEntry(e); err != nil {
		t.Fatal(err)
	}
	if e.ID != 8 {
		t.Errorf("expected the added entry to get id 8, got %d", e.ID)
	}
	// sorted by start, so the new entry comes first
	if val := ids(pcd.Entries); val[0] != 8 || val[1] != 7 || val[2] != 2 {
		t.Errorf("expected ids [8 7 2], got %v", val)
	}
}

func TestRunningEntryGetsIDWhenFinished(t *testing.T) {
	pcd := overlapTestData()
	resumed := pcd.Entries[0] // a copy of entry 1, as `work resume` makes it
	resumed.Start, resumed.End = at(13, 0), time.Time{}
	if err := pcd.SetCurrent(&resumed); err != nil {
		t.Fatal(err)
	}
	if pcd.Current.ID != 0 {
		t.Errorf("running entry: expected no id, got %d", pcd.Current.ID)
	}
	if err := pcd.FinishCurrent(at(14, 0)); err != nil {
		t.Fatal(err)
	}
	if last := pcd.GetLastEntry(); last.ID != 3 {
		t.Errorf("finished entry: expected id 3, got %d", last.ID)
	}
}

func TestGetEntryFindsByID(t *testing.T) {
	pcd := overlapTestData()
	pcd.Entries[0].ID, pcd.Entries[1].ID = 5, 3
	if e := pcd.GetEntry(3); e == nil || e.Message != "second" {
		t.Errorf("expected entry \"second\", got %v", e)
	}
	if e := pcd.GetEntry(0); e != nil {
		t.Errorf("id 0: expected no entry, got %v", e)
	}
}

func readTestData(t *testing.T, entries string) (*PunchcardData, error) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "data.yaml")
	content := "projects:\n  a: {name: a}\nentries:\n" + entries
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return ReadData(path)
}

func TestReadDataAssignsMissingIDs(t *testing.T) {
	pcd, err := readTestData(t, `
- {start: 2020-03-24T13:00:00+01:00, end: 2020-03-24T14:00:00+01:00, project: a, message: third}
- {id: 4, start: 2020-03-24T11:00:00+01:00, end: 2020-03-24T12:00:00+01:00, project: a, message: second}
- {start: 2020-03-24T09:00:00+01:00, end: 2020-03-24T10:00:00+01:00, project: a, message: first}
`)
	if err != nil {
		t.Fatal(err)
	}
	// entries without id get the next ids, in the order of their start
	if val := ids(pcd.Entries); val[0] != 5 || val[1] != 4 || val[2] != 6 {
		t.Errorf("expected ids [5 4 6], got %v", val)
	}
}

func TestReadDataRejectsInvalidIDs(t *testing.T) {
	cases := map[string]string{
		"duplicate": `
- {id: 1, start: 2020-03-24T09:00:00+01:00, end: 2020-03-24T10:00:00+01:00, project: a, message: first}
- {id: 1, start: 2020-03-24T11:00:00+01:00, end: 2020-03-24T12:00:00+01:00, project: a, message: copied}
`,
		"invalid": `
- {id: -1, start: 2020-03-24T09:00:00+01:00, end: 2020-03-24T10:00:00+01:00, project: a, message: first}
`,
	}
	for name, entries := range cases {
		_, err := readTestData(t, entries)
		if err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%s: expected an error, got %v", name, err)
		}
	}
}

func TestWriteDataKeepsIDs(t *testing.T) {
	pcd := overlapTestData()
	pcd.Entries[0].ID, pcd.Entries[1].ID = 9, 4
	path := filepath.Join(t.TempDir(), "data.yaml")
	if err := WriteData(path, pcd); err != nil {
		t.Fatal(err)
	}
	read, err := ReadData(path)
	if err != nil {
		t.Fatal(err)
	}
	if val := ids(read.Entries); val[0] != 9 || val[1] != 4 {
		t.Errorf("expected ids [9 4], got %v", val)
	}
}
