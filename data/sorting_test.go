// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package data

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func messages(entries WorkLog) []string {
	var result []string
	for _, e := range entries {
		result = append(result, e.Message)
	}
	return result
}

func TestInsertEntryKeepsEntriesSorted(t *testing.T) {
	cases := map[string]struct {
		entry    WorkLogEntry
		expected []string
	}{
		"before":     {WorkLogEntry{Message: "new", Start: at(8, 0)}, []string{"new", "first", "second"}},
		"between":    {WorkLogEntry{Message: "new", Start: at(10, 30)}, []string{"first", "new", "second"}},
		"after":      {WorkLogEntry{Message: "new", Start: at(13, 0)}, []string{"first", "second", "new"}},
		"same start": {WorkLogEntry{Message: "new", Start: at(9, 0)}, []string{"first", "new", "second"}},
	}
	for name, c := range cases {
		pcd := overlapTestData() // first 09:00-10:00, second 11:00-12:00
		pcd.insertEntry(&c.entry)
		if val := messages(pcd.Entries); !slices.Equal(val, c.expected) {
			t.Errorf("%s: expected %v, got %v", name, c.expected, val)
		}
	}
}

func TestAddEntryInsertsEarlierEntryInPlace(t *testing.T) {
	pcd := overlapTestData()
	if err := pcd.AddEntry(entry(at(10, 0), at(11, 0))); err != nil {
		t.Fatal(err)
	}
	expected := []string{"first", "new", "second"}
	if val := messages(pcd.Entries); !slices.Equal(val, expected) {
		t.Errorf("expected %v, got %v", expected, val)
	}
	if last := pcd.GetLastEntry(); last.Message != "second" {
		t.Errorf("GetLastEntry: expected the latest entry by time, got %q", last.Message)
	}
}

func TestReadDataSortsEntries(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.yaml")
	unsorted := `projects:
  a: {name: a}
entries:
- {start: 2020-03-24T11:00:00+01:00, end: 2020-03-24T12:00:00+01:00, project: a, message: second}
- {start: 2020-03-24T13:00:00+01:00, end: 2020-03-24T14:00:00+01:00, project: a, message: third}
- {start: 2020-03-24T09:00:00+01:00, end: 2020-03-24T10:00:00+01:00, project: a, message: first}
`
	if err := os.WriteFile(path, []byte(unsorted), 0o600); err != nil {
		t.Fatal(err)
	}
	pcd, err := ReadData(path)
	if err != nil {
		t.Fatal(err)
	}
	expected := []string{"first", "second", "third"}
	if val := messages(pcd.Entries); !slices.Equal(val, expected) {
		t.Errorf("expected %v, got %v", expected, val)
	}
}
