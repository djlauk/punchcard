<!--
SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
SPDX-License-Identifier: GPL-3.0-or-later
-->

<!-- Recent work, to resume with one click. -->
<script lang="ts">
  import { errorMessage, start, type Recent } from '../lib/api'

  let { recent, onchange }: { recent: Recent[]; onchange: () => void } = $props()

  let error = $state('')
  let busy = $state(false)

  async function resume(r: Recent) {
    busy = true
    error = ''
    try {
      await start(r)
      onchange()
    } catch (err) {
      error = errorMessage(err)
    } finally {
      busy = false
    }
  }
</script>

{#if recent.length > 0}
  <section aria-labelledby="recent-heading">
    <h2 id="recent-heading">Recent</h2>
    {#if error}
      <p class="error" role="alert">{error}</p>
    {/if}
    <ul class="list">
      {#each recent as r (`${r.project}\n${r.message}\n${r.reference}`)}
        <li class="item">
          <div>
            <p class="title">{r.message}</p>
            <p class="muted">{r.project}{#if r.reference}&ensp;·&ensp;{r.reference}{/if}</p>
          </div>
          <button onclick={() => resume(r)} disabled={busy}>Resume</button>
        </li>
      {/each}
    </ul>
  </section>
{/if}
