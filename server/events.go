// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package server

import (
	"fmt"
	"net/http"
	"path/filepath"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
)

// debounce combines the file system events of one save into one
// notification.
const debounce = 100 * time.Millisecond

// broker passes notifications on to the open event streams.
type broker struct {
	mu   sync.Mutex
	subs map[chan struct{}]struct{}
}

func newBroker() *broker {
	return &broker{subs: make(map[chan struct{}]struct{})}
}

// subscribe returns a channel that receives a value after changes. Changes
// while a value is pending are combined into it.
func (b *broker) subscribe() chan struct{} {
	ch := make(chan struct{}, 1)
	b.mu.Lock()
	b.subs[ch] = struct{}{}
	b.mu.Unlock()
	return ch
}

func (b *broker) unsubscribe(ch chan struct{}) {
	b.mu.Lock()
	delete(b.subs, ch)
	b.mu.Unlock()
}

// notify tells all subscribers that the data changed.
func (b *broker) notify() {
	b.mu.Lock()
	defer b.mu.Unlock()
	for ch := range b.subs {
		select {
		case ch <- struct{}{}:
		default: // a notification is already pending
		}
	}
}

// watch starts watching the data file. It watches the file's folder and
// filters by name: saving replaces the file, which would end a watch on the
// file itself. Symlinks are resolved first, as when saving.
func (s *Server) watch() error {
	path := s.opts.DataFile
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		path = resolved
	}
	dir, name := filepath.Dir(path), filepath.Base(path)
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return fmt.Errorf("watching the data file: %w", err)
	}
	if err := w.Add(dir); err != nil {
		_ = w.Close()
		return fmt.Errorf("watching the folder of the data file, %s: %w", dir, err)
	}
	s.watcher = w
	go s.watchLoop(name)
	return nil
}

// watchLoop notifies the event streams after changes of the file name, once
// no further change followed for the debounce time.
func (s *Server) watchLoop(name string) {
	var timer *time.Timer
	for {
		select {
		case event, ok := <-s.watcher.Events:
			if !ok {
				return
			}
			if filepath.Base(event.Name) != name {
				continue
			}
			if timer == nil {
				timer = time.AfterFunc(debounce, s.events.notify)
			} else {
				timer.Reset(debounce)
			}
		case err, ok := <-s.watcher.Errors:
			if !ok {
				return
			}
			s.opts.Log.Printf("web view: watching the data file: %v", err)
		}
	}
}

// handleEvents streams a `changed` event (Server-Sent Events) after each
// change of the data file. Pages load again what they show after each
// event, and each time the stream (re)connects.
func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	ch := s.events.subscribe()
	defer s.events.unsubscribe(ch)

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	rc := http.NewResponseController(w)
	// A comment, so the browser sees the connection open right away.
	if _, err := fmt.Fprint(w, ": connected\n\n"); err != nil {
		return
	}
	if err := rc.Flush(); err != nil {
		return
	}
	for {
		select {
		case <-r.Context().Done():
			return
		case <-s.done:
			return
		case <-ch:
			// Browsers ignore events without data.
			if _, err := fmt.Fprint(w, "event: changed\ndata: changed\n\n"); err != nil {
				return
			}
			if err := rc.Flush(); err != nil {
				return
			}
		}
	}
}
