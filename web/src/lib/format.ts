// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

// Formatting of times, dates and durations, always in English and 24-hour
// time, as on the command line. All times are local.

const days = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat']
const months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec']

function pad(n: number): string {
  return String(n).padStart(2, '0')
}

/** formatTime gives the time of day: "08:15". */
export function formatTime(d: Date): string {
  return `${pad(d.getHours())}:${pad(d.getMinutes())}`
}

/** formatDay gives the day: "Mon 21 Dec". */
export function formatDay(d: Date): string {
  return `${days[d.getDay()]} ${d.getDate()} ${months[d.getMonth()]}`
}

/** formatDuration gives hours and minutes: "1:23". Negative counts as 0. */
export function formatDuration(ms: number): string {
  const minutes = Math.max(0, Math.floor(ms / 60_000))
  return `${Math.floor(minutes / 60)}:${pad(minutes % 60)}`
}

/** sameDay tells whether two times are on the same calendar day. */
export function sameDay(a: Date, b: Date): boolean {
  return a.getFullYear() === b.getFullYear() && a.getMonth() === b.getMonth() && a.getDate() === b.getDate()
}

/** formatSince gives when something started: "08:15", with the day if it
 * isn't today: "Mon 21 Dec, 08:15". */
export function formatSince(start: Date, now: Date): string {
  return sameDay(start, now) ? formatTime(start) : `${formatDay(start)}, ${formatTime(start)}`
}

/** dateInput gives a day as typed on the command line: "2026-12-21". */
export function dateInput(d: Date): string {
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`
}

/** dateTimeInput gives a time as typed on the command line, with the
 * seconds only if there are any, so an unchanged time stays exactly the
 * same: "2026-12-21 08:15", "2026-12-21 08:15:30". */
export function dateTimeInput(d: Date): string {
  const seconds = d.getSeconds() ? `:${pad(d.getSeconds())}` : ''
  return `${dateInput(d)} ${formatTime(d)}${seconds}`
}

const monthNames = [
  'January', 'February', 'March', 'April', 'May', 'June',
  'July', 'August', 'September', 'October', 'November', 'December',
]

/** formatDate gives the day, with the year if it isn't the current one:
 * "Mon 21 Dec", "Mon 22 Dec 2025". */
export function formatDate(d: Date, now: Date): string {
  return d.getFullYear() === now.getFullYear() ? formatDay(d) : `${formatDay(d)} ${d.getFullYear()}`
}

/** addDays gives the start of the day n calendar days after d's. */
export function addDays(d: Date, n: number): Date {
  return new Date(d.getFullYear(), d.getMonth(), d.getDate() + n)
}

/** daysBetween counts the calendar days from a's day to b's. */
export function daysBetween(a: Date, b: Date): number {
  const utc = (d: Date) => Date.UTC(d.getFullYear(), d.getMonth(), d.getDate())
  return Math.round((utc(b) - utc(a)) / 86_400_000)
}

/** formatRange gives the days from start to end (excluded) as a heading:
 * "Mon 21 Dec", "Mon 21 – Sun 27 Dec", "December 2026",
 * "Mon 28 Dec 2026 – Sun 3 Jan 2027". The year is left out if it is the
 * current one, except for a month. */
export function formatRange(start: Date, end: Date, now: Date): string {
  const last = addDays(end, -1)
  if (sameDay(start, last)) {
    return formatDate(start, now)
  }
  if (start.getDate() === 1 && sameDay(end, new Date(start.getFullYear(), start.getMonth() + 1, 1))) {
    return `${monthNames[start.getMonth()]} ${start.getFullYear()}`
  }
  const year = last.getFullYear() === now.getFullYear() ? '' : ` ${last.getFullYear()}`
  if (start.getFullYear() !== last.getFullYear()) {
    return `${formatDay(start)} ${start.getFullYear()} – ${formatDay(last)} ${last.getFullYear()}`
  }
  if (start.getMonth() === last.getMonth()) {
    return `${days[start.getDay()]} ${start.getDate()} – ${formatDay(last)}${year}`
  }
  return `${formatDay(start)} – ${formatDay(last)}${year}`
}

/** A span of time: a finished entry has an end, the running one doesn't. */
export interface Span {
  start: Date
  end?: Date
}

/** totalToday adds up the entries that started today, counting the running
 * one up to now. Like the reports, an entry counts for the day it started. */
export function totalToday(entries: Span[], now: Date): number {
  let total = 0
  for (const e of entries) {
    if (sameDay(e.start, now)) {
      total += (e.end ?? now).getTime() - e.start.getTime()
    }
  }
  return total
}
