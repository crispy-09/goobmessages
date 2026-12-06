<!--
  The box you type in: the reply you are answering above it, the paperclip, the text (grows to eight lines) and Send.
  Enter sends and Shift+Enter starts a line, or the other way round (Settings > Messages). Pictures can be pasted;
  files are attached with the paperclip or dropped on the thread. Drafts are kept per conversation while the app runs.
-->
<script module>
  // Drafts per conversation, for this window's life: kept here so they outlive the composer (the menu bar panel
  // drops its composer when it goes back to its list).
  const drafts = {}
</script>

<script>
  import { tick, onDestroy } from 'svelte'
  import { IconButton, Notice, Menu, toast as kitToast } from '@goobkit/ui'
  import Clock from '@lucide/svelte/icons/clock'
  import Camera from '@lucide/svelte/icons/camera'
  import FileUp from '@lucide/svelte/icons/file-up'
  import ScheduleDialog from './ScheduleDialog.svelte'
  import { quickTimes, whenText } from '../lib/when.js'
  import Paperclip from '@lucide/svelte/icons/paperclip'
  import ArrowUp from '@lucide/svelte/icons/arrow-up'
  import X from '@lucide/svelte/icons/x'
  import CornerUpLeft from '@lucide/svelte/icons/corner-up-left'
  import { api } from '../lib/api.js'
  import { ui, toast } from '../lib/state.svelte.js'
  import { settings } from '../lib/settings.svelte.js'
  import { fileToBase64 } from '../lib/format.js'

  // compact: the menu bar panel's chat: text only (no attachments, no Send Later: a file picker or a menu would close
  // the panel), and smaller.
  let { conv, replyTo = $bindable(null), replyMessage = null, compact = false } = $props()

  let text = $state('')
  let input = $state()
  let currentId = ''

  $effect(() => {
    const id = conv?.id ?? ''
    if (id !== currentId) {
      if (currentId) drafts[currentId] = text
      currentId = id
      text = drafts[id] ?? ''
      tick().then(() => { resize(); input?.focus() })
    }
  })
  $effect(() => { if (replyTo) tick().then(() => input?.focus()) })
  onDestroy(() => { if (currentId) drafts[currentId] = text })

  export function focus() { input?.focus() }
  export function attach() { pick() }

  function resize() {
    if (!input) return
    input.style.height = 'auto'
    input.style.height = Math.min(input.scrollHeight, 160) + 'px'
  }

  async function send() {
    const body = text
    if (!body.trim() || !conv) return
    const reply = replyTo
    text = ''
    replyTo = null
    drafts[conv.id] = ''
    await tick()
    resize()
    try {
      await api.sendText(conv.id, body, reply || '')
    } catch (e) {
      toast(e)
      if (!text) text = body
    }
  }

  function onKey(e) {
    if (e.key === 'Enter' && !e.isComposing) {
      const enterSends = ui.prefs.enterToSend
      if ((enterSends && !e.shiftKey) || (!enterSends && (e.ctrlKey || e.metaKey))) {
        e.preventDefault()
        send()
      }
    } else if (e.key === 'Escape' && replyTo) {
      e.stopPropagation()
      replyTo = null
    }
  }

  function onInput() {
    resize()
    if (conv && text) api.setTyping(conv.id).catch(() => {})
  }

  async function onPaste(e) {
    const files = [...(e.clipboardData?.files ?? [])]
    if (!files.length || !conv || compact) return
    e.preventDefault()
    for (const f of files) {
      if (f.size > 100 * 1024 * 1024) { toast('That file is too large (100 MB at most).'); continue }
      try {
        await api.sendFileData(conv.id, f.name || 'pasted', f.type || '', await fileToBase64(f))
      } catch (err) { toast(err) }
    }
  }

  async function pickFiles() {
    try { await api.pickAndSendFiles(conv.id) } catch (e) { toast(e) }
  }
  // With the GoobLink switch on, the paperclip offers the phone's camera as well as files.
  let attachOpen = $state(false)
  let attachAnchor = $state(null)
  const attachItems = [
    { label: 'Choose files…', icon: FileUp, onSelect: pickFiles },
    { label: "Picture from the phone's camera", icon: Camera, onSelect: () => api.phoneCamera(conv.id).catch(toast) },
  ]
  function pick(e) {
    if (!settings.gooblink) return pickFiles()
    const r = e?.currentTarget?.getBoundingClientRect?.()
    attachAnchor = r ?? null
    attachOpen = true
  }

  // Send Later: hold Send down, or right-click it (no button of its own).
  let laterOpen = $state(false)
  let laterAnchor = $state(null)
  let pickTime = $state(false)
  let holdTimer = 0
  let held = false
  const canLater = $derived(!compact && settings.sendLater && !!text.trim() && !!conv)
  // What is scheduled is fixed when the menu opens: this conversation, this text, this reply. Switching chats while
  // the menu or the "Pick a time…" dialog is open doesn't change it. The quick times are worked out then too, from
  // the clock at that moment.
  let laterItems = $state([])
  let pickFor = $state(null) // { cid, name, text, replyTo } for the dialog
  function openLater(el) {
    const target = { cid: conv.id, name: conv.name || 'this chat', text, replyTo }
    laterItems = [
      ...quickTimes().map((q) => ({ label: `${q.label} · ${new Date(q.at).toLocaleTimeString([], { hour: 'numeric', minute: '2-digit' })}`, icon: Clock, onSelect: () => schedule(target, q.at) })),
      { label: 'Pick a time…', icon: Clock, onSelect: () => { pickFor = target; pickTime = true } },
    ]
    laterAnchor = el.getBoundingClientRect()
    laterOpen = true
  }
  function holdStart(e) {
    held = false
    if (!canLater || e.button !== 0) return
    const el = e.currentTarget
    holdTimer = setTimeout(() => { held = true; openLater(el) }, 500)
  }
  const holdEnd = () => clearTimeout(holdTimer)
  function sendClick() { if (held) { held = false; return } send() }
  function laterMenu(e) {
    e.preventDefault()
    if (canLater) openLater(e.currentTarget)
  }
  async function schedule(target, at, body = target.text) {
    try {
      await api.scheduleText(target.cid, body, target.replyTo || '', at)
      // The box is emptied if it still holds what was scheduled (in that chat); a draft left elsewhere is dropped.
      if (conv?.id === target.cid) {
        if (text === target.text) text = ''
        if (replyTo === target.replyTo) replyTo = null
        await tick()
        resize()
      } else if (drafts[target.cid] === target.text) {
        drafts[target.cid] = ''
      }
      kitToast(`Scheduled for ${whenText(at)}`)
    } catch (e) { toast(e) }
  }
