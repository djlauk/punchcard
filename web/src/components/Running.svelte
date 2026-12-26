<!--
SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
SPDX-License-Identifier: GPL-3.0-or-later
-->

<!-- What's running, with Stop and Stop at…. -->
<script lang="ts">
  import { errorMessage, parseTime, stop, type Entry } from '../lib/api'
  import { dateInput, formatDay, formatDuration, formatSince, formatTime, sameDay } from '../lib/format'
  import TimeField from './TimeField.svelte'

  let { running, clock, onchange }: { running: Entry | null; clock: Date; onchange: () => void } = $props()

  let error = $state('')
  let busy = $state(false)
  // Asking for the end time, for Stop at….
  let asking = $state(false)
  let end = $state('')

  const earlier = $derived(running !== null && !sameDay(running.start, clock))

  function askEnd() {
    if (!running) {
      return
    }
    // A forgotten entry most likely ended on the day it started: only the
    // time is left to fill in.
    end = earlier ? `${dateInput(running.start)} ` : formatTime(clock)
    error = ''
    asking = true
  }

  async function doStop(at?: Date) {
    busy = true
    error = ''
    try {
      await stop(at)
      asking = false
      onchange()
    } catch (err) {
      error = errorMessage(err)
    } finally {
      busy = false
    }
  }

  async function stopAt(event: SubmitEvent) {
    event.preventDefault()
    let at: Date
    try {
      at = await parseTime(end.trim())
    } catch (err) {
      error = errorMessage(err)
      return
    }
    if (running && at <= running.start) {
      error = `The end must be after the start (${formatSince(running.start, clock)}).`
      return
    }
    doStop(at)
  }
</script>

<section aria-labelledby="running-heading">
  <h2 id="running-heading">Working on</h2>
  {#if running}
    {#if error}
      <p class="error" role="alert">{error}</p>
    {/if}
    {#if earlier}
      <p class="notice">This has been running since {formatDay(running.start)}. Did you forget to stop it?</p>
    {/if}
    <div class="card">
      <p class="title">{running.message}</p>
      <p class="muted">
        {running.project}{#if running.reference}&ensp;·&ensp;{running.reference}{/if}
      </p>
      <p>
        since {formatSince(running.start, clock)}&ensp;·&ensp;<strong class="elapsed"
          >{formatDuration(clock.getTime() - running.start.getTime())}</strong
        >
      </p>
    </div>
    {#if asking}
      <form class="stack ask" onsubmit={stopAt}>
        <TimeField label="Stopped at" bind:value={end} focus />
        <div class="row">
          <button class="primary" disabled={busy}>Stop</button>
          <button type="button" onclick={() => (asking = false)} disabled={busy}>Cancel</button>
        </div>
      </form>
    {:else}
      <div class="row">
        <button class="primary" onclick={() => doStop()} disabled={busy}>Stop</button>
        <button onclick={askEnd} disabled={busy}>Stop at…</button>
      </div>
    {/if}
  {:else}
    <p class="muted">You're not working on anything.</p>
  {/if}
</section>
