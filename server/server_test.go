// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package server

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/djlauk/punchcard/data"
)

// testNow is the time of the tests: Monday afternoon.
var testNow = time.Date(2026, 12, 21, 15, 0, 0, 0, time.Local)

// today returns a time of testNow's day.
func today(hour, minute int) time.Time {
	return time.Date(2026, 12, 21, hour, minute, 0, 0, time.Local)
}

// testData has open projects a and b, a closed project, entries yesterday
// and today, and a running entry.
func testData() *data.PunchcardData {
	yesterday := func(hour int) time.Time { return today(hour, 0).AddDate(0, 0, -1) }
	return &data.PunchcardData{
		Projects: data.ProjectMap{
			"a":   {Name: "a", Description: "Project A"},
			"b":   {Name: "b", Description: "Project B", Reference: "B-1"},
			"old": {Name: "old", Closed: true},
		},
		Entries: data.WorkLog{
			{ID: 1, Start: yesterday(9), End: yesterday(10), Project: "a", Message: "x"},
			{ID: 2, Start: today(8, 0), End: today(9, 0), Project: "a", Message: "x"},
			{ID: 3, Start: today(9, 0), End: today(10, 0), Project: "old", Message: "closed work"},
			{ID: 4, Start: today(10, 0), End: today(11, 0), Project: "b", Message: "y", Reference: "r"},
		},
		Current: &data.WorkLogEntry{Start: today(11, 0), Project: "a", Message: "z"},
	}
}

// newTestServer returns a server on a data file with pcd; with nil, the
// data file doesn't exist yet.
func newTestServer(t *testing.T, pcd *data.PunchcardData) (*Server, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "data.yaml")
	if pcd != nil {
		if err := data.WriteData(path, pcd); err != nil {
			t.Fatal(err)
		}
	}
	s, err := New(Options{
		DataFile: path,
		Static:   fstest.MapFS{"index.html": {Data: []byte("<title>punchcard</title>")}},
		Now:      func() time.Time { return testNow },
		Log:      log.New(io.Discard, "", 0),
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s, path
}

// do sends a request as the browser would, from the web view itself.
func do(s *Server, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Host = "127.0.0.1:6006"
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	return rec
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("invalid JSON %q: %v", rec.Body.String(), err)
	}
	return v
}

func readData(t *testing.T, path string) *data.PunchcardData {
	t.Helper()
	pcd, err := data.ReadData(path)
	if err != nil {
		t.Fatal(err)
	}
	return pcd
}

// expectError checks an error response's status and code.
func expectError(t *testing.T, name string, rec *httptest.ResponseRecorder, status int, code string) apiError {
	t.Helper()
	if rec.Code != status {
		t.Errorf("%s: expected status %d, got %d: %s", name, status, rec.Code, rec.Body.String())
		return apiError{}
	}
	e := decode[apiError](t, rec)
	if e.Code != code || e.Error == "" {
		t.Errorf("%s: expected code %q with a message, got %+v", name, code, e)
	}
	return e
}

