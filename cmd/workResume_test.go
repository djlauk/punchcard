// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package cmd

import (
	"testing"

	"github.com/djlauk/punchcard/data"
)

var resumeTestData = data.PunchcardData{
	Entries: data.WorkLog{
		{ID: 3, Project: "alpha", Message: "first"},
		{ID: 1, Project: "beta", Message: "second"},
		{ID: 4, Project: "alpha", Message: "third"},
		{ID: 2, Project: "gamma", Message: "fourth"},
	},
}

func TestFindEntryToResume(t *testing.T) {
	cases := []struct {
		name     string
		project  string
		id       int
		expected string
	}{
		{"last entry by default", "", -1, "fourth"},
		{"entry with id 1", "", 1, "second"},
		{"entry with id 4", "", 4, "third"},
		{"last entry of project", "alpha", -1, "third"},
	}
	for _, c := range cases {
		entry, err := findEntryToResume(&resumeTestData, c.project, c.id)
		if err != nil {
			t.Errorf("%s: unexpected error: %v", c.name, err)
			continue
		}
		if entry.Message != c.expected {
			t.Errorf("%s: expected %q, got %q", c.name, c.expected, entry.Message)
		}
	}
}

func TestFindEntryToResumeErrors(t *testing.T) {
	cases := []struct {
		name    string
		project string
		id      int
	}{
		{"project and id", "alpha", 0},
		{"unknown id", "", 5},
		{"id 0", "", 0},
		{"unknown project", "delta", -1},
	}
	for _, c := range cases {
		if _, err := findEntryToResume(&resumeTestData, c.project, c.id); err == nil {
			t.Errorf("%s: expected error", c.name)
		}
	}
	if _, err := findEntryToResume(&data.PunchcardData{}, "", -1); err == nil {
		t.Error("empty log: expected error")
	}
}
