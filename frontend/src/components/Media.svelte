<!--
  One attachment in a message: a picture (drawn when it scrolls near the view, at its own proportions so the thread
  doesn't jump when it arrives), a video (its still until played), a voice message, or a file card.
  A download that fails can be retried; a video or sound the web view can't play becomes a "Save" card.
-->
<script>
  import { onMount } from 'svelte'
  import Play from '@lucide/svelte/icons/play'
  import Download from '@lucide/svelte/icons/download'
  import FileText from '@lucide/svelte/icons/file-text'
  import Music from '@lucide/svelte/icons/music'
  import Film from '@lucide/svelte/icons/film'
  import TriangleAlert from '@lucide/svelte/icons/triangle-alert'
  import Spinner from './Spinner.svelte'
  import { api } from '../lib/api.js'
  import { toast } from '../lib/state.svelte.js'
  import { fileSize } from '../lib/format.js'

  let { media, fromMe, local, onview, corners = '' } = $props()
  let el = $state()
  let url = $state('')
  let thumb = $state('')
  let failed = $state(false)
  let loading = $state(false)
  let unplayable = $state(false) // downloaded, but the web view can't play it: offer to save it instead
  let saving = $state(false)

  const kind = $derived(
    media.mime?.startsWith('image/') ? 'image' : media.mime?.startsWith('video/') ? 'video' : media.mime?.startsWith('audio/') ? 'audio' : 'file',
  )
  const aspect = $derived(media.width > 0 && media.height > 0 ? `${media.width} / ${media.height}` : '4 / 3')

  // WebKitGTK's media player only plays http(s) and blob: URLs, not the app's own scheme, so video and audio are
  // handed to it as a blob: URL there. Pictures (and macOS and Windows) use the media URL directly.
  const needsBlob = !/^https?:$/.test(location.protocol) && /linux/i.test(navigator.userAgent)
  let blobUrl = ''

  async function playableUrl(src) {
    if (!needsBlob || kind === 'image') return src
    const res = await fetch(src)
    if (!res.ok) throw new Error('unavailable')
    const blob = await res.blob()
    revokeBlob()
    blobUrl = URL.createObjectURL(blob.type ? blob : new Blob([blob], { type: media.mime }))
    return blobUrl
  }
  function revokeBlob() {
    if (blobUrl) URL.revokeObjectURL(blobUrl)
    blobUrl = ''
  }

  async function load(full = true) {
    if (!media.id || loading || url) return
    loading = true
    try {
      // Scrolled into view (not full): only the still. A video without one stays a play button; fetching the video
      // itself here would start it playing unasked.
      if (!full) { if (media.thumbId) thumb = await api.getMedia(media.thumbId, media.thumbKey, 'image/jpeg') }
      else url = await playableUrl(await api.getMedia(media.id, media.key, media.mime))
    } catch {
      failed = true
    } finally {
      loading = false
    }
  }

  onMount(() => {
    if (!media.id || (kind !== 'image' && kind !== 'video')) return revokeBlob
    const io = new IntersectionObserver((entries) => {
      if (entries.some((e) => e.isIntersecting)) {
        io.disconnect()
        load(kind === 'image')
      }
    }, { rootMargin: '400px' })
    io.observe(el)
    return () => { io.disconnect(); revokeBlob() }
  })

  function retry() {
    failed = false
    url = ''
    thumb = ''
    revokeBlob()
    load(kind === 'image' || kind === 'audio' || !media.thumbId)
  }
  function displayError() {
    if (kind === 'video' || kind === 'audio') {
      unplayable = true
      url = ''
      revokeBlob()
      return
    }
    failed = true
  }

  // A broken file can leave the player stuck on its first frame without an error: if playback hasn't advanced 10 s
  // after loading (and wasn't paused), treat it as unplayable.
  let stallTimer
  const watchStall = () => { clearTimeout(stallTimer); stallTimer = setTimeout(displayError, 10000) }
  const progressed = (e) => { if (e.currentTarget.currentTime > 0.5) clearTimeout(stallTimer) }
  $effect(() => () => clearTimeout(stallTimer))

  async function save() {
    if (saving) return
    saving = true
    try {
      await api.saveMedia(media.id, media.key, media.name || (kind === 'video' ? 'video.mp4' : 'audio'))
    } catch (e) {
      toast(e)
    } finally {
      saving = false
    }
  }
</script>

<div bind:this={el} class="media {kind} {corners}" class:me={fromMe}>
  {#if local}
    <div class="card pending"><Spinner /> <span class="name">Sending {media.name || 'attachment'}…</span></div>
  {:else if unplayable}
    <div class="card">
      {#if kind === 'video'}<Film size={18} strokeWidth={2} aria-hidden="true" />{:else}<Music size={18} strokeWidth={2} aria-hidden="true" />{/if}
      <span class="info"><span class="name">{media.name || (kind === 'video' ? 'Video' : 'Voice message')}</span><small>Can't play here{media.size ? ` · ${fileSize(media.size)}` : ''}</small></span>
      <button class="act" onclick={save} disabled={saving}>{saving ? 'Saving…' : 'Save'}</button>
    </div>
  {:else if failed}
    <div class="card">
      <TriangleAlert size={18} strokeWidth={2} aria-hidden="true" />
      <span class="info"><span class="name">Couldn't load {kind === 'file' ? media.name || 'the attachment' : `the ${kind}`}</span></span>
      <button class="act" onclick={retry}>Retry</button>
    </div>
  {:else if kind === 'image'}
    {#if url}
      <button class="pic" onclick={() => onview({ url, mime: media.mime, name: media.name, media })} aria-label={`Open ${media.name || 'picture'}`}>
        <img src={url} alt={media.name || 'Picture'} style="aspect-ratio:{aspect}" draggable="false" decoding="sync" class="shown" onerror={displayError} />
      </button>
    {:else}
      <div class="ph" style="aspect-ratio:{aspect}">{#if loading}<Spinner size={20} />{/if}</div>
    {/if}
  {:else if kind === 'video'}
    <div class="vwrap">
      {#if url}
        <!-- svelte-ignore a11y_media_has_caption -->
        <video src={url} controls autoplay style="aspect-ratio:{aspect}" onerror={displayError} onloadstart={watchStall} ontimeupdate={progressed} onpause={() => clearTimeout(stallTimer)}></video>
      {:else}
        <button class="ph still" style="aspect-ratio:{aspect};{thumb ? `background-image:url(${thumb})` : ''}" onclick={() => load(true)} aria-label="Play video">
          <span class="play">{#if loading}<Spinner size={18} />{:else}<Play size={20} strokeWidth={2} aria-hidden="true" />{/if}</span>
        </button>
      {/if}
      <button class="dl" onclick={save} disabled={saving} aria-label="Save video"><Download size={15} strokeWidth={2} aria-hidden="true" /></button>
    </div>
  {:else if kind === 'audio'}
    {#if url}
      <audio src={url} controls autoplay onerror={displayError}></audio>
    {:else}
      <button class="card btn" onclick={() => load(true)}>
        {#if loading}<Spinner />{:else}<Play size={16} strokeWidth={2} aria-hidden="true" />{/if}
        <span class="info"><span class="name">Voice message</span>{#if media.size}<small>{fileSize(media.size)}</small>{/if}</span>
      </button>
    {/if}
  {:else}
    <button class="card btn" onclick={() => onview({ url: '', mime: media.mime, name: media.name, media, download: true })}>
      <FileText size={18} strokeWidth={2} aria-hidden="true" />
      <span class="info"><span class="name">{media.name || 'Attachment'}</span>{#if media.size}<small>{fileSize(media.size)}</small>{/if}</span>
    </button>
  {/if}
</div>

<style>
  .media { max-width: 100%; }
  .image, .video { width: min(300px, 100%); }
  .pic { display: block; width: 100%; padding: 0; border: none; background: none; cursor: zoom-in; border-radius: inherit; }
  img, video { display: block; width: 100%; height: auto; max-height: 420px; object-fit: cover; border-radius: var(--radius-bubble); background: var(--fill); }
  .ph { display: grid; place-items: center; width: 100%; max-height: 420px; border-radius: var(--radius-bubble); background: var(--fill); border: none; color: var(--text-2); }
  .still { background-size: cover; background-position: center; cursor: pointer; }
  .play { width: 46px; height: 46px; border-radius: var(--radius-full); background: var(--scrim); color: var(--on-accent); display: grid; place-items: center; }
  .vwrap { position: relative; }
  .dl {
    position: absolute; top: var(--space-4); right: var(--space-4); width: 28px; height: 28px; border-radius: var(--radius-full); border: none;
    background: var(--scrim); color: var(--on-accent); display: grid; place-items: center; cursor: pointer; opacity: 0; transition: opacity var(--duration-fast);
  }
  .vwrap:hover .dl, .dl:focus-visible { opacity: 1; }
  audio { max-width: 280px; height: 40px; }
  .card {
    display: flex; align-items: center; gap: var(--space-4); border: none; text-align: left; font: inherit; max-width: 300px;
    padding: var(--space-4) var(--space-5); border-radius: var(--radius-bubble); background: var(--fill); color: var(--text);
  }
  .me .card { background: var(--accent); color: var(--on-accent); }
  .btn { cursor: pointer; }
  .info { display: flex; flex-direction: column; min-width: 0; }
  .name { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  small { font-size: var(--text-xs); opacity: 0.8; }
  .pending { opacity: 0.8; }
  .act { flex: none; border: none; border-radius: var(--radius-full); padding: var(--space-2) var(--space-5); font: inherit; font-size: var(--text-sm); font-weight: var(--weight-medium); cursor: pointer; background: var(--accent); color: var(--on-accent); }
  .me .act { background: var(--on-accent); color: var(--accent-text); }
</style>
