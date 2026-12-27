<!--
SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
SPDX-License-Identifier: GPL-3.0-or-later
-->

<!-- What's running, with Stop, Stop at… and Edit. -->
<script lang="ts">
  import {
    ApiError,
    errorMessage,
    parseTime,
    stop,
    updateRunning,
    type Entry,
    type EntryValues,
    type Project,
  } from '../lib/api'
  import { dateInput, formatDay, formatDuration, formatSince, formatTime, sameDay } from '../lib/format'
  import EntryForm from './EntryForm.svelte'
  import TimeField from './TimeField.svelte'

  let {
    running,
    projects,
    clock,
    onchange,
  }: {
    running: Entry | null
    /** The open projects. */
    projects: Project[]
    clock: Date
    onchange: () => void
  } = $props()

  let error = $state('')
  let busy = $state(false)
  // Asking for the end time, for Stop at….
  let asking = $state(false)
  let end = $state('')
  // Correcting: the running entry as it was when the form opened; a change
  // is checked against that.
  let editing = $state<Entry | null>(null)

  // The open projects, and the running entry's own, if it was closed
  // meanwhile: it can stay there.
  const choices = $derived(
    running && !projects.some((p) => p.name === running.project)
      ? [...projects, { name: running.project, description: '', reference: '', closed: true }]
      : projects,
  )

  function edit() {
    if (running) {
      error = ''
      asking = false
      editing = $state.snapshot(running)
    }
  }

  async function save(values: EntryValues) {
    if (!editing) {
      return
    }
    try {
      await updateRunning(editing, values)
    } catch (err) {
      // Changed or stopped elsewhere: close the form, and say so.
      if (err instanceof ApiError && (err.code === 'changed' || err.code === 'not-running')) {
        editing = null
        error = errorMessage(err)
        onchange()
        return
      }
      throw err
    }
    editing = null
    onchange()
  }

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
    {#if editing}
      <div class="card">
        <EntryForm entry={editing} projects={choices} onsave={save} oncancel={() => (editing = null)} />
      </div>
    {:else}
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
        <button onclick={edit} disabled={busy}>Edit</button>
      </div>
    {/if}
    {/if}
  {:else}
    <p class="muted">You're not working on anything.</p>
  {/if}
</section>
