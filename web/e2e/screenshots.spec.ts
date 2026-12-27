// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

// Screenshots of the pages at full width and in a narrow window, saved to
// web/screenshots/, to look at changes without opening a browser. They are
// not compared with earlier ones: fonts differ between computers.

import { expect, minutesAgo, test } from './fixtures.ts'

test.use({
  seed: {
    projects: [{ name: 'admin', description: 'Administration' }, { name: 'teaching' }],
    entries: [
      { start: minutesAgo(180), end: minutesAgo(120), project: 'teaching', message: 'class A', reference: 'room 12' },
      { start: minutesAgo(110), end: minutesAgo(45), project: 'admin', message: 'weekly meeting' },
      // A clash, recorded before the check for overlaps existed.
      { start: minutesAgo(170), end: minutesAgo(130), project: 'teaching', message: 'recorded twice' },
    ],
    running: { start: minutesAgo(40), project: 'admin', message: 'email' },
  },
})

for (const [name, width] of [
  ['wide', 1280],
  ['narrow', 360],
] as const) {
  test(`Now page, ${name}`, async ({ page, app }, testInfo) => {
    await page.setViewportSize({ width, height: 900 })
    await page.goto(app.url)
    await expect(page.getByText('email').first()).toBeVisible()
    await page.getByLabel('earlier').check()
    await page.getByLabel('Started at').fill('-1 815')
    await expect(page.getByText(/^→ /)).toBeVisible()
    await page.screenshot({ path: `screenshots/${testInfo.project.name}-now-${name}.png`, fullPage: true })
  })

  test(`Entries page, ${name}`, async ({ page, app }, testInfo) => {
    await page.setViewportSize({ width, height: 900 })
    await page.goto(app.url + '#/entries?period=week')
    await expect(page.getByText('email').first()).toBeVisible()
    await page.screenshot({ path: `screenshots/${testInfo.project.name}-entries-${name}.png`, fullPage: true })
  })
}
