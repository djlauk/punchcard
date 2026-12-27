// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

import { describe, expect, it } from 'vitest'
import {
  addDays,
  dateInput,
  daysBetween,
  formatDate,
  formatRange,
  formatDay,
  formatDuration,
  formatSince,
  formatTime,
  sameDay,
  totalToday,
} from './format'

// Local times, so the tests don't depend on the machine's time zone.
const mon = new Date(2026, 11, 21, 8, 5, 30)
const tue = new Date(2026, 11, 22, 15, 0)

describe('formatTime and formatDay', () => {
  it('formats in 24-hour time and English', () => {
    expect(formatTime(mon)).toBe('08:05')
    expect(formatTime(new Date(2026, 11, 21, 23, 59))).toBe('23:59')
    expect(formatDay(mon)).toBe('Mon 21 Dec')
    expect(formatDay(new Date(2027, 0, 3))).toBe('Sun 3 Jan')
  })
})

describe('formatDuration', () => {
  it('gives hours and minutes', () => {
    expect(formatDuration(0)).toBe('0:00')
    expect(formatDuration(59_999)).toBe('0:00')
    expect(formatDuration(83 * 60_000)).toBe('1:23')
    expect(formatDuration(25 * 3_600_000 + 5 * 60_000)).toBe('25:05')
  })

  it('counts negative durations as 0', () => {
    expect(formatDuration(-60_000)).toBe('0:00')
  })
})

describe('sameDay and formatSince', () => {
  it('leaves out the day for today', () => {
    expect(sameDay(mon, new Date(2026, 11, 21, 23, 59))).toBe(true)
    expect(sameDay(mon, tue)).toBe(false)
    expect(formatSince(mon, new Date(2026, 11, 21, 12, 0))).toBe('08:05')
    expect(formatSince(mon, tue)).toBe('Mon 21 Dec, 08:05')
  })
})

describe('dateInput', () => {
  it('gives the day as on the command line', () => {
    expect(dateInput(mon)).toBe('2026-12-21')
    expect(dateInput(new Date(2027, 0, 3))).toBe('2027-01-03')
  })
})

describe('formatDate', () => {
  it('adds the year if it is not the current one', () => {
    expect(formatDate(mon, tue)).toBe('Mon 21 Dec')
    expect(formatDate(mon, new Date(2027, 0, 1))).toBe('Mon 21 Dec 2026')
  })
})

describe('addDays and daysBetween', () => {
  it('count calendar days, also across a daylight saving change', () => {
    expect(addDays(mon, 11)).toEqual(new Date(2027, 0, 1))
    expect(addDays(new Date(2026, 2, 28, 23, 30), 1)).toEqual(new Date(2026, 2, 29))
    expect(daysBetween(new Date(2026, 2, 28), new Date(2026, 3, 4))).toBe(7)
    expect(daysBetween(new Date(2026, 9, 25, 23, 0), new Date(2026, 9, 26, 1, 0))).toBe(1)
  })
})

describe('formatRange', () => {
  const now = new Date(2026, 11, 22)
  const range = (from: Date, days: number) => formatRange(from, addDays(from, days), now)

  it('gives a day, a week, a month', () => {
    expect(range(mon, 1)).toBe('Mon 21 Dec')
    expect(range(mon, 7)).toBe('Mon 21 – Sun 27 Dec')
    expect(formatRange(new Date(2026, 11, 1), new Date(2027, 0, 1), now)).toBe('December 2026')
    expect(formatRange(new Date(2026, 1, 1), new Date(2026, 2, 1), now)).toBe('February 2026')
  })

  it('names both months, and both years if they differ', () => {
    expect(range(new Date(2026, 10, 30), 7)).toBe('Mon 30 Nov – Sun 6 Dec')
    expect(range(new Date(2026, 11, 28), 7)).toBe('Mon 28 Dec 2026 – Sun 3 Jan 2027')
  })

  it('adds the year if it is not the current one', () => {
    expect(range(new Date(2025, 11, 22), 7)).toBe('Mon 22 – Sun 28 Dec 2025')
    expect(range(new Date(2025, 11, 22), 1)).toBe('Mon 22 Dec 2025')
  })
})

describe('totalToday', () => {
  const now = new Date(2026, 11, 22, 12, 0)

  it('adds up today, with the running entry up to now', () => {
    const entries = [
      { start: new Date(2026, 11, 22, 8, 0), end: new Date(2026, 11, 22, 9, 30) },
      { start: new Date(2026, 11, 22, 10, 0), end: new Date(2026, 11, 22, 11, 0) },
      { start: new Date(2026, 11, 22, 11, 15) },
    ]
    expect(formatDuration(totalToday(entries, now))).toBe('3:15')
  })

  it('leaves out entries that started on another day', () => {
    const entries = [{ start: new Date(2026, 11, 21, 17, 0) }]
    expect(totalToday(entries, now)).toBe(0)
  })
})
