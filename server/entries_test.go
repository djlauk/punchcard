// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package server

import (
	"encoding/json"
	"net/http"
	"reflect"
	"testing"
	"time"

	"github.com/djlauk/punchcard/data"
)

// body encodes v as the JSON body of a command.
func body(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func ids(entries []listEntryJSON) []int {
	result := []int{}
	for _, e := range entries {
		result = append(result, e.ID)
	}
	return result
}

func day(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.Local)
}

func TestEntriesOfAPeriod(t *testing.T) {
	s, _ := newTestServer(t, testData())
	cases := []struct {
		query      string
		start, end time.Time
		ids        []int
		running    bool
	}{
		// testNow is Monday, 21 December 2026; entry 1 is on Sunday.
		{"period=day", day(2026, 12, 21), day(2026, 12, 22), []int{2, 3, 4}, true},
		{"period=week&date=2026-12-23", day(2026, 12, 21), day(2026, 12, 28), []int{2, 3, 4}, true},
		{"period=week&date=-1", day(2026, 12, 14), day(2026, 12, 21), []int{1}, false},
		{"period=month&date=1205", day(2026, 12, 1), day(2027, 1, 1), []int{1, 2, 3, 4}, true},
		{"from=2026-12-20&to=2026-12-20", day(2026, 12, 20), day(2026, 12, 21), []int{1}, false},
		{"from=-1&to=.", day(2026, 12, 20), day(2026, 12, 22), []int{1, 2, 3, 4}, true},
		{"from=2026-11-01&to=2026-11-30", day(2026, 11, 1), day(2026, 12, 1), []int{}, false},
	}
	for _, c := range cases {
		rec := do(s, "GET", "/api/entries?"+c.query, "")
		if rec.Code != http.StatusOK {
			t.Errorf("%s: expected status 200, got %d: %s", c.query, rec.Code, rec.Body.String())
			continue
		}
		got := decode[entriesJSON](t, rec)
		if !got.Start.Equal(c.start) || !got.End.Equal(c.end) {
			t.Errorf("%s: expected %v - %v, got %v - %v", c.query, c.start, c.end, got.Start, got.End)
		}
		if !reflect.DeepEqual(ids(got.Entries), c.ids) {
			t.Errorf("%s: expected entries %v, got %v", c.query, c.ids, ids(got.Entries))
		}
		if (got.Running != nil) != c.running {
			t.Errorf("%s: expected running %v, got %+v", c.query, c.running, got.Running)
		}
	}
}

func TestEntriesTotalsAndProjects(t *testing.T) {
	s, _ := newTestServer(t, testData())
	got := decode[entriesJSON](t, do(s, "GET", "/api/entries?from=-1&to=.", ""))
	expected := []dayJSON{{"2026-12-20", 1}, {"2026-12-21", 3}}
	if !reflect.DeepEqual(got.Days, expected) || got.Total != 4 {
		t.Errorf("expected days %v and total 4, got %v and %v", expected, got.Days, got.Total)
	}
	var names []string
	for _, p := range got.Projects {
		names = append(names, p.Name)
	}
	if !reflect.DeepEqual(names, []string{"a", "b", "old"}) || !got.Projects[2].Closed {
		t.Errorf("expected all projects, the closed one marked, got %+v", got.Projects)
	}
}

func TestEntriesMarksClashes(t *testing.T) {
	pcd := testData()
	// Recorded before the check for overlaps existed.
	pcd.Entries = append(pcd.Entries, data.WorkLogEntry{ID: 5, Start: today(8, 30), End: today(9, 30), Project: "b", Message: "twice"})
	s, _ := newTestServer(t, pcd)
	got := decode[entriesJSON](t, do(s, "GET", "/api/entries?period=day", ""))
	overlaps := map[int][]int{}
	for _, e := range got.Entries {
		overlaps[e.ID] = []int{}
		for _, o := range e.Overlaps {
			overlaps[e.ID] = append(overlaps[e.ID], o.ID)
		}
	}
	expected := map[int][]int{2: {5}, 5: {2, 3}, 3: {5}, 4: {}}
	if !reflect.DeepEqual(overlaps, expected) {
		t.Errorf("expected %v, got %v", expected, overlaps)
	}
}

func TestEntriesRejectsInvalidRanges(t *testing.T) {
	s, _ := newTestServer(t, testData())
	for _, query := range []string{
		"", "period=year", "period=week&date=someday", "from=2026-12-01", "to=2026-12-01",
		"from=2026-12-02&to=2026-12-01", "from=x&to=.", "period=day&from=.&to=.",
	} {
		expectError(t, query, do(s, "GET", "/api/entries?"+query, ""), http.StatusBadRequest, "invalid")
	}
}

func TestAdd(t *testing.T) {
	s, path := newTestServer(t, testData())
	rec := do(s, "POST", "/api/add", body(t, map[string]any{
		"project": "b", "message": " forgotten ", "reference": "", "start": today(6, 0), "end": today(7, 30),
	}))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if got := decode[entryJSON](t, rec); got.ID != 5 || got.Message != "forgotten" {
		t.Errorf("expected the new entry with id 5, got %+v", got)
	}
	if e := readData(t, path).GetEntry(5); e == nil || !e.Start.Equal(today(6, 0)) || !e.End.Equal(today(7, 30)) {
		t.Errorf("expected entry 5 to be saved, got %+v", e)
	}
}

