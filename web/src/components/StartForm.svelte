<!--
SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
SPDX-License-Identifier: GPL-3.0-or-later
-->

<!-- Start work, or switch to other work if something is running. -->
<script lang="ts">
  import { errorMessage, parseTime, start, type Project } from '../lib/api'
  import TimeField from './TimeField.svelte'

  let { projects, isRunning, onchange }: { projects: Project[]; isRunning: boolean; onchange: () => void } = $props()

  let project = $state('')
  let message = $state('')
  let reference = $state('')
  let when = $state<'now' | 'earlier'>('now')
  let startText = $state('')
  let error = $state('')
  let busy = $state(false)

  async function submit(event: SubmitEvent) {
    event.preventDefault()
    error = ''
    if (!project) {
      error = 'Choose a project.'
      return
    }
    if (!message.trim()) {
      error = 'Enter a description of what you are working on.'
      return
    }
    busy = true
    try {
      const at = when === 'earlier' ? await parseTime(startText.trim()) : undefined
      await start({ project, message, reference }, at)
      message = ''
      reference = ''
      when = 'now'
      startText = ''
      onchange()
    } catch (err) {
      error = errorMessage(err)
    } finally {
      busy = false
    }
  }
</script>

<section aria-labelledby="start-heading">
  <h2 id="start-heading">{isRunning ? 'Switch to' : 'Start'}</h2>
  {#if projects.length === 0}
    <p class="notice">
      There are no projects yet. Create one on the command line:
      <code>punchcard project add --name … --description …</code>
    </p>
  {:else}
    {#if error}
      <p class="error" role="alert">{error}</p>
    {/if}
    <form class="stack" onsubmit={submit}>
      <label>
        Project
        <select bind:value={project} required>
          <option value="" disabled>Choose a project…</option>
          {#each projects as p (p.name)}
            <option value={p.name}>{p.description ? `${p.name} (${p.description})` : p.name}</option>
          {/each}
        </select>
      </label>
      <label>
        Description
        <input type="text" bind:value={message} required placeholder="What are you working on?" />
      </label>
      <label>
        <span>Reference <span class="muted">(optional)</span></span>
        <input type="text" bind:value={reference} placeholder="e.g. a ticket number" />
      </label>
      <fieldset>
        <legend>When</legend>
        <label class="inline"><input type="radio" bind:group={when} value="now" /> now</label>
        <label class="inline"><input type="radio" bind:group={when} value="earlier" /> earlier</label>
        {#if when === 'earlier'}
          <TimeField label="Started at" bind:value={startText} focus />
        {/if}
      </fieldset>
      <div class="row">
        <button class="primary" disabled={busy}>{isRunning ? 'Switch' : 'Start'}</button>
      </div>
    </form>
  {/if}
</section>
