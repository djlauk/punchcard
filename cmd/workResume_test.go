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

	"github.com/djlauk/punchcard/data"
)

var resumeTestData = data.PunchcardData{
	Entries: data.WorkLog{
		{Project: "alpha", Message: "first"},
		{Project: "beta", Message: "second"},
		{Project: "alpha", Message: "third"},
		{Project: "gamma", Message: "fourth"},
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
		{"entry with id 0", "", 0, "first"},
		{"entry with id 2", "", 2, "third"},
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
		{"id out of range", "", 4},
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