func TestNowWithoutDataFile(t *testing.T) {
	s, _ := newTestServer(t, nil)
	rec := do(s, "GET", "/api/now", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	// empty lists, not null, so the page needs no special cases
	expected := `{"running":null,"projects":[],"recent":[],"today":[]}`
	if got := strings.TrimSpace(rec.Body.String()); got != expected {
		t.Errorf("expected %s, got %s", expected, got)
	}
}

func TestNow(t *testing.T) {
	s, _ := newTestServer(t, testData())
	rec := do(s, "GET", "/api/now", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	now := decode[nowJSON](t, rec)
	if now.Running == nil || now.Running.Message != "z" || now.Running.End != nil || !now.Running.Start.Equal(today(11, 0)) {
		t.Errorf("running incorrect: %+v", now.Running)
	}
	if len(now.Projects) != 2 || now.Projects[0].Name != "a" || now.Projects[1].Reference != "B-1" {
		t.Errorf("expected the open projects a and b, got %+v", now.Projects)
	}
	// newest first; the closed project and duplicates are left out
	expectedRecent := []recentJSON{{"b", "y", "r"}, {"a", "x", ""}}
	if len(now.Recent) != len(expectedRecent) || now.Recent[0] != expectedRecent[0] || now.Recent[1] != expectedRecent[1] {
		t.Errorf("expected recent %v, got %v", expectedRecent, now.Recent)
	}
	var ids []int
	for _, e := range now.Today {
		ids = append(ids, e.ID)
	}
	if len(ids) != 3 || ids[0] != 2 || ids[2] != 4 {
		t.Errorf("expected today's entries 2, 3 and 4, got %v", ids)
	}
}

func TestRecentLeavesOutTheRunningCombination(t *testing.T) {
	pcd := testData()
	pcd.Current.Message, pcd.Current.Reference, pcd.Current.Project = "y", "r", "b"
	recent := recentEntries(pcd, recentCount)
	if len(recent) != 1 || recent[0].Message != "x" {
		t.Errorf("expected only a/x, got %v", recent)
	}
}

func TestStart(t *testing.T) {
	pcd := testData()
	pcd.Current = nil
	s, path := newTestServer(t, pcd)
	rec := do(s, "POST", "/api/start", `{"project": " b ", "message": " new work ", "reference": "R-7", "start": "2026-12-21T12:30:15+01:00"}`)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d: %s", rec.Code, rec.Body.String())
	}
	current := readData(t, path).Current
	start := time.Date(2026, 12, 21, 11, 30, 15, 0, time.UTC)
	if current == nil || current.Project != "b" || current.Message != "new work" || current.Reference != "R-7" || !current.Start.Equal(start) {
		t.Errorf("running entry incorrect: %+v", current)
	}
}

func TestStartNow(t *testing.T) {
	pcd := testData()
	pcd.Current = nil
	s, path := newTestServer(t, pcd)
	if rec := do(s, "POST", "/api/start", `{"project": "a", "message": "now"}`); rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d: %s", rec.Code, rec.Body.String())
	}
	if current := readData(t, path).Current; current == nil || !current.Start.Equal(testNow) {
		t.Errorf("expected a start at %v, got %+v", testNow, current)
	}
}

func TestStartSwitches(t *testing.T) {
	s, path := newTestServer(t, testData())
	rec := do(s, "POST", "/api/start", `{"project": "b", "message": "next", "start": "`+today(12, 0).Format(time.RFC3339)+`"}`)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d: %s", rec.Code, rec.Body.String())
	}
	pcd := readData(t, path)
	finished := pcd.GetLastEntry()
	if finished.Message != "z" || finished.ID != 5 || !finished.End.Equal(today(12, 0)) {
		t.Errorf("expected the running entry finished at 12:00 as entry 5, got %+v", finished)
	}
	if pcd.Current == nil || pcd.Current.Message != "next" {
		t.Errorf("expected the new entry running, got %+v", pcd.Current)
	}
}

func TestStartRefusesToSwitchFromAForgottenEntry(t *testing.T) {
	pcd := testData()
	pcd.Current.Start = today(11, 0).AddDate(0, 0, -2)
	s, path := newTestServer(t, pcd)
	rec := do(s, "POST", "/api/start", `{"project": "b", "message": "next"}`)
	e := expectError(t, "forgotten", rec, http.StatusConflict, "forgotten-stop")
	if e.Entry == nil || e.Entry.Message != "z" {
		t.Errorf("expected the running entry in the error, got %+v", e.Entry)
	}
	if current := readData(t, path).Current; current.Message != "z" {
		t.Errorf("data was changed despite the error: %+v", current)
	}
}

func TestStartRejectsInvalidInput(t *testing.T) {
	cases := map[string]string{
		"empty description": `{"project": "a", "message": " "}`,
		"unknown project":   `{"project": "nope", "message": "x"}`,
		"closed project":    `{"project": "old", "message": "x"}`,
		"unknown field":     `{"project": "a", "message": "x", "comment": "typo"}`,
		"not JSON":          `project=a`,
		"invalid time":      `{"project": "a", "message": "x", "start": "12:00"}`,
	}
	for name, body := range cases {
		pcd := testData()
		pcd.Current = nil
		s, path := newTestServer(t, pcd)
		expectError(t, name, do(s, "POST", "/api/start", body), http.StatusBadRequest, "invalid")
		if readData(t, path).Current != nil {
			t.Errorf("%s: data was changed despite the error", name)
		}
	}
}

