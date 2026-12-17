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
