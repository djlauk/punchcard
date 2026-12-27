// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

import type { Page } from '@playwright/test'
import { expect, test, type SeedEntry } from './fixtures.ts'

// Fixed days in the past, so the tests don't depend on today: the week of
// Monday, 16 June 2025.
const at = (day: number, hours: number, minutes = 0, month = 5) => new Date(2025, month, day, hours, minutes)

const entries: SeedEntry[] = [
  { start: at(13, 9), end: at(13, 10), project: 'admin', message: 'last week' },
  { start: at(16, 8), end: at(16, 9, 30), project: 'teaching', message: 'class A', reference: 'room 12' },
  { start: at(16, 10), end: at(16, 11), project: 'admin', message: 'weekly meeting' },
  // Recorded before the check for overlaps existed: these two clash.
  { start: at(18, 8), end: at(18, 12), project: 'teaching', message: 'marking' },
  { start: at(18, 11), end: at(18, 12, 30), project: 'admin', message: 'twice' },
  { start: at(1, 9, 0, 6), end: at(1, 10, 0, 6), project: 'admin', message: 'next month' },
]

test.use({ seed: { projects: [{ name: 'admin' }, { name: 'teaching' }], entries } })

const week = '#/entries?period=week&date=2025-06-18'

function heading(page: Page) {
  return page.locator('#period-heading')
}

function day(page: Page, name: string) {
  return page.getByRole('region', { name })
}

test('shows the entries of a week, by day, with totals', async ({ page, app }) => {
  await page.goto(app.url + week)
  await expect(heading(page)).toHaveText('Mon 16 – Sun 22 Jun 2025')
  await expect(page.getByRole('button', { name: 'Week', exact: true })).toHaveAttribute('aria-pressed', 'true')

  const monday = day(page, 'Mon 16 Jun 2025')
  await expect(monday.getByRole('heading')).toHaveText(/Mon 16 Jun 2025\s+·\s+2:30/)
  await expect(monday.getByRole('listitem')).toHaveCount(2)
  await expect(monday.getByRole('listitem').first()).toContainText('08:00–09:30')
  await expect(monday.getByRole('listitem').first()).toContainText('class A')
  await expect(monday.getByRole('listitem').first()).toContainText('teaching · room 12')
  await expect(monday.getByRole('listitem').first()).toContainText('1:30')
  await expect(day(page, 'Wed 18 Jun 2025').getByRole('heading')).toHaveText(/5:30/)
  await expect(page.getByText('last week')).toHaveCount(0)
  await expect(page.locator('.total')).toHaveText('Total: 8:00')
})

test('marks clashes', async ({ page, app }) => {
  await page.goto(app.url + week)
  await expect(page.getByText('2 entries clash with others.')).toBeVisible()
  const marking = page.getByRole('listitem').filter({ has: page.getByText('marking', { exact: true }) })
  await expect(marking).toHaveClass(/clash/)
  await expect(marking).toContainText('Clashes with 11:00–12:30 "twice"')
  await expect(page.getByRole('listitem').filter({ has: page.getByText('class A', { exact: true }) })).not.toHaveClass(
    /clash/,
  )
})

test('goes back and forth, and keeps the place on reload', async ({ page, app }) => {
  await page.goto(app.url + week)
  await page.getByRole('button', { name: 'Previous' }).click()
  await expect(heading(page)).toHaveText('Mon 9 – Sun 15 Jun 2025')
  await expect(page.getByText('last week')).toBeVisible()
  await page.reload()
  await expect(heading(page)).toHaveText('Mon 9 – Sun 15 Jun 2025')
  await page.getByRole('button', { name: 'Next' }).click()
  await page.getByRole('button', { name: 'Next' }).click()
  await expect(heading(page)).toHaveText('Mon 23 – Sun 29 Jun 2025')
  await expect(page.getByText('No entries in this period.')).toBeVisible()
  await page.goBack()
  await expect(heading(page)).toHaveText('Mon 16 – Sun 22 Jun 2025')
})

test('switches between day, week, month and from–to', async ({ page, app }) => {
  await page.goto(app.url + week)
  await expect(heading(page)).toHaveText('Mon 16 – Sun 22 Jun 2025')
  // Today isn't in that week: the first day.
  await page.getByRole('button', { name: 'Day', exact: true }).click()
  await expect(heading(page)).toHaveText('Mon 16 Jun 2025')
  await expect(page.getByRole('listitem')).toHaveCount(2)

  await page.getByRole('button', { name: 'Month', exact: true }).click()
  await expect(heading(page)).toHaveText('June 2025')
  await expect(page.getByText('last week')).toBeVisible()
  await expect(page.getByText('next month')).toHaveCount(0)

  await page.getByRole('button', { name: 'From–to' }).click()
  await expect(page.getByLabel('From')).toHaveValue('2025-06-01')
  await expect(page.getByLabel('To')).toHaveValue('2025-06-30')
  await page.getByLabel('From').fill('20250613')
  await page.getByLabel('To').fill('2025-06-16')
  await page.getByRole('button', { name: 'Show' }).click()
  await expect(heading(page)).toHaveText('Fri 13 – Mon 16 Jun 2025')
  await expect(page.locator('.total')).toHaveText('Total: 3:30')
  await page.getByRole('button', { name: 'Next' }).click()
  await expect(heading(page)).toHaveText('Tue 17 – Fri 20 Jun 2025')
})

test('explains a range it cannot read', async ({ page, app }) => {
  await page.goto(app.url + '#/entries?from=someday&to=.')
  await expect(page.getByRole('alert')).toContainText('invalid date "someday"')
})

test('navigates between the pages', async ({ page, app }) => {
  await page.goto(app.url)
  await page.getByRole('link', { name: 'Entries' }).click()
  await expect(page.getByRole('button', { name: 'Week', exact: true })).toHaveAttribute('aria-pressed', 'true')
  await expect(page.getByRole('link', { name: 'Entries' })).toHaveAttribute('aria-current', 'page')
  await page.getByRole('link', { name: 'Now' }).click()
  await page.getByRole('link', { name: 'Today' }).click()
  await expect(page.getByRole('button', { name: 'Day', exact: true })).toHaveAttribute('aria-pressed', 'true')
})

test('shows a change made on the command line', async ({ page, app }) => {
  // After all the other entries: a start before them would clash with them
  // while it runs.
  await page.goto(app.url + '#/entries?period=day&date=2025-07-02')
  await expect(page.getByText('No entries in this period.')).toBeVisible()
  await app.cli('work', 'start', '--project', 'admin', '--message', 'from the terminal', '--time', '2025-07-02 10:00')
  await app.cli('work', 'stop', '--time', '2025-07-02 11:15')
  await expect(page.getByText('from the terminal')).toBeVisible()
  await expect(page.locator('.total')).toHaveText('Total: 1:15')
})

test.describe('narrow window', () => {
  test.use({ viewport: { width: 360, height: 800 } })

  test('nothing sticks out to the side', async ({ page, app }) => {
    await page.goto(app.url + week)
    await expect(heading(page)).toHaveText('Mon 16 – Sun 22 Jun 2025')
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(360)
  })
})
