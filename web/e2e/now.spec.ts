// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

import type { Page } from '@playwright/test'
import { daysAgo, expect, minutesAgo, test } from './fixtures.ts'

const projects = [{ name: 'admin', description: 'Administration' }, { name: 'teaching' }]

function running(page: Page) {
  return page.getByRole('region', { name: 'Working on' })
}

function todayList(page: Page) {
  return page.getByRole('region', { name: 'Today' })
}

test.describe('nothing running', () => {
  test('starts work now', async ({ page, app }) => {
    await page.goto(app.url)
    await expect(running(page)).toContainText("You're not working on anything.")
    await page.getByLabel('Project').selectOption('admin')
    await page.getByLabel('Description').fill('weekly meeting')
    await page.getByLabel('Reference').fill('R-1')
    await page.getByRole('button', { name: 'Start' }).click()

    await expect(running(page)).toContainText('weekly meeting')
    await expect(running(page)).toContainText('admin · R-1')
    await expect(todayList(page)).toContainText('now')
    expect(await app.cli('work', 'status')).toContain('weekly meeting')
    // The form is ready for the next one.
    await expect(page.getByLabel('Description')).toHaveValue('')
    await expect(page.getByRole('button', { name: 'Switch' })).toBeVisible()
  })

  test('starts work earlier, with a short form', async ({ page, app }) => {
    await page.goto(app.url)
    await page.getByLabel('Project').selectOption('teaching')
    await page.getByLabel('Description').fill('class A')
    await page.getByLabel('earlier').check()
    await page.getByLabel('Started at').fill('-10m')
    await expect(page.getByText(/^→ /)).toBeVisible()
    await page.getByRole('button', { name: 'Start' }).click()

    await expect(running(page)).toContainText('class A')
    await expect(running(page).locator('.elapsed')).toHaveText(/^0:(09|10|11)$/)
  })

  test('says what a typed time means, or why it is wrong', async ({ page, app }) => {
    await page.goto(app.url)
    await page.getByLabel('earlier').check()
    const field = page.getByLabel('Started at')
    await field.fill('-1 815')
    await expect(page.getByText(/^→ \w{3} \d{1,2} \w{3}, 08:15$/)).toBeVisible()
    await field.fill('noon')
    await expect(page.getByText(/invalid time "noon"/i)).toBeVisible()
  })

  test('asks for the missing values', async ({ page, app }) => {
    await page.goto(app.url)
    await page.getByRole('button', { name: 'Start' }).click()
    // The browser's own check comes first: nothing is sent.
    expect(await page.getByLabel('Project').evaluate((el: HTMLSelectElement) => el.validity.valid)).toBe(false)
    await expect(running(page)).toContainText("You're not working on anything.")
  })

  test.describe('without projects', () => {
    test.use({ seed: { projects: [] } })

    test('explains how to create one', async ({ page, app }) => {
      await page.goto(app.url)
      await expect(page.getByText('There are no projects yet.')).toBeVisible()
      await expect(page.getByLabel('Project')).toHaveCount(0)
    })
  })
})

