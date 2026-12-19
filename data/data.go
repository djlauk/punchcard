// SPDX-FileCopyrightText: 2020 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package data

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"time"

	"go.yaml.in/yaml/v4"
)

// Project is a container for WorkLogEntry objects.
// I.e. every WorkLogEntry belongs to a Project.
type Project struct {
	Name        string
	Description string
	Reference   string `yaml:",omitempty"`
	Closed      bool   `yaml:",omitempty"`
}

// ProjectMap maps the Project.Name to the Project
type ProjectMap map[string]Project

// WorkLogEntry holds the details of a single entry in the work log.
type WorkLogEntry struct {
	// ID identifies the entry: 1, 2, 3, ... in the order entries were added.
	// The running entry has none (0) until it is finished.
	ID        int `yaml:"id,omitempty"`
	Start     time.Time
	End       time.Time
	Project   string
	Message   string
	Reference string `yaml:",omitempty"`
}

// WorkLog is a collection of WorkLogEntry items
type WorkLog []WorkLogEntry

// PunchcardData is the overall type for data stored
type PunchcardData struct {
	Projects ProjectMap
	// Entries are sorted by start.
	Entries WorkLog
	Current *WorkLogEntry `yaml:",omitempty"`
}

// nextID returns the id for a new entry: one more than the highest.
func (pcd *PunchcardData) nextID() int {
	highest := 0
	for i := range pcd.Entries {
		highest = max(highest, pcd.Entries[i].ID)
	}
	return highest + 1
}

// insertEntry gives entry a new id and inserts it into Entries, keeping them
// sorted by start. An entry with the same start as existing ones goes after
// them.
func (pcd *PunchcardData) insertEntry(entry *WorkLogEntry) {
	entry.ID = pcd.nextID()
	i := sort.Search(len(pcd.Entries), func(i int) bool {
		return pcd.Entries[i].Start.After(entry.Start)
	})
	pcd.Entries = slices.Insert(pcd.Entries, i, *entry)
}

// AddProject adds a Project to the data
func (pcd *PunchcardData) AddProject(p *Project) error {
	if _, ok := pcd.Projects[p.Name]; ok {
		return fmt.Errorf("project name already in use: %s", p.Name)
	}
	pcd.Projects[p.Name] = *p
	return nil
}

// RenameProject renames a Project and the entries
func (pcd *PunchcardData) RenameProject(oldName string, newName string) error {
	if oldName == newName {
		return fmt.Errorf("old and new name are the same")
	}
	project, ok := pcd.Projects[oldName]
	if !ok {
		return fmt.Errorf("project name not found: %s", oldName)
	}
	if _, ok := pcd.Projects[newName]; ok {
		return fmt.Errorf("project name already in use: %s", newName)
	}
	for i := range pcd.Entries {
		e := &pcd.Entries[i]
		if e.Project != oldName {
			continue
		}
		e.Project = newName
	}
	project.Name = newName
	delete(pcd.Projects, oldName)
	pcd.Projects[newName] = project
	return nil
}

// AddEntry adds a WorkLogEntry to the data, and sets its ID.
func (pcd *PunchcardData) AddEntry(entry *WorkLogEntry) error {
	if err := CheckEntry(entry, pcd.Projects); err != nil {
		return err
	}
	if err := pcd.checkOverlap(entry, true); err != nil {
		return err
	}
	pcd.insertEntry(entry)
	return nil
}

// SetCurrent adds a WorkLogEntry as the current
func (pcd *PunchcardData) SetCurrent(entry *WorkLogEntry) error {
	if err := CheckEntry(entry, pcd.Projects); err != nil {
		return err
	}
	if pcd.Current != nil {
		return fmt.Errorf("already working on something")
	}
	if err := pcd.checkOverlap(entry, false); err != nil {
		return err
	}
	pcd.Current = entry
	pcd.Current.ID = 0 // gets an id when finished
	return nil
}

