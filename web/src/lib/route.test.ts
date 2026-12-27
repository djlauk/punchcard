// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

import { describe, expect, it } from 'vitest'
import { parseRoute, queryString, routeHash, type Route } from './route'

describe('parseRoute', () => {
  it('reads the page and the period', () => {
    expect(parseRoute('')).toEqual({ page: 'now' })
    expect(parseRoute('#/')).toEqual({ page: 'now' })
    expect(parseRoute('#/entries')).toEqual({ page: 'entries', query: { kind: 'week' } })
    expect(parseRoute('#/entries?period=day')).toEqual({ page: 'entries', query: { kind: 'day' } })
    expect(parseRoute('#/entries?period=month&date=2026-12-21')).toEqual({
      page: 'entries',
      query: { kind: 'month', date: '2026-12-21' },
    })
    expect(parseRoute('#/entries?from=-7&to=.')).toEqual({ page: 'entries', query: { kind: 'range', from: '-7', to: '.' } })
  })

  it('falls back for what it does not know', () => {
    expect(parseRoute('#/elsewhere')).toEqual({ page: 'now' })
    expect(parseRoute('#/entries?period=year')).toEqual({ page: 'entries', query: { kind: 'week' } })
    expect(parseRoute('#/entries?from=-7')).toEqual({ page: 'entries', query: { kind: 'week' } })
  })
})

describe('routeHash', () => {
  it('round-trips', () => {
    const routes: Route[] = [
      { page: 'now' },
      { page: 'entries', query: { kind: 'week' } },
      { page: 'entries', query: { kind: 'day', date: '2026-12-21' } },
      { page: 'entries', query: { kind: 'range', from: '2026-12-01', to: '-1' } },
    ]
    for (const r of routes) {
      expect(parseRoute(routeHash(r))).toEqual(r)
    }
  })

  it('gives the query for the server', () => {
    expect(queryString({ kind: 'week', date: '2026-12-21' })).toBe('period=week&date=2026-12-21')
    expect(queryString({ kind: 'range', from: '-7', to: '.' })).toBe('from=-7&to=.')
  })
})
