<!--
  The macOS menu bar panel: the same web UI in a small NSPanel under the menu bar icon, kept loaded so it opens at once.
  It lists the conversations with something unread first, then the most recent; typing goes straight to its search
  field; ↑/↓ move. Clicking a conversation (or Enter) shows it in the panel itself (PanelChat: its messages and a
  compact composer), with a back button and an expand button that opens it in the main window; with "Open chats in
  the panel" off, it opens in the main window as before. Escape closes an open menu first, then goes back from a chat
  to the list, then closes the panel.
  Read state: the panel tells the backend which chat it shows ("" for the list). The backend counts that only while
  the panel is on screen (backend.go, Messages.SetViewing), so a chat is marked read while it is drawn in the open
  panel, and never just because the panel opened.
-->
<script>
  import { onMount, tick, untrack } from 'svelte'
  import { SearchField, ListRow, IconButton, onEscape, listNav } from '@goobkit/ui'
  import { Events, Window } from '@wailsio/runtime'
  import AppWindowIcon from '@lucide/svelte/icons/app-window'
  import SquarePen from '@lucide/svelte/icons/square-pen'
  import Power from '@lucide/svelte/icons/power'
  import Avatar from './components/Avatar.svelte'
  import PanelChat from './components/PanelChat.svelte'
  import { ui, init } from './lib/state.svelte.js'
  import { listTime } from './lib/format.js'
  import { panelList, replyTarget, escapeStep, viewedChat } from './lib/panel.js'
  import { api } from './lib/api.js'
  import { settings } from './lib/settings.svelte.js'
  import ArrowUp from '@lucide/svelte/icons/arrow-up'

  let search = $state(null)
  let query = $state('')
  // The highlighted conversation, by id: the list reorders when a message is sent or arrives, and a reply must
  // still go to the chat the user chose.
  let targetId = $state('')

  onMount(() => { init({ panel: true }) })

  const shown = $derived(panelList(ui.conversations, query))
  const target = $derived(replyTarget(ui.conversations, targetId))
  // A new search highlights its first hit; with nothing chosen yet (or the chosen chat gone) the first row is.
  $effect(() => { query; untrack(() => choose(shown[0])) })
  $effect(() => { if (!target && shown[0]) untrack(() => (targetId = shown[0].id)) })

  const open = (arg) => Events.Emit('panel:open-main', arg)
  // The chat shown in the panel, by id ('' = the list).
  let chatId = $state('')
  function chat(c) {
    if (!c) return
    if (!settings.panelChat) return open('chat:' + c.id)
    choose(c)
    chatId = c.id
  }
  async function back() {
    const id = chatId
    chatId = ''
    await tick()
    // the row of the chat just left, else the search field
    const row = [...document.querySelectorAll('.places [role="option"]')].find((el) => el.dataset.id === id)
    if (row) row.focus()
    else search?.focus()
  }
  const expand = () => { if (chatId) open('chat:' + chatId) }
  // Tell the backend what the panel shows; it counts only while the panel is open (see the comment at the top).
  const viewed = $derived(viewedChat(ui.conversations, chatId))
  $effect(() => { api.setViewing(viewed, !!viewed).catch(() => {}) })

  // Each time the panel opens: start fresh at the list, with the caret in the search field.
  onMount(() => Events.On('panel:shown', async () => {
    chatId = ''
    query = ''
    choose(shown[0])
    await tick()
    document.querySelector('.places')?.scrollTo(0, 0)
    search?.focus()
  }))
  // Go may ask the panel to show a chat (the mock's GOOBMESSAGES_MOCK_PANEL does).
  onMount(() => Events.On('panel:open-chat', (e) => { const id = Array.isArray(e.data) ? e.data[0] : e.data; if (typeof id === 'string') chat(replyTarget(ui.conversations, id)) }))
  onEscape(() => (escapeStep(chatId) === 'back' ? back() : Window.Hide()))

  function fieldKeys(e) {
    if (e.key === 'ArrowDown' && shown.length) {
      e.preventDefault()
      document.querySelector('.places [role="option"]')?.focus()
    } else if (e.key === 'Enter' && target) {
      chat(target)
    }
  }
  // Quick reply to the highlighted conversation, from the panel (switch: Settings > General). The text typed is
  // kept while messages come and go; it is cleared when the user picks another chat.
  let reply = $state('')
  let sent = $state('')
  const canReply = $derived(settings.panelReply && target && !target.readOnly)
  function choose(c) {
    const id = c?.id ?? ''
    if (id === targetId) return
    targetId = id
    reply = ''
    sent = ''
  }
  async function sendReply() {
    const body = reply.trim()
    if (!body || !target) return
    const id = target.id, name = target.name || 'this chat' // fixed now: the list may reorder during the await
    reply = ''
    try { await api.sendText(id, body, ''); sent = `Sent to ${name}` } catch (e) { sent = String(e?.message ?? e) }
    setTimeout(() => (sent = ''), 2500)
  }
  function replyKeys(e) { if (e.key === 'Enter' && !e.isComposing) { e.preventDefault(); sendReply() } }
  const unread = $derived(ui.conversations.filter((c) => c.unread && !c.archived).length)
