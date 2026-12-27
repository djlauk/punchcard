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
)

// recentCount is the number of recent entries on the Now page.
const recentCount = 8

type projectJSON struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Reference   string `json:"reference"`
	Closed      bool   `json:"closed"`
}

func toProjectJSON(p data.Project) projectJSON {
	return projectJSON{Name: p.Name, Description: p.Description, Reference: p.Reference, Closed: p.Closed}
}

// recentJSON is a recent combination of project, description and reference,
// to resume.
type recentJSON struct {
	Project   string `json:"project"`
	Message   string `json:"message"`
	Reference string `json:"reference"`
}

// nowJSON is what the Now page shows.
type nowJSON struct {
	// Running is the running entry, or null.
	Running *entryJSON `json:"running"`
	// Projects are the open projects, sorted by name.
	Projects []projectJSON `json:"projects"`
	// Recent are the latest different combinations of project, description
	// and reference, newest first, of open projects, without the running one.
	Recent []recentJSON `json:"recent"`
	// Today are the finished entries starting today.
	Today []entryJSON `json:"today"`
}

func (s *Server) handleNow(w http.ResponseWriter, r *http.Request) {
	pcd, err := s.load()
	if err != nil {
		s.writeError(w, err)
		return
	}
	result := nowJSON{
		Projects: openProjects(pcd.Projects),
		Recent:   recentEntries(pcd, recentCount),
		Today:    []entryJSON{},
	}
	if pcd.Current != nil {
		running := toEntryJSON(*pcd.Current)
		result.Running = &running
	}
	today := report.StartOfDay(s.now())
	for _, e := range report.InRange(pcd.Entries, today, today.AddDate(0, 0, 1)) {
		result.Today = append(result.Today, toEntryJSON(e))
	}
	writeJSON(w, http.StatusOK, result)
}

// openProjects returns the open projects, sorted by name.
func openProjects(projects data.ProjectMap) []projectJSON {
	result := []projectJSON{}
	for _, p := range projects {
		if !p.Closed {
			result = append(result, toProjectJSON(p))
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Name < result[j].Name })
	return result
}

// recentEntries returns up to n of the latest different combinations of
// project, description and reference, newest first. Entries of closed or
// unknown projects are left out, and so is the running combination.
func recentEntries(pcd *data.PunchcardData, n int) []recentJSON {
	result := []recentJSON{}
	seen := make(map[recentJSON]bool)
	if pcd.Current != nil {
		seen[recentJSON{pcd.Current.Project, pcd.Current.Message, pcd.Current.Reference}] = true
	}
	for i := len(pcd.Entries) - 1; i >= 0 && len(result) < n; i-- {
		e := pcd.Entries[i]
		if p, ok := pcd.Projects[e.Project]; !ok || p.Closed {
			continue
		}
		key := recentJSON{e.Project, e.Message, e.Reference}
		if seen[key] {
			continue
		}
		seen[key] = true
		result = append(result, key)
	}
	return result
}

// startRequest is the input of POST /api/start.
type startRequest struct {
	Project   string `json:"project"`
	Message   string `json:"message"`
	Reference string `json:"reference"`
	// Start is the start time; now if missing.
	Start *time.Time `json:"start"`
}

// handleStart starts work. If something is running, it switches: the
// running entry ends when the new one starts, unless it has been running
// for so long that it was probably forgotten.
func (s *Server) handleStart(w http.ResponseWriter, r *http.Request) {
	var req startRequest
	if err := readRequest(w, r, &req); err != nil {
		s.writeError(w, err)
		return
	}
	start := s.now()
	if req.Start != nil {
		start = req.Start.Local().Truncate(time.Second)
	}
	err := s.change(func(pcd *data.PunchcardData) error {
		if pcd.Current != nil {
			if err := data.CheckForgottenStop(pcd.Current, start); err != nil {
				return err
			}
			if err := pcd.FinishCurrent(start); err != nil {
				return err
			}
		}
		return pcd.SetCurrent(&data.WorkLogEntry{
			Start:     start,
			Project:   strings.TrimSpace(req.Project),
			Message:   strings.TrimSpace(req.Message),
			Reference: strings.TrimSpace(req.Reference),
		})
	})
	if err != nil {
		s.writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// updateRunningRequest is the input of POST /api/update-running: the
// running entry as the page showed it, and its new values.
type updateRunningRequest struct {
	Entry     entryJSON  `json:"entry"`
	Project   string     `json:"project"`
	Message   string     `json:"message"`
	Reference string     `json:"reference"`
	Start     *time.Time `json:"start"`
}

// handleUpdateRunning corrects the running entry, and answers with it.
func (s *Server) handleUpdateRunning(w http.ResponseWriter, r *http.Request) {
	var req updateRunningRequest
	if err := readRequest(w, r, &req); err != nil {
		s.writeError(w, err)
		return
	}
	if req.Start == nil {
		s.writeError(w, &requestError{http.StatusBadRequest, "invalid", "start must be given"})
		return
	}
	old := fromEntryJSON(req.Entry)
	updated := data.WorkLogEntry{
		Start:     req.Start.Local().Truncate(time.Second),
		Project:   strings.TrimSpace(req.Project),
		Message:   strings.TrimSpace(req.Message),
		Reference: strings.TrimSpace(req.Reference),
	}
	err := s.change(func(pcd *data.PunchcardData) error {
		return pcd.UpdateCurrent(&old, &updated)
	})
	if err != nil {
		s.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toEntryJSON(updated))
}

// stopRequest is the input of POST /api/stop.
type stopRequest struct {
	// End is the end time; now if missing.
	End *time.Time `json:"end"`
}

// handleStop stops the running entry.
func (s *Server) handleStop(w http.ResponseWriter, r *http.Request) {
	var req stopRequest
	if err := readRequest(w, r, &req); err != nil {
		s.writeError(w, err)
		return
	}
	end := s.now()
	if req.End != nil {
		end = req.End.Local().Truncate(time.Second)
	}
	err := s.change(func(pcd *data.PunchcardData) error {
		if pcd.Current == nil {
			return &requestError{http.StatusConflict, "not-running", "You're not working on anything."}
		}
		return pcd.FinishCurrent(end)
	})
	if err != nil {
		s.writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
