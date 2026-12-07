<!--
  The sidebar, on the window's frame: the title with "New message", the search field, a filter (Inbox, Unread, Archived), and the
  conversations in a virtual list (fixed row height, so thousands scroll as smoothly as ten). Search matches names,
  numbers, the last message and the messages of the chats already loaded. ↑/↓ move through the list.
-->
<script>
  import { tick } from 'svelte'
  import { IconButton, SearchField, Segmented, Menu, Dialog, Button, ListRow, tooltip } from '@goobkit/ui'
  import SquarePen from '@lucide/svelte/icons/square-pen'
  import Settings from '@lucide/svelte/icons/settings'
  import Pin from '@lucide/svelte/icons/pin'
  import BellOff from '@lucide/svelte/icons/bell-off'
  import CircleAlert from '@lucide/svelte/icons/circle-alert'
  import Archive from '@lucide/svelte/icons/archive'
  import ArchiveRestore from '@lucide/svelte/icons/archive-restore'
  import Trash2 from '@lucide/svelte/icons/trash-2'
  import MailOpen from '@lucide/svelte/icons/mail-open'
  import MessageSquare from '@lucide/svelte/icons/message-square'
  import SearchX from '@lucide/svelte/icons/search-x'
  import Inbox from '@lucide/svelte/icons/inbox'
  import Avatar from './Avatar.svelte'
  import VirtualList from './VirtualList.svelte'
  import Empty from './Empty.svelte'
  import { ui, select, toast } from '../lib/state.svelte.js'
  import { settings } from '../lib/settings.svelte.js'
  import { api } from '../lib/api.js'
  import { listTime } from '../lib/format.js'
  import { plural } from '../lib/util.js'

  let { onnew, onsettings, search = $bindable(null), query = $bindable(''), jump = $bindable(null) } = $props()

  let filter = $state('inbox') // inbox | unread | archived
  const ROW = $derived(settings.compactList ? 54 : 72)

  const unreadCount = $derived(ui.conversations.reduce((n, c) => n + (c.unread && !c.archived ? 1 : 0), 0))

  // The rows: conversations (filtered), then, while searching, the loaded messages that match.
  const rows = $derived.by(() => {
    const q = query.trim().toLowerCase()
    const inFilter = (c) => (filter === 'archived' ? c.archived : !c.archived && (filter !== 'unread' || c.unread))
    const out = []
    const seen = new Set()
    for (const c of ui.conversations) {
      if (!inFilter(c)) continue
      if (q) {
        const hit = c.name?.toLowerCase().includes(q) || c.preview?.toLowerCase().includes(q) || c.participants?.some((p) => p.toLowerCase().includes(q))
        if (!hit) continue
      }
      seen.add(c.id)
      out.push({ id: c.id, conv: c })
    }
    if (q.length >= 2) {
      for (const c of ui.conversations) {
        const msgs = ui.messages[c.id]
        if (!msgs || !inFilter(c) || seen.has(c.id)) continue
        for (let i = msgs.length - 1; i >= 0; i--) {
          const m = msgs[i]
          if (!m.tombstone && m.text?.toLowerCase().includes(q)) {
            out.push({ id: c.id + '#' + m.id, conv: c, snippet: m.text, msgId: m.id, ts: m.timestamp })
            break
          }
        }
      }
    }
    return out
  })

  let list = $state()
  const index = $derived(rows.findIndex((r) => r.conv.id === ui.selectedId))

  function open(r) {
    select(r.conv.id)
    if (r.msgId) jump = { cid: r.conv.id, msgId: r.msgId }
  }

  // ↑/↓ open the next or previous conversation, as in the system's Messages.
  function listKeys(e) {
    if (e.key !== 'ArrowDown' && e.key !== 'ArrowUp') return
    if (!rows.length) return
    e.preventDefault()
    const i = Math.min(rows.length - 1, Math.max(0, index + (e.key === 'ArrowDown' ? 1 : -1)))
    open(rows[i])
    list?.scrollToIndex(i)
  }
  /** For the window's shortcuts: step to the previous or next conversation, or the next unread one. */
  export function step(dir, unreadOnly = false) {
    const all = rows
    if (!all.length) return
    let i = index
    for (let n = 0; n < all.length; n++) {
      i = i < 0 ? (dir > 0 ? 0 : all.length - 1) : i + dir
      if (i < 0 || i >= all.length) return
      if (!unreadOnly || all[i].conv.unread) {
        open(all[i])
        list?.scrollToIndex(i)
        return
      }
    }
  }

  // ---- the context menu
  let menuOpen = $state(false)
  let menuAnchor = $state(null)
  let menuConv = $state(null)
  let confirm = $state(null)
  const menuItems = $derived.by(() => {
    const c = menuConv
    if (!c) return []
    const items = [
      { label: c.pinned ? 'Unpin' : 'Pin', icon: Pin, onSelect: () => run(api.setPinned(c.id, !c.pinned)) },
      { label: ui.prefs.hiddenAlerts?.[c.id] ? 'Show alerts' : 'Hide alerts', icon: BellOff, onSelect: () => { api.hideAlerts(c.id, !ui.prefs.hiddenAlerts?.[c.id]); ui.prefs.hiddenAlerts = { ...ui.prefs.hiddenAlerts, [c.id]: !ui.prefs.hiddenAlerts?.[c.id] } } },
    ]
    if (c.unread) items.push({ label: 'Mark as read', icon: MailOpen, onSelect: () => api.markRead(c.id) })
    items.push(
      { label: c.archived ? 'Move to inbox' : 'Archive', icon: c.archived ? ArchiveRestore : Archive, onSelect: () => run(api.setArchived(c.id, !c.archived)) },
      { separator: true },
      { label: 'Delete…', icon: Trash2, danger: true, onSelect: () => (confirm = c) },
    )
    return items
  })
  function context(e, c) {
    menuConv = c
    menuAnchor = { x: e.clientX, y: e.clientY }
    menuOpen = true
  }
  function run(p) { p.catch(toast) }
  async function del() {
    const c = confirm
    confirm = null
    try {
      await api.deleteConversation(c.id)
      if (ui.selectedId === c.id) select('')
    } catch (e) { toast(e) }
  }

  const title = (c) => c.name || 'Unknown'
  function subtitle(r) {
    if (r.snippet) return r.snippet
    const c = r.conv
    if (ui.typing[c.id] > Date.now()) return 'typing…'
    return c.preview || ''
  }