func TestStartRejectsOverlaps(t *testing.T) {
	pcd := testData()
	pcd.Current = nil
	s, _ := newTestServer(t, pcd)
	rec := do(s, "POST", "/api/start", `{"project": "a", "message": "x", "start": "`+today(9, 30).Format(time.RFC3339)+`"}`)
	e := expectError(t, "overlap", rec, http.StatusConflict, "overlap")
	if e.Entry == nil || e.Entry.ID != 3 {
		t.Errorf("expected the overlap with entry 3, got %+v", e.Entry)
	}
}

func TestStop(t *testing.T) {
	s, path := newTestServer(t, testData())
	if rec := do(s, "POST", "/api/stop", ``); rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d: %s", rec.Code, rec.Body.String())
	}
	pcd := readData(t, path)
	if last := pcd.GetLastEntry(); pcd.Current != nil || last.Message != "z" || !last.End.Equal(testNow) {
		t.Errorf("expected the running entry finished now, got %+v, running %+v", last, pcd.Current)
	}
	expectError(t, "not running", do(s, "POST", "/api/stop", `{}`), http.StatusConflict, "not-running")
}

func TestStopAt(t *testing.T) {
	s, path := newTestServer(t, testData())
	rec := do(s, "POST", "/api/stop", `{"end": "`+today(12, 15).Format(time.RFC3339)+`"}`)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d: %s", rec.Code, rec.Body.String())
	}
	if last := readData(t, path).GetLastEntry(); !last.End.Equal(today(12, 15)) {
		t.Errorf("expected the end 12:15, got %+v", last)
	}
	s2, _ := newTestServer(t, testData())
	before := `{"end": "` + today(10, 0).Format(time.RFC3339) + `"}`
	expectError(t, "end before start", do(s2, "POST", "/api/stop", before), http.StatusBadRequest, "invalid")
}

func TestStaticFilesAndUnknownAPIRequests(t *testing.T) {
	s, _ := newTestServer(t, nil)
	if rec := do(s, "GET", "/", ""); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "<title>punchcard</title>") {
		t.Errorf("expected the index page, got %d: %s", rec.Code, rec.Body.String())
	}
	expectError(t, "unknown", do(s, "GET", "/api/nope", ""), http.StatusNotFound, "not-found")
	if rec := do(s, "GET", "/api/start", ""); rec.Code == http.StatusNoContent {
		t.Errorf("GET /api/start must not start anything")
	}
}

func TestGuard(t *testing.T) {
	s, _ := newTestServer(t, testData())
	request := func(method, host string, header map[string]string) int {
		req := httptest.NewRequest(method, "/api/stop", strings.NewReader(`{}`))
		req.Host = host
		for k, v := range header {
			req.Header.Set(k, v)
		}
		rec := httptest.NewRecorder()
		s.Handler().ServeHTTP(rec, req)
		return rec.Code
	}
	if code := request("POST", "evil.example:6006", nil); code != http.StatusForbidden {
		t.Errorf("foreign host (DNS rebinding): expected 403, got %d", code)
	}
	if code := request("POST", "127.0.0.1:6006", map[string]string{"Sec-Fetch-Site": "cross-site"}); code != http.StatusForbidden {
		t.Errorf("cross-site request: expected 403, got %d", code)
	}
	if code := request("POST", "127.0.0.1:6006", map[string]string{"Origin": "https://evil.example"}); code != http.StatusForbidden {
		t.Errorf("foreign origin: expected 403, got %d", code)
	}
	if code := request("POST", "localhost:6006", map[string]string{"Sec-Fetch-Site": "same-origin"}); code != http.StatusNoContent {
		t.Errorf("same-origin request: expected 204, got %d", code)
	}
}

func TestIsLoopbackHost(t *testing.T) {
	for host, expected := range map[string]bool{
		"127.0.0.1:6006": true, "localhost": true, "LocalHost:1": true, "[::1]:6006": true, "::1": true,
		"evil.example": false, "192.168.1.2:6006": false, "": false,
	} {
		if val := isLoopbackHost(host); val != expected {
			t.Errorf("%q: expected %v, got %v", host, expected, val)
		}
	}
}
