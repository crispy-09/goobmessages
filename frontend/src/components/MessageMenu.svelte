<!--
  What you can do with one message: react (six quick reactions and a grid of more) and, from the context menu or the
  "more" button, reply, copy, save an attachment or delete it. Opens at the pointer; Escape or a click outside closes it.
-->
<script>
  import { tick } from 'svelte'
  import { pushLayer } from '@goobkit/ui'
  import Reply from '@lucide/svelte/icons/reply'
  import Copy from '@lucide/svelte/icons/copy'
  import Download from '@lucide/svelte/icons/download'
  import Trash2 from '@lucide/svelte/icons/trash-2'
  import Plus from '@lucide/svelte/icons/plus'
  import Minus from '@lucide/svelte/icons/minus'
  import Info from '@lucide/svelte/icons/info'

  // msg: the message; anchor: {x, y}; actions: show the list under the reactions
  let { open = $bindable(false), msg = null, anchor = null, actions = true, onreact, onreply, oncopy, onsave, ondelete, oninfo = null } = $props()

  const QUICK = ['❤️', '👍', '👎', '😂', '😮', '😢']
  const MORE = ['😍', '🤔', '😡', '🔥', '🎉', '🙏', '👏', '💯', '👀', '🥺', '😭', '🤣', '😊', '😎', '🤯', '🥳', '💀', '🤝', '✅', '❌', '💔', '😬', '🙌', '😴']
  let more = $state(false)
  let el = $state()
  let pos = $state({ x: -9999, y: -9999 })
  const mine = (e) => msg?.reactions?.some((r) => r.byMe && r.emoji === e)
  const files = $derived((msg?.media ?? []).filter((m) => m.id))

  function close() { open = false }

  $effect(() => {
    if (!open) return
    more = false
    const pop = pushLayer(close)
    const outside = (e) => { if (el && !el.contains(e.target)) close() }
    const t = setTimeout(() => { window.addEventListener('pointerdown', outside, true); window.addEventListener('blur', close); window.addEventListener('resize', close) })
    tick().then(place)
    return () => { clearTimeout(t); pop(); window.removeEventListener('pointerdown', outside, true); window.removeEventListener('blur', close); window.removeEventListener('resize', close) }
  })
  $effect(() => { more; tick().then(place) })

  function place() {
    if (!el || !anchor) return
    const r = el.getBoundingClientRect()
    pos = {
      x: Math.max(8, Math.min(anchor.x, window.innerWidth - r.width - 8)),
      y: Math.max(8, Math.min(anchor.y, window.innerHeight - r.height - 8)),
    }
    el.querySelector('button')?.focus({ preventScroll: true })
  }

  function keys(e) {
    if (e.key !== 'ArrowDown' && e.key !== 'ArrowUp') return
    const all = [...el.querySelectorAll('button')]
    const i = all.indexOf(document.activeElement)
    e.preventDefault()
    all[(i + (e.key === 'ArrowDown' ? 1 : -1) + all.length) % all.length]?.focus()
  }
  const pick = (fn) => () => { close(); fn?.() }
</script>

{#if open && msg}
  <div bind:this={el} class="menu" style="left:{pos.x}px;top:{pos.y}px" role="menu" tabindex="-1" aria-label="Message" onkeydown={keys}>
    <div class="quick" role="group" aria-label="React">
      {#each QUICK as e}
        <button class:mine={mine(e)} aria-label={`React ${e}`} aria-pressed={mine(e)} onclick={pick(() => onreact(e, mine(e)))}>{e}</button>
      {/each}
      <button class="toggle" aria-label={more ? 'Fewer reactions' : 'More reactions'} onclick={() => (more = !more)}>
        {#if more}<Minus size={16} strokeWidth={2} aria-hidden="true" />{:else}<Plus size={16} strokeWidth={2} aria-hidden="true" />{/if}
      </button>
    </div>
    {#if more}
      <div class="grid" role="group" aria-label="More reactions">
        {#each MORE as e}
          <button class:mine={mine(e)} aria-label={`React ${e}`} onclick={pick(() => onreact(e, mine(e)))}>{e}</button>
        {/each}
      </div>
    {/if}
    {#if actions}
      <div class="sep"></div>
      {#if !msg.local}<button class="item" role="menuitem" onclick={pick(onreply)}><Reply size={14} strokeWidth={2} aria-hidden="true" />Reply</button>{/if}
      {#if msg.text}<button class="item" role="menuitem" onclick={pick(oncopy)}><Copy size={14} strokeWidth={2} aria-hidden="true" />Copy</button>{/if}
      {#each files as f}
        <button class="item" role="menuitem" onclick={pick(() => onsave(f))}><Download size={14} strokeWidth={2} aria-hidden="true" />Save {f.mime?.startsWith('image/') ? 'picture' : 'attachment'}…</button>
      {/each}
      {#if oninfo}<button class="item" role="menuitem" onclick={pick(oninfo)}><Info size={14} strokeWidth={2} aria-hidden="true" />Info</button>{/if}
      <button class="item danger" role="menuitem" onclick={pick(ondelete)}><Trash2 size={14} strokeWidth={2} aria-hidden="true" />Delete</button>
    {/if}
  </div>
{/if}

<style>
  .menu {
    position: fixed; z-index: 50; min-width: 220px; padding: var(--space-3); border-radius: var(--radius-lg);
    background: var(--raised); box-shadow: var(--shadow-md); border: 0.5px solid var(--separator); outline: none;
  }
  .quick { display: flex; justify-content: space-between; gap: 2px; }
  .quick button, .grid button {
    border: none; background: none; width: 32px; height: 32px; border-radius: var(--radius-full); font-size: 18px; line-height: 1; padding: 0;
    display: grid; place-items: center; cursor: pointer; color: var(--text-2);
  }
  .quick button:hover, .grid button:hover { background: var(--hover); }
  .quick button.mine, .grid button.mine { background: var(--accent); }
  .grid { display: grid; grid-template-columns: repeat(6, 1fr); gap: 2px; margin-top: var(--space-2); }
  .grid button { border-radius: var(--radius-md); width: auto; }
  .sep { height: 0.5px; background: var(--separator); margin: var(--space-3) calc(-1 * var(--space-3)); }
  .item {
    display: flex; align-items: center; gap: var(--space-4); width: 100%; border: none; background: none; text-align: left; font: inherit;
    font-size: var(--text-base); color: var(--text); padding: 5px var(--space-4); border-radius: var(--radius-sm); cursor: pointer;
  }
  .item:hover, .item:focus-visible { background: var(--accent); color: var(--on-accent); outline: none; }
  .item.danger { color: var(--danger-text); }
  .item.danger:hover, .item.danger:focus-visible { background: var(--danger); color: var(--on-danger); }
  .quick button:focus-visible, .grid button:focus-visible { outline: none; box-shadow: var(--focus-ring); }
</style>
