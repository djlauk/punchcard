// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package cmd

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/djlauk/punchcard/data"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

const templateConfig = `
templates:
  WorkWeek:
    - weekday: monday
      start: "07:15"
      end: "07:30"
      project: teaching
      message: setup classroom
    - weekday: Monday
      start: 07:30
      end: "11:45"
      project: teaching
      message: class A
      reference: room 12
    - weekday: tuesday
      start: "07:15"
      end: "07:30"
      project: teaching
      message: setup classroom
`

func configWith(t *testing.T, yaml string) *viper.Viper {
	t.Helper()
	v := viper.New()
	v.SetConfigType("yaml")
	if err := v.ReadConfig(strings.NewReader(yaml)); err != nil {
		t.Fatal(err)
	}
	return v
}

// 2020-01-06 is a Monday.
func monday(hour, minute int) time.Time {
	return time.Date(2020, 1, 6, hour, minute, 0, 0, time.Local)
}

func TestFindTemplate(t *testing.T) {
	v := configWith(t, templateConfig)
	template, err := findTemplate(v, "workweek") // names are not case sensitive
	if err != nil {
		t.Fatal(err)
	}
	if len(template) != 3 {
		t.Fatalf("expected 3 entries, got %d", len(template))
	}
	// unquoted 07:30 is read as text, too
	if template[1].Start != "07:30" || template[1].Reference != "room 12" {
		t.Errorf("entry 2 incorrect: %+v", template[1])
	}
	if _, err := findTemplate(v, "holidays"); err == nil {
		t.Error("expected error for an unknown template")
	}
}

func TestLoadTemplatesRejectsUnknownFields(t *testing.T) {
	v := configWith(t, `
templates:
  week:
    - weekday: monday
      start: "07:15"
      end: "07:30"
      project: teaching
      comment: setup classroom
`)
	_, err := loadTemplates(v)
	if err == nil || !strings.Contains(err.Error(), "comment") {
		t.Errorf("expected an error naming the unknown field, got %v", err)
	}
}

func TestTemplateEntries(t *testing.T) {
	template, err := findTemplate(configWith(t, templateConfig), "workweek")
	if err != nil {
		t.Fatal(err)
	}
	// one day: only that weekday's entries, on that date
	entries, err := templateEntries(template, monday(0, 0), monday(0, 0).AddDate(0, 0, 1))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 || !entries[0].Start.Equal(monday(7, 15)) || !entries[1].End.Equal(monday(11, 45)) {
		t.Errorf("Monday incorrect: %v", entries)
	}
	if entries[1].Reference != "room 12" {
		t.Errorf("reference not copied: %v", entries[1])
	}
	// a week: all entries, sorted
	entries, err = templateEntries(template, monday(0, 0), monday(0, 0).AddDate(0, 0, 7))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 3 || !entries[2].Start.Equal(monday(7, 15).AddDate(0, 0, 1)) {
		t.Errorf("week incorrect: %v", entries)
	}
	// a day without entries
	entries, err = templateEntries(template, monday(0, 0).AddDate(0, 0, 2), monday(0, 0).AddDate(0, 0, 3))
	if err != nil || len(entries) != 0 {
		t.Errorf("Wednesday: expected no entries, got %v, %v", entries, err)
	}
}

func TestTemplateEntriesRejectsInvalidValues(t *testing.T) {
	cases := map[string]templateEntry{
		"weekday": {Weekday: "mon", Start: "07:15", End: "07:30"},
		"start":   {Weekday: "monday", Start: "7:15", End: "07:30"},
		"end":     {Weekday: "monday", Start: "07:15", End: "25:00"},
	}
	for name, te := range cases {
		if _, err := templateEntries([]templateEntry{te}, monday(0, 0), monday(0, 0).AddDate(0, 0, 1)); err == nil {
			t.Errorf("invalid %s: expected error", name)
		}
	}
}

