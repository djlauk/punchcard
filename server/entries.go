// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package server

import (
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/djlauk/punchcard/data"
	"github.com/djlauk/punchcard/report"
	"github.com/djlauk/punchcard/timeinput"
)

// listEntryJSON is an entry on the Entries page.
type listEntryJSON struct {
	entryJSON
	// Overlaps are the entries this one clashes with, anywhere in the data
	// file, by start.
	Overlaps []entryJSON `json:"overlaps"`
}

// dayJSON is the time spent on one day.
type dayJSON struct {
	// Date as YYYY-MM-DD.
	Date  string  `json:"date"`
	Hours float64 `json:"hours"`
}

// entriesJSON is what the Entries page shows.
type entriesJSON struct {
	// Start and End are the range shown; End is excluded.
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
	// Entries are the finished entries starting in the range, by start.
	Entries []listEntryJSON `json:"entries"`
	// Running is the running entry if it started in the range, or null.
	Running *entryJSON `json:"running"`
	// Days and Total are the time spent per day and in all, with the exact
	// times, as `report daily-totals --exact` gives them: an entry across
	// midnight counts on both days.
	Days  []dayJSON `json:"days"`
	Total float64   `json:"total"`
	// Projects are all projects, closed ones included, sorted by name.
	Projects []projectJSON `json:"projects"`
}

// handleEntries answers GET /api/entries?period=week&date=2026-12-21 (any
// day of a day, week or month; default today) or
// GET /api/entries?from=2026-12-01&to=2026-12-15 (both days included).
func (s *Server) handleEntries(w http.ResponseWriter, r *http.Request) {
	start, end, err := s.entriesRange(r)
	if err != nil {
		s.writeError(w, err)
		return
	}
	pcd, err := s.load()
	if err != nil {
		s.writeError(w, err)
		return
	}

	inRange := report.InRange(pcd.Entries, start, end)
	clashes := data.Clashes(pcd.Entries)
	result := entriesJSON{
		Start:    start,
		End:      end,
		Entries:  []listEntryJSON{},
		Days:     []dayJSON{},
		Projects: []projectJSON{},
	}
	for _, e := range inRange {
		overlaps := []entryJSON{}
		for _, id := range clashes[e.ID] {
			if other := pcd.GetEntry(id); other != nil {
				overlaps = append(overlaps, toEntryJSON(*other))
			}
		}
		result.Entries = append(result.Entries, listEntryJSON{toEntryJSON(e), overlaps})
	}
	if c := pcd.Current; c != nil && !c.Start.Before(start) && c.Start.Before(end) {
		running := toEntryJSON(*c)
		result.Running = &running
	}
	daily := report.Daily(inRange)
	for _, d := range daily.Days {
		result.Days = append(result.Days, dayJSON{d.Date, d.Hours})
	}
	result.Total = daily.Total
	for _, p := range pcd.Projects {
		result.Projects = append(result.Projects, toProjectJSON(p))
	}
	sort.Slice(result.Projects, func(i, j int) bool { return result.Projects[i].Name < result.Projects[j].Name })
	writeJSON(w, http.StatusOK, result)
}

// entriesRange reads the range of GET /api/entries.
func (s *Server) entriesRange(r *http.Request) (time.Time, time.Time, error) {
	q := r.URL.Query()
	invalid := func(message string) error {
		return &requestError{http.StatusBadRequest, "invalid", message}
	}
	day := func(name, value string) (time.Time, error) {
		t, err := timeinput.ParseDate(value, s.now())
		if err != nil {
			return time.Time{}, invalid(name + ": " + err.Error())
		}
		return timeinput.StartOfDay(t), nil
	}

	if q.Has("from") || q.Has("to") {
		if q.Has("period") || q.Has("date") {
			return time.Time{}, time.Time{}, invalid("give either period and date, or from and to")
		}
		from, err := day("from", q.Get("from"))
		if err != nil {
			return time.Time{}, time.Time{}, err
		}
		to, err := day("to", q.Get("to"))
		if err != nil {
			return time.Time{}, time.Time{}, err
		}
		if to.Before(from) {
			return time.Time{}, time.Time{}, invalid("the first day must not be after the last one")
		}
		return from, to.AddDate(0, 0, 1), nil
	}

	date := s.now()
	if q.Has("date") {
		var err error
		if date, err = day("date", q.Get("date")); err != nil {
			return time.Time{}, time.Time{}, err
		}
	}
	start, end, err := report.PeriodOf(q.Get("period"), date)
	if err != nil {
		return time.Time{}, time.Time{}, invalid(err.Error())
	}
	return start, end, nil
}

