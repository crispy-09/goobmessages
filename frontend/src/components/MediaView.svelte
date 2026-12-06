<!-- A picture shown large over the thread (Escape or a click closes it); other files offer "Save". -->
<script>
  import { Button, IconButton, pushLayer } from '@goobkit/ui'
  import X from '@lucide/svelte/icons/x'
  import Download from '@lucide/svelte/icons/download'
  import FileText from '@lucide/svelte/icons/file-text'
  import { fileSize } from '../lib/format.js'
  import { onMount } from 'svelte'

  let { item, onclose, onsave } = $props()
  onMount(() => pushLayer(onclose))
</script>

<div class="viewer" role="dialog" aria-modal="true" aria-label="Attachment">
  <button class="backdrop" aria-label="Close" onclick={onclose}></button>
  <div class="bar">
    <span class="name">{item.name || (item.mime?.startsWith('image/') ? 'Picture' : 'Attachment')}</span>
    <IconButton icon={Download} label="Save…" onclick={onsave} />
    <IconButton icon={X} label="Close" onclick={onclose} />
  </div>
  {#if item.url && item.mime?.startsWith('image/')}
    <img src={item.url} alt={item.name || 'Picture'} draggable="false" />
  {:else}
    <div class="file">
      <FileText size={34} strokeWidth={1.5} aria-hidden="true" />
      <p class="fname">{item.name || 'Attachment'}</p>
      {#if item.media?.size}<p class="hint">{fileSize(item.media.size)}</p>{/if}
      <p class="hint">Save the file to open it with another app.</p>
      <Button variant="primary" icon={Download} onclick={onsave}>Save…</Button>
    </div>
  {/if}
</div>

<style>
  .viewer { position: fixed; inset: 0; z-index: 70; display: grid; place-items: center; }
  .backdrop { position: absolute; inset: 0; border: none; background: var(--scrim); backdrop-filter: blur(14px) brightness(0.55); cursor: zoom-out; }
  .bar { position: absolute; top: 0; left: 0; right: 0; display: flex; align-items: center; gap: var(--space-2); padding: var(--space-5) var(--space-6); padding-top: calc(var(--space-5) + 6px); color: var(--on-accent); z-index: 1; --wails-draggable: no-drag; }
  .bar :global(.gk-icon-button) { color: var(--on-accent); }
  .name { flex: 1; font-weight: var(--weight-medium); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  img { position: relative; max-width: 92vw; max-height: 84vh; border-radius: var(--radius-lg); box-shadow: var(--shadow-lg); object-fit: contain; }
  .file { position: relative; background: var(--raised); color: var(--text); padding: var(--space-8); border-radius: var(--radius-xl); display: flex; flex-direction: column; align-items: center; gap: var(--space-3); box-shadow: var(--shadow-lg); max-width: 360px; text-align: center; }
  .file p { margin: 0; }
  .fname { font-weight: var(--weight-medium); overflow-wrap: anywhere; }
  .hint { color: var(--text-2); font-size: var(--text-md); }
</style>
