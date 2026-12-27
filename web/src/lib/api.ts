// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

// The API of `punchcard web`: queries are GET requests, commands are
// POST /api/<operation>. Times are converted to Date here.

import { formatDay, formatTime } from './format'

export interface Entry {
  /** 0 for the running entry. */
  id: number
  start: Date
  /** Missing for the running entry. */
  end?: Date
  project: string
  message: string
  reference: string
}

export interface Project {
  name: string
  description: string
  reference: string
  closed: boolean
}

/** An entry on the Entries page. */
export interface ListEntry extends Entry {
  /** The entries this one clashes with, by start. */
  overlaps: Entry[]
}

/** What the Entries page shows. */
export interface Entries {
  /** The range shown; end is excluded. */
  start: Date
  end: Date
  /** The finished entries starting in the range, by start. */
  entries: ListEntry[]
  /** The running entry, if it started in the range. */
  running: Entry | null
  /** The hours per day (YYYY-MM-DD) of the finished entries, and in all. */
  days: { date: string; hours: number }[]
  total: number
  /** All projects, closed ones included. */
  projects: Project[]
}

export interface Recent {
  project: string
  message: string
  reference: string
}

export interface Now {
  running: Entry | null
  projects: Project[]
  recent: Recent[]
  today: Entry[]
}

interface EntryJSON {
  id: number
  start: string
  end?: string
  project: string
  message: string
  reference: string
}

function toEntry(e: EntryJSON): Entry {
  return { ...e, start: new Date(e.start), end: e.end ? new Date(e.end) : undefined }
}

/** ApiError is an error response of the server, or a failed connection
 * (code "offline"). */
export class ApiError extends Error {
  code: string
  entry?: Entry

  constructor(message: string, code: string, entry?: Entry) {
    super(message)
    this.code = code
    this.entry = entry
  }
}

async function request(path: string, body?: object): Promise<Response> {
  let resp: Response
  try {
    resp = await fetch(
      path,
      body
        ? { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) }
        : undefined,
    )
  } catch {
    throw new ApiError("Can't reach punchcard. Is `punchcard web` still running?", 'offline')
  }
  if (!resp.ok) {
    let e: { error?: string; code?: string; entry?: EntryJSON } = {}
    try {
      e = await resp.json()
    } catch {
      // Not from the API, e.g. a proxy error; the status says enough.
    }
    throw new ApiError(e.error ?? `Request failed: ${resp.status} ${resp.statusText}`, e.code ?? 'internal', e.entry && toEntry(e.entry))
  }
  return resp
}

export async function getNow(): Promise<Now> {
  const resp = await request('api/now')
  const now = await resp.json()
  return { ...now, running: now.running && toEntry(now.running), today: now.today.map(toEntry) }
}

/** The values of an entry, to add or correct it; the running one has no
 * end. */
export interface EntryValues {
  project: string
  message: string
  reference: string
  start: Date
  end?: Date
}

/** The entry as the page shows it, as the server expects it back. */
function shownEntry(e: Entry) {
  const { id, start, end, project, message, reference } = e
  return { id, start: start.toISOString(), end: end?.toISOString(), project, message, reference }
}

function valuesJSON(v: EntryValues) {
  const { project, message, reference, start, end } = v
  return { project, message, reference, start: start.toISOString(), end: end?.toISOString() }
}

/** updateRunning corrects the running entry, as the page showed it, and
 * gives it back as saved. Refused with code "changed" if it was changed
 * elsewhere, or another one runs by now, and "not-running" if it was
 * stopped. */
export async function updateRunning(entry: Entry, values: EntryValues): Promise<Entry> {
  const { project, message, reference, start } = values
  const resp = await request('api/update-running', {
    entry: shownEntry(entry),
    project,
    message,
    reference,
    start: start.toISOString(),
  })
  return toEntry(await resp.json())
}

/** addEntry adds a finished entry, and gives it back as saved. */
export async function addEntry(values: EntryValues): Promise<Entry> {
  const resp = await request('api/add', valuesJSON(values))
  return toEntry(await resp.json())
}

/** updateEntry corrects an entry, as the page showed it, and gives it back
 * as saved. Refused with code "changed" or "not-found" if it was changed or
 * deleted elsewhere in the meantime. */
export async function updateEntry(entry: Entry, values: EntryValues): Promise<Entry> {
  const resp = await request('api/update', { entry: shownEntry(entry), ...valuesJSON(values) })
  return toEntry(await resp.json())
}

/** deleteEntry deletes an entry, as the page showed it. */
export async function deleteEntry(entry: Entry): Promise<void> {
  await request('api/delete', { entry: shownEntry(entry) })
}

/** getEntries loads the Entries page, for a query as from queryString. */
export async function getEntries(query: string): Promise<Entries> {
  const resp = await request(`api/entries?${query}`)
  const e = await resp.json()
  return {
    ...e,
    start: new Date(e.start),
    end: new Date(e.end),
    entries: e.entries.map((le: EntryJSON & { overlaps: EntryJSON[] }) => ({
      ...toEntry(le),
      overlaps: le.overlaps.map(toEntry),
    })),
    running: e.running && toEntry(e.running),
  }
}

/** parseTime reads a time as typed, e.g. "-1 815", the same way as the
 * command line does. */
export async function parseTime(text: string): Promise<Date> {
  const resp = await request(`api/time?text=${encodeURIComponent(text)}`)
  const result: { time: string } = await resp.json()
  return new Date(result.time)
}

export async function start(work: Recent, at?: Date): Promise<void> {
  const { project, message, reference } = work
  await request('api/start', { project, message, reference, start: at?.toISOString() })
}

export async function stop(at?: Date): Promise<void> {
  await request('api/stop', { end: at?.toISOString() })
}

/** describe names an entry in a message: "admin: weekly meeting". */
export function describe(e: Recent): string {
  return `${e.project}: ${e.message}`
}

/** errorMessage gives the message to show for an error, in plain language. */
export function errorMessage(err: unknown): string {
  if (!(err instanceof ApiError)) {
    return `Something went wrong: ${err}`
  }
  const e = err.entry
  if (err.code === 'forgotten-stop' && e) {
    return `"${describe(e)}" has been running since ${formatDay(e.start)}, ${formatTime(e.start)}. Did you forget to stop it? Stop it at the time you finished first.`
  }
  if (err.code === 'changed') {
    return 'This entry was changed elsewhere in the meantime. It now shows as it is saved; make your change again if it is still needed.'
  }
  if (err.code === 'not-found') {
    return 'This entry was deleted elsewhere in the meantime.'
  }
  if (err.code === 'overlap' && e) {
    const when = e.end
      ? `${formatDay(e.start)}, ${formatTime(e.start)} to ${formatTime(e.end)}`
      : `the running entry since ${formatDay(e.start)}, ${formatTime(e.start)}`
    return `This overlaps with "${describe(e)}" (${when}).`
  }
  const message = err.message
  return message.charAt(0).toUpperCase() + message.slice(1) + (/[.?!]$/.test(message) ? '' : '.')
}
