<!--
  The box you type in: the reply you are answering above it, the paperclip, the text (grows to eight lines) and Send.
  Enter sends and Shift+Enter starts a line, or the other way round (Settings > Messages). Pictures can be pasted;
  files are attached with the paperclip or dropped on the thread. Drafts are kept per conversation while the app runs.
-->
<script>
  import { tick } from 'svelte'
  import { IconButton, Notice } from '@goobkit/ui'
  import Paperclip from '@lucide/svelte/icons/paperclip'
  import ArrowUp from '@lucide/svelte/icons/arrow-up'
  import X from '@lucide/svelte/icons/x'
  import CornerUpLeft from '@lucide/svelte/icons/corner-up-left'
  import { api } from '../lib/api.js'
  import { ui, toast } from '../lib/state.svelte.js'
  import { settings } from '../lib/settings.svelte.js'
  import { fileToBase64 } from '../lib/format.js'

  let { conv, replyTo = $bindable(null), replyMessage = null } = $props()

  const drafts = {} // conversation -> text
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
    if (!files.length || !conv) return
    e.preventDefault()
    for (const f of files) {
      if (f.size > 100 * 1024 * 1024) { toast('That file is too large (100 MB at most).'); continue }
      try {
        await api.sendFileData(conv.id, f.name || 'pasted', f.type || '', await fileToBase64(f))
      } catch (err) { toast(err) }
    }
  }

  async function pick() {
    try { await api.pickAndSendFiles(conv.id) } catch (e) { toast(e) }
  }
</script>

{#if conv?.readOnly}
  <div class="readonly"><Notice tone="info">You can't reply to this sender.</Notice></div>
{:else}
  <div class="composer">
    {#if replyTo}
      <div class="reply">
        <CornerUpLeft size={14} strokeWidth={2} aria-hidden="true" />
        <span class="rtext">Replying to {replyMessage?.fromMe ? 'yourself' : replyMessage?.senderName || 'this message'}: {replyMessage?.text || (replyMessage?.media?.length ? 'Attachment' : 'Message')}</span>
        <IconButton icon={X} label="Cancel reply" size="sm" onclick={() => (replyTo = null)} />
      </div>
    {/if}
    <div class="row">
      <IconButton icon={Paperclip} label="Attach files" onclick={pick} />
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
      <IconButton icon={ArrowUp} label="Send" variant="round-accent" disabled={!text.trim()} onclick={send} />
    </div>
  </div>
{/if}

<style>
  .composer { flex: none; padding: var(--space-4) var(--space-6) var(--space-5); }
  .readonly { flex: none; padding: var(--space-4) var(--space-6) var(--space-5); }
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
