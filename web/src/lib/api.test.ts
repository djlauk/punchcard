// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

import { describe, expect, it } from 'vitest'
import { ApiError, errorMessage } from './api'

const entry = {
  id: 3,
  start: new Date(2026, 11, 21, 8, 15),
  end: new Date(2026, 11, 21, 9, 30),
  project: 'admin',
  message: 'weekly meeting',
  reference: '',
}

describe('errorMessage', () => {
  it('names the entry a start overlaps with', () => {
    expect(errorMessage(new ApiError('overlaps with entry 3 (…)', 'overlap', entry))).toBe(
      'This overlaps with "admin: weekly meeting" (Mon 21 Dec, 08:15 to 09:30).',
    )
  })

  it('asks about a forgotten stop', () => {
    const running = { ...entry, id: 0, end: undefined }
    expect(errorMessage(new ApiError('still working on …', 'forgotten-stop', running))).toBe(
      '"admin: weekly meeting" has been running since Mon 21 Dec, 08:15. Did you forget to stop it? Stop it at the time you finished first.',
    )
  })

  it('turns the other messages into a sentence', () => {
    expect(errorMessage(new ApiError('project is closed: admin', 'invalid'))).toBe('Project is closed: admin.')
    expect(errorMessage(new ApiError("You're not working on anything.", 'not-running'))).toBe(
      "You're not working on anything.",
    )
  })
})
