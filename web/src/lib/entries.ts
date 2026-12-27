// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

// The logic of the Entries page: going back and forth between periods,
// grouping entries by day, and naming clashes.

import type { Entry } from './api'
import { addDays, dateInput, daysBetween, formatDate, formatTime, sameDay } from './format'
import type { EntriesQuery, Kind } from './route'

/** shift gives the period before (by -1) or after (by 1) the one shown,
 * from start to end (excluded). A range keeps its length. */
export function shift(q: EntriesQuery, start: Date, end: Date, by: -1 | 1): EntriesQuery {
  if (q.kind === 'range') {
    const length = daysBetween(start, end)
    const from = by < 0 ? addDays(start, -length) : end
    return { kind: 'range', from: dateInput(from), to: dateInput(addDays(from, length - 1)) }
  }
  return { kind: q.kind, date: dateInput(by < 0 ? addDays(start, -1) : end) }
}

/** switchKind gives the period of another kind, so the place is kept:
 * around today if it is in the period shown, else around its first day. A
 * range starts as the days shown. */
export function switchKind(kind: Kind | 'range', start: Date, end: Date, now: Date): EntriesQuery {
  if (kind === 'range') {
    return { kind, from: dateInput(start), to: dateInput(addDays(end, -1)) }
  }
  return { kind, date: dateInput(start <= now && now < end ? now : start) }
}

export interface DayGroup {
  /** The day, as YYYY-MM-DD. */
  date: string
  day: Date
  entries: Entry[]
}

/** groupByDay groups entries by the day they start, in order; the running
 * entry goes last on its day. */
export function groupByDay(entries: Entry[], running: Entry | null): DayGroup[] {
  const groups: DayGroup[] = []
  for (const e of running ? [...entries, running] : entries) {
    const date = dateInput(e.start)
    let group = groups.find((g) => g.date === date)
    if (!group) {
      group = { date, day: new Date(e.start.getFullYear(), e.start.getMonth(), e.start.getDate()), entries: [] }
      groups.push(group)
    }
    group.entries.push(e)
  }
  return groups.sort((a, b) => a.date.localeCompare(b.date))
}

/** clashText names the entry that another one clashes with:
 * 'Clashes with 09:00–10:00 "class A"', with the day if it's another one. */
export function clashText(entry: Entry, other: Entry, now: Date): string {
  const day = sameDay(entry.start, other.start) ? '' : `${formatDate(other.start, now)}, `
  const end = other.end ? formatTime(other.end) : 'now'
  return `Clashes with ${day}${formatTime(other.start)}–${end} "${other.message}"`
}
