<!--
SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
SPDX-License-Identifier: GPL-3.0-or-later
-->

<!-- Correct an entry, or add one: project, description, reference, start
and end. Correcting also offers Delete, which asks first. -->
<script lang="ts">
  import { untrack } from 'svelte'
  import { errorMessage, parseTime, type Entry, type EntryValues, type Project } from '../lib/api'
  import { dateInput, dateTimeInput, formatTime } from '../lib/format'
  import TimeField from './TimeField.svelte'

  let {
    entry,
    day,
    projects,
    onsave,
    ondelete,
    oncancel,
  }: {
    /** The entry to correct; none to add one. */
    entry?: Entry
    /** For adding: the day filled in for start and end. */
    day?: Date
    /** All projects, closed ones included. */
    projects: Project[]
    /** Saves the values; an error it throws is shown in the form. */
    onsave: (values: EntryValues) => Promise<void>
    ondelete?: () => Promise<void>
    oncancel: () => void
  } = $props()

  // What is typed starts from the entry, and then stays as typed, also when
  // the list updates.
  const initial = untrack(() => ({
    // The running entry: no end, and it isn't deleted here.
    running: entry !== undefined && !entry.end,
    project: entry?.project ?? '',
    message: entry?.message ?? '',
    reference: entry?.reference ?? '',
    start: entry ? dateTimeInput(entry.start) : `${dateInput(day ?? new Date())} `,
    end: entry?.end ? dateTimeInput(entry.end) : `${dateInput(day ?? new Date())} `,
  }))
  let project = $state(initial.project)
  let message = $state(initial.message)
  let reference = $state(initial.reference)
  let start = $state(initial.start)
  let end = $state(initial.end)

  let error = $state('')
  let busy = $state(false)
  let confirming = $state(false)

  // The open projects, and the entry's own if it is closed: it can stay.
  const choices = $derived(projects.filter((p) => !p.closed || p.name === entry?.project))

  async function submit(event: SubmitEvent) {
    event.preventDefault()
    error = ''
    if (!project) {
      error = 'Choose a project.'
      return
    }
    if (!message.trim()) {
      error = initial.running ? 'Enter a description of what you are working on.' : 'Enter a description of what was done.'
      return
    }
    busy = true
    try {
      if (initial.running) {
        await onsave({ project, message, reference, start: await parseTime(start.trim()) })
        return
      }
      const [s, e] = await Promise.all([parseTime(start.trim()), parseTime(end.trim())])
      if (e <= s) {
        error = 'The end must be after the start.'
        return
      }
      await onsave({ project, message, reference, start: s, end: e })
    } catch (err) {
      error = errorMessage(err)
    } finally {
      busy = false
    }
  }

  async function remove() {
    if (!ondelete) {
      return
    }
    busy = true
    error = ''
    try {
      await ondelete()
    } catch (err) {
      error = errorMessage(err)
      confirming = false
    } finally {
      busy = false
    }
  }
</script>

<form class="stack entry-form" onsubmit={submit} aria-label={entry ? 'Correct entry' : 'Add entry'}>
  {#if error}
    <p class="error" role="alert">{error}</p>
  {/if}
  <label>
    Project
    <select bind:value={project} required>
      <option value="" disabled>Choose a project…</option>
      {#each choices as p (p.name)}
        <option value={p.name}>
          {p.name}{p.description ? ` (${p.description})` : ''}{p.closed ? ' – closed' : ''}
        </option>
      {/each}
    </select>
  </label>
  <label>
    Description
    <input type="text" bind:value={message} required placeholder="What was done?" />
  </label>
  <label>
    <span>Reference <span class="muted">(optional)</span></span>
    <input type="text" bind:value={reference} placeholder="e.g. a ticket number" />
  </label>
  <TimeField label="Start" bind:value={start} focus={!entry} />
  {#if !initial.running}
    <TimeField label="End" bind:value={end} />
  {/if}
  {#if confirming && entry}
    <div class="confirm" role="alertdialog" aria-label="Delete entry">
      <p>
        Delete this entry ({formatTime(entry.start)}–{entry.end ? formatTime(entry.end) : 'now'} "{entry.message}")?
      </p>
      <div class="row">
        <button type="button" class="danger" onclick={remove} disabled={busy}>Delete</button>
        <button type="button" onclick={() => (confirming = false)} disabled={busy}>Keep</button>
      </div>
    </div>
  {:else}
    <div class="row">
      <button class="primary" disabled={busy}>{entry ? 'Save' : 'Add'}</button>
      <button type="button" onclick={oncancel} disabled={busy}>Cancel</button>
      {#if entry && ondelete && !initial.running}
        <button type="button" class="danger-outline" onclick={() => (confirming = true)} disabled={busy}>Delete</button>
      {/if}
    </div>
  {/if}
</form>
