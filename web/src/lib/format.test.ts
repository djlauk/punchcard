// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

import { describe, expect, it } from 'vitest'
import {
  dateInput,
  formatDay,
  formatDuration,
  formatSince,
  formatTime,
  fromInputs,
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

describe('inputs', () => {
  it('round-trips date and time', () => {
    expect(dateInput(mon)).toBe('2026-12-21')
    expect(formatTime(mon)).toBe('08:05')
    expect(fromInputs('2026-12-21', '08:05')).toEqual(new Date(2026, 11, 21, 8, 5))
    expect(fromInputs('2026-12-21', '08:05:30')).toEqual(mon)
  })

  it('refuses empty and invalid values', () => {
    expect(fromInputs('', '08:05')).toBeNull()
    expect(fromInputs('2026-12-21', '')).toBeNull()
    expect(fromInputs('2026-02-30', '08:05')).toBeNull()
    expect(fromInputs('2026-12-21', '24:00')).toBeNull()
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
