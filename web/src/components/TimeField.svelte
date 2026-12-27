<!--
SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
SPDX-License-Identifier: GPL-3.0-or-later
-->

<!-- A day and time as typed, e.g. "815" or "-1 8:15", read the same way as on
the command line. Below it, what it means, or why it can't be read. -->
<script lang="ts">
  import { errorMessage, parseTime } from '../lib/api'
  import { formatDate, formatTime } from '../lib/format'

  let {
    label,
    value = $bindable(''),
    focus = false,
  }: {
    label: string
    value: string
    /** Focus the field when it appears, with the cursor at the end, after
     * what is filled in. */
    focus?: boolean
  } = $props()

  const id = $props.id()
  let input: HTMLInputElement

  $effect(() => {
    if (focus) {
      input.focus()
      input.setSelectionRange(input.value.length, input.value.length)
    }
  })
  let meaning = $state('')
  let problem = $state('')
  // Counts the requests, so an older answer can't replace a newer one.
  let requests = 0

  $effect(() => {
    const text = value.trim()
    const n = ++requests
    if (!text) {
      meaning = ''
      problem = ''
      return
    }
    parseTime(text).then(
      (t) => {
        if (n === requests) {
          meaning = `${formatDate(t, new Date())}, ${formatTime(t)}`
          problem = ''
        }
      },
      (err) => {
        if (n === requests) {
          meaning = ''
          problem = errorMessage(err)
        }
      },
    )
  })
</script>

<div class="field">
  <label for={id}>{label}</label>
  <input
    bind:this={input}
    {id}
    type="text"
    bind:value
    required
    autocomplete="off"
    placeholder="e.g. 8:15, 815, -1 8:15, -15m"
    aria-describedby="{id}-meaning"
  />
  <p id="{id}-meaning" class={['meaning', { problem }]} aria-live="polite">
    {#if problem}{problem}{:else if meaning}→ {meaning}{/if}
  </p>
</div>
