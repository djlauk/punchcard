/*
Copyright © 2020 Daniel J. Lauk <daniel.lauk@gmail.com>

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU General Public License as published by
the Free Software Foundation, either version 3 of the License, or
(at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
GNU General Public License for more details.

You should have received a copy of the GNU General Public License
along with this program. If not, see <http://www.gnu.org/licenses/>.
*/

package cmd

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/spf13/viper"
)

var startOfToday = startOfDay(time.Now())

func TestStartOfDay(t *testing.T) {
	val := startOfDay(time.Date(2020, 3, 24, 9, 10, 11, 12, time.Local))
	expected := time.Date(2020, 3, 24, 0, 0, 0, 0, time.Local)
	if !val.Equal(expected) {
		t.Errorf("val incorrect, expected %v, got %v", expected, val)
	}
}

func TestParseTimeUnderstandsNow(t *testing.T) {
	val := mustParseTime(t, "now")
	expected := time.Now()
	if val.Sub(expected) > 0 {
		t.Errorf("Time math incorrect: val > expected")
	}
	if val.Nanosecond() != 0 {
		t.Errorf("val not truncated to seconds: %v", val)
	}
	if expected.Sub(val) >= time.Second+100*time.Millisecond {
		t.Errorf("val incorrect, expected %v, got %v", expected, val)
	}
}

func TestParseTimeHHMM(t *testing.T) {
	val := mustParseTime(t, "08:09")
	expected := startOfToday.Add(8 * time.Hour).Add(9 * time.Minute)
	if !val.Equal(expected) {
		t.Errorf("val incorrect, expected %v, got %v", expected, val)
	}
}

func TestParseTimeHHMMSS(t *testing.T) {
	val := mustParseTime(t, "08:09:10")
	expected := startOfToday.Add(8 * time.Hour).Add(9 * time.Minute).Add(10 * time.Second)
	if !val.Equal(expected) {
		t.Errorf("val incorrect, expected %v, got %v", expected, val)
	}
}

func TestParseTimeRelativePlus5Seconds(t *testing.T) {
	val := mustParseTime(t, "+5s")
	expected := time.Now().Local().Add(5 * time.Second)
	if val.Sub(expected) > 0 {
		t.Errorf("Time math incorrect: val > expected")
	}
	if val.Nanosecond() != 0 {
		t.Errorf("val not truncated to seconds: %v", val)
	}
	if expected.Sub(val) >= time.Second+100*time.Millisecond {
		t.Errorf("val incorrect, expected %v, got %v", expected, val)
	}
}

func TestParseTimeRelativeMinus5Seconds(t *testing.T) {
	val := mustParseTime(t, "-5s")
	expected := time.Now().Local().Add(-5 * time.Second)
	if val.Sub(expected) > 0 {
		t.Errorf("Time math incorrect: val > expected")
	}
	if val.Nanosecond() != 0 {
		t.Errorf("val not truncated to seconds: %v", val)
	}
	if expected.Sub(val) >= time.Second+100*time.Millisecond {
		t.Errorf("val incorrect, expected %v, got %v", expected, val)
	}
}

func TestParseTimeRelativePlus5Minutes(t *testing.T) {
	val := mustParseTime(t, "+5m")
	expected := time.Now().Local().Add(5 * time.Minute)
	if val.Sub(expected) > 0 {
		t.Errorf("Time math incorrect: val > expected")
	}
	if val.Nanosecond() != 0 {
		t.Errorf("val not truncated to seconds: %v", val)
	}
	if expected.Sub(val) >= time.Second+100*time.Millisecond {
		t.Errorf("val incorrect, expected %v, got %v", expected, val)
	}
}

func TestParseTimeRelativeMinus5Minutes(t *testing.T) {
	val := mustParseTime(t, "-5m")
	expected := time.Now().Local().Add(-5 * time.Minute)
	if val.Sub(expected) > 0 {
		t.Errorf("Time math incorrect: val > expected")
	}
	if val.Nanosecond() != 0 {
		t.Errorf("val not truncated to seconds: %v", val)
	}
	if expected.Sub(val) >= time.Second+100*time.Millisecond {
		t.Errorf("val incorrect, expected %v, got %v", expected, val)
	}
}

func TestParseTimeRelativePlus5Hours(t *testing.T) {
	val := mustParseTime(t, "+5h")
	expected := time.Now().Local().Add(5 * time.Hour)
	if val.Sub(expected) > 0 {
		t.Errorf("Time math incorrect: val > expected")
	}
	if val.Nanosecond() != 0 {
		t.Errorf("val not truncated to seconds: %v", val)
	}
	if expected.Sub(val) >= time.Second+100*time.Millisecond {
		t.Errorf("val incorrect, expected %v, got %v", expected, val)
	}
}

func TestParseTimeRelativeMinus5Hours(t *testing.T) {
	val := mustParseTime(t, "-5h")
	expected := time.Now().Local().Add(-5 * time.Hour)
	if val.Sub(expected) > 0 {
		t.Errorf("Time math incorrect: val > expected")
	}
	if val.Nanosecond() != 0 {
		t.Errorf("val not truncated to seconds: %v", val)
	}
	if expected.Sub(val) >= time.Second+100*time.Millisecond {
		t.Errorf("val incorrect, expected %v, got %v", expected, val)
	}
}

