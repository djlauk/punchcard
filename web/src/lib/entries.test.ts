// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

import { describe, expect, it } from 'vitest'
import type { Entry } from './api'
import { clashText, groupByDay, shift, switchKind } from './entries'

const day = (d: number, h = 0, m = 0) => new Date(2026, 11, d, h, m)

function entry(id: number, start: Date, end: Date | undefined, message = `entry ${id}`): Entry {
  return { id, start, end, project: 'p', message, reference: '' }
}

describe('shift', () => {
  it('goes to the period before and after', () => {
    // Monday 21 to Monday 28 December.
    expect(shift({ kind: 'week' }, day(21), day(28), -1)).toEqual({ kind: 'week', date: '2026-12-20' })
    expect(shift({ kind: 'week' }, day(21), day(28), 1)).toEqual({ kind: 'week', date: '2026-12-28' })
    expect(shift({ kind: 'month' }, day(1), new Date(2027, 0, 1), 1)).toEqual({ kind: 'month', date: '2027-01-01' })
  })

  it('keeps the length of a range', () => {
    const q = { kind: 'range' as const, from: '2026-12-01', to: '2026-12-03' }
    expect(shift(q, day(1), day(4), -1)).toEqual({ kind: 'range', from: '2026-11-28', to: '2026-11-30' })
    expect(shift(q, day(1), day(4), 1)).toEqual({ kind: 'range', from: '2026-12-04', to: '2026-12-06' })
  })
})

describe('switchKind', () => {
  it('keeps the place: today if shown, else the first day', () => {
    const now = day(23, 15)
    expect(switchKind('day', day(21), day(28), now)).toEqual({ kind: 'day', date: '2026-12-23' })
    expect(switchKind('day', day(14), day(21), now)).toEqual({ kind: 'day', date: '2026-12-14' })
    expect(switchKind('month', day(21), day(28), now)).toEqual({ kind: 'month', date: '2026-12-23' })
    expect(switchKind('range', day(21), day(28), now)).toEqual({ kind: 'range', from: '2026-12-21', to: '2026-12-27' })
  })
})

describe('groupByDay', () => {
  it('groups by the day of the start, the running entry last', () => {
    const entries = [entry(1, day(21, 8), day(21, 9)), entry(2, day(21, 23), day(22, 1)), entry(3, day(23, 8), day(23, 9))]
    const running = entry(0, day(23, 10), undefined)
    const groups = groupByDay(entries, running)
    expect(groups.map((g) => [g.date, g.entries.map((e) => e.id)])).toEqual([
      ['2026-12-21', [1, 2]],
      ['2026-12-23', [3, 0]],
    ])
    expect(groups[0].day).toEqual(day(21))
  })
})

describe('clashText', () => {
  it('names the other entry, with its day if it is another one', () => {
    const e = entry(1, day(21, 8), day(21, 10))
    expect(clashText(e, entry(2, day(21, 9), day(21, 11), 'class A'), day(22))).toBe('Clashes with 09:00–11:00 "class A"')
    expect(clashText(e, entry(3, day(20, 23), day(21, 9), 'night'), day(22))).toBe(
      'Clashes with Sun 20 Dec, 23:00–09:00 "night"',
    )
    expect(clashText(e, entry(0, day(21, 9, 30), undefined, 'running'), day(22))).toBe('Clashes with 09:30–now "running"')
  })
})
