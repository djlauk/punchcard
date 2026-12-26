// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package data

import (
	"reflect"
	"testing"
	"time"
)

func TestClashes(t *testing.T) {
	at := func(hour, minute int) time.Time { return time.Date(2026, 12, 21, hour, minute, 0, 0, time.UTC) }
	entries := WorkLog{
		// 1 spans 2 and 3, which overlap each other too.
		{ID: 1, Start: at(8, 0), End: at(12, 0)},
		{ID: 2, Start: at(9, 0), End: at(10, 30)},
		{ID: 3, Start: at(10, 0), End: at(11, 0)},
		// Adjacent to 1: no clash.
		{ID: 4, Start: at(12, 0), End: at(13, 0)},
		// Same times as 5: recorded twice.
		{ID: 5, Start: at(14, 0), End: at(15, 0)},
		{ID: 6, Start: at(14, 0), End: at(15, 0)},
		{ID: 7, Start: at(16, 0), End: at(17, 0)},
	}
	expected := map[int][]int{
		1: {2, 3},
		2: {1, 3},
		3: {1, 2},
		5: {6},
		6: {5},
	}
	if got := Clashes(entries); !reflect.DeepEqual(got, expected) {
		t.Errorf("expected %v, got %v", expected, got)
	}
}

func TestClashesOfAnUnsortedLog(t *testing.T) {
	at := func(hour int) time.Time { return time.Date(2026, 12, 21, hour, 0, 0, 0, time.UTC) }
	entries := WorkLog{
		{ID: 2, Start: at(9), End: at(11)},
		{ID: 1, Start: at(8), End: at(10)},
	}
	expected := map[int][]int{1: {2}, 2: {1}}
	if got := Clashes(entries); !reflect.DeepEqual(got, expected) {
		t.Errorf("expected %v, got %v", expected, got)
	}
}
