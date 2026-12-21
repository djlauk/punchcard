// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package server

import (
	"bufio"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/djlauk/punchcard/data"
)

// eventStream connects to /api/events and returns the lines it receives.
// The channel is closed when the stream ends.
func eventStream(t *testing.T, url string) <-chan string {
	t.Helper()
	resp, err := http.Get(url + "/api/events")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = resp.Body.Close() })
	if ct := resp.Header.Get("Content-Type"); ct != "text/event-stream" {
		t.Fatalf("expected an event stream, got %q", ct)
	}
	lines := make(chan string, 100)
	go func() {
		defer close(lines)
		scanner := bufio.NewScanner(resp.Body)
		for scanner.Scan() {
			lines <- scanner.Text()
		}
	}()
	return lines
}

// expectLine waits for the next line that isn't empty.
func expectLine(t *testing.T, lines <-chan string, expected string) {
	t.Helper()
	timeout := time.After(3 * time.Second)
	for {
		select {
		case line, ok := <-lines:
			if !ok {
				t.Fatalf("stream ended, expected %q", expected)
			}
			if line == "" {
				continue
			}
			if line != expected {
				t.Fatalf("expected %q, got %q", expected, line)
			}
			return
		case <-timeout:
			t.Fatalf("timeout, expected %q", expected)
		}
	}
}

// expectNoEvent checks that no event follows within a while.
func expectNoEvent(t *testing.T, lines <-chan string) {
	t.Helper()
	timeout := time.After(5 * debounce)
	for {
		select {
		case line := <-lines:
			if strings.HasPrefix(line, "event:") {
				t.Fatalf("expected no further event, got %q", line)
			}
		case <-timeout:
			return
		}
	}
}

func TestEventsAfterChanges(t *testing.T) {
	s, path := newTestServer(t, testData())
	ts := httptest.NewServer(s.Handler())
	// Cleanups run in reverse: the stream is closed before the test server.
	t.Cleanup(ts.Close)
	lines := eventStream(t, ts.URL)
	expectLine(t, lines, ": connected")

	// a change from outside, e.g. the command line
	pcd := testData()
	pcd.Current = nil
	if err := data.WriteData(path, pcd); err != nil {
		t.Fatal(err)
	}
	expectLine(t, lines, "event: changed")
	expectLine(t, lines, "data: changed")
	expectNoEvent(t, lines)

	// a change by the web view itself
	resp, err := http.Post(ts.URL+"/api/start", "application/json", strings.NewReader(`{"project": "a", "message": "x"}`))
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("start: expected 204, got %d", resp.StatusCode)
	}
	expectLine(t, lines, "event: changed")
	expectLine(t, lines, "data: changed")
	expectNoEvent(t, lines)
}

func TestEventsIgnoreOtherFiles(t *testing.T) {
	s, path := newTestServer(t, testData())
	ts := httptest.NewServer(s.Handler())
	// Cleanups run in reverse: the stream is closed before the test server.
	t.Cleanup(ts.Close)
	lines := eventStream(t, ts.URL)
	expectLine(t, lines, ": connected")

	other := filepath.Join(filepath.Dir(path), "other.yaml")
	if err := os.WriteFile(other, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	expectNoEvent(t, lines)
}

func TestCloseEndsTheEventStreams(t *testing.T) {
	s, _ := newTestServer(t, testData())
	ts := httptest.NewServer(s.Handler())
	// Cleanups run in reverse: the stream is closed before the test server.
	t.Cleanup(ts.Close)
	lines := eventStream(t, ts.URL)
	expectLine(t, lines, ": connected")

	_ = s.Close()
	timeout := time.After(3 * time.Second)
	for {
		select {
		case _, ok := <-lines:
			if !ok {
				return // the stream ended
			}
		case <-timeout:
			t.Fatal("the stream is still open after Close")
		}
	}
}
