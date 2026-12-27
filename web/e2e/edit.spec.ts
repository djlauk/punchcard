// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

import type { Page } from '@playwright/test'
import { expect, test, type SeedEntry } from './fixtures.ts'

// Fixed days in the past, so the tests don't depend on today: the week of
// Monday, 16 June 2025.
const at = (day: number, hours: number, minutes = 0, seconds = 0) => new Date(2025, 5, day, hours, minutes, seconds)

const entries: SeedEntry[] = [
  { start: at(16, 8, 0, 30), end: at(16, 9, 30), project: 'teaching', message: 'class A', reference: 'room 12' },
  { start: at(16, 10), end: at(16, 11), project: 'admin', message: 'weekly meeting' },
  { start: at(18, 8), end: at(18, 9), project: 'old', message: 'closed work' },
]

test.use({
  seed: {
    projects: [{ name: 'admin' }, { name: 'teaching', description: 'Classes' }, { name: 'old', closed: true }],
    entries,
  },
})

const week = '#/entries?period=week&date=2025-06-16'

function item(page: Page, message: string) {
  return page.getByRole('listitem').filter({ has: page.getByText(message, { exact: true }) })
}

function form(page: Page) {
  return page.getByRole('form')
}

async function edit(page: Page, name: string) {
  await page.getByRole('button', { name: `Edit ${name}` }).click()
  await expect(form(page)).toBeVisible()
}

/** The entries of a day as the command line lists them. */
async function listed(app: { cli(...args: string[]): Promise<string> }, day: string, next: string) {
  return app.cli('report', 'list', '--start', day, '--end', next)
}

test('corrects an entry', async ({ page, app }) => {
  await page.goto(app.url + week)
  await edit(page, '08:00 class A')
  await expect(page.getByLabel('Start', { exact: true })).toHaveValue('2025-06-16 08:00:30')
  await expect(page.getByLabel('End', { exact: true })).toHaveValue('2025-06-16 09:30')
  await expect(page.getByLabel('Project')).toHaveValue('teaching')

  await page.getByLabel('Description').fill('class B')
  await page.getByLabel('End', { exact: true }).fill('2025-06-16 0945')
  await expect(form(page).getByText('→ Mon 16 Jun 2025, 09:45')).toBeVisible()
  await page.getByRole('button', { name: 'Save' }).click()

  await expect(form(page)).toHaveCount(0)
  await expect(item(page, 'class B')).toContainText('08:00–09:45')
  await expect(item(page, 'class B')).toHaveClass(/saved/)
  // The start wasn't touched: still exact to the second.
  expect(await listed(app, '2025-06-16', '2025-06-17')).toContain('"2025-06-16T08:00:30";"2025-06-16T09:45:00"')
})

test('moves an entry to another week, and says where it went', async ({ page, app }) => {
  await page.goto(app.url + week)
  await edit(page, '10:00 weekly meeting')
  await page.getByLabel('Start', { exact: true }).fill('2025-06-24 10:00')
  await page.getByLabel('End', { exact: true }).fill('2025-06-24 11:00')
  await page.getByRole('button', { name: 'Save' }).click()
  await expect(page.getByRole('status')).toContainText('Saved. The entry is now on Tue 24 Jun 2025, outside the period shown.')
  await page.getByRole('link', { name: 'Tue 24 Jun 2025' }).click()
  await expect(page.locator('#period-heading')).toHaveText('Tue 24 Jun 2025')
  await expect(item(page, 'weekly meeting')).toBeVisible()
})

test('refuses a clash and an end before the start, and keeps the input', async ({ page, app }) => {
  await page.goto(app.url + week)
  await edit(page, '08:00 class A')
  await page.getByLabel('Description').fill('longer class')
  await page.getByLabel('End', { exact: true }).fill('2025-06-16 10:30')
  await page.getByRole('button', { name: 'Save' }).click()
  await expect(form(page).getByRole('alert')).toHaveText(
    'This overlaps with "admin: weekly meeting" (Mon 16 Jun, 10:00 to 11:00).',
  )
  await expect(page.getByLabel('Description')).toHaveValue('longer class')

  await page.getByLabel('End', { exact: true }).fill('2025-06-16 0700')
  await page.getByRole('button', { name: 'Save' }).click()
  await expect(form(page).getByRole('alert')).toHaveText('The end must be after the start.')
  await page.getByRole('button', { name: 'Cancel' }).click()
  await expect(item(page, 'class A')).toContainText('08:00–09:30')
})