func TestAddRejectsInvalidInput(t *testing.T) {
	s, path := newTestServer(t, testData())
	cases := []struct {
		name   string
		input  map[string]any
		status int
		code   string
	}{
		{"no end", map[string]any{"project": "a", "message": "m", "start": today(6, 0)}, 400, "invalid"},
		{"closed project", map[string]any{"project": "old", "message": "m", "start": today(6, 0), "end": today(7, 0)}, 400, "invalid"},
		{"no description", map[string]any{"project": "a", "message": " ", "start": today(6, 0), "end": today(7, 0)}, 400, "invalid"},
		{"end before start", map[string]any{"project": "a", "message": "m", "start": today(7, 0), "end": today(6, 0)}, 400, "invalid"},
		{"overlap", map[string]any{"project": "a", "message": "m", "start": today(8, 30), "end": today(9, 30)}, 409, "overlap"},
		{"overlaps the running entry", map[string]any{"project": "a", "message": "m", "start": today(12, 0), "end": today(13, 0)}, 409, "overlap"},
		{"unknown field", map[string]any{"project": "a", "message": "m", "start": today(6, 0), "end": today(7, 0), "id": 9}, 400, "invalid"},
	}
	for _, c := range cases {
		expectError(t, c.name, do(s, "POST", "/api/add", body(t, c.input)), c.status, c.code)
	}
	if n := len(readData(t, path).Entries); n != 4 {
		t.Errorf("expected nothing saved, got %d entries", n)
	}
}

// shown returns entry id of testData as the page shows it.
func shown(t *testing.T, id int) entryJSON {
	t.Helper()
	e := testData().GetEntry(id)
	if e == nil {
		t.Fatalf("no entry %d", id)
	}
	return toEntryJSON(*e)
}

func TestUpdate(t *testing.T) {
	s, path := newTestServer(t, testData())
	rec := do(s, "POST", "/api/update", body(t, map[string]any{
		"entry": shown(t, 2), "project": "b", "message": "corrected", "reference": "R",
		"start": today(7, 45), "end": today(9, 0),
	}))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if got := decode[entryJSON](t, rec); got.ID != 2 || got.Message != "corrected" {
		t.Errorf("expected entry 2 as saved, got %+v", got)
	}
	e := readData(t, path).GetEntry(2)
	if e == nil || e.Project != "b" || e.Message != "corrected" || e.Reference != "R" || !e.Start.Equal(today(7, 45)) {
		t.Errorf("expected entry 2 to be corrected, got %+v", e)
	}
}

func TestUpdateKeepsAClosedProject(t *testing.T) {
	s, _ := newTestServer(t, testData())
	rec := do(s, "POST", "/api/update", body(t, map[string]any{
		"entry": shown(t, 3), "project": "old", "message": "still closed", "start": today(9, 0), "end": today(10, 0),
	}))
	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestUpdateRejectsOutdatedAndInvalidInput(t *testing.T) {
	s, path := newTestServer(t, testData())
	outdated := shown(t, 2)
	outdated.Message = "as it was before"
	gone := shown(t, 2)
	gone.ID = 99
	values := map[string]any{"project": "a", "message": "m", "start": today(8, 0), "end": today(9, 0)}
	with := func(entry entryJSON, changes map[string]any) map[string]any {
		result := map[string]any{"entry": entry}
		for k, v := range values {
			result[k] = v
		}
		for k, v := range changes {
			result[k] = v
		}
		return result
	}
	cases := []struct {
		name   string
		input  map[string]any
		status int
		code   string
	}{
		{"changed in the meantime", with(outdated, nil), 409, "changed"},
		{"deleted in the meantime", with(gone, nil), 404, "not-found"},
		{"overlap", with(shown(t, 2), map[string]any{"end": today(9, 30)}), 409, "overlap"},
		{"to a closed project", with(shown(t, 2), map[string]any{"project": "old"}), 400, "invalid"},
		{"no start", with(shown(t, 2), map[string]any{"start": nil}), 400, "invalid"},
	}
	for _, c := range cases {
		expectError(t, c.name, do(s, "POST", "/api/update", body(t, c.input)), c.status, c.code)
	}
	if e := readData(t, path).GetEntry(2); e == nil || e.Message != "x" || !e.End.Equal(today(9, 0)) {
		t.Errorf("expected entry 2 unchanged, got %+v", e)
	}
}

func TestDelete(t *testing.T) {
	s, path := newTestServer(t, testData())
	outdated := shown(t, 4)
	outdated.Reference = "other"
	expectError(t, "outdated", do(s, "POST", "/api/delete", body(t, map[string]any{"entry": outdated})), 409, "changed")
	if readData(t, path).GetEntry(4) == nil {
		t.Fatal("expected entry 4 to be kept")
	}

	rec := do(s, "POST", "/api/delete", body(t, map[string]any{"entry": shown(t, 4)}))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected status 204, got %d: %s", rec.Code, rec.Body.String())
	}
	if readData(t, path).GetEntry(4) != nil {
		t.Error("expected entry 4 to be deleted")
	}
	expectError(t, "again", do(s, "POST", "/api/delete", body(t, map[string]any{"entry": shown(t, 4)})), 404, "not-found")
}
