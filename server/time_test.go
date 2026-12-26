// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package server

import (
	"net/http"
	"net/url"
	"testing"
	"time"
)

func TestTime(t *testing.T) {
	s, _ := newTestServer(t, nil)
	cases := map[string]string{
		"815":    today(8, 15).Format(time.RFC3339),
		"-1 815": today(8, 15).AddDate(0, 0, -1).Format(time.RFC3339),
		"-15m":   today(14, 45).Format(time.RFC3339),
	}
	for text, expected := range cases {
		rec := do(s, "GET", "/api/time?text="+url.QueryEscape(text), "")
		if rec.Code != http.StatusOK {
			t.Errorf("%q: expected status 200, got %d: %s", text, rec.Code, rec.Body.String())
			continue
		}
		if got := decode[timeJSON](t, rec).Time.Format(time.RFC3339); got != expected {
			t.Errorf("%q: expected %s, got %s", text, expected, got)
		}
	}
}

func TestTimeRejectsInvalidInput(t *testing.T) {
	s, _ := newTestServer(t, nil)
	for _, text := range []string{"", "noon", "-1"} {
		expectError(t, text, do(s, "GET", "/api/time?text="+url.QueryEscape(text), ""), http.StatusBadRequest, "invalid")
	}
}
