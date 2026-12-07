<!--
  One conversation inside the menu bar panel: a header (back to the list, the chat's picture and name, expand into the
  main window), its messages drawn by the thread's own MessageRow (compact: no message actions, reactions shown but
  not toggled) in the same DynamicList, and the compact Composer. Everything is keyed by the conversation id it was
  given, never by a list position: the list may reorder while it is open, and the composer keeps its draft per id.
  Which chat counts as viewed (and so is marked read) is up to Panel.svelte and the backend's rule.
-->
<script>
  import { tick, untrack } from 'svelte'
  import { IconButton } from '@goobkit/ui'
  import ChevronLeft from '@lucide/svelte/icons/chevron-left'
  import Maximize2 from '@lucide/svelte/icons/maximize-2'
  import Avatar from './Avatar.svelte'
  import DynamicList from './DynamicList.svelte'
  import MessageRow from './MessageRow.svelte'
  import Composer from './Composer.svelte'
  import Skeleton from './Skeleton.svelte'
  import { ui, loadOlder, retryLoad } from '../lib/state.svelte.js'
  import { layout, estimateHeight } from '../lib/thread.js'
  import { previewAllowed } from '../lib/previews.svelte.js'
  import { replyTarget } from '../lib/panel.js'

  // id: the conversation; canReply: the "Quick reply in the panel" switch
  let { id, canReply = true, onback, onexpand } = $props()

  let list = $state()
  let atBottom = $state(true)
  let loadingOlder = $state(false)

  const conv = $derived(replyTarget(ui.conversations, id))
  const messages = $derived(ui.messages[id] ?? [])
  const typing = $derived((ui.typing[id] ?? 0) > Date.now())
  const state = $derived(ui.loadState[id])
  const rows = $derived(layout(messages, { isGroup: !!conv?.isGroup }))
  const items = $derived.by(() => {
    const out = rows.map((r) => ({ ...r, id: r.m.id }))
    if (typing) out.push({ id: '~typing', kind: 'typing' })
    return out
  })
  const estimate = (it) => (it.kind === 'typing' ? 44 : estimateHeight(it))

  // Opening a chat loads it if it isn't loaded yet (this marks nothing read) and starts at the newest message.
  $effect(() => {
    const cid = id
    untrack(() => {
      if (cid && !ui.messages[cid] && ui.loadState[cid] !== 'loading') retryLoad(cid)
      tick().then(() => list?.scrollToEnd())
    })
  })

  async function older() {
    if (!id || loadingOlder || !ui.messages[id] || ui.hasMore[id] === false) return
    loadingOlder = true
    try { return await loadOlder(id) } finally { loadingOlder = false }
  }
</script>

<header class="head">
  <IconButton icon={ChevronLeft} label="Back to conversations" size="sm" onclick={onback} />
  <span class="who">
    {#if conv}<Avatar {conv} size={28} />{/if}
    <span class="name">{conv?.name || 'Conversation'}</span>
  </span>
  <IconButton icon={Maximize2} label="Open in the window" size="sm" onclick={onexpand} />
</header>

<div class="body">
  {#if !conv}
    <p class="note">This conversation is no longer in the list.</p>
  {:else if state === 'loading' && !messages.length}
    <div class="loading" aria-busy="true" aria-label="Loading messages">
      {#each [60, 40, 70] as w, i}<div class="bar" class:me={i % 2}><Skeleton width="{w}%" height={28} /></div>{/each}
    </div>
  {:else if state === 'error' && !messages.length}
    <p class="note">{ui.loadError[id] || "Couldn't load this conversation."}</p>
  {:else if !messages.length}
    <p class="note">No messages yet</p>
  {:else}
    <DynamicList bind:this={list} bind:atBottom {items} key={(it) => it.id} {estimate} ontop={older} role="log" aria-label="Messages">
      {#snippet row(it)}
        {#if it.kind === 'typing'}
          <div class="typing" role="status" aria-label="Typing"><span></span><span></span><span></span></div>
        {:else}
          <MessageRow row={it} {conv} compact previewOK={previewAllowed(ui.prefs.linkPreviews ?? 'contacts', it.m, conv)} onview={onexpand} />
        {/if}
      {/snippet}
    </DynamicList>
  {/if}
</div>

{#if conv && canReply}<Composer {conv} compact />{/if}

<style>
  .head { display: flex; align-items: center; gap: var(--space-2); flex: none; padding: var(--space-4) var(--space-4) var(--space-3); }
  .who { flex: 1; min-width: 0; display: flex; align-items: center; gap: var(--space-3); }
  .name { font-weight: var(--weight-semibold); font-size: var(--text-md); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .body { flex: 1; min-height: 0; position: relative; display: flex; flex-direction: column; }
  /* no line under the header on the frame: the messages fade out as they scroll up to it */
  .body :global(.dl-scroll) { mask-image: linear-gradient(to bottom, transparent, #000 var(--space-5)); }
  .note { color: var(--text-2); text-align: center; margin: var(--space-8) var(--space-6) 0; font-size: var(--text-sm); }
  .loading { flex: 1; display: flex; flex-direction: column; justify-content: flex-end; gap: var(--space-3); padding: var(--space-5); }
  .bar { display: flex; }
  .bar.me { justify-content: flex-end; }
  .bar :global(.skeleton) { border-radius: var(--radius-bubble); }
  /* the thread's rows, scaled for a 360 px panel */
  .body :global(.msg) { padding: 0 var(--space-4); }
  .body :global(.col) { max-width: 82%; }
  .body :global(.bubble) { font-size: var(--text-md); padding: 6px var(--space-4) 7px; }
  .body :global(.big-emoji) { font-size: 30px; }
  .body :global(.image), .body :global(.video) { width: min(200px, 100%); }
  .body :global(.media img), .body :global(.media video) { max-height: 240px; }
  .body :global(.sep) { margin: var(--space-4) 0 var(--space-2); font-size: var(--text-xs); }
  .body :global(.dl-scroll) { padding-bottom: var(--space-3); overflow-x: hidden; }
  .typing { display: inline-flex; gap: var(--space-2); margin: var(--space-3) var(--space-4); background: var(--fill); border-radius: var(--radius-bubble); padding: 10px 12px; }
  .typing span { width: 6px; height: 6px; border-radius: var(--radius-full); background: var(--text-2); animation: blink 1.2s infinite; }
  .typing span:nth-child(2) { animation-delay: 0.2s }
  .typing span:nth-child(3) { animation-delay: 0.4s }
  @keyframes blink { 0%, 60%, 100% { opacity: 0.3 } 30% { opacity: 1 } }
  @media (prefers-reduced-motion: reduce) { .typing span { animation: none; opacity: 0.6 } }
</style>