</script>

{#if conv?.readOnly}
  <div class="readonly" class:compact><Notice tone="info">You can't reply to this sender.</Notice></div>
{:else}
  <div class="composer" class:compact>
    {#if replyTo}
      <div class="reply">
        <CornerUpLeft size={14} strokeWidth={2} aria-hidden="true" />
        <span class="rtext">Replying to {replyMessage?.fromMe ? 'yourself' : replyMessage?.senderName || 'this message'}: {replyMessage?.text || (replyMessage?.media?.length ? 'Attachment' : 'Message')}</span>
        <IconButton icon={X} label="Cancel reply" size="sm" onclick={() => (replyTo = null)} />
      </div>
    {/if}
    <div class="row">
      {#if !compact}<IconButton icon={Paperclip} label="Attach files" onclick={pick} />{/if}
      <div class="field">
        <textarea
          bind:this={input}
          bind:value={text}
          rows="1"
          placeholder={conv?.isRcs ? 'RCS message' : 'Text message'}
          aria-label="Message"
          onkeydown={onKey}
          oninput={onInput}
          onpaste={onPaste}
          spellcheck={settings.spellcheck}
        ></textarea>
      </div>
      <span class="send" role="presentation" onpointerdown={holdStart} onpointerup={holdEnd} onpointerleave={holdEnd} oncontextmenu={laterMenu}>
        <IconButton icon={ArrowUp} label={canLater ? 'Send (hold or right-click for Send Later)' : 'Send'} variant="round-accent" size={compact ? 'sm' : undefined} disabled={!text.trim()} onclick={sendClick} />
      </span>
    </div>
  </div>
{/if}

<Menu bind:open={laterOpen} anchor={laterAnchor} items={laterItems} label="Send later" align="end" />
<Menu bind:open={attachOpen} anchor={attachAnchor} items={attachItems} label="Attach" />
<ScheduleDialog bind:open={pickTime} title={`Send later to ${pickFor?.name ?? 'this chat'}`} text={pickFor?.text ?? ''} onsubmit={(body, at) => pickFor && schedule(pickFor, at, body)} />

<style>
  .send { display: inline-flex; }
  .composer { flex: none; padding: var(--space-4) var(--space-6) var(--space-5); }
  .readonly { flex: none; padding: var(--space-4) var(--space-6) var(--space-5); }
  .composer.compact, .readonly.compact { padding: var(--space-3) var(--space-5) var(--space-4); }
  .compact .row { align-items: center; }
  .compact textarea { font-size: var(--text-md); max-height: 96px; }
  .reply {
    display: flex; align-items: center; gap: var(--space-3); margin: 0 var(--space-8) var(--space-3); padding: var(--space-2) var(--space-3) var(--space-2) var(--space-5);
    border-radius: var(--radius-md); background: var(--fill); color: var(--text-2); font-size: var(--text-md);
  }
  .rtext { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .row { display: flex; align-items: flex-end; gap: var(--space-3); }
  .row > :global(.gk-icon-button) { margin-bottom: 0; }
  .field { flex: 1; min-width: 0; display: flex; background: var(--field); border: 1px solid var(--field-border); border-radius: calc(var(--control-height) / 2 + 3px); padding: 3px var(--space-5); }
  .field:focus-within { border-color: var(--accent-text); }
  textarea {
    flex: 1; min-width: 0; border: none; outline: none; resize: none; background: none; color: var(--text); font: inherit; font-size: var(--text-base);
    line-height: var(--leading); padding: 3px 0; max-height: 160px; unicode-bidi: plaintext; user-select: text;
  }
  textarea:focus-visible { outline: none; box-shadow: none; }
  textarea::placeholder { color: var(--placeholder); }
</style>
