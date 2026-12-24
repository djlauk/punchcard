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

/** dateInput gives the value of an <input type="date">: "2026-12-21". */
export function dateInput(d: Date): string {
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`
}

/** fromInputs combines the values of a date and a time input into a local
 * time, or null if one of them is empty or invalid. */
export function fromInputs(date: string, time: string): Date | null {
  const dm = /^(\d{4})-(\d{2})-(\d{2})$/.exec(date)
  const tm = /^(\d{2}):(\d{2})(?::(\d{2}))?$/.exec(time)
  if (!dm || !tm) {
    return null
  }
  const [year, month, day] = [Number(dm[1]), Number(dm[2]), Number(dm[3])]
  const [hours, minutes, seconds] = [Number(tm[1]), Number(tm[2]), Number(tm[3] ?? 0)]
  const d = new Date(year, month - 1, day, hours, minutes, seconds)
  if (d.getFullYear() !== year || d.getMonth() !== month - 1 || d.getDate() !== day || hours > 23 || minutes > 59 || seconds > 59) {
    return null
  }
  return d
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
