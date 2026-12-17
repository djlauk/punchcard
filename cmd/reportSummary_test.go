// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package cmd

import "testing"

func TestPercentOf(t *testing.T) {
	cases := []struct {
		part, total, expected float64
	}{
		{1, 4, 25},
		{0, 4, 0},
		{0, 0, 0},
	}
	for _, c := range cases {
		val := percentOf(c.part, c.total)
		if val != c.expected {
			t.Errorf("percentOf(%v, %v) incorrect, expected %v, got %v", c.part, c.total, c.expected, val)
		}
	}
}
