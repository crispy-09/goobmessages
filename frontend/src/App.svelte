<!--
  The main window, framed (GoobKit's AppWindow): the conversation list on the frame as the sidebar, the open
  conversation in the rounded card beside it, and, when asked, Settings over the card's content. Until the phone is
  paired the card holds the pairing screen. Banners (connecting, offline, open elsewhere) sit above the thread. The
  sidebar's width can be dragged. A narrow window shows the list (the whole window, no card) or the conversation or
  Settings (the card, with Back in a top bar beside the traffic lights).
-->
<script>
  import { onMount } from 'svelte'
  import { AppWindow, Toaster, Notice, IconButton, onEscape } from '@goobkit/ui'
  import { Events, System } from '@wailsio/runtime'
  import ChevronLeft from '@lucide/svelte/icons/chevron-left'
  import Settings from '@lucide/svelte/icons/settings'
  import ConversationList from './components/ConversationList.svelte'
  import Thread from './components/Thread.svelte'
  import PairingView from './components/PairingView.svelte'
  import SettingsView from './components/SettingsView.svelte'
  import NewChat from './components/NewChat.svelte'
  import ShortcutsSheet from './components/ShortcutsSheet.svelte'
  import Spinner from './components/Spinner.svelte'
  import { ui, init, select } from './lib/state.svelte.js'
  import { settings, setSetting } from './lib/settings.svelte.js'
  import { api } from './lib/api.js'
  import { command } from './lib/keys.js'

  const mac = System.IsMac() || /Macintosh/.test(navigator.userAgent)
  let list = $state()
  let thread = $state()
  let search = $state(null)
  let query = $state('')
  let jump = $state(null)
  let settingsOpen = $state(false)
  let settingsPane = $state('account')
  let newOpen = $state(false)
  let shortcutsOpen = $state(false)
  let width = $state(settings.sidebarWidth)
  // A narrow window shows the list or the conversation, not both (the list's width is the whole window).
  let innerWidth = $state(1200)
  const narrow = $derived(innerWidth < 720)
  const single = $derived(narrow && ready && (!!ui.selectedId || settingsOpen))

  onMount(() => { init() })

  const phase = $derived(ui.status.phase)
  const ready = $derived(phase === 'ready' || phase === 'connecting')

  // The menu bar panel can open the window at a conversation or at Settings.
  Events.On('navigate', (e) => {
    const what = Array.isArray(e.data) ? e.data[0] : e.data
    if (what === 'settings') openSettings()
    else if (typeof what === 'string' && what.startsWith('settings:')) openSettings(what.slice(9))
    else if (what === 'new') newOpen = true
    else if (typeof what === 'string' && what.startsWith('chat:')) { settingsOpen = false; select(what.slice(5)) }
  })

  function openSettings(pane) {
    if (pane) settingsPane = pane
    settingsOpen = true
  }
  // A conversation chosen in the list leaves Settings.
  $effect(() => { ui.selectedId; settingsOpen = false })

  onEscape(() => { if (settingsOpen) settingsOpen = false })

  function keys(e) {
    if (e.defaultPrevented || e.isComposing) return
    const cmd = command(e, mac)
    if (!cmd) return
    if (document.querySelector('dialog[open]') && cmd !== 'shortcuts') return
    if (!ready && cmd !== 'settings' && cmd !== 'shortcuts') return
    e.preventDefault()
    if (cmd === 'settings') { if (settingsOpen) settingsOpen = false; else openSettings() }
    else if (cmd === 'shortcuts') shortcutsOpen = !shortcutsOpen
    else if (cmd === 'new') newOpen = true
    else if (cmd === 'search') { settingsOpen = false; search?.focus(); search?.select?.() }
    else if (cmd === 'find') { settingsOpen = false; thread?.openFind() }
    else if (cmd === 'attach') thread?.attach()
    else if (cmd === 'prev') list?.step(-1)
    else if (cmd === 'next') list?.step(1)
    else if (cmd === 'nextUnread') list?.step(1, true)
    else if (cmd === 'archive') thread?.toggleArchive()
    else if (cmd === 'pin') thread?.togglePin()
    else if (cmd === 'mute') thread?.toggleMute()
  }

  // ---- dragging the sidebar's edge
  function startResize(e) {
    e.preventDefault()
    const x0 = e.clientX, w0 = width
    const move = (ev) => (width = Math.min(460, Math.max(260, w0 + ev.clientX - x0)))
    const up = () => {
      window.removeEventListener('pointermove', move)
      window.removeEventListener('pointerup', up)
      setSetting('sidebarWidth', width)
    }
    window.addEventListener('pointermove', move)
    window.addEventListener('pointerup', up)
  }
  function resizeKey(e) {
    if (e.key !== 'ArrowLeft' && e.key !== 'ArrowRight') return
    e.preventDefault()
    width = Math.min(460, Math.max(260, width + (e.key === 'ArrowRight' ? 16 : -16)))
    setSetting('sidebarWidth', width)
  }
</script>

<svelte:window onkeydown={keys} bind:innerWidth />

<svelte:boundary onerror={(e) => console.error('UI error', e)}>
  <AppWindow sidebarWidth={!ready ? 260 : narrow ? (single ? 0 : innerWidth) : width} toolbar={single ? backBar : undefined}>
    {#snippet sidebar()}
      {#if single}
        <!-- the conversation has the whole window; Back (in the top bar) returns to the list -->
      {:else if ready}
        <div class="side" class:solo={narrow}>
          <ConversationList bind:this={list} bind:search bind:query bind:jump onnew={() => (newOpen = true)} onsettings={() => (settingsOpen ? (settingsOpen = false) : openSettings())} />
          <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions (a focusable separator: arrow keys resize) -->
          {#if !narrow}<div class="resizer" role="separator" aria-orientation="vertical" aria-label="Resize the conversation list" tabindex="0" onpointerdown={startResize} onkeydown={resizeKey}></div>{/if}
        </div>
      {:else}
        <header class="plain gk-drag">
          <h1>Messages</h1>
          <span class="grow"></span>
          <IconButton icon={Settings} label="Settings" onclick={() => openSettings('appearance')} />
        </header>
      {/if}
    {/snippet}

    <div class="stage">
      {#if ready}
        <div class="thread">
          {#if phase === 'connecting'}
            <div class="banner"><Notice tone="info">Connecting to your phone…</Notice></div>
          {:else if ui.status.inactive}
            <div class="banner"><Notice tone="warning" action="Use here" onaction={() => api.useHere()}>Messages is open somewhere else.</Notice></div>
          {:else if ui.status.banner}
            <div class="banner"><Notice tone="warning">{ui.status.banner}</Notice></div>
          {/if}
          <Thread bind:this={thread} bind:jump onnew={() => (newOpen = true)} />
        </div>
      {:else if phase === 'login'}
        <PairingView />
      {:else}
        <div class="loading"><Spinner size={22} /></div>
      {/if}
      {#if settingsOpen}<SettingsView bind:pane={settingsPane} onshortcuts={() => (shortcutsOpen = true)} onclose={() => (settingsOpen = false)} />{/if}
    </div>
  </AppWindow>

  {#snippet backBar()}
    <IconButton icon={ChevronLeft} label={settingsOpen ? 'Close settings' : 'Back to conversations'} onclick={() => (settingsOpen ? (settingsOpen = false) : select(''))} />
  {/snippet}

  {#snippet failed(error, reset)}
    <div class="loading">
      <div class="crash">
        <p>Something went wrong showing your messages.</p>
        <button onclick={reset}>Try again</button>
      </div>
    </div>
  {/snippet}
</svelte:boundary>

<NewChat bind:open={newOpen} />
<ShortcutsSheet bind:open={shortcutsOpen} />
<Toaster />

<style>
  /* what is behind a dialog fades back so the dialog alone has the eye */
  :global(.gk-dialog::backdrop) { background: color-mix(in srgb, var(--bg) 62%, transparent); backdrop-filter: blur(3px); }
  .stage { position: absolute; inset: 0; display: flex; flex-direction: column; min-width: 0; }
  .thread { flex: 1; min-height: 0; display: flex; flex-direction: column; }
  .banner { flex: none; padding: var(--space-4) var(--space-5) 0; }
  .side { flex: 1; min-height: 0; display: flex; flex-direction: column; }
  /* A narrow window's list is the whole window: the card (and its frame around it) steps aside. */
  :global(.gk-window.framed:has(.side.solo) > .main) { display: none; }
  /* The sidebar's edge, between the list and the card: dragged (or arrow keys) to resize. */
  .resizer { position: absolute; right: -4px; top: 0; bottom: 0; width: 8px; cursor: col-resize; z-index: 5; outline: none; --wails-draggable: no-drag; }
  .resizer:hover, .resizer:focus-visible { background: linear-gradient(to right, transparent 3px, var(--accent) 3px, var(--accent) 5px, transparent 5px); }
  .plain { display: flex; align-items: center; padding: var(--space-2) var(--space-4) var(--space-3) var(--space-6); }
  .plain h1 { margin: 0; font-size: var(--text-2xl); font-weight: var(--weight-semibold); }
  .grow { flex: 1; }
  .loading { height: 100%; display: grid; place-items: center; color: var(--text-2); }
  .crash { text-align: center; color: var(--text-2); }
  .crash button { margin-top: var(--space-3); }
</style>
