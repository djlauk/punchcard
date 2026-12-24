<!--
SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
SPDX-License-Identifier: GPL-3.0-or-later
-->

<script lang="ts">
  import RecentList from './components/RecentList.svelte'
  import Running from './components/Running.svelte'
  import StartForm from './components/StartForm.svelte'
  import TodayList from './components/TodayList.svelte'
  import { errorMessage, getNow, type Now } from './lib/api'

  let now = $state<Now | null>(null)
  let loadError = $state('')
  // The current time, for the running time and today's total.
  let clock = $state(new Date())

  // Counts the loads, so an older answer can't replace a newer one.
  let loads = 0

  async function load() {
    const n = ++loads
    try {
      const result = await getNow()
      if (n === loads) {
        now = result
        loadError = ''
      }
    } catch (err) {
      if (n === loads) {
        loadError = errorMessage(err)
      }
    }
  }

  $effect(() => {
    const timer = setInterval(() => (clock = new Date()), 1000)
    return () => clearInterval(timer)
  })

  // Load on each (re)connect, which covers changes missed while the
  // connection was down, and after each change of the data file.
  $effect(() => {
    const events = new EventSource('api/events')
    events.onopen = load
    events.addEventListener('changed', load)
    // The browser keeps trying to reconnect; until then, say so.
    events.onerror = () => {
      loadError = "Can't reach punchcard. Is `punchcard web` still running?"
    }
    return () => events.close()
  })
</script>

<header>
  <h1>punchcard</h1>
  <nav>
    <a href="./" aria-current="page">Now</a>
  </nav>
</header>

<main>
  {#if loadError}
    <p class="error" role="alert">{loadError}</p>
  {/if}
  {#if now}
    {#key now.running?.start.getTime()}
      <Running running={now.running} {clock} onchange={load} />
    {/key}
    <StartForm projects={now.projects} isRunning={now.running !== null} {clock} onchange={load} />
    <RecentList recent={now.recent} onchange={load} />
    <TodayList today={now.today} running={now.running} {clock} />
  {:else if !loadError}
    <p class="muted">Loading…</p>
  {/if}
</main>