test('deletes an entry, after asking', async ({ page, app }) => {
  await page.goto(app.url + week)
  await edit(page, '10:00 weekly meeting')
  await form(page).getByRole('button', { name: 'Delete' }).click()
  const confirm = page.getByRole('alertdialog')
  await expect(confirm).toContainText('Delete this entry (10:00–11:00 "weekly meeting")?')
  await confirm.getByRole('button', { name: 'Keep' }).click()
  await expect(page.getByRole('alertdialog')).toHaveCount(0)
  await expect(form(page)).toBeVisible()

  await form(page).getByRole('button', { name: 'Delete' }).click()
  await page.getByRole('alertdialog').getByRole('button', { name: 'Delete' }).click()
  await expect(item(page, 'weekly meeting')).toHaveCount(0)
  expect(await listed(app, '2025-06-16', '2025-06-17')).not.toContain('weekly meeting')
})

test('adds an entry', async ({ page, app }) => {
  await page.goto(app.url + '#/entries?period=day&date=2025-06-17')
  await expect(page.getByText('No entries in this period.')).toBeVisible()
  await page.getByRole('button', { name: 'Add entry' }).click()
  // The day shown is filled in, and the cursor is after it.
  const start = page.getByLabel('Start', { exact: true })
  await expect(start).toHaveValue('2025-06-17 ')
  await expect(start).toBeFocused()
  await page.keyboard.type('1400')
  await page.getByLabel('End', { exact: true }).fill('2025-06-17 1515')
  await page.getByLabel('Project').selectOption('admin')
  await page.getByLabel('Description').fill('forgotten')
  await page.getByRole('button', { name: 'Add', exact: true }).click()

  await expect(item(page, 'forgotten')).toContainText('14:00–15:15')
  await expect(page.locator('.total')).toHaveText('Total: 1:15')
  // Closed projects can't get new entries.
  await page.getByRole('button', { name: 'Add entry' }).click()
  await expect(page.getByLabel('Project').locator('option', { hasText: 'old' })).toHaveCount(0)
})

test('keeps the closed project of an entry', async ({ page, app }) => {
  await page.goto(app.url + week)
  await edit(page, '08:00 closed work')
  await expect(page.getByLabel('Project')).toHaveValue('old')
  await page.getByLabel('Description').fill('closed work, corrected')
  await page.getByRole('button', { name: 'Save' }).click()
  await expect(item(page, 'closed work, corrected')).toBeVisible()
})

test('only one form at a time', async ({ page, app }) => {
  await page.goto(app.url + week)
  await edit(page, '08:00 class A')
  await expect(page.getByRole('button', { name: 'Edit 10:00 weekly meeting' })).toBeDisabled()
  await expect(page.getByRole('button', { name: 'Add entry' })).toBeDisabled()
})

test('refuses a change to an entry changed elsewhere', async ({ page, app, context }) => {
  await page.goto(app.url + week)
  await edit(page, '10:00 weekly meeting')
  await page.getByLabel('Description').fill('my change')

  // Meanwhile, in another window.
  const other = await context.newPage()
  await other.goto(app.url + week)
  await edit(other, '10:00 weekly meeting')
  await other.getByLabel('Description').fill('their change')
  await other.getByRole('button', { name: 'Save' }).click()
  await expect(item(other, 'their change')).toBeVisible()

  // The list updated, the form kept what was typed.
  await expect(page.getByLabel('Description')).toHaveValue('my change')
  await page.getByRole('button', { name: 'Save' }).click()
  await expect(page.getByRole('status')).toContainText('This entry was changed elsewhere in the meantime.')
  await expect(form(page)).toHaveCount(0)
  await expect(item(page, 'their change')).toBeVisible()
})

test('says so when the entry being corrected is deleted elsewhere', async ({ page, app, context }) => {
  await page.goto(app.url + week)
  await edit(page, '10:00 weekly meeting')

  const other = await context.newPage()
  await other.goto(app.url + week)
  await edit(other, '10:00 weekly meeting')
  await form(other).getByRole('button', { name: 'Delete' }).click()
  await other.getByRole('alertdialog').getByRole('button', { name: 'Delete' }).click()

  await expect(page.getByRole('status')).toContainText('The entry you were correcting was changed or deleted elsewhere')
  await expect(form(page)).toHaveCount(0)
})

test.describe('narrow window', () => {
  test.use({ viewport: { width: 360, height: 800 } })

  test('the form fits', async ({ page, app }) => {
    await page.goto(app.url + week)
    await edit(page, '08:00 class A')
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(360)
    await page.screenshot({ path: `screenshots/${test.info().project.name}-edit-narrow.png`, fullPage: true })
  })
})
