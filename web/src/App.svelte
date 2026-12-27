<!--
SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
SPDX-License-Identifier: GPL-3.0-or-later
-->

<script lang="ts">
  import { parseRoute } from './lib/route'
  import EntriesPage from './pages/EntriesPage.svelte'
  import NowPage from './pages/NowPage.svelte'

  let route = $state(parseRoute(location.hash))
  // The current time, for running times and totals.
  let clock = $state(new Date())
  // Counts the (re)connects and changes of the data file: the pages load
  // again when it changes. Reconnecting covers changes missed while the
  // connection was down.
  let revision = $state(0)
  let offline = $state(false)

  $effect(() => {
    const update = () => (route = parseRoute(location.hash))
    window.addEventListener('hashchange', update)
    return () => window.removeEventListener('hashchange', update)
  })

  $effect(() => {
    const timer = setInterval(() => (clock = new Date()), 1000)
    return () => clearInterval(timer)
  })

  $effect(() => {
    const events = new EventSource('api/events')
    events.onopen = () => {
      offline = false
      revision++
    }
    events.addEventListener('changed', () => revision++)
    // The browser keeps trying to reconnect; until then, say so.
    events.onerror = () => (offline = true)
    return () => events.close()
  })
</script>

<header>
  <h1>punchcard</h1>
  <nav>
    <a href="#/" aria-current={route.page === 'now' ? 'page' : undefined}>Now</a>
    <a href="#/entries?period=week" aria-current={route.page === 'entries' ? 'page' : undefined}>Entries</a>
  </nav>
</header>

<main>
  {#if offline}
    <p class="error" role="alert">Can't reach punchcard. Is `punchcard web` still running?</p>
  {/if}
  {#if route.page === 'now'}
    <NowPage {revision} {clock} />
  {:else}
    <EntriesPage query={route.query} {revision} {clock} />
  {/if}
</main>
