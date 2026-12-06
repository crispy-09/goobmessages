<!--
  One conversation: the header (picture, name, who or how, find, more), the messages in a DynamicList (only the rows
  in view are drawn; older history loads as you scroll up and keeps your place), the typing indicator, "jump to latest",
  and the composer. Find in conversation (Cmd+Shift+F) steps through the loaded messages. Files dropped on the thread
  are sent. Reactions, reply, copy, save and delete are in the message menu (right-click or the "more" button).
-->
<script>
  import { onMount, tick, untrack } from 'svelte'
  import { IconButton, SearchField, Menu, Dialog, Button, Notice, toast as kitToast } from '@goobkit/ui'
  import Search from '@lucide/svelte/icons/search'
  import Ellipsis from '@lucide/svelte/icons/ellipsis'
  import ChevronLeft from '@lucide/svelte/icons/chevron-left'
  import ChevronUp from '@lucide/svelte/icons/chevron-up'
  import ChevronDown from '@lucide/svelte/icons/chevron-down'
  import X from '@lucide/svelte/icons/x'
  import ArrowDown from '@lucide/svelte/icons/arrow-down'
  import Pin from '@lucide/svelte/icons/pin'
  import BellOff from '@lucide/svelte/icons/bell-off'
  import Archive from '@lucide/svelte/icons/archive'
  import ArchiveRestore from '@lucide/svelte/icons/archive-restore'
  import Trash2 from '@lucide/svelte/icons/trash-2'
  import Users from '@lucide/svelte/icons/users'
  import MessageSquare from '@lucide/svelte/icons/message-square'
  import SquarePen from '@lucide/svelte/icons/square-pen'
  import Avatar from './Avatar.svelte'
  import DynamicList from './DynamicList.svelte'
  import MessageRow from './MessageRow.svelte'
  import MessageMenu from './MessageMenu.svelte'
  import MediaView from './MediaView.svelte'
  import Composer from './Composer.svelte'
  import ScheduledList from './ScheduledList.svelte'
  import { settings } from '../lib/settings.svelte.js'
  import Calendar from '@lucide/svelte/icons/calendar-days'
  import Images from '@lucide/svelte/icons/images'
  import Phone from '@lucide/svelte/icons/phone'
  import Ban from '@lucide/svelte/icons/ban'
  import Media from './Media.svelte'
  import { fullTime, fileSize } from '../lib/format.js'
  import { fromField } from '../lib/when.js'
  import Empty from './Empty.svelte'
  import Skeleton from './Skeleton.svelte'
  import { ui, loadOlder, retryLoad, select, toast } from '../lib/state.svelte.js'
  import { api, on } from '../lib/api.js'
  import { layout, estimateHeight } from '../lib/thread.js'
  import { chips } from '../lib/reactions.js'
  import { previewAllowed } from '../lib/previews.svelte.js'
  import { formatShortcut } from '@goobkit/ui'

  let { onnew, onback = null, jump = $bindable(null) } = $props()

  let list = $state()
  let composer = $state()
  let atBottom = $state(true)
  let loadingOlder = $state(false)
  let replyTo = $state(null)
  let viewing = $state(null)
  let highlightId = $state('')

  const conv = $derived(ui.conversations.find((c) => c.id === ui.selectedId))
  const messages = $derived(ui.messages[ui.selectedId] ?? [])
  const byId = $derived(new Map(messages.map((m) => [m.id, m])))
  const typing = $derived((ui.typing[ui.selectedId] ?? 0) > Date.now())
  const state = $derived(ui.loadState[ui.selectedId])

  const rows = $derived(layout(messages, { isGroup: !!conv?.isGroup }))
  const items = $derived.by(() => {
    const out = []
    if (messages.length) out.push({ id: '~top', kind: 'top' })
    for (const r of rows) out.push({ ...r, id: r.m.id })
    if (typing) out.push({ id: '~typing', kind: 'typing' })
    return out
  })
  const estimate = (it) => (it.kind === 'top' ? 48 : it.kind === 'typing' ? 44 : estimateHeight(it))

  // ---- older history
  async function older() {
    const id = ui.selectedId
    if (!id || loadingOlder || !ui.messages[id] || ui.hasMore[id] === false) return
    loadingOlder = true
    try { return await loadOlder(id) } finally { loadingOlder = false }
  }
  // A short thread that doesn't fill the view loads more by itself.
  $effect(() => {
    messages.length
    untrack(() => tick().then(() => { if (list && atBottom && messages.length && messages.length < 30) older() }))
  })

  // ---- a conversation was chosen
  let lastId = ''
  $effect(() => {
    const id = ui.selectedId
    if (id === lastId) return
    lastId = id
    replyTo = null
    closeFind()
    menu.open = false
    list?.scrollToEnd()
  })

  // A search result or a notification asks for one message.
  $effect(() => {
    const j = jump
    if (!j || j.cid !== ui.selectedId || !ui.messages[j.cid]) return
    untrack(async () => {
      jump = null
      await jumpTo(j.msgId)
    })
  })

  // Brings a message into view, paging in older history until it is loaded, then flashes it.
  async function jumpTo(id, quiet = false) {
    const cid = ui.selectedId
    if (!id) return
    for (let i = 0; i < 40 && !ui.messages[cid]?.some((m) => m.id === id); i++) {
      if (ui.selectedId !== cid || ui.hasMore[cid] === false) break
      loadingOlder = true
      let more
      try { more = await loadOlder(cid) } finally { loadingOlder = false }
      await tick()
      if (!more) break
    }
    if (ui.selectedId !== cid || !(await list?.scrollToKey(id, 'center'))) {
      if (!quiet) kitToast("Couldn't find the original message")
      return
    }
    highlightId = ''
    await tick()
    highlightId = id
    setTimeout(() => { if (highlightId === id) highlightId = '' }, 1700)
  }

  // ---- find in conversation
  let findOpen = $state(false)
  let findQuery = $state('')
  let findIndex = $state(-1)
  let findField = $state(null)
  const matches = $derived.by(() => {
    const q = findQuery.trim().toLowerCase()
    if (!findOpen || !q) return []
    return messages.filter((m) => !m.tombstone && m.text?.toLowerCase().includes(q)).map((m) => m.id).reverse() // newest first
  })
  export async function openFind() {
    if (!conv) return
    findOpen = true
    await tick()
    findField?.focus()
    findField?.select?.()
  }
  function closeFind() { findOpen = false; findQuery = ''; findIndex = -1 }
  function step(dir) {
    if (!matches.length) return
    findIndex = (findIndex + dir + matches.length) % matches.length
    jumpTo(matches[findIndex], true)
  }
  $effect(() => { findQuery; findIndex = -1 })
  function findKeys(e) {
    if (e.key === 'Enter') { e.preventDefault(); step(e.shiftKey ? -1 : 1) }
    else if (e.key === 'Escape') { e.preventDefault(); e.stopPropagation(); closeFind(); composer?.focus() }
  }
  export function focusComposer() { composer?.focus() }
  export function attach() { composer?.attach() }
  export const isFinding = () => findOpen

  // ---- message menu
  let menu = $state({ open: false, msg: null, anchor: null, actions: true })
  function openMenu(e, msg, fromButton = false) {
    const r = fromButton ? e.currentTarget?.getBoundingClientRect?.() : null
    menu = { open: true, msg, actions: true, anchor: r ? { x: r.left, y: r.bottom + 4 } : { x: e.clientX, y: e.clientY } }
  }
  function openReactions(e, msg) {
    const r = e.currentTarget?.getBoundingClientRect?.()
    menu = { open: true, msg, actions: false, anchor: r ? { x: r.left, y: r.bottom + 4 } : { x: e.clientX, y: e.clientY } }
  }
  // Actions go to the message's own conversation (the selection may change while one is under way), and each runs
  // once per message at a time: a second click while the first is pending does nothing.
  const cidOf = (m) => m.conversationId || ui.selectedId
  const busy = new Set()
  async function once(key, fn) {
    if (busy.has(key)) return
    busy.add(key)
    try { await fn() } catch (e) { toast(e) } finally { busy.delete(key) }
  }
  const react = (msg) => (emoji, remove) => once(`react:${msg.id}:${emoji}`, () => api.react(cidOf(msg), msg.id, emoji, remove))
  let confirmDelete = $state(null)
  function delMessage() {
    const m = confirmDelete
    confirmDelete = null
    if (!m) return
    return once(`delete:${m.id}`, () => api.deleteMessage(cidOf(m), m.id))
  }
  async function save(media) {
    try { await api.saveMedia(media.id, media.key, media.name || 'attachment') } catch (e) { toast(e) }
  }
  function retrySend(m) {
    return once(`retry:${m.id}`, async () => {
      const cid = cidOf(m)
      await api.sendText(cid, m.text, m.replyToId || '')
      await api.deleteMessage(cid, m.id)
    })
  }
  async function copy(m) {
    try { await navigator.clipboard.writeText(m.text); kitToast('Copied') } catch { kitToast("Couldn't copy", { tone: 'error' }) }
  }

  // ---- Send Later: what waits in this conversation
  let scheduled = $state([])
  async function loadScheduled() {
    const id = ui.selectedId
    scheduled = id && settings.sendLater ? await api.scheduled(id).catch(() => []) : []
  }
  $effect(() => { ui.selectedId; settings.sendLater; loadScheduled() })
  onMount(() => on('scheduled:changed', loadScheduled))

  // ---- jump to date, photos and files, message info, block
  let dateOpen = $state(false)
  let dateValue = $state('')
  let jumping = $state(false)
  async function jumpToDate() {
    const t = fromField(dateValue + 'T00:00')
    if (Number.isNaN(t)) return
    jumping = true
    try {
      // load history until the oldest loaded message is older than the day, or there is no more
      for (let i = 0; i < 200; i++) {
        const ms = ui.messages[ui.selectedId] ?? []
        if (ms.length && ms[0].timestamp <= t) break
        if (ui.hasMore[ui.selectedId] === false) break
        await loadOlder(ui.selectedId)
      }
      const ms = ui.messages[ui.selectedId] ?? []
      const hit = ms.find((m) => m.timestamp >= t)
      dateOpen = false
      if (hit) { await tick(); list?.scrollToKey(hit.id); highlightId = hit.id; setTimeout(() => (highlightId = ''), 1800) }
      else kitToast('Nothing on or after that day')
    } catch (e) { toast(e) } finally { jumping = false }
  }
  let galleryOpen = $state(false)
  const galleryItems = $derived(messages.filter((m) => !m.tombstone).flatMap((m) => (m.media ?? []).filter((x) => x.id && /^(image|video)\//.test(x.mime)).map((x) => ({ ...x, fromMe: m.fromMe, mid: m.id }))).reverse())
  const fileItems = $derived(messages.flatMap((m) => (m.media ?? []).filter((x) => x.id && !/^(image|video)\//.test(x.mime))).reverse())
  let infoMsg = $state(null)
  let blockOpen = $state(false)
  let blockReport = $state(false)
  async function block() {
    const id = conv.id, report = blockReport
    blockOpen = false
    try { await api.blockConversation(id, report); select('') } catch (e) { toast(e) }
  }
  const callOK = $derived(settings.gooblink && !!conv?.callNumber)
  const phoneCall = () => api.phoneCall(conv.callNumber).then(() => kitToast('Calling from your phone')).catch(toast)

  // ---- header menu
  let moreOpen = $state(false)
  let moreAnchor = $state(null)
  const muted = $derived(!!ui.prefs.hiddenAlerts?.[conv?.id])
  const moreItems = $derived.by(() => {
    const c = conv
    if (!c) return []
    return [
      { label: c.pinned ? 'Unpin' : 'Pin', icon: Pin, onSelect: () => api.setPinned(c.id, !c.pinned).catch(toast) },
      { label: muted ? 'Show alerts' : 'Hide alerts', icon: BellOff, onSelect: () => toggleMute() },
      { label: c.archived ? 'Move to inbox' : 'Archive', icon: c.archived ? ArchiveRestore : Archive, onSelect: () => api.setArchived(c.id, !c.archived).catch(toast) },
      ...(c.isGroup ? [{ label: 'Participants', icon: Users, onSelect: () => (details = true) }] : []),
      ...(settings.jumpToDate ? [{ label: 'Jump to date…', icon: Calendar, onSelect: () => (dateOpen = true) }] : []),
      ...(settings.mediaGallery ? [{ label: 'Photos and files', icon: Images, onSelect: () => (galleryOpen = true) }] : []),
      { separator: true },
      ...(settings.blocking && !c.readOnly ? [{ label: 'Block…', icon: Ban, danger: true, onSelect: () => (blockOpen = true) }] : []),
      { label: 'Delete conversation…', icon: Trash2, danger: true, onSelect: () => (confirmConv = true) },
    ]
  })
  export function toggleMute() {
    if (!conv) return
    const next = !muted
    api.hideAlerts(conv.id, next)
    ui.prefs.hiddenAlerts = { ...ui.prefs.hiddenAlerts, [conv.id]: next }
  }
  export function togglePin() { if (conv) api.setPinned(conv.id, !conv.pinned).catch(toast) }
  export function toggleArchive() { if (conv) api.setArchived(conv.id, !conv.archived).catch(toast) }
  let details = $state(false)
  let confirmConv = $state(false)
  async function delConv() {
    const id = conv.id
    confirmConv = false
    try { await api.deleteConversation(id); select('') } catch (e) { toast(e) }
  }

  const subtitle = $derived.by(() => {
    if (!conv) return ''
    if (typing) return 'typing…'
    if (conv.isGroup) return `${conv.participants?.length ?? 0} people`
    return conv.isRcs ? 'RCS' : 'Text message · SMS/MMS'
  })

  // ---- files dropped on the thread
  onMount(() => on('files:dropped', async (paths) => {
    if (!ui.selectedId || conv?.readOnly || !paths?.length) return
    try { await api.sendFiles(ui.selectedId, paths) } catch (e) { toast(e) }
  }))
</script>

{#if !conv}
  <div class="none">
    <Empty icon={MessageSquare} title="Select a conversation" text="Choose one from the list, or start a new message.">
      <Button icon={SquarePen} onclick={onnew}>New message</Button>
      <p class="hint">{formatShortcut('Mod+N')} starts a new message, {formatShortcut('Mod+/')} lists every shortcut.</p>
    </Empty>
  </div>
{:else}
  <header class="head gk-drag" class:back={!!onback}>
    {#if onback}<IconButton icon={ChevronLeft} label="Back to conversations" onclick={onback} />{/if}
    <button class="who" onclick={() => conv.isGroup && (details = true)} disabled={!conv.isGroup} aria-label={conv.isGroup ? `${conv.name}, show participants` : conv.name}>
      <Avatar {conv} size={32} />
      <span class="title">
        <span class="name">{conv.name || 'Unknown'}</span>
        <span class="sub">{subtitle}</span>
      </span>
    </button>
    {#if findOpen}
      <div class="find" role="search">
        <SearchField bind:value={findQuery} bind:ref={findField} placeholder="Find in conversation" label="Find in conversation" onkeydown={findKeys} />
        <span class="count" aria-live="polite">{findQuery.trim() ? (!matches.length ? 'No matches' : findIndex < 0 ? `${matches.length} found` : `${findIndex + 1} of ${matches.length}`) : ''}</span>
        <IconButton icon={ChevronUp} label="Older match" size="sm" onclick={() => step(1)} disabled={!matches.length} />
        <IconButton icon={ChevronDown} label="Newer match" size="sm" onclick={() => step(-1)} disabled={!matches.length} />
        <IconButton icon={X} label="Close find" size="sm" onclick={() => { closeFind(); composer?.focus() }} />
      </div>
    {:else}
      {#if callOK}<IconButton icon={Phone} label="Call {conv.name} from your phone" onclick={phoneCall} />{/if}
      <IconButton icon={Search} label="Find in conversation" onclick={openFind} />
      <IconButton icon={Ellipsis} label="More" onclick={(e) => { const r = e.currentTarget.getBoundingClientRect(); moreAnchor = r; moreOpen = true }} />
    {/if}
  </header>

  <div class="body" data-file-drop-target>
    {#if state === 'loading' && !messages.length}
      <div class="loading" aria-busy="true" aria-label="Loading messages">
        {#each [60, 40, 70, 30, 55] as w, i}<div class="bar" class:me={i % 2}><Skeleton width="{w}%" height={34} /></div>{/each}
      </div>
    {:else if state === 'error' && !messages.length}
      <Empty title="Couldn't load this conversation" text={ui.loadError[ui.selectedId]}>
        <Button onclick={() => retryLoad(ui.selectedId)}>Try again</Button>
      </Empty>
    {:else if !messages.length}
      <Empty icon={MessageSquare} title="No messages yet" text="Say hello. It is sent as {conv.isRcs ? 'RCS' : 'a text message'}." />
    {:else}
      <DynamicList bind:this={list} bind:atBottom {items} key={(it) => it.id} {estimate} ontop={older} role="log" aria-label="Messages" aria-live="polite">
        {#snippet row(it)}
          {#if it.kind === 'top'}
            <div class="edge">{#if loadingOlder}Loading earlier messages…{:else if ui.hasMore[ui.selectedId] === false}Beginning of the conversation{/if}</div>
          {:else if it.kind === 'typing'}
            <div class="typing" role="status" aria-label="Typing"><span></span><span></span><span></span></div>
          {:else}
            <MessageRow
              row={it}
              {conv}
              previewOK={previewAllowed(ui.prefs.linkPreviews ?? 'contacts', it.m, conv)}
              highlight={highlightId === it.m.id}
              onmenu={openMenu}
              onreactpicker={openReactions}
              onreply={(m) => (replyTo = m.id)}
              onreact={react(it.m)}
              onview={(v) => (viewing = v)}
              onjump={jumpTo}
              onretry={retrySend}
            />
          {/if}
        {/snippet}
      </DynamicList>
      {#if !atBottom}
        <div class="latest"><IconButton icon={ArrowDown} label="Jump to the latest message" variant="round" onclick={() => list?.scrollToEnd()} /></div>
      {/if}
    {/if}
    <div class="drop" aria-hidden="true">Drop files to send them</div>
  </div>

  {#if settings.sendLater}<ScheduledList items={scheduled} />{/if}
  <Composer bind:this={composer} {conv} bind:replyTo replyMessage={replyTo ? byId.get(replyTo) : null} />
{/if}

<MessageMenu bind:open={menu.open} msg={menu.msg} anchor={menu.anchor} actions={menu.actions}
  onreact={(e, r) => react(menu.msg)(e, r)} onreply={() => (replyTo = menu.msg.id)} oncopy={() => copy(menu.msg)} oninfo={settings.messageInfo ? () => (infoMsg = menu.msg) : null} onsave={save} ondelete={() => (confirmDelete = menu.msg)} />
<Menu bind:open={moreOpen} anchor={moreAnchor} items={moreItems} label="Conversation" align="end" />
{#if viewing}<MediaView item={viewing} onclose={() => (viewing = null)} onsave={() => save(viewing.media)} />{/if}

<Dialog open={!!confirmDelete} title="Delete this message?" onclose={() => (confirmDelete = null)}>
  <p class="warn">The message is deleted on your phone. People you sent it to keep their copy.</p>
  {#snippet actions()}<Button onclick={() => (confirmDelete = null)}>Cancel</Button><Button variant="danger" onclick={delMessage}>Delete</Button>{/snippet}
</Dialog>
<Dialog bind:open={confirmConv} title="Delete this conversation?">
  <p class="warn">This deletes “{conv?.name}” from your phone too. It can't be undone.</p>
  {#snippet actions()}<Button onclick={() => (confirmConv = false)}>Cancel</Button><Button variant="danger" onclick={delConv}>Delete</Button>{/snippet}
</Dialog>
<Dialog bind:open={dateOpen} title="Jump to date" width={360}>
  <input class="date" type="date" bind:value={dateValue} max={new Date().toISOString().slice(0, 10)} aria-label="Date" onkeydown={(e) => e.key === 'Enter' && dateValue && jumpToDate()} />
  {#snippet actions()}<Button onclick={() => (dateOpen = false)}>Cancel</Button><Button variant="primary" disabled={!dateValue || jumping} onclick={jumpToDate}>{jumping ? 'Looking…' : 'Jump'}</Button>{/snippet}
</Dialog>
<Dialog bind:open={galleryOpen} title="Photos and files" width={640}>
  {#if !galleryItems.length && !fileItems.length}
    <p class="warn">Nothing yet in the messages that are loaded.{#if ui.hasMore[ui.selectedId] !== false} Older ones load as you scroll up in the conversation.{/if}</p>
  {:else}
    <div class="gallery">
      {#each galleryItems as g (g.id)}
        <button class="g" onclick={() => { galleryOpen = false; viewing = { media: g, mime: g.mime, name: g.name } }} aria-label={g.name || 'Open picture'}>
          <Media media={g} fromMe={g.fromMe} onview={() => {}} />
        </button>
      {/each}
    </div>
    {#if fileItems.length}
      <h4>Files</h4>
      <ul class="files">{#each fileItems as f (f.id)}<li><span class="fname">{f.name || 'File'}</span><Button size="sm" onclick={() => save(f)}>Save</Button></li>{/each}</ul>
    {/if}
  {/if}
  {#snippet actions()}<Button variant="primary" onclick={() => (galleryOpen = false)}>Done</Button>{/snippet}
</Dialog>
<Dialog open={!!infoMsg} title="Message info" width={380} onclose={() => (infoMsg = null)}>
  {#if infoMsg}
    <dl class="info">
      <dt>From</dt><dd>{infoMsg.fromMe ? 'You' : infoMsg.senderName || conv?.name}</dd>
      <dt>Time</dt><dd>{fullTime(infoMsg.timestamp)}</dd>
      <dt>Status</dt><dd>{infoMsg.fromMe ? ({ sending: 'Sending', sent: 'Sent', delivered: 'Delivered', read: 'Read', failed: 'Not sent' }[infoMsg.state] ?? infoMsg.state) : 'Received'}</dd>
      <dt>Sent as</dt><dd>{conv?.isRcs ? 'RCS' : 'SMS/MMS'}</dd>
      {#if infoMsg.media?.length}<dt>Attachments</dt><dd>{infoMsg.media.map((m) => `${m.name || m.mime} (${fileSize(m.size)})`).join(', ')}</dd>{/if}
      {#if infoMsg.reactions?.length}<dt>Reactions</dt><dd>{chips(infoMsg.reactions).map((r) => `${r.custom ? 'Custom' : r.emoji} ${r.count}`).join('  ')}</dd>{/if}
    </dl>
  {/if}
  {#snippet actions()}<Button variant="primary" onclick={() => (infoMsg = null)}>Done</Button>{/snippet}
</Dialog>
<Dialog bind:open={blockOpen} title="Block {conv?.name}?">
  <p class="warn">The phone moves this conversation to Spam &amp; blocked and stops its messages. You can unblock it there.</p>
  <label class="check"><input type="checkbox" bind:checked={blockReport} /> Also report it as spam</label>
  {#snippet actions()}<Button onclick={() => (blockOpen = false)}>Cancel</Button><Button variant="danger" onclick={block}>Block</Button>{/snippet}
</Dialog>
<Dialog bind:open={details} title={conv?.name || 'Participants'}>
  <ul class="people">
    {#each conv?.participants ?? [] as p, i}
      <li><Avatar name={p} akey={conv.avatarIds?.[i]} size={30} /><span>{p}</span></li>
    {/each}
  </ul>
  {#snippet actions()}<Button variant="primary" onclick={() => (details = false)}>Done</Button>{/snippet}
</Dialog>

<style>
  .none { flex: 1; display: flex; height: 100%; }
  .hint { color: var(--text-3); font-size: var(--text-sm); margin-top: var(--space-4); }
  .head { display: flex; align-items: center; gap: var(--space-2); flex: none; padding: var(--space-3) var(--space-4) var(--space-3) var(--space-6); border-bottom: 0.5px solid var(--separator); min-height: 52px; box-sizing: border-box; }
  :global(html[data-titlebar='inset']) .head { padding-top: var(--space-4); }
  /* with the list hidden, the window's buttons sit over the header */
  :global(html[data-titlebar='inset']) .head.back { padding-left: 84px; }
  .who { display: flex; align-items: center; gap: var(--space-4); border: none; background: none; padding: 0; margin: 0; flex: 1; min-width: 0; text-align: left; color: inherit; font: inherit; cursor: default; border-radius: var(--radius-md); --wails-draggable: no-drag; }
  .who:not(:disabled) { cursor: pointer; }
  .title { display: flex; flex-direction: column; min-width: 0; }
  .name { font-weight: var(--weight-semibold); font-size: var(--text-lg); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .sub { font-size: var(--text-sm); color: var(--text-2); }
  .head :global(button) { --wails-draggable: no-drag; position: relative; z-index: 3; }
  .find { display: flex; align-items: center; gap: var(--space-2); --wails-draggable: no-drag; }
  .find :global(.gk-search) { width: 200px; }
  .count { font-size: var(--text-sm); color: var(--text-2); min-width: 64px; text-align: right; white-space: nowrap; }
  .body { flex: 1; min-height: 0; position: relative; display: flex; flex-direction: column; }
  .body > :global(.dl-scroll) { user-select: text; -webkit-user-select: text; }
  .edge { text-align: center; color: var(--text-2); font-size: var(--text-sm); padding: var(--space-5) 0 var(--space-3); min-height: 28px; box-sizing: border-box; }
  .typing { display: inline-flex; gap: var(--space-2); margin: var(--space-3) var(--space-6) var(--space-4); background: var(--fill); border-radius: var(--radius-bubble); padding: 12px 14px; }
  .typing span { width: 7px; height: 7px; border-radius: var(--radius-full); background: var(--text-2); animation: blink 1.2s infinite; }
  .typing span:nth-child(2) { animation-delay: 0.2s }
  .typing span:nth-child(3) { animation-delay: 0.4s }
  @keyframes blink { 0%, 60%, 100% { opacity: 0.3 } 30% { opacity: 1 } }
  @media (prefers-reduced-motion: reduce) { .typing span { animation: none; opacity: 0.6 } }
  .latest { position: absolute; right: var(--space-6); bottom: var(--space-5); z-index: 2; }
  .loading { flex: 1; display: flex; flex-direction: column; justify-content: flex-end; gap: var(--space-4); padding: var(--space-6); }
  .bar { display: flex; }
  .bar.me { justify-content: flex-end; }
  .bar :global(.skeleton) { border-radius: var(--radius-bubble); }
  .drop { position: absolute; inset: var(--space-4); border: 2px dashed var(--accent); border-radius: var(--radius-xl); display: none; place-items: center; background: color-mix(in srgb, var(--bg) 85%, transparent); color: var(--accent-text); font-weight: var(--weight-medium); pointer-events: none; z-index: 3; }
  .body:global(.file-drop-target-active) .drop { display: grid; }
  .warn { margin: 0; color: var(--text-2); line-height: var(--leading); }
  .people { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: var(--space-3); max-height: 50vh; overflow: auto; }
  .date { font: inherit; color: var(--text); background: var(--field); border: 1px solid var(--field-border); border-radius: var(--radius-md); padding: var(--space-3) var(--space-4); outline: none; width: 100%; box-sizing: border-box; }
  .date:focus { border-color: var(--accent-text); }
  .gallery { display: grid; grid-template-columns: repeat(auto-fill, minmax(120px, 1fr)); gap: var(--space-3); max-height: 55vh; overflow: auto; }
  .g { border: none; padding: 0; background: none; border-radius: var(--radius-md); overflow: hidden; aspect-ratio: 1; cursor: pointer; }
  .g :global(img), .g :global(video), .g :global(.ph) { height: 100%; width: 100%; object-fit: cover; aspect-ratio: 1 !important; }
  h4 { margin: var(--space-5) 0 var(--space-3); font-size: var(--text-sm); color: var(--text-2); }
  .files { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: var(--space-3); }
  .files li { display: flex; align-items: center; gap: var(--space-4); }
  .fname { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .info { display: grid; grid-template-columns: 90px 1fr; gap: var(--space-3) var(--space-4); margin: 0; }
  .info dt { color: var(--text-2); font-size: var(--text-sm); }
  .info dd { margin: 0; overflow-wrap: anywhere; }
  .check { display: flex; align-items: center; gap: var(--space-3); margin-top: var(--space-5); }
  .people li { display: flex; align-items: center; gap: var(--space-4); }
</style>
