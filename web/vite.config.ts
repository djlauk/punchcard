// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

import { svelte } from '@sveltejs/vite-plugin-svelte'
import { loadEnv } from 'vite'
import { defineConfig } from 'vitest/config'

export default defineConfig(({ mode }) => {
  // Port of `punchcard web` for the dev proxy: PORT, as for the server
  // itself, else its default.
  const backendPort = loadEnv(mode, '.', '')['PORT'] || '6006'

  return {
    plugins: [svelte()],
    // Relative asset paths: no assumptions about hosting.
    base: './',
    server: {
      host: '127.0.0.1',
      port: 5173,
      strictPort: true,
      proxy: {
        '/api': `http://127.0.0.1:${backendPort}`,
      },
    },
    build: {
      // Embedded into the Go binary by the webui package.
      outDir: '../webui/dist',
      emptyOutDir: true,
    },
    test: {
      include: ['src/**/*.test.ts'],
      passWithNoTests: true,
    },
  }
})
