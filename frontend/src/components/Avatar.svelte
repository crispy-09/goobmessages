<!--
  A conversation's or a person's picture: their photo when there is one, a collage of up to four for a group, else
  their initials on one of the suite's palette colours (picked from the name, so it follows the theme).
  Give `conv` for a conversation, or `name` (+ `akey`, the avatar key) for one person.
-->
<script>
  import { onMount } from 'svelte'
  import Users from '@lucide/svelte/icons/users'
  import { api } from '../lib/api.js'
  import { ui, avatarFor } from '../lib/state.svelte.js'
  import { initials } from '../lib/format.js'
  import { paletteVar } from '../lib/avatarcolor.js'

  let { conv = null, name = '', akey = '', size = 40 } = $props()

  const av = $derived(conv ? avatarFor(conv) : { url: akey ? ui.avatars[akey] ?? '' : '', collage: [] })
  const label = $derived(conv?.name ?? name)
  const isGroup = $derived(!!conv?.isGroup)

  // Photos that loaded before the window subscribed are fetched from the backend once, only when drawn.
  onMount(() => {
    const keys = conv ? (conv.hasGroupAvatar ? ['group:' + conv.id] : (conv.avatarIds ?? []).slice(0, 4)) : akey ? [akey] : []
    for (const k of keys) {
      if (k && ui.avatars[k] === undefined) {
        ui.avatars[k] = ''
        api.avatar(k).then((u) => { if (u) ui.avatars[k] = u }).catch(() => {})
      }
    }
  })
</script>

<div class="avatar" style="width:{size}px;height:{size}px;font-size:{Math.round(size * 0.4)}px">
  {#if av.url}
    <img src={av.url} alt="" draggable="false" />
  {:else if av.collage.length >= 2}
    <div class="collage" class:four={av.collage.length >= 3}>
      {#each av.collage as u}<img src={u} alt="" draggable="false" />{/each}
    </div>
  {:else if isGroup}
    <div class="initials group"><Users size={Math.round(size * 0.5)} strokeWidth={2} aria-hidden="true" /></div>
  {:else}
    <div class="initials" style="background:{paletteVar(label)}">{initials(label)}</div>
  {/if}
</div>

<style>
  .avatar { border-radius: var(--radius-full); overflow: hidden; flex: none; background: var(--fill); }
  img { width: 100%; height: 100%; object-fit: cover; display: block; }
  .initials { width: 100%; height: 100%; display: grid; place-items: center; font-weight: var(--weight-semibold); color: var(--on-accent); user-select: none; }
  .initials.group { background: var(--fill); color: var(--text-2); }
  .collage { width: 100%; height: 100%; display: grid; grid-template-columns: 1fr 1fr; gap: 1px; background: var(--bg); }
  .collage:not(.four) { grid-template-rows: 1fr; }
  .collage.four { grid-template-rows: 1fr 1fr; }
</style>
