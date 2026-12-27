// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package server

import (
	"net/http"
	"testing"
)

// shownRunning returns the running entry of testData as the page shows it.
func shownRunning() entryJSON {
	return toEntryJSON(*testData().Current)
}

func TestUpdateRunning(t *testing.T) {
	s, path := newTestServer(t, testData())
	rec := do(s, "POST", "/api/update-running", body(t, map[string]any{
		"entry": shownRunning(), "project": "b", "message": " corrected ", "reference": "R", "start": today(11, 15),
	}))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if got := decode[entryJSON](t, rec); got.Message != "corrected" || got.End != nil {
		t.Errorf("expected the running entry as saved, got %+v", got)
	}
	c := readData(t, path).Current
	if c == nil || c.Project != "b" || c.Message != "corrected" || c.Reference != "R" || !c.Start.Equal(today(11, 15)) {
		t.Errorf("expected the running entry corrected, got %+v", c)
	}
}

func TestUpdateRunningRefuses(t *testing.T) {
	s, path := newTestServer(t, testData())
	outdated := shownRunning()
	outdated.Message = "as it was before"
	cases := []struct {
		name   string
		input  map[string]any
		status int
		code   string
	}{
		{"changed in the meantime", map[string]any{"entry": outdated, "project": "a", "message": "m", "start": today(11, 0)}, 409, "changed"},
		{"overlap", map[string]any{"entry": shownRunning(), "project": "a", "message": "m", "start": today(10, 30)}, 409, "overlap"},
		{"closed project", map[string]any{"entry": shownRunning(), "project": "old", "message": "m", "start": today(11, 0)}, 400, "invalid"},
		{"no start", map[string]any{"entry": shownRunning(), "project": "a", "message": "m"}, 400, "invalid"},
		{"an end", map[string]any{"entry": shownRunning(), "project": "a", "message": "m", "start": today(11, 0), "end": today(12, 0)}, 400, "invalid"},
	}
	for _, c := range cases {
		expectError(t, c.name, do(s, "POST", "/api/update-running", body(t, c.input)), c.status, c.code)
	}
	if c := readData(t, path).Current; c == nil || c.Message != "z" {
		t.Errorf("expected the running entry unchanged, got %+v", c)
	}
}

func TestUpdateRunningWithNothingRunning(t *testing.T) {
	pcd := testData()
	running := toEntryJSON(*pcd.Current)
	pcd.Current = nil
	s, _ := newTestServer(t, pcd)
	expectError(t, "not running", do(s, "POST", "/api/update-running", body(t, map[string]any{
		"entry": running, "project": "a", "message": "m", "start": today(11, 0),
	})), 409, "not-running")
}