</script>

<div class="list">
  <header class="head gk-drag">
    <span class="grow"></span>
    <IconButton icon={SquarePen} label="New message" onclick={onnew} />
    <IconButton icon={Settings} label="Settings" onclick={onsettings} />
  </header>
  <div class="tools">
    <SearchField bind:value={query} bind:ref={search} placeholder="Search" label="Search conversations" onkeydown={listKeys} />
    <Segmented
      bind:value={filter}
      label="Show"
      options={[
        { value: 'inbox', label: 'All' },
        { value: 'unread', label: unreadCount ? `Unread ${unreadCount > 99 ? '99+' : unreadCount}` : 'Unread' },
        { value: 'archived', label: 'Archived' },
      ]}
    />
  </div>

  <div class="scroll gk-scroll" role="listbox" aria-label="Conversations" tabindex="0" onkeydown={listKeys} data-list="conversations">
    {#if rows.length}
      <VirtualList bind:this={list} items={rows} rowHeight={ROW} key={(r) => r.id}>
        {#snippet row(r)}
          {@const c = r.conv}
          <div class="slot" style="height:{ROW}px">
            <ListRow
              title={title(c)}
              subtitle={subtitle(r)}
              lines={settings.compactList ? 1 : 2}
              meta={listTime(r.ts ?? c.timestamp)}
              selected={c.id === ui.selectedId}
              unread={c.unread}
              onclick={() => open(r)}
              oncontextmenu={(e) => context(e, c)}
            >
              {#snippet leading()}<Avatar conv={c} size={settings.compactList ? 34 : 44} />{/snippet}
              {#snippet trailing()}
                <span class="marks">
                  {#if c.pinned}<Pin size={13} strokeWidth={2} aria-label="Pinned" />{/if}
                  {#if ui.prefs.hiddenAlerts?.[c.id]}<BellOff size={13} strokeWidth={2} aria-label="Alerts hidden" />{/if}
                </span>
              {/snippet}
            </ListRow>
          </div>
        {/snippet}
      </VirtualList>
    {:else if !ui.conversations.length}
      <Empty icon={MessageSquare} title="No conversations yet" text="Messages you send and receive on your phone appear here.">
        <IconButton icon={SquarePen} label="New message" variant="round-accent" onclick={onnew} />
      </Empty>
    {:else if query}
      <Empty icon={SearchX} title="Nothing found" text={`No conversation or loaded message matches “${query.trim()}”.`} />
    {:else if filter === 'unread'}
      <Empty icon={Inbox} title="All caught up" text="No unread conversations." />
    {:else}
      <Empty icon={Archive} title="Nothing here" text="Archived conversations show up here." />
    {/if}
  </div>
  <footer class="count" aria-live="polite">
    {#if query.trim()}{plural(rows.length, 'result')}{:else}{plural(rows.length, 'conversation')}{/if}
  </footer>
</div>

<Menu bind:open={menuOpen} anchor={menuAnchor} items={menuItems} label="Conversation" />
<Dialog open={!!confirm} title="Delete this conversation?" onclose={() => (confirm = null)}>
  <p class="warn">This deletes “{confirm ? title(confirm) : ''}” from your phone too. It can't be undone.</p>
  {#snippet actions()}
    <Button onclick={() => (confirm = null)}>Cancel</Button>
    <Button variant="danger" onclick={del}>Delete</Button>
  {/snippet}
</Dialog>

<style>
  .list { display: flex; flex-direction: column; height: 100%; min-height: 0; }
  /* The buttons share the row of the window's buttons on macOS (the kit leaves --gk-titlebar of room above the
     sidebar; elsewhere it is 0 and this is an ordinary row). */
  .head {
    position: relative; box-sizing: border-box; display: flex; align-items: center; gap: var(--space-1);
    margin: calc(-1 * var(--gk-titlebar, 0px)) 0 var(--space-2); min-height: var(--gk-titlebar, 0px);
    padding: var(--space-2) var(--space-4) 0 var(--space-6);  /* the top: level with the window's buttons */
  }
  .grow { flex: 1; }
  .tools { display: flex; flex-direction: column; gap: var(--space-4); padding: 0 var(--space-5) var(--space-4); }
  /* The filter spans the list's width, so its three choices share it evenly. */
  .tools :global(.gk-segmented) { display: flex; }
  .tools :global(.gk-segmented button) { flex: 1; }
  .scroll { flex: 1; min-height: 0; overflow-y: auto; padding: 0 var(--space-4); outline: none; display: flex; flex-direction: column; }
  /* The scroll area is a flex column (to centre the empty states), and a flex item may shrink: the list must keep
     its full height or there is nothing to scroll. */
  .scroll :global(.virtual) { flex: none; }
  .scroll:focus-visible { box-shadow: inset var(--focus-ring); }
  .slot { padding: 1px 0; box-sizing: border-box; }
  .slot :global(.gk-list-row) { height: 100%; }
  .marks { display: flex; flex-direction: column; align-items: center; gap: var(--space-2); width: 14px; color: inherit; opacity: 0.65; }
  .count { padding: var(--space-3) var(--space-6) var(--space-4); font-size: var(--text-sm); color: var(--text-2); }
  .warn { margin: 0; color: var(--text-2); line-height: var(--leading); }
</style>
