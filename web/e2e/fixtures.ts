// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

// The `app` fixture starts `punchcard web` on a temporary config and data
// file, filled from the `seed` option, and stops it after the test. The
// browser and the server run on the same computer, so they share the time
// zone, and times can be given as local Date values.

import { test as base } from '@playwright/test'
import { execFile, spawn } from 'node:child_process'
import { mkdtemp, rm, writeFile } from 'node:fs/promises'
import { createServer } from 'node:net'
import { tmpdir } from 'node:os'
import path from 'node:path'
import { promisify } from 'node:util'

export { expect } from '@playwright/test'

const binary = path.resolve(import.meta.dirname, '../..', process.platform === 'win32' ? 'punchcard.exe' : 'punchcard')

export interface SeedProject {
  name: string
  description?: string
  closed?: boolean
}

export interface SeedEntry {
  start: Date
  end?: Date
  project: string
  message: string
  reference?: string
}

export interface Seed {
  projects: SeedProject[]
  entries?: SeedEntry[]
  running?: SeedEntry
}

export interface App {
  /** The address of the web view. */
  url: string
  /** Runs the command line on the same config and data file. */
  cli(...args: string[]): Promise<string>
}

/** today gives a time of today. */
export function today(hours: number, minutes = 0): Date {
  const d = new Date()
  return new Date(d.getFullYear(), d.getMonth(), d.getDate(), hours, minutes)
}

/** minutesAgo gives a time before now, to the minute. */
export function minutesAgo(minutes: number): Date {
  const d = new Date(Date.now() - minutes * 60_000)
  d.setSeconds(0, 0)
  return d
}

/** daysAgo gives a time of an earlier day. */
export function daysAgo(days: number, hours: number, minutes = 0): Date {
  const d = today(hours, minutes)
  d.setDate(d.getDate() - days)
  return d
}

const pad = (n: number) => String(Math.abs(n)).padStart(2, '0')

/** yamlTime gives a local time with its offset, as the data file has it. */
function yamlTime(d: Date): string {
  const offset = -d.getTimezoneOffset()
  const sign = offset < 0 ? '-' : '+'
  return (
    `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}` +
    `T${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}` +
    `${sign}${pad(Math.trunc(offset / 60))}:${pad(offset % 60)}`
  )
}

/** yamlString quotes a string for YAML. */
function yamlString(s: string): string {
  return `'${s.replaceAll("'", "''")}'`
}

function yamlEntry(e: SeedEntry, indent: string): string {
  let s = `${indent}start: ${yamlTime(e.start)}\n`
  if (e.end) {
    s += `${indent}end: ${yamlTime(e.end)}\n`
  }
  s += `${indent}project: ${yamlString(e.project)}\n${indent}message: ${yamlString(e.message)}\n`
  if (e.reference) {
    s += `${indent}reference: ${yamlString(e.reference)}\n`
  }
  return s
}

function dataFile(seed: Seed): string {
  let s = 'projects:\n'
  if (seed.projects.length === 0) {
    s = 'projects: {}\n'
  }
  for (const p of seed.projects) {
    s += `  ${yamlString(p.name)}:\n    name: ${yamlString(p.name)}\n`
    s += `    description: ${yamlString(p.description ?? '')}\n`
    if (p.closed) {
      s += '    closed: true\n'
    }
  }
  s += 'entries:\n'
  for (const e of seed.entries ?? []) {
    s += yamlEntry(e, '  ').replace(/^ {2}/, '- ')
  }
  if (seed.running) {
    s += `current:\n${yamlEntry(seed.running, '  ')}`
  }
  return s
}

/** freePort asks the system for a port that is free right now. */
function freePort(): Promise<number> {
  return new Promise((resolve, reject) => {
    const server = createServer()
    server.on('error', reject)
    server.listen(0, '127.0.0.1', () => {
      const address = server.address()
      server.close(() => (typeof address === 'object' && address ? resolve(address.port) : reject(new Error('no port'))))
    })
  })
}

export const test = base.extend<{ seed: Seed; app: App }>({
  seed: [{ projects: [{ name: 'admin', description: 'Administration' }, { name: 'teaching' }] }, { option: true }],

  app: async ({ seed }, use) => {
    const dir = await mkdtemp(path.join(tmpdir(), 'punchcard-e2e-'))
    const config = path.join(dir, 'config.yaml')
    const data = path.join(dir, 'data.yaml')
    await writeFile(config, `storage:\n  data: ${yamlString(data)}\n`)
    await writeFile(data, dataFile(seed))

    const port = await freePort()
    const server = spawn(binary, ['--config', config, 'web', '--no-open', '--port', String(port)])
    let output = ''
    await new Promise<void>((resolve, reject) => {
      server.on('error', reject)
      server.on('exit', (code) => reject(new Error(`punchcard web ended (${code}): ${output}`)))
      const collect = (chunk: Buffer) => {
        output += chunk
        if (output.includes('punchcard web view:')) {
          resolve()
        }
      }
      server.stdout.on('data', collect)
      server.stderr.on('data', collect)
    })

    const cli = async (...args: string[]) => {
      const { stdout } = await promisify(execFile)(binary, ['--config', config, ...args])
      return stdout
    }
    try {
      await use({ url: `http://127.0.0.1:${port}/`, cli })
    } finally {
      server.removeAllListeners('exit')
      // Wait until it has ended: on Windows, its folder can't be removed
      // while it watches it.
      await new Promise((resolve) => {
        server.on('exit', resolve)
        server.kill()
      })
      await rm(dir, { recursive: true, force: true, maxRetries: 5 })
    }
  },
})
