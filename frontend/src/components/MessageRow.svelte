<!--
  One message in the thread, with the time separator above it when a new run starts. Bubbles of one sender join into
  a run (the inner corners square off); in groups the sender's name sits above the run and their picture beside its last
  bubble. Reactions are chips on the bubble's corner, a reply shows the message it answers above the bubble, and the
  newest message of yours carries its delivery state. Hovering or focusing a message shows react / reply / more.
-->
<script>
  import { tooltip, IconButton } from '@goobkit/ui'
  import Smile from '@lucide/svelte/icons/smile'
  import Reply from '@lucide/svelte/icons/reply'
  import Ellipsis from '@lucide/svelte/icons/ellipsis'
  import CornerUpLeft from '@lucide/svelte/icons/corner-up-left'
  import CircleAlert from '@lucide/svelte/icons/circle-alert'
  import Sticker from '@lucide/svelte/icons/sticker'
  import Avatar from './Avatar.svelte'
  import Media from './Media.svelte'
  import LinkCard from './LinkCard.svelte'
  import { api } from '../lib/api.js'
  import { linkify, isEmojiOnly, firstWebLink } from '../lib/linkify.js'
  import { previews } from '../lib/previews.svelte.js'
  import { separatorTime, fullTime } from '../lib/format.js'
  import { settings } from '../lib/settings.svelte.js'
  import { chips, chipCount } from '../lib/reactions.js'

  // compact: the menu bar panel's chat, which shows messages and reactions but offers no actions on them.
  let { row, conv, onmenu, onreactpicker, onreply, onview, onreact, onjump, onretry, previewOK = false, highlight = false, compact = false } = $props()

  const m = $derived(row.m)
  const segments = $derived(linkify(m.text))
  const bigEmoji = $derived(settings.bigEmoji && !m.media?.length && isEmojiOnly(m.text))
  // A link card for the first web link; when the message is only that link, the loaded card replaces the bubble.
  const link = $derived(previewOK && !bigEmoji && !m.local ? firstWebLink(m.text) : null)
  const cardOnly = $derived(!!(link?.whole && !m.subject && previews[link.href]))
  const statusText = $derived({ sending: 'Sending…', sent: 'Sent', delivered: 'Delivered', read: 'Read', failed: 'Not delivered' }[m.state] ?? '')
  const idx = $derived(conv?.participants?.indexOf(m.senderName) ?? -1)
  const photoKey = $derived(idx >= 0 ? conv?.avatarIds?.[idx] : '')
  const hasBubble = $derived(!bigEmoji && !!m.text && !cardOnly)
  const showPhotoCol = $derived(conv?.isGroup && !m.fromMe && settings.showGroupPhotos)
  const reactions = $derived(chips(m.reactions))

  const click = (e, href) => { e.preventDefault(); api.openLink(href) }
  const replySummary = (r) => (!r ? 'Original message' : r.text ? r.text : r.media?.length ? 'Attachment' : 'Message')
  const replyWho = (r) => (!r ? '' : r.fromMe ? 'You' : r.senderName || '')
</script>

