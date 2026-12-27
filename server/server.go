// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

// Package server serves the web view: the embedded frontend, a JSON API in
// RPC style (queries are GET requests, commands are POST /api/<operation>),
// and Server-Sent Events that tell open pages when the data file changed.
//
// The data file stays the only storage: it is read for each request and
// saved atomically, so the command line can be used at the same time.
package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/djlauk/punchcard/data"
	"github.com/fsnotify/fsnotify"
)

// Options configure a Server.
type Options struct {
	// DataFile is the path of the data file.
	DataFile string
	// Static is the web view, served at /.
	Static fs.FS
	// Now returns the current time. Defaults to time.Now; set by tests.
	Now func() time.Time
	// Log receives errors that are not the user's. Defaults to stderr.
	Log *log.Logger
}

// Server serves the web view. Create it with New, and Close it when done.
type Server struct {
	opts    Options
	handler http.Handler

	// mu serializes changes to the data file.
	mu sync.Mutex

	events    *broker
	watcher   *fsnotify.Watcher
	done      chan struct{}
	closeOnce sync.Once
}

// New creates a Server, and starts watching the data file.
func New(opts Options) (*Server, error) {
	if opts.Now == nil {
		opts.Now = time.Now
	}
	if opts.Log == nil {
		opts.Log = log.New(os.Stderr, "", log.LstdFlags)
	}
	s := &Server{
		opts:   opts,
		events: newBroker(),
		done:   make(chan struct{}),
	}
	if err := s.watch(); err != nil {
		return nil, err
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/now", s.handleNow)
	mux.HandleFunc("GET /api/events", s.handleEvents)
	mux.HandleFunc("GET /api/time", s.handleTime)
	mux.HandleFunc("POST /api/start", s.handleStart)
	mux.HandleFunc("POST /api/stop", s.handleStop)
	mux.HandleFunc("POST /api/update-running", s.handleUpdateRunning)
	mux.HandleFunc("GET /api/entries", s.handleEntries)
	mux.HandleFunc("POST /api/add", s.handleAdd)
	mux.HandleFunc("POST /api/update", s.handleUpdate)
	mux.HandleFunc("POST /api/delete", s.handleDelete)
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusNotFound, apiError{Error: "unknown API request", Code: "not-found"})
	})
	mux.Handle("/", http.FileServerFS(opts.Static))
	s.handler = guard(mux)
	return s, nil
}

// Handler returns the HTTP handler of the server.
func (s *Server) Handler() http.Handler {
	return s.handler
}

// Close stops watching the data file and ends the open event streams, so an
// http.Server can shut down without waiting for them.
func (s *Server) Close() error {
	var err error
	s.closeOnce.Do(func() {
		close(s.done)
		err = s.watcher.Close()
	})
	return err
}

// now returns the current time, to the second, as times are stored.
func (s *Server) now() time.Time {
	return s.opts.Now().Local().Truncate(time.Second)
}

// internalError marks errors that are not caused by the request, e.g. the
// data file can't be read.
type internalError struct{ err error }

func (e *internalError) Error() string { return e.err.Error() }
func (e *internalError) Unwrap() error { return e.err }

// requestError is an error caused by the request, with its status and code.
type requestError struct {
	status  int
	code    string
	message string
}

func (e *requestError) Error() string { return e.message }

// load reads the data file. A data file that doesn't exist yet is not an
// error: it gives empty data.
func (s *Server) load() (*data.PunchcardData, error) {
	pcd, err := data.ReadData(s.opts.DataFile)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, &internalError{fmt.Errorf("reading data file %s: %w", s.opts.DataFile, err)}
	}
	return pcd, nil
}

// change loads the data, applies f, and saves the result if f succeeds.
// Errors of f are the request's; nothing is saved then.
func (s *Server) change(f func(pcd *data.PunchcardData) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	pcd, err := s.load()
	if err != nil {
		return err
	}
	if err := f(pcd); err != nil {
		return err
	}
	if err := data.WriteData(s.opts.DataFile, pcd); err != nil {
		return &internalError{fmt.Errorf("writing data file %s: %w", s.opts.DataFile, err)}
	}
	return nil
}

// apiError is the JSON body of an error response.
type apiError struct {
	// Error is the message, in plain language.
	Error string `json:"error"`
	// Code tells the page what happened: invalid, overlap, forgotten-stop,
	// not-running, not-found, changed or internal.
	Code string `json:"code"`
	// Entry is the existing entry an overlap is with, or the running entry
	// that was probably forgotten.
	Entry *entryJSON `json:"entry,omitempty"`
}

// writeError writes err as an error response.
func (s *Server) writeError(w http.ResponseWriter, err error) {
	var (
		reqErr    *requestError
		internal  *internalError
		overlap   *data.OverlapError
		forgotten *data.ForgottenStopError
	)
	switch {
	case errors.As(err, &reqErr):
		writeJSON(w, reqErr.status, apiError{Error: reqErr.message, Code: reqErr.code})
	case errors.As(err, &internal):
		s.opts.Log.Printf("web view: %v", err)
		writeJSON(w, http.StatusInternalServerError, apiError{Error: "Something went wrong: " + err.Error(), Code: "internal"})
	case errors.As(err, &overlap):
		e := toEntryJSON(overlap.Entry)
		writeJSON(w, http.StatusConflict, apiError{Error: err.Error(), Code: "overlap", Entry: &e})
	case errors.As(err, &forgotten):
		e := toEntryJSON(forgotten.Entry)
		writeJSON(w, http.StatusConflict, apiError{Error: err.Error(), Code: "forgotten-stop", Entry: &e})
	case errors.Is(err, data.ErrEntryNotFound):
		writeJSON(w, http.StatusNotFound, apiError{Error: err.Error(), Code: "not-found"})
	case errors.Is(err, data.ErrNotRunning):
		writeJSON(w, http.StatusConflict, apiError{Error: "You're not working on anything.", Code: "not-running"})
	case errors.Is(err, data.ErrEntryChanged):
		writeJSON(w, http.StatusConflict, apiError{Error: err.Error(), Code: "changed"})
	default:
		// The checks of the data package, e.g. an empty description.
		writeJSON(w, http.StatusBadRequest, apiError{Error: err.Error(), Code: "invalid"})
	}
}

// writeJSON writes v as a JSON response with the given status.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// maxRequestSize limits the body of a command.
const maxRequestSize = 1 << 20

// readRequest decodes the JSON body of a command into v. Unknown fields are
// an error, so a typo in the page doesn't silently drop a value. An empty
// body leaves v as it is.
func readRequest(w http.ResponseWriter, r *http.Request, v any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRequestSize))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil && !errors.Is(err, io.EOF) {
		return &requestError{http.StatusBadRequest, "invalid", "invalid request: " + err.Error()}
	}
	return nil
}

// entryJSON is a work log entry in the API.
type entryJSON struct {
	// ID is 0 for the running entry.
	ID        int        `json:"id"`
	Start     time.Time  `json:"start"`
	End       *time.Time `json:"end,omitempty"`
	Project   string     `json:"project"`
	Message   string     `json:"message"`
	Reference string     `json:"reference"`
}

func toEntryJSON(e data.WorkLogEntry) entryJSON {
	result := entryJSON{
		ID:        e.ID,
		Start:     e.Start.Local(),
		Project:   e.Project,
		Message:   e.Message,
		Reference: e.Reference,
	}
	if !e.End.IsZero() {
		end := e.End.Local()
		result.End = &end
	}
	return result
}