// entryFields are the values of an entry in the commands add and update.
type entryFields struct {
	Project   string     `json:"project"`
	Message   string     `json:"message"`
	Reference string     `json:"reference"`
	Start     *time.Time `json:"start"`
	End       *time.Time `json:"end"`
}

// toEntry checks that start and end are given, and returns the entry.
func (f entryFields) toEntry() (data.WorkLogEntry, error) {
	if f.Start == nil || f.End == nil {
		return data.WorkLogEntry{}, &requestError{http.StatusBadRequest, "invalid", "start and end must be given"}
	}
	return data.WorkLogEntry{
		Start:     f.Start.Local().Truncate(time.Second),
		End:       f.End.Local().Truncate(time.Second),
		Project:   strings.TrimSpace(f.Project),
		Message:   strings.TrimSpace(f.Message),
		Reference: strings.TrimSpace(f.Reference),
	}, nil
}

// fromEntryJSON returns the entry as the page showed it.
func fromEntryJSON(e entryJSON) data.WorkLogEntry {
	result := data.WorkLogEntry{
		ID:        e.ID,
		Start:     e.Start,
		Project:   e.Project,
		Message:   e.Message,
		Reference: e.Reference,
	}
	if e.End != nil {
		result.End = *e.End
	}
	return result
}

// handleAdd adds a finished entry, and answers with it, id included.
func (s *Server) handleAdd(w http.ResponseWriter, r *http.Request) {
	var req entryFields
	if err := readRequest(w, r, &req); err != nil {
		s.writeError(w, err)
		return
	}
	entry, err := req.toEntry()
	if err != nil {
		s.writeError(w, err)
		return
	}
	err = s.change(func(pcd *data.PunchcardData) error {
		return pcd.AddEntry(&entry)
	})
	if err != nil {
		s.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toEntryJSON(entry))
}

// updateRequest is the input of POST /api/update: the entry as the page
// showed it, and its new values.
type updateRequest struct {
	Entry entryJSON `json:"entry"`
	entryFields
}

// handleUpdate corrects an entry, and answers with it as saved.
func (s *Server) handleUpdate(w http.ResponseWriter, r *http.Request) {
	var req updateRequest
	if err := readRequest(w, r, &req); err != nil {
		s.writeError(w, err)
		return
	}
	updated, err := req.toEntry()
	if err != nil {
		s.writeError(w, err)
		return
	}
	old := fromEntryJSON(req.Entry)
	err = s.change(func(pcd *data.PunchcardData) error {
		return pcd.UpdateEntry(&old, &updated)
	})
	if err != nil {
		s.writeError(w, err)
		return
	}
	updated.ID = old.ID
	writeJSON(w, http.StatusOK, toEntryJSON(updated))
}

// deleteRequest is the input of POST /api/delete: the entry as the page
// showed it.
type deleteRequest struct {
	Entry entryJSON `json:"entry"`
}

// handleDelete deletes an entry.
func (s *Server) handleDelete(w http.ResponseWriter, r *http.Request) {
	var req deleteRequest
	if err := readRequest(w, r, &req); err != nil {
		s.writeError(w, err)
		return
	}
	old := fromEntryJSON(req.Entry)
	err := s.change(func(pcd *data.PunchcardData) error {
		return pcd.DeleteEntry(&old)
	})
	if err != nil {
		s.writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
