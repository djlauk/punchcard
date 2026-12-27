<!--
SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
SPDX-License-Identifier: GPL-3.0-or-later
-->

<!-- Today's entries and the total, with the running entry up to now. -->
<script lang="ts">
  import type { Entry } from '../lib/api'
  import { formatDuration, formatTime, sameDay, totalToday } from '../lib/format'

  let { today, running, clock }: { today: Entry[]; running: Entry | null; clock: Date } = $props()

  const entries = $derived(running && sameDay(running.start, clock) ? [...today, running] : today)
</script>

<section aria-labelledby="today-heading">
  <h2 id="today-heading"><a href="#/entries?period=day" title="Today's entries, to correct them">Today</a></h2>
  {#if entries.length === 0}
    <p class="muted">Nothing yet today.</p>
  {:else}
    <ul class="list">
      {#each entries as e (e.id)}
        <li class="item">
          <span class="time">{formatTime(e.start)}–{e.end ? formatTime(e.end) : 'now'}</span>
          <div>
            <p class="title">{e.message}</p>
            <p class="muted">{e.project}</p>
          </div>
        </li>
      {/each}
    </ul>
  {/if}
  <p class="total">Total today: <strong>{formatDuration(totalToday(entries, clock))}</strong></p>
</section>
