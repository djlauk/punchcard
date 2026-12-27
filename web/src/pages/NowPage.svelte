<!--
SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
SPDX-License-Identifier: GPL-3.0-or-later
-->

<!-- What's running; start, stop, switch, resume; today's entries. -->
<script lang="ts">
  import RecentList from '../components/RecentList.svelte'
  import Running from '../components/Running.svelte'
  import StartForm from '../components/StartForm.svelte'
  import TodayList from '../components/TodayList.svelte'
  import { errorMessage, getNow, type Now } from '../lib/api'

  /** revision changes when the data file may have changed. */
  let { revision, clock }: { revision: number; clock: Date } = $props()

  let now = $state<Now | null>(null)
  let loadError = $state('')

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
    void revision
    load()
  })
</script>

{#if loadError}
  <p class="error" role="alert">{loadError}</p>
{/if}
{#if now}
  {#key now.running?.start.getTime()}
    <Running running={now.running} projects={now.projects} {clock} onchange={load} />
  {/key}
  <StartForm projects={now.projects} isRunning={now.running !== null} onchange={load} />
  <RecentList recent={now.recent} onchange={load} />
  <TodayList today={now.today} running={now.running} {clock} />
{:else if !loadError}
  <p class="muted">Loading…</p>
{/if}
