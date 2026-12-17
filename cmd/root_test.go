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
	"strings"
	"testing"
)

func TestNeedsConfig(t *testing.T) {
	cases := map[string]bool{
		"work status":     true,
		"report list":     true,
		"project add":     true,
		"examples":        false,
		"completion bash": false,
	}
	rootCmd.InitDefaultCompletionCmd()
	for path, expected := range cases {
		cmd, _, err := rootCmd.Find(strings.Fields(path))
		if err != nil {
			t.Fatalf("command %q not found: %v", path, err)
		}
		if val := needsConfig(cmd); val != expected {
			t.Errorf("needsConfig(%q) incorrect, expected %v, got %v", path, expected, val)
		}
	}
}