func TestParseTimeRelativePlusComplex(t *testing.T) {
	val := mustParseTime(t, "+1h2m3s")
	expected := time.Now().Local().Add(1 * time.Hour).Add(2 * time.Minute).Add(3 * time.Second)
	if val.Sub(expected) > 0 {
		t.Errorf("Time math incorrect: val > expected")
	}
	if val.Nanosecond() != 0 {
		t.Errorf("val not truncated to seconds: %v", val)
	}
	if expected.Sub(val) >= time.Second+100*time.Millisecond {
		t.Errorf("val incorrect, expected %v, got %v", expected, val)
	}
}

func TestParseTimeRelativeMinusComplex(t *testing.T) {
	val := mustParseTime(t, "-1h2m3s")
	expected := time.Now().Local().Add(-1 * time.Hour).Add(-2 * time.Minute).Add(-3 * time.Second)
	if val.Sub(expected) > 0 {
		t.Errorf("Time math incorrect: val > expected")
	}
	if val.Nanosecond() != 0 {
		t.Errorf("val not truncated to seconds: %v", val)
	}
	if expected.Sub(val) >= time.Second+100*time.Millisecond {
		t.Errorf("val incorrect, expected %v, got %v", expected, val)
	}
}

func TestParseDate(t *testing.T) {
	val := mustParseDate(t, "2020-04-07")
	expected := time.Date(2020, time.April, 7, 0, 0, 0, 0, time.Local)
	if val.Sub(expected) > 0 {
		t.Errorf("Time math incorrect: val > expected: %v > %v", val, expected)
	}
	if expected.Sub(val).Milliseconds() > 100 {
		t.Errorf("val incorrect, expected %v, got %v", expected, val)
	}
}

func TestParseDateUnderstandsNow(t *testing.T) {
	val := mustParseDate(t, "now")
	expected := time.Now()
	if val.Sub(expected) > 0 {
		t.Errorf("Time math incorrect: val > expected")
	}
	if expected.Sub(val).Milliseconds() > 100 {
		t.Errorf("val incorrect, expected %v, got %v", expected, val)
	}
}

func TestParseDateUnderstandsToday(t *testing.T) {
	val := mustParseDate(t, "today")
	expected := startOfToday
	if val.Sub(expected) > 0 {
		t.Errorf("Time math incorrect: val > expected")
	}
	if expected.Sub(val).Milliseconds() > 100 {
		t.Errorf("val incorrect, expected %v, got %v", expected, val)
	}
}

func TestParseDateUnderstandsTomorrow(t *testing.T) {
	val := mustParseDate(t, "tomorrow")
	expected := startOfToday.Add(24 * time.Hour)
	if val.Sub(expected) > 0 {
		t.Errorf("Time math incorrect: val > expected")
	}
	if expected.Sub(val).Milliseconds() > 100 {
		t.Errorf("val incorrect, expected %v, got %v", expected, val)
	}
}

func TestParseDateUnderstandsYesterday(t *testing.T) {
	val := mustParseDate(t, "yesterday")
	expected := startOfToday.Add(-24 * time.Hour)
	if val.Sub(expected) > 0 {
		t.Errorf("Time math incorrect: val > expected")
	}
	if expected.Sub(val).Milliseconds() > 100 {
		t.Errorf("val incorrect, expected %v, got %v", expected, val)
	}
}

func TestExpandHome(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]string{
		"~":                     home,
		"~/punchcard/data.yaml": filepath.Join(home, "punchcard", "data.yaml"),
		"/abs/data.yaml":        "/abs/data.yaml",
		"rel/data.yaml":         "rel/data.yaml",
		"~other/data.yaml":      "~other/data.yaml",
	}
	for in, expected := range cases {
		val, err := expandHome(in)
		if err != nil {
			t.Errorf("expandHome(%q) failed: %v", in, err)
		}
		if val != expected {
			t.Errorf("expandHome(%q) incorrect, expected %v, got %v", in, expected, val)
		}
	}
}

func TestCsvRow(t *testing.T) {
	cases := []struct {
		fields   []string
		expected string
	}{
		{[]string{"a", "b"}, `"a";"b"`},
		{[]string{`say "hi"`, ""}, `"say ""hi""";""`},
		{[]string{"semi;colon"}, `"semi;colon"`},
		{[]string{}, ``},
	}
	for _, c := range cases {
		val := csvRow(c.fields...)
		if val != c.expected {
			t.Errorf("csvRow(%q) incorrect, expected %v, got %v", c.fields, c.expected, val)
		}
	}
}

func mustParseTime(t *testing.T, s string) time.Time {
	t.Helper()
	val, err := parseTime(s)
	if err != nil {
		t.Fatalf("parseTime(%q) failed: %v", s, err)
	}
	return val
}

func mustParseDate(t *testing.T, s string) time.Time {
	t.Helper()
	val, err := parseDate(s)
	if err != nil {
		t.Fatalf("parseDate(%q) failed: %v", s, err)
	}
	return val
}

func TestParseTimeRejectsInvalidInput(t *testing.T) {
	for _, s := range []string{"", "8", "8:00", "25:00", "08:61", "08:00:00:00", "noon", "-15x"} {
		if _, err := parseTime(s); err == nil {
			t.Errorf("parseTime(%q): expected error", s)
		}
	}
}

func TestParseDateRejectsInvalidInput(t *testing.T) {
	for _, s := range []string{"", "2020-13-01", "2020-02-30", "07.04.2020", "someday"} {
		if _, err := parseDate(s); err == nil {
			t.Errorf("parseDate(%q): expected error", s)
		}
	}
}

func TestDataFilePathRequiresConfig(t *testing.T) {
	viper.Set("storage.data", "")
	defer viper.Set("storage.data", nil)
	if _, err := dataFilePath(); err == nil {
		t.Error("expected error when storage.data is not configured")
	}
}
