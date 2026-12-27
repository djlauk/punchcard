// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

// The page shown, in the address after #, so reloading, the back button
// and bookmarks keep the place: "#/" for Now,
// "#/entries?period=week&date=2026-12-21" or "#/entries?from=…&to=…".

export type Kind = 'day' | 'week' | 'month'

/** The period of the Entries page: a day, week or month containing date
 * (today if missing), or the days from–to, both included. Days are kept as
 * typed, e.g. "2026-12-21" or "-7"; the server reads them. */
export type EntriesQuery = { kind: Kind; date?: string } | { kind: 'range'; from: string; to: string }

export type Route = { page: 'now' } | { page: 'entries'; query: EntriesQuery }

const kinds: Kind[] = ['day', 'week', 'month']

export function parseRoute(hash: string): Route {
  const [path, search = ''] = hash.replace(/^#/, '').split('?', 2)
  if (path !== '/entries') {
    return { page: 'now' }
  }
  const params = new URLSearchParams(search)
  const from = params.get('from')
  const to = params.get('to')
  if (from !== null && to !== null) {
    return { page: 'entries', query: { kind: 'range', from, to } }
  }
  const period = params.get('period') as Kind
  const date = params.get('date')
  const query: EntriesQuery = { kind: kinds.includes(period) ? period : 'week' }
  if (date) {
    query.date = date
  }
  return { page: 'entries', query }
}

/** queryString gives the query of the Entries page, for the address and
 * for GET /api/entries. */
export function queryString(q: EntriesQuery): string {
  const params =
    q.kind === 'range'
      ? new URLSearchParams({ from: q.from, to: q.to })
      : new URLSearchParams(q.date ? { period: q.kind, date: q.date } : { period: q.kind })
  return params.toString()
}

export function routeHash(route: Route): string {
  return route.page === 'now' ? '#/' : `#/entries?${queryString(route.query)}`
}
