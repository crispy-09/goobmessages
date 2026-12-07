<!-- A link card under a message: title, site and picture, fetched only when the row scrolls near the view. -->
<script>
  import { onMount } from 'svelte'
  import { api } from '../lib/api.js'
  import { previews, loadPreview } from '../lib/previews.svelte.js'

  let { href, cid, mid } = $props() // the link, and the chat and message it is in (Go checks the setting against them)
  let el = $state()
  const p = $derived(previews[href])

  onMount(() => {
    const io = new IntersectionObserver((entries) => {
      if (entries.some((e) => e.isIntersecting)) { io.disconnect(); loadPreview(href, cid, mid) }
    }, { rootMargin: '600px' })
    io.observe(el)
    return () => io.disconnect()
  })
  function open(e) {
    e.preventDefault()
    api.openLink(href)
  }
</script>

<div bind:this={el} class="slot">
  {#if p}
    <a class="card" class:image-only={!p.title} {href} onclick={open} title={href}>
      {#if !p.title && p.image}
        <img class="big" src={p.image} alt="" draggable="false" />
      {:else}
        {#if p.image || p.icon}<img class="thumb" src={p.image || p.icon} alt="" draggable="false" />{/if}
        <span class="text">
          <span class="title">{p.title}</span>
          <span class="host">{p.siteName && p.siteName.toLowerCase() !== p.host ? `${p.siteName} · ${p.host}` : p.host}</span>
        </span>
      {/if}
    </a>
  {/if}
</div>

<style>
  .slot { min-height: 1px; }
  .card {
    display: flex; align-items: center; gap: var(--space-4); width: 270px; max-width: 100%; padding: var(--space-3); border-radius: var(--radius-xs) var(--radius-xs) var(--radius-xl) var(--radius-xl);
    background: var(--fill); color: var(--text); text-decoration: none; overflow: hidden; cursor: pointer;
  }
  .card:hover { background: var(--pressed); }
  .card.image-only { padding: 0; }
  .big { display: block; width: 100%; max-height: 180px; object-fit: cover; }
  .thumb { width: 52px; height: 52px; border-radius: var(--radius-md); object-fit: cover; flex: none; background: var(--bg); }
  .text { display: flex; flex-direction: column; gap: var(--space-1); min-width: 0; }
  .title { font-size: var(--text-md); font-weight: var(--weight-semibold); line-height: var(--leading-tight); overflow: hidden; display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow-wrap: anywhere; }
  .host { font-size: var(--text-xs); color: var(--text-2); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
</style>
