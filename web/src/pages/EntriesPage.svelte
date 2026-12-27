<!--
SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
SPDX-License-Identifier: GPL-3.0-or-later
-->

<!-- The entries of a period, by day, with totals and clashes. -->
<script lang="ts">
  import EntryForm from '../components/EntryForm.svelte'
  import {
    addEntry,
    ApiError,
    deleteEntry,
    errorMessage,
    getEntries,
    updateEntry,
    type Entries,
    type Entry,
    type EntryValues,
    type ListEntry,
  } from '../lib/api'
  import { clashText, groupByDay, shift, switchKind } from '../lib/entries'
  import { addDays, dateInput, daysBetween, formatDate, formatDuration, formatRange, formatTime } from '../lib/format'
  import { queryString, routeHash, type EntriesQuery, type Kind } from '../lib/route'

  let { query, revision, clock }: { query: EntriesQuery; revision: number; clock: Date } = $props()

  let shown = $state<Entries | null>(null)
  // The query of what is shown: until the period asked for has loaded, ←
  // and → would count from the one before.
  let shownQuery = $state('')
  const current = $derived(shown !== null && shownQuery === queryString(query))
  let loadError = $state('')
  // The days typed for From–to, before they are shown.
  let from = $state('')
  let to = $state('')

  // The open form: the entry being corrected, as it was when the form
  // opened (a change is checked against that, even if the list has updated
  // since), or "new". Only one at a time.
  let editing = $state<Entry | 'new' | null>(null)
  const editingId = $derived(editing !== null && editing !== 'new' ? editing.id : null)
  // What happened elsewhere to the entry being corrected.
  let notice = $state('')
  // The entry just saved: highlighted, or named if it is now outside the
  // period shown.
  let saved = $state<Entry | null>(null)
  const savedShown = $derived(saved !== null && shown !== null && shown.entries.some((e) => e.id === saved?.id))

  // Counts the loads, so an older answer can't replace a newer one.
  let loads = 0

  async function load(q: string) {
    const n = ++loads
    try {
      const result = await getEntries(q)
      if (n !== loads) {
        return
      }
      shown = result
      shownQuery = q
      loadError = ''
      if (editingId !== null && !result.entries.some((e) => e.id === editingId)) {
        // The form would be gone with its entry: say why.
        editing = null
        notice = 'The entry you were correcting was changed or deleted elsewhere, and is no longer in this period.'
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

  // Another period: the forms and notices were about the one before.
  $effect(() => {
    void queryString(query)
    editing = null
    notice = ''
    saved = null
  })

  function done(entry: Entry | null) {
    editing = null
    notice = ''
    saved = entry
    load(queryString(query))
    if (entry) {
      // The highlight fades; the notice of an entry now elsewhere stays.
      setTimeout(() => {
        if (saved === entry && savedShown) {
          saved = null
        }
      }, 3000)
    }
  }

  /** A change refused because the entry was changed or deleted elsewhere:
   * the form closes, and the list shows the entry as it is saved. */
  function outdated(err: unknown): boolean {
    if (err instanceof ApiError && (err.code === 'changed' || err.code === 'not-found')) {
      done(null)
      notice = errorMessage(err)
      return true
    }
    return false
  }

  async function add(values: EntryValues) {
    done(await addEntry(values))
  }

  /** The entry being corrected, as it was when the form opened. */
  function opened(): Entry {
    if (editing === null || editing === 'new') {
      throw new Error('no entry is being corrected')
    }
    return editing
  }

  async function correct(values: EntryValues) {
    try {
      done(await updateEntry(opened(), values))
    } catch (err) {
      if (!outdated(err)) {
        throw err
      }
    }
  }

  async function remove() {
    try {
      await deleteEntry(opened())
      done(null)
    } catch (err) {
      if (!outdated(err)) {
        throw err
      }
    }
  }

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
    <button aria-label="Previous" title="Previous" disabled={!current} onclick={() => shown && go(shift(query, shown.start, shown.end, -1))}
      >←</button
    >
    <h2 id="period-heading">{shown ? formatRange(shown.start, shown.end, clock) : 'Entries'}</h2>
    <button aria-label="Next" title="Next" disabled={!current} onclick={() => shown && go(shift(query, shown.start, shown.end, 1))}
      >→</button
    >
    <button onclick={today}>Today</button>
  </div>
</section>

{#if loadError}
  <p class="error" role="alert">{loadError}</p>
{/if}

{#if notice}
  <p class="notice" role="status">{notice}</p>
{/if}
{#if saved && shown && !savedShown}
  <p class="notice" role="status">
    Saved. The entry is now on
    <a href={routeHash({ page: 'entries', query: { kind: 'day', date: dateInput(saved.start) } })}
      >{formatDate(saved.start, clock)}</a
    >, outside the period shown.
  </p>
{/if}

{#if shown}
  {#if editing === 'new'}
    <div class="card add">
      <EntryForm
        projects={shown.projects}
        day={query.kind === 'day' ? shown.start : clock}
        onsave={add}
        oncancel={() => (editing = null)}
      />
    </div>
  {:else}
    <div class="row">
      <button onclick={() => (editing = 'new')} disabled={editing !== null}>Add entry</button>
    </div>
  {/if}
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
          {#if editingId === e.id && editing !== null && editing !== 'new'}
            <li class="item editing">
              <EntryForm
                entry={editing}
                projects={shown.projects}
                onsave={correct}
                ondelete={remove}
                oncancel={() => (editing = null)}
              />
            </li>
          {:else}
          <li class={['item', { clash: overlaps(e).length > 0, saved: saved?.id === e.id && e.end }]}>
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
            {#if e.end}
              <button
                onclick={() => (editing = $state.snapshot(e))}
                disabled={editing !== null}
                aria-label={`Edit ${formatTime(e.start)} ${e.message}`}>Edit</button
              >
            {/if}
          </li>
          {/if}
        {/each}
      </ul>
    </section>
  {/each}
  <p class="total">Total: <strong>{formatDuration(total(shown))}</strong></p>
{:else if !loadError}
  <p class="muted">Loading…</p>
{/if}