// FinishCurrent finishes the Current and adds it to Entries
func (pcd *PunchcardData) FinishCurrent(t time.Time) error {
	if pcd.Current == nil {
		return fmt.Errorf("not working on anything")
	}
	// Work on a copy, so Current stays untouched if the entry is rejected.
	finished := *pcd.Current
	finished.End = t
	if err := CheckEntry(&finished, pcd.Projects); err != nil {
		return err
	}
	// Current is the entry being finished, so don't check against it.
	if err := pcd.checkOverlap(&finished, false); err != nil {
		return err
	}
	pcd.insertEntry(&finished)
	pcd.Current = nil
	return nil
}

// OverlapError reports that an entry overlaps an existing one.
type OverlapError struct {
	// Entry is the existing entry.
	Entry WorkLogEntry
	// Running is set if Entry is the running entry.
	Running bool
}

func (e *OverlapError) Error() string {
	const layout = "2006-01-02T15:04:05"
	start := e.Entry.Start.Local().Format(layout)
	if e.Running {
		return fmt.Sprintf("overlaps with the running entry (project %s, started %s)", e.Entry.Project, start)
	}
	end := e.Entry.End.Local().Format(layout)
	return fmt.Sprintf("overlaps with entry %d (project %s, %s - %s)", e.Entry.ID, e.Entry.Project, start, end)
}

// endOrMax returns the end of an entry, treating a missing end (an entry
// that is still running) as open-ended.
func endOrMax(e *WorkLogEntry) time.Time {
	if e.End.IsZero() {
		return time.Unix(1<<62, 0)
	}
	return e.End
}

// overlaps reports whether two entries share any time. Entries are
// half-open intervals: one ending at 10:00 and another starting at 10:00
// do not overlap.
func overlaps(a, b *WorkLogEntry) bool {
	return a.Start.Before(endOrMax(b)) && b.Start.Before(endOrMax(a))
}

// CheckOverlap returns an *OverlapError if entry overlaps an entry in
// Entries or the running entry, without adding it.
func (pcd *PunchcardData) CheckOverlap(entry *WorkLogEntry) error {
	return pcd.checkOverlap(entry, true)
}

// checkOverlap returns an *OverlapError if entry overlaps any entry in
// Entries or, if includeCurrent is set, the running entry.
func (pcd *PunchcardData) checkOverlap(entry *WorkLogEntry, includeCurrent bool) error {
	for i := range pcd.Entries {
		if overlaps(entry, &pcd.Entries[i]) {
			return &OverlapError{Entry: pcd.Entries[i]}
		}
	}
	if includeCurrent && pcd.Current != nil && pcd.Current != entry && overlaps(entry, pcd.Current) {
		return &OverlapError{Entry: *pcd.Current, Running: true}
	}
	return nil
}

// Overlap is a pair of indexes of overlapping entries in a WorkLog.
type Overlap struct {
	First, Second int
}

// FindOverlaps returns overlapping entries in a work log. Each entry that
// overlaps an earlier-starting one is reported once, paired with the
// overlapping entry that ends last.
func FindOverlaps(entries WorkLog) []Overlap {
	order := make([]int, len(entries))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool {
		return entries[order[a]].Start.Before(entries[order[b]].Start)
	})

	var result []Overlap
	latest := -1 // the entry ending last among those seen so far
	for _, i := range order {
		if latest >= 0 && overlaps(&entries[latest], &entries[i]) {
			result = append(result, Overlap{First: latest, Second: i})
		}
		if latest < 0 || endOrMax(&entries[i]).After(endOrMax(&entries[latest])) {
			latest = i
		}
	}
	return result
}

// GetEntry returns the WorkLogEntry at index, or nil if index < 0 or index >= len(pcd.Entries)
func (pcd *PunchcardData) GetEntry(id int) *WorkLogEntry {
	for i := range pcd.Entries {
		if pcd.Entries[i].ID == id {
			return &pcd.Entries[i]
		}
	}
	return nil
}