</script>

<div class="panel">
  {#if chatId}
    <PanelChat id={chatId} canReply={settings.panelReply} onback={back} onexpand={expand} />
  {:else}
  <header>
    <span class="title">Messages{#if unread}<span class="count">{unread} unread</span>{/if}</span>
    <IconButton icon={SquarePen} label="New message" size="sm" onclick={() => open('new')} />
    <IconButton icon={AppWindowIcon} label="Open the window" size="sm" onclick={() => open('')} />
    <IconButton icon={Power} label="Quit" size="sm" onclick={() => Events.Emit('app:quit')} />
  </header>
  <div class="search"><SearchField bind:value={query} bind:ref={search} onkeydown={fieldKeys} label="Search conversations" /></div>
  <div class="places gk-scroll" role="listbox" aria-label="Conversations" use:listNav={{ select: false }}>
    {#each shown as c (c.id)}
      <ListRow title={c.name || 'Unknown'} subtitle={c.preview} lines={2} meta={listTime(c.timestamp)} unread={c.unread} selected={c.id === targetId} data-id={c.id} onclick={() => chat(c)} onfocus={() => choose(c)}>
        {#snippet leading()}<Avatar conv={c} size={34} />{/snippet}
      </ListRow>
    {:else}
      <p class="none">{ui.status.phase === 'ready' ? (query ? 'No matches' : 'No conversations') : 'Open the window to connect your phone.'}</p>
    {/each}
  </div>
  {#if canReply}
    <div class="reply">
      <input bind:value={reply} onkeydown={replyKeys} placeholder={`Reply to ${target.name || 'this chat'}`} aria-label="Quick reply" />
      <IconButton icon={ArrowUp} label="Send" variant="round-accent" size="sm" disabled={!reply.trim()} onclick={sendReply} />
    </div>
    {#if sent}<p class="sent" role="status">{sent}</p>{/if}
  {/if}
  {/if}
</div>

<style>
  :global(html[data-surface='panel']), :global(html[data-surface='panel'] body) { background: transparent; }
  /* GoobKit's panel: the framed window's language at popover size. The window is transparent with native rounded
     corners (12 pt) and shadow; the page paints the frame's colour with the card's thin outline along those corners.
     No card inside: the panel is one surface, and what is drawn "on the background" (bubbles, chips) meets it. */
  .panel {
    --bg: var(--frame);
    height: 100vh; display: flex; flex-direction: column; background: var(--bg);
    border-radius: 12px; box-shadow: inset 0 0 0 1px var(--card-border); overflow: hidden;
  }
  header { display: flex; align-items: center; gap: var(--space-1); padding: var(--space-4) var(--space-4) var(--space-3) var(--space-6); }
  .title { flex: 1; font-weight: var(--weight-semibold); font-size: var(--text-lg); display: flex; align-items: baseline; gap: var(--space-3); }
  .count { font-size: var(--text-sm); font-weight: var(--weight-regular); color: var(--text-2); }
  .search { padding: 0 var(--space-5) var(--space-4); }
  .places { flex: 1; padding: 0 var(--space-4) var(--space-4); display: flex; flex-direction: column; gap: 1px; outline: none; }
  .places > :global(*) { flex: none; }
  .places { overflow-y: auto; }
  .reply { display: flex; align-items: center; gap: var(--space-3); margin: 0 var(--space-5) var(--space-4); padding: 3px 3px 3px var(--space-5); border: 1px solid var(--field-border); background: var(--field); border-radius: var(--radius-full); }
  .reply:focus-within { border-color: var(--accent-text); }
  .reply input { flex: 1; min-width: 0; border: none; outline: none; background: none; color: var(--text); font: inherit; font-size: var(--text-md); box-shadow: none; }
  .reply input::placeholder { color: var(--placeholder); }
  .sent { margin: 0 var(--space-6) var(--space-4); font-size: var(--text-sm); color: var(--text-2); }
  .none { color: var(--text-2); text-align: center; margin-top: var(--space-8); }
</style>
