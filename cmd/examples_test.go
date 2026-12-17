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

	"github.com/spf13/pflag"
)

// splitCommandLine splits a shell command line into arguments, honoring
// single quotes (enough for the examples).
func splitCommandLine(line string) []string {
	var args []string
	var current strings.Builder
	inArg, quoted := false, false
	for _, r := range line {
		switch {
		case r == '\'':
			quoted = !quoted
			inArg = true
		case r == ' ' && !quoted:
			if inArg {
				args = append(args, current.String())
				current.Reset()
				inArg = false
			}
		default:
			current.WriteRune(r)
			inArg = true
		}
	}
	if inArg {
		args = append(args, current.String())
	}
	return args
}

func TestExamplesAreValidCommands(t *testing.T) {
	n := 0
	for _, line := range strings.Split(examplesText, "\n") {
		if !strings.HasPrefix(line, "punchcard ") {
			continue
		}
		n++
		args := splitCommandLine(line)[1:]
		cmd, rest, err := rootCmd.Find(args)
		if err != nil {
			t.Errorf("%s: %v", line, err)
			continue
		}
		if !cmd.Runnable() {
			t.Errorf("%s: not a runnable command", line)
			continue
		}
		// Reset flags from previous examples.
		cmd.Flags().VisitAll(func(f *pflag.Flag) {
			f.Value.Set(f.DefValue)
			f.Changed = false
		})
		if err := cmd.ParseFlags(rest); err != nil {
			t.Errorf("%s: %v", line, err)
			continue
		}
		if err := cmd.ValidateRequiredFlags(); err != nil {
			t.Errorf("%s: %v", line, err)
		}
	}
	if n == 0 {
		t.Error("no examples found")
	}
}