func TestAddTemplateEntries(t *testing.T) {
	newData := func() *data.PunchcardData {
		return &data.PunchcardData{
			Projects: data.ProjectMap{"teaching": {Name: "teaching"}, "old": {Name: "old", Closed: true}},
			Entries: data.WorkLog{
				{ID: 1, Project: "teaching", Message: "earlier", Start: monday(6, 0), End: monday(7, 0)},
			},
		}
	}
	template, err := findTemplate(configWith(t, templateConfig), "workweek")
	if err != nil {
		t.Fatal(err)
	}
	entries, err := templateEntries(template, monday(0, 0), monday(0, 0).AddDate(0, 0, 1))
	if err != nil {
		t.Fatal(err)
	}

	pcd := newData()
	if err := addTemplateEntries(pcd, entries); err != nil {
		t.Fatal(err)
	}
	// the template entries get ids, which are also set in entries
	if len(pcd.Entries) != 3 || pcd.Entries[2].ID != 3 || pcd.Entries[2].Message != "class A" || entries[1].ID != 3 {
		t.Errorf("entries incorrect: %v", pcd.Entries)
	}
	// applying again overlaps the entries just added
	err = addTemplateEntries(pcd, entries)
	var overlap *data.OverlapError
	if !errors.As(err, &overlap) || !strings.Contains(err.Error(), "setup classroom") {
		t.Errorf("applying twice: expected an overlap error naming the entry, got %v", err)
	}

	closed := []data.WorkLogEntry{{Project: "old", Message: "x", Start: monday(8, 0), End: monday(9, 0)}}
	if err := addTemplateEntries(newData(), closed); err == nil {
		t.Error("closed project: expected error")
	}
}

func TestTemplateRange(t *testing.T) {
	newCmd := func(date, period string) *cobra.Command {
		cmd := &cobra.Command{}
		cmd.Flags().String("date", date, "")
		cmd.Flags().String("period", period, "")
		return cmd
	}
	start, end, err := templateRange(newCmd("2020-01-06", ""))
	if err != nil || !start.Equal(monday(0, 0)) || !end.Equal(monday(0, 0).AddDate(0, 0, 1)) {
		t.Errorf("--date: got %v - %v, %v", start, end, err)
	}
	if _, _, err := templateRange(newCmd("", "this-week")); err != nil {
		t.Errorf("--period: unexpected error %v", err)
	}
	if _, _, err := templateRange(newCmd("today", "this-week")); err == nil {
		t.Error("--date and --period: expected error")
	}
	if _, _, err := templateRange(newCmd("", "")); err == nil {
		t.Error("neither --date nor --period: expected error")
	}
}

func TestAddTemplateEntriesAddsNothingOnError(t *testing.T) {
	// The saved entry overlaps the second template entry only.
	pcd := &data.PunchcardData{
		Projects: data.ProjectMap{"teaching": {Name: "teaching"}},
		Entries: data.WorkLog{
			{ID: 1, Project: "teaching", Message: "saved", Start: monday(9, 0), End: monday(10, 0)},
		},
	}
	entries := []data.WorkLogEntry{
		{Project: "teaching", Message: "earlier", Start: monday(7, 0), End: monday(8, 0)},
		{Project: "teaching", Message: "clash", Start: monday(9, 30), End: monday(10, 30)},
	}
	err := addTemplateEntries(pcd, entries)
	var overlap *data.OverlapError
	if !errors.As(err, &overlap) || overlap.Entry.ID != 1 {
		t.Errorf("expected an overlap with entry 1, got %v", err)
	}
	if len(pcd.Entries) != 1 {
		t.Errorf("entries were added despite the error: %v", pcd.Entries)
	}
}

func TestAddTemplateEntriesRejectsOverlapsWithinTheTemplate(t *testing.T) {
	pcd := &data.PunchcardData{Projects: data.ProjectMap{"teaching": {Name: "teaching"}}}
	entries := []data.WorkLogEntry{
		{Project: "teaching", Message: "a", Start: monday(7, 0), End: monday(8, 0)},
		{Project: "teaching", Message: "b", Start: monday(7, 30), End: monday(8, 30)},
	}
	if err := addTemplateEntries(pcd, entries); err == nil || !strings.Contains(err.Error(), "each other") {
		t.Errorf("expected an error about overlapping template entries, got %v", err)
	}
}