{#if row.separator}
  <div class="sep"><span>{separatorTime(row.separator)}</span></div>
{/if}

{#if m.tombstone}
  <div class="tomb">This message was deleted</div>
{:else}
  <div class="msg" class:me={m.fromMe} class:first={row.first} class:last={row.last} class:highlight data-mid={m.id}>
    {#if showPhotoCol}
      <div class="photo">{#if row.showPhoto}<Avatar name={m.senderName} akey={photoKey} size={26} />{/if}</div>
    {/if}
    <div class="col">
      {#if row.showName && settings.showSenderNames}<div class="sender">{m.senderName}</div>{/if}

      {#if m.replyToId}
        <button class="reply-ref" class:mine={row.replyTo?.fromMe} onclick={() => onjump?.(m.replyToId)} aria-label="Show the original message">
          <CornerUpLeft size={12} strokeWidth={2} aria-hidden="true" />
          <span class="reply-text">{#if replyWho(row.replyTo)}<b>{replyWho(row.replyTo)}</b> {/if}{replySummary(row.replyTo)}</span>
        </button>
      {/if}

      <div class="stack" class:has-reactions={reactions.length} oncontextmenu={(e) => { e.preventDefault(); if (!compact) onmenu(e, m) }} role="group">
        {#each m.media ?? [] as md, i (md.id || i)}
          <Media media={md} fromMe={m.fromMe} local={m.local} {onview} />
        {/each}
        {#if m.subject}<div class="bubble subject"><b>{m.subject}</b></div>{/if}
        {#if bigEmoji}
          <div class="big-emoji" use:tooltip={fullTime(m.timestamp)}>{m.text}</div>
        {:else if hasBubble}
          <div class="bubble" class:failed={m.state === 'failed'} use:tooltip={fullTime(m.timestamp)}>
            {#each segments as s}{#if s.href}<a href={s.href} onclick={(e) => click(e, s.href)} title={s.href}>{s.text}</a>{:else}{s.text}{/if}{/each}
          </div>
        {:else if m.local && !m.media?.length}
          <div class="bubble">Attachment</div>
        {/if}
        {#if link}<LinkCard href={link.href} cid={m.conversationId} mid={m.id} />{/if}

        {#if reactions.length}
          <div class="reactions">
            {#each reactions as r (r.key)}
              {#if r.custom}
                <!-- a sticker or photomoji: its picture can't be fetched, so a neutral mark stands for it -->
                <span class="chip" class:mine={r.byMe} use:tooltip={r.count > 1 ? `${r.count} custom reactions` : 'Custom reaction'} role="img" aria-label={`Custom reaction ${r.count}`}>
                  <span class="glyph"><Sticker size={13} strokeWidth={2} aria-hidden="true" /></span>{#if chipCount(r.count)}<small>{chipCount(r.count)}</small>{/if}
                </span>
              {:else if compact}
                <span class="chip" class:mine={r.byMe} role="img" aria-label={`${r.emoji} ${r.count}`}><span class="glyph">{r.emoji}</span>{#if chipCount(r.count)}<small>{chipCount(r.count)}</small>{/if}</span>
              {:else}
                <button class="chip" class:mine={r.byMe} onclick={() => onreact(r.emoji, r.byMe)} aria-label={`${r.emoji} ${r.count}${r.byMe ? ', yours: remove' : ''}`}>
                  <span class="glyph">{r.emoji}</span>{#if chipCount(r.count)}<small>{chipCount(r.count)}</small>{/if}
                </button>
              {/if}
            {/each}
          </div>
        {/if}

        {#if !m.local && !compact}
          <div class="hover" aria-label="Message actions">
            <IconButton icon={Smile} label="React" size="sm" onclick={(e) => onreactpicker(e, m)} />
            <IconButton icon={Reply} label="Reply" size="sm" onclick={() => onreply(m)} />
            <IconButton icon={Ellipsis} label="More" size="sm" onclick={(e) => onmenu(e, m, true)} />
          </div>
        {/if}
      </div>

      {#if row.showStatus && statusText && (settings.showReceipts || m.state === 'failed')}
        <div class="status" class:err={m.state === 'failed'}>
          {#if m.state === 'failed'}<CircleAlert size={12} strokeWidth={2.2} aria-hidden="true" />{/if}
          {statusText}
          {#if m.state === 'failed'}<button class="retry" onclick={() => onretry(m)}>Try again</button>{/if}
        </div>
      {/if}
    </div>
  </div>
{/if}

<style>
  .sep { text-align: center; margin: var(--space-6) 0 var(--space-3); font-size: var(--text-sm); color: var(--text-2); font-weight: var(--weight-medium); user-select: none; }
  .tomb { text-align: center; font-size: var(--text-sm); color: var(--text-2); margin: var(--space-4) var(--space-7); font-style: italic; }

  .msg { display: flex; align-items: flex-end; gap: var(--space-3); margin-top: 2px; padding: 0 var(--space-6); }
  .msg.first { margin-top: var(--space-4); }
  .msg.me { justify-content: flex-end; }
  .photo { width: 26px; flex: none; }
  .col { display: flex; flex-direction: column; align-items: flex-start; min-width: 0; max-width: min(74%, 580px); }
  .me .col { align-items: flex-end; }
  .sender { font-size: var(--text-sm); color: var(--text-2); margin: 0 0 2px var(--space-5); }

  .stack :global(.slot) { max-width: 100%; margin-top: -2px; }
  .stack > .bubble:has(+ :global(.slot)) { border-bottom-left-radius: var(--radius-xs); border-bottom-right-radius: var(--radius-xs); }
  .me :global(.card) { background: color-mix(in srgb, var(--accent) 16%, var(--bg)); }
  .stack { position: relative; display: flex; flex-direction: column; align-items: inherit; gap: 2px; max-width: 100%; }
  .stack.has-reactions { margin-top: var(--space-4); }

  .bubble {
    padding: 7px var(--space-5) 8px; border-radius: var(--radius-bubble); line-height: var(--leading); font-size: var(--text-base);
    white-space: pre-wrap; overflow-wrap: anywhere; background: var(--fill); color: var(--text); max-width: 100%; unicode-bidi: plaintext; text-align: start;
  }
  /* sent: a tint of the accent with normal text, which keeps the text contrast for any accent */
  .me .bubble { background: color-mix(in srgb, var(--accent) 26%, var(--bg)); color: var(--text); }
  .bubble.failed { background: var(--error-bg); color: var(--on-error); }
  .bubble a { color: var(--accent-text); text-decoration: underline; text-underline-offset: 2px; cursor: pointer; }
  .me .bubble a { color: var(--accent-text); }
  .bubble.failed a { color: inherit; }

  /* runs: the corners on the side of a neighbouring bubble of the same sender square off */
  .msg:not(.me):not(.first) .bubble { border-top-left-radius: var(--radius-xs); }
  .msg:not(.me):not(.last) .bubble { border-bottom-left-radius: var(--radius-xs); }
  .msg.me:not(.first) .bubble { border-top-right-radius: var(--radius-xs); }
  .msg.me:not(.last) .bubble { border-bottom-right-radius: var(--radius-xs); }

  .big-emoji { font-size: 40px; line-height: 1.15; padding: 0 var(--space-2); unicode-bidi: plaintext; }

  /* the message a reply answers */
  /* a quiet line above the bubble, set apart from it: a thin bar, who, and the start of what they said */
  .reply-ref {
    display: flex; align-items: center; gap: var(--space-2); max-width: min(100%, 420px); margin: 2px var(--space-4) 4px; padding: 1px 0 1px var(--space-3);
    border: none; border-left: 2px solid var(--text-3); border-radius: 0; background: none; color: var(--text-2);
    font: inherit; font-size: var(--text-sm); cursor: pointer; text-align: start;
  }
  .reply-ref:hover { color: var(--text); border-left-color: var(--accent); }
  .reply-text { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; min-width: 0; }
  .reply-text b { font-weight: var(--weight-semibold); margin-right: var(--space-2); }

  .reactions { position: absolute; top: -14px; right: -8px; display: flex; gap: 2px; z-index: 1; }
  /* on your own (right-aligned) messages the chips start at the bubble's left corner and grow to the left, into the
     free side, so they never run past the window's edge */
  .me .reactions { left: auto; right: calc(100% - 28px); }
  /* chips have one fixed height and a capped width: whatever a reaction carries can't make one bigger */
  .chip {
    display: inline-flex; align-items: center; gap: 2px; flex: none; box-sizing: border-box; height: 24px; max-width: 64px; overflow: hidden;
    border: 2px solid var(--bg); background: var(--raised); box-shadow: var(--shadow-sm); color: var(--text);
    border-radius: var(--radius-full); padding: 0 6px; font: inherit; font-size: var(--text-md); line-height: 1; white-space: nowrap;
  }
  button.chip { cursor: pointer; }
  .glyph { display: inline-flex; align-items: center; justify-content: center; min-width: 0; max-width: 40px; overflow: hidden; color: var(--text-2); }
  .chip.mine { background: color-mix(in srgb, var(--accent) 26%, var(--bg)); color: var(--text); }
  .chip small { font-size: var(--text-xs); color: var(--text-2); flex: none; }

  .status { display: flex; align-items: center; gap: var(--space-2); font-size: var(--text-xs); color: var(--text-2); margin: 2px var(--space-4) 0; }
  .status.err { color: var(--danger-text); font-weight: var(--weight-medium); }
  .retry { border: none; background: none; padding: 0; font: inherit; color: var(--accent-text); cursor: pointer; text-decoration: underline; }

  /* hover actions sit beside the message, on the side away from the edge */
  .hover { position: absolute; top: 50%; transform: translateY(-50%); display: flex; opacity: 0; pointer-events: none; transition: opacity var(--duration-fast); left: 100%; padding-left: var(--space-2); }
  .me .hover { left: auto; right: 100%; padding-left: 0; padding-right: var(--space-2); }
  .msg:hover .hover, .msg:focus-within .hover { opacity: 1; pointer-events: auto; }

  .msg.highlight .stack { animation: flash 1.4s var(--ease); }
  @keyframes flash { 0%, 100% { filter: none } 15% { filter: brightness(1.25) } 40% { filter: brightness(1.1) } }
  @media (prefers-reduced-motion: reduce) { .msg.highlight .stack { animation: none; outline: 2px solid var(--accent); outline-offset: 2px } }
</style>
