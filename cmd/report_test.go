// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package cmd

import (
	"testing"

	"github.com/spf13/cobra"
)

func TestReportRangeRejectsPeriodWithStartOrEnd(t *testing.T) {
	for _, flag := range []string{"start", "end"} {
		cmd := &cobra.Command{}
		cmd.Flags().String("start", "today", "")
		cmd.Flags().String("end", "tomorrow", "")
		addPeriodFlag(cmd)
		cmd.Flags().Set("period", "this-week")
		cmd.Flags().Set(flag, "2020-01-01")
		if _, _, err := reportRange(cmd); err == nil {
			t.Errorf("--period with --%s: expected error", flag)
		}
	}
}
