<!--
  The messages waiting to be sent from this conversation (Send Later), shown above the box you type in as pending
  bubbles with Edit and Cancel. One that came due while the app was closed, asleep or offline is never sent on its
  own: it asks (Send now or Edit).
-->
<script>
  import { Button } from '@goobkit/ui'
  import Clock from '@lucide/svelte/icons/clock'
  import CircleAlert from '@lucide/svelte/icons/circle-alert'
  import { api } from '../lib/api.js'
  import { toast } from '../lib/state.svelte.js'
  import { whenText } from '../lib/when.js'
  import ScheduleDialog from './ScheduleDialog.svelte'

  let { items = [] } = $props()
  let editing = $state(null)
  let editOpen = $state(false)
  const edit = (it) => { editing = it; editOpen = true }
  const run = (p) => p.catch(toast)
  // "Send now" is pressed once: the button stays disabled until the backend answers.
  let pending = $state({})
  async function sendNow(id) {
    if (pending[id]) return
    pending[id] = true
    try { await api.sendScheduledNow(id) } catch (e) { toast(e) } finally { delete pending[id] }
  }
</script>

{#if items.length}
  <div class="list" role="region" aria-label="Scheduled messages">
    {#each items as it (it.id)}
      <div class="item" class:stale={it.state === 'stale' || it.state === 'failed'}>
        <div class="bubble">{it.text}</div>
        <div class="meta">
          {#if it.state === 'waiting'}
            <Clock size={13} strokeWidth={2} aria-hidden="true" />
            <span>Sends {whenText(it.at)}, while GoobMessages is open and connected.</span>
          {:else if it.state === 'sending'}
            <Clock size={13} strokeWidth={2} aria-hidden="true" />
            <span>Sending…</span>
          {:else}
            <CircleAlert size={13} strokeWidth={2} aria-hidden="true" />
            <span>{it.state === 'failed' ? `Couldn't send: ${it.error}` : 'The time passed while GoobMessages was closed, asleep or offline. Send it now?'}</span>
          {/if}
          {#if it.state !== 'sending'}
            <span class="grow"></span>
            {#if it.state !== 'waiting'}<Button size="sm" variant="primary" disabled={!!pending[it.id]} onclick={() => sendNow(it.id)}>Send now</Button>{/if}
            <Button size="sm" onclick={() => edit(it)}>Edit</Button>
            <Button size="sm" onclick={() => run(api.cancelScheduled(it.id))}>{it.state === 'waiting' ? 'Cancel' : 'Delete'}</Button>
          {/if}
        </div>
      </div>
    {/each}
  </div>
{/if}

<ScheduleDialog bind:open={editOpen} title="Edit scheduled message" showText confirm="Save" text={editing?.text ?? ''} at={editing?.at ?? 0}
  onsubmit={(text, at) => run(api.editScheduled(editing.id, text, at))} />

<style>
  .list { flex: none; display: flex; flex-direction: column; gap: var(--space-4); padding: var(--space-3) var(--space-6) 0; max-height: 34%; overflow: auto; }
  .item { display: flex; flex-direction: column; align-items: flex-end; gap: var(--space-2); }
  .bubble {
    max-width: min(74%, 580px); padding: 7px var(--space-5) 8px; border-radius: var(--radius-bubble); white-space: pre-wrap; overflow-wrap: anywhere; line-height: var(--leading);
    border: 1.5px dashed color-mix(in srgb, var(--accent) 60%, var(--bg)); color: var(--text); background: none;
  }
  .stale .bubble { border-color: var(--danger-text); }
  .meta { display: flex; align-items: center; gap: var(--space-3); flex-wrap: wrap; justify-content: flex-end; font-size: var(--text-sm); color: var(--text-2); }
  .grow { flex: 1; }
</style>
