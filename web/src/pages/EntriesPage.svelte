<!--
SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
SPDX-License-Identifier: GPL-3.0-or-later
-->

<!-- The entries of a period, by day, with totals and clashes. -->
<script lang="ts">
  import { errorMessage, getEntries, type Entries, type Entry, type ListEntry } from '../lib/api'
  import { clashText, groupByDay, shift, switchKind } from '../lib/entries'
  import { addDays, dateInput, daysBetween, formatDate, formatDuration, formatRange, formatTime } from '../lib/format'
  import { queryString, routeHash, type EntriesQuery, type Kind } from '../lib/route'

  let { query, revision, clock }: { query: EntriesQuery; revision: number; clock: Date } = $props()

  let shown = $state<Entries | null>(null)
  let loadError = $state('')
  // The days typed for From–to, before they are shown.
  let from = $state('')
  let to = $state('')

  // Counts the loads, so an older answer can't replace a newer one.
  let loads = 0

  async function load(q: string) {
    const n = ++loads
    try {
      const result = await getEntries(q)
      if (n === loads) {
        shown = result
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
    load(queryString(query))
  })

  // The From–to fields show the range as asked for.
  $effect(() => {
    if (query.kind === 'range') {
      from = query.from
      to = query.to
    }
  })

  const kinds: { kind: Kind | 'range'; label: string }[] = [
    { kind: 'day', label: 'Day' },
    { kind: 'week', label: 'Week' },
    { kind: 'month', label: 'Month' },
    { kind: 'range', label: 'From–to' },
  ]

  function go(q: EntriesQuery) {
    location.hash = routeHash({ page: 'entries', query: q })
  }

  function choose(kind: Kind | 'range') {
    if (shown) {
      go(switchKind(kind, shown.start, shown.end, clock))
      return
    }
    // Not loaded yet: keep the day asked for.
    const date = query.kind === 'range' ? query.from : (query.date ?? dateInput(clock))
    go(kind === 'range' ? { kind, from: date, to: date } : { kind, date })
  }

  /** Back to the period containing today; a range keeps its length and
   * ends today. */
  function today() {
    if (query.kind !== 'range') {
      go({ kind: query.kind })
    } else if (shown) {
      const length = daysBetween(shown.start, shown.end)
      go({ kind: 'range', from: dateInput(addDays(clock, 1 - length)), to: dateInput(clock) })
    }
  }

  function showRange(event: SubmitEvent) {
    event.preventDefault()
    go({ kind: 'range', from: from.trim(), to: to.trim() })
  }

  /** The time spent on a day: the finished entries, and the running one up
   * to now. */
  function dayTotal(e: Entries, date: string, entries: Entry[]): number {
    const hours = e.days.find((d) => d.date === date)?.hours ?? 0
    const running = entries.find((x) => !x.end)
    return hours * 3_600_000 + (running ? clock.getTime() - running.start.getTime() : 0)
  }

  function total(e: Entries): number {
    return e.total * 3_600_000 + (e.running ? clock.getTime() - e.running.start.getTime() : 0)
  }

  function overlaps(e: Entry): Entry[] {
    return (e as ListEntry).overlaps ?? []
  }

  const groups = $derived(shown ? groupByDay(shown.entries, shown.running) : [])
  const clashing = $derived(shown ? shown.entries.filter((e) => e.overlaps.length > 0).length : 0)
</script>

<section aria-labelledby="period-heading">
  <div class="kinds" role="group" aria-label="Period">
    {#each kinds as k (k.kind)}
      <button aria-pressed={query.kind === k.kind} onclick={() => choose(k.kind)}>{k.label}</button>
    {/each}
  </div>
  {#if query.kind === 'range'}
    <form class="row range" onsubmit={showRange}>
      <label>From <input type="text" bind:value={from} required autocomplete="off" placeholder="e.g. 2026-12-01, -7" /></label>
      <label>To <input type="text" bind:value={to} required autocomplete="off" placeholder="e.g. 2026-12-15, ." /></label>
      <button class="primary">Show</button>
    </form>
  {/if}
  <div class="period">
    <button aria-label="Previous" title="Previous" disabled={!shown} onclick={() => shown && go(shift(query, shown.start, shown.end, -1))}
      >←</button
    >
    <h2 id="period-heading">{shown ? formatRange(shown.start, shown.end, clock) : 'Entries'}</h2>
    <button aria-label="Next" title="Next" disabled={!shown} onclick={() => shown && go(shift(query, shown.start, shown.end, 1))}
      >→</button
    >
    <button onclick={today}>Today</button>
  </div>
</section>

{#if loadError}
  <p class="error" role="alert">{loadError}</p>
{/if}

{#if shown}
  {#if clashing > 0}
    <p class="notice clash-notice">
      {clashing === 1 ? '1 entry clashes' : `${clashing} entries clash`} with others. Correct the times, or delete the one
      recorded twice.
    </p>
  {/if}
  {#if groups.length === 0}
    <p class="muted">No entries in this period.</p>
  {/if}
  {#each groups as g (g.date)}
    <section aria-label={formatDate(g.day, clock)} class="day">
      <h3>
        {formatDate(g.day, clock)}<span class="muted">&ensp;·&ensp;{formatDuration(dayTotal(shown, g.date, g.entries))}</span>
      </h3>
      <ul class="list">
        {#each g.entries as e (e.id)}
          <li class={['item', { clash: overlaps(e).length > 0 }]}>
            <span class="time">{formatTime(e.start)}–{e.end ? formatTime(e.end) : 'now'}</span>
            <div>
              <p class="title">{e.message}</p>
              <p class="muted">
                {e.project}{#if e.reference}&ensp;·&ensp;{e.reference}{/if}{#if !e.end}&ensp;·&ensp;running, see
                  <a href="#/">Now</a>{/if}
              </p>
              {#each overlaps(e) as other (other.id)}
                <p class="clash-text">{clashText(e, other, clock)}</p>
              {/each}
            </div>
            <span class="duration">{formatDuration((e.end ?? clock).getTime() - e.start.getTime())}</span>
          </li>
        {/each}
      </ul>
    </section>
  {/each}
  <p class="total">Total: <strong>{formatDuration(total(shown))}</strong></p>
{:else if !loadError}
  <p class="muted">Loading…</p>
{/if}
