// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package server

import (
	"net/http"
	"time"

	"github.com/djlauk/punchcard/timeinput"
)

// timeJSON is the answer of GET /api/time.
type timeJSON struct {
	Time time.Time `json:"time"`
}

// handleTime reads a time as typed, e.g. "-1 815", the same way as the
// command line does, so the page can show what it means and send it on.
func (s *Server) handleTime(w http.ResponseWriter, r *http.Request) {
	t, err := timeinput.ParseTime(r.URL.Query().Get("text"), s.now())
	if err != nil {
		writeJSON(w, http.StatusBadRequest, apiError{Error: err.Error(), Code: "invalid"})
		return
	}
	writeJSON(w, http.StatusOK, timeJSON{t})
}
