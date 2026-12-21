// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package data

import (
	"fmt"
	"time"
)

// ForgottenStopAfter is how long a running entry may get when it is
// finished implicitly, by starting or resuming other work. Anything longer
// is most likely a forgotten stop.
const ForgottenStopAfter = 12 * time.Hour

// ForgottenStopError reports that finishing the running entry implicitly
// would make it longer than ForgottenStopAfter.
type ForgottenStopError struct {
	// Entry is the running entry.
	Entry WorkLogEntry
}

func (e *ForgottenStopError) Error() string {
	return fmt.Sprintf("still working on %q since %s (%dh ago); forgot to stop?",
		e.Entry.Project, e.Entry.Start.Local().Format("2006-01-02T15:04"), int(time.Since(e.Entry.Start).Hours()))
}

// CheckForgottenStop returns a *ForgottenStopError if finishing the running
// entry current at end would make it longer than ForgottenStopAfter.
// Stopping explicitly doesn't check this: there, the end time is given
// deliberately.
func CheckForgottenStop(current *WorkLogEntry, end time.Time) error {
	if end.Sub(current.Start) <= ForgottenStopAfter {
		return nil
	}
	return &ForgottenStopError{Entry: *current}
}