// GetLastEntry returns the last WorkLogEntry in the list
func (pcd *PunchcardData) GetLastEntry() *WorkLogEntry {
	if len(pcd.Entries) == 0 {
		return nil
	}
	return &pcd.Entries[len(pcd.Entries)-1]
}

// GetLastEntryForProject returns the last WorkLogEntry in the list for project
func (pcd *PunchcardData) GetLastEntryForProject(name string) *WorkLogEntry {
	for i := len(pcd.Entries) - 1; i >= 0; i-- {
		if pcd.Entries[i].Project == name {
			return &pcd.Entries[i]
		}
	}
	return nil
}

func newPunchcardData() *PunchcardData {
	x := PunchcardData{
		Projects: make(ProjectMap),
		Entries:  make(WorkLog, 0),
		Current:  nil,
	}
	return &x
}

// ReadData reads all the data from the data file
func ReadData(path string) (*PunchcardData, error) {
	punchcardData := newPunchcardData()
	content, err := os.ReadFile(path)
	if err != nil {
		return punchcardData, err
	}
	if err := yaml.Load(content, punchcardData); err != nil {
		return punchcardData, err
	}
	// Entries are kept sorted; sort files that were edited by hand.
	sort.SliceStable(punchcardData.Entries, func(i, j int) bool {
		return punchcardData.Entries[i].Start.Before(punchcardData.Entries[j].Start)
	})
	return punchcardData, punchcardData.checkIDs()
}

// checkIDs checks the entry ids of data that was read, and gives entries
// without one (e.g. added by hand) a new id.
func (pcd *PunchcardData) checkIDs() error {
	if pcd.Current != nil {
		pcd.Current.ID = 0
	}
	seen := make(map[int]*WorkLogEntry)
	for i := range pcd.Entries {
		e := &pcd.Entries[i]
		if e.ID < 0 {
			return fmt.Errorf("invalid id %d of the entry starting %s", e.ID, e.Start.Local().Format("2006-01-02T15:04:05"))
		}
		if e.ID == 0 {
			continue
		}
		if other, ok := seen[e.ID]; ok {
			const layout = "2006-01-02T15:04:05"
			return fmt.Errorf("duplicate id %d of the entries starting %s and %s: remove the id of a copied entry, to give it a new one",
				e.ID, other.Start.Local().Format(layout), e.Start.Local().Format(layout))
		}
		seen[e.ID] = e
	}
	next := pcd.nextID()
	for i := range pcd.Entries {
		if pcd.Entries[i].ID == 0 {
			pcd.Entries[i].ID = next
			next++
		}
	}
	return nil
}

// WriteData writes all the data to the data file.
//
// The data is written to a temporary file next to the data file first,
// which then replaces the data file. This way, the data file is never
// left truncated or half-written, e.g. if the program is interrupted or
// the disk is full.
func WriteData(path string, pcd *PunchcardData) error {
	content, err := yaml.Dump(pcd)
	if err != nil {
		return err
	}

	// If the data file is a symlink, replace its target, not the link.
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		path = resolved
	}

	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	// Clean up on failure. After a successful rename, this is a no-op.
	defer os.Remove(tmpName)

	if _, err := tmp.Write(content); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	// Keep the permissions of an existing data file.
	if info, err := os.Stat(path); err == nil {
		if err := os.Chmod(tmpName, info.Mode().Perm()); err != nil {
			return err
		}
	}
	return os.Rename(tmpName, path)
}

// CheckEntry validates a WorkLogEntry
func CheckEntry(w *WorkLogEntry, projects ProjectMap) error {
	p, ok := projects[w.Project]
	if !ok {
		return fmt.Errorf("project not found: %s", w.Project)
	}
	if p.Closed {
		return fmt.Errorf("project is closed: %s", w.Project)
	}
	if w.Message == "" {
		return fmt.Errorf("message must not be empty")
	}
	if !w.End.IsZero() {
		if w.Start.Equal(w.End) {
			return fmt.Errorf("start and end are the same")
		}
		if !w.Start.Before(w.End) {
			return fmt.Errorf("start must be before end (or end is zero)")
		}
	}
	return nil
}