test.describe('something running', () => {
  test.use({
    seed: {
      projects,
      entries: [{ start: minutesAgo(120), end: minutesAgo(90), project: 'teaching', message: 'class A', reference: 'room 12' }],
      running: { start: minutesAgo(30), project: 'admin', message: 'email' },
    },
  })

  test('shows it, with the time so far', async ({ page, app }) => {
    await page.goto(app.url)
    await expect(running(page)).toContainText('email')
    await expect(running(page).locator('.elapsed')).toHaveText(/^0:(29|30|31)$/)
    await expect(page.getByRole('heading', { name: 'Switch to' })).toBeVisible()
  })

  test('stops it', async ({ page, app }) => {
    await page.goto(app.url)
    await running(page).getByRole('button', { name: 'Stop', exact: true }).click()
    await expect(running(page)).toContainText("You're not working on anything.")
    await expect(todayList(page)).toContainText('email')
  })

  test('stops it at a time', async ({ page, app }) => {
    await page.goto(app.url)
    await running(page).getByRole('button', { name: 'Stop at…' }).click()
    await page.getByLabel('Stopped at').fill('-5m')
    await running(page).getByRole('button', { name: 'Stop', exact: true }).click()
    await expect(running(page)).toContainText("You're not working on anything.")
    expect(await app.cli('report', 'list')).toContain('"admin";"email"')
  })

  test('refuses an end before the start', async ({ page, app }) => {
    await page.goto(app.url)
    await running(page).getByRole('button', { name: 'Stop at…' }).click()
    await page.getByLabel('Stopped at').fill('-1h')
    await running(page).getByRole('button', { name: 'Stop', exact: true }).click()
    await expect(running(page).getByRole('alert')).toContainText('The end must be after the start')
    await expect(running(page)).toContainText('email')
  })

  test('switches to other work', async ({ page, app }) => {
    await page.goto(app.url)
    await page.getByLabel('Project').selectOption('teaching')
    await page.getByLabel('Description').fill('marking')
    await page.getByRole('button', { name: 'Switch' }).click()
    await expect(running(page)).toContainText('marking')
    await expect(todayList(page)).toContainText('email')
  })

  test('resumes recent work', async ({ page, app }) => {
    await page.goto(app.url)
    const recent = page.getByRole('region', { name: 'Recent' })
    await expect(recent).toContainText('class A')
    await expect(recent).not.toContainText('email')
    await recent.getByRole('button', { name: 'Resume' }).click()
    await expect(running(page)).toContainText('class A')
    await expect(running(page)).toContainText('teaching · room 12')
  })

  test('corrects it', async ({ page, app }) => {
    await page.goto(app.url)
    await running(page).getByRole('button', { name: 'Edit' }).click()
    const start = page.getByLabel('Start', { exact: true })
    await expect(start).toHaveValue(/^\d{4}-\d{2}-\d{2} \d{2}:\d{2}$/)
    // It keeps running: no end, and it isn't deleted here.
    await expect(page.getByLabel('End', { exact: true })).toHaveCount(0)
    await expect(running(page).getByRole('button', { name: 'Delete' })).toHaveCount(0)

    await running(page).getByLabel('Description').fill('email and calls')
    await running(page).getByLabel('Reference').fill('R-7')
    await start.fill('-45m')
    await running(page).getByRole('button', { name: 'Save' }).click()
    await expect(running(page)).toContainText('email and calls')
    await expect(running(page)).toContainText('admin · R-7')
    await expect(running(page).locator('.elapsed')).toHaveText(/^0:(44|45|46)$/)
    expect(await app.cli('work', 'status')).toContain('email and calls')
  })

  test('refuses a start during a finished entry', async ({ page, app }) => {
    await page.goto(app.url)
    await running(page).getByRole('button', { name: 'Edit' }).click()
    await page.getByLabel('Start', { exact: true }).fill('-100m')
    await running(page).getByRole('button', { name: 'Save' }).click()
    await expect(running(page).getByRole('alert')).toContainText('This overlaps with "teaching: class A"')
    await running(page).getByRole('button', { name: 'Cancel' }).click()
    await expect(running(page).locator('.elapsed')).toHaveText(/^0:(29|30|31)$/)
  })

  test('refuses a correction if it was changed elsewhere', async ({ page, app, context }) => {
    await page.goto(app.url)
    await running(page).getByRole('button', { name: 'Edit' }).click()
    await running(page).getByLabel('Description').fill('my change')

    const other = await context.newPage()
    await other.goto(app.url)
    await running(other).getByRole('button', { name: 'Edit' }).click()
    await running(other).getByLabel('Description').fill('their change')
    await running(other).getByRole('button', { name: 'Save' }).click()
    await expect(running(other)).toContainText('their change')

    await expect(running(page).getByLabel('Description')).toHaveValue('my change')
    await running(page).getByRole('button', { name: 'Save' }).click()
    await expect(running(page).getByRole('alert')).toContainText('This entry was changed elsewhere in the meantime.')
    await expect(running(page)).toContainText('their change')
  })

  test('shows a change made on the command line', async ({ page, app }) => {
    await page.goto(app.url)
    await expect(running(page)).toContainText('email')
    await app.cli('work', 'stop')
    await expect(running(page)).toContainText("You're not working on anything.")
  })
})

test.describe('forgotten', () => {
  test.use({ seed: { projects, running: { start: daysAgo(2, 8), project: 'admin', message: 'email' } } })

  test('asks whether it was forgotten, and stops it on its day', async ({ page, app }) => {
    await page.goto(app.url)
    await expect(running(page)).toContainText('Did you forget to stop it?')
    await running(page).getByRole('button', { name: 'Stop at…' }).click()
    const field = page.getByLabel('Stopped at')
    // The day is filled in; only the time is left to type.
    await expect(field).toHaveValue(/^\d{4}-\d{2}-\d{2} $/)
    await expect(field).toBeFocused()
    await page.keyboard.type('1700')
    await expect(page.getByText(/^→ .*, 17:00$/)).toBeVisible()
    await running(page).getByRole('button', { name: 'Stop', exact: true }).click()
    await expect(running(page)).toContainText("You're not working on anything.")
  })

  test('refuses to switch away from it', async ({ page, app }) => {
    await page.goto(app.url)
    await page.getByLabel('Project').selectOption('teaching')
    await page.getByLabel('Description').fill('class A')
    await page.getByRole('button', { name: 'Switch' }).click()
    await expect(page.getByRole('region', { name: 'Switch to' }).getByRole('alert')).toContainText(
      'Stop it at the time you finished first.',
    )
    // What was typed stays.
    await expect(page.getByLabel('Description')).toHaveValue('class A')
  })
})

test.describe('narrow window', () => {
  test.use({ viewport: { width: 360, height: 800 } })

  test('buttons span the width', async ({ page, app }) => {
    await page.goto(app.url)
    const button = page.getByRole('button', { name: 'Start' })
    const form = page.getByRole('region', { name: 'Start' })
    const [b, f] = [await button.boundingBox(), await form.boundingBox()]
    expect(b && f && Math.abs(b.width - f.width)).toBeLessThan(2)
    // Nothing sticks out to the side.
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(360)
  })
})
