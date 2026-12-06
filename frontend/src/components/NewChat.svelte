<!--
  A new message: type a name or a number, pick from the phone's contacts (a virtual list), add several people for a
  group, and press Enter to start. Typed numbers become recipients on comma or Enter.
-->
<script>
  import { tick } from 'svelte'
  import { Dialog, Button, ListRow, Notice } from '@goobkit/ui'
  import X from '@lucide/svelte/icons/x'
  import Avatar from './Avatar.svelte'
  import VirtualList from './VirtualList.svelte'
  import Spinner from './Spinner.svelte'
  import { api } from '../lib/api.js'
  import { select } from '../lib/state.svelte.js'
  import { errorText } from '../lib/util.js'

  let { open = $bindable(false) } = $props()

  let query = $state('')
  let recipients = $state([]) // { name, number, raw }
  let contacts = $state([])
  let loaded = $state(false)
  let contactsError = $state('')
  let busy = $state(false)
  let error = $state('')
  let input = $state()
  let chosen = $state(0)
  let list = $state()

  $effect(() => {
    if (!open) return
    query = ''
    recipients = []
    error = ''
    chosen = 0
    tick().then(() => input?.focus())
    if (!loaded) {
      api.contacts()
        .then((c) => { contacts = c ?? []; loaded = true })
        .catch((e) => { contactsError = errorText(e, "Couldn't load your contacts."); loaded = true })
    }
  })

  const digits = (s) => s.replace(/\D/g, '')
  const matches = $derived.by(() => {
    const q = query.trim().toLowerCase()
    if (!q) return contacts
    const qd = digits(q)
    return contacts.filter((c) => c.name.toLowerCase().includes(q) || (qd.length >= 3 && digits(c.raw).includes(qd)))
  })
  $effect(() => { query; chosen = 0 })

  function add(c) {
    if (!recipients.some((r) => r.raw === c.raw)) recipients.push(c)
    query = ''
    input?.focus()
  }
  function addTyped() {
    for (const p of query.split(/[,;\n]/).map((s) => s.trim()).filter(Boolean)) if (digits(p).length >= 3) add({ name: '', number: p, raw: p })
    query = ''
  }
  function onKey(e) {
    if (e.isComposing) return
    if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      e.preventDefault()
      chosen = Math.min(matches.length - 1, Math.max(0, chosen + (e.key === 'ArrowDown' ? 1 : -1)))
      list?.scrollToIndex(chosen)
    } else if (e.key === 'Enter') {
      e.preventDefault()
      if (query.trim()) {
        if (matches.length && !/^[+\d\s().-]+$/.test(query)) add(matches[chosen] ?? matches[0])
        else addTyped()
      } else if (recipients.length) start()
    } else if (e.key === ',' || e.key === ';') {
      e.preventDefault()
      addTyped()
    } else if (e.key === 'Backspace' && !query && recipients.length) {
      recipients.pop()
    }
  }

  async function start() {
    if (query.trim()) addTyped()
    if (!recipients.length || busy) return
    busy = true
    error = ''
    try {
      const id = await api.startConversation(recipients.map((r) => r.raw))
      open = false
      select(id)
    } catch (err) {
      error = errorText(err, "Couldn't start the conversation.")
    } finally {
      busy = false
    }
  }
</script>

<Dialog bind:open title="New message" width={460}>
  <div class="to">
    <span class="label">To:</span>
    <div class="chips">
      {#each recipients as r, i (r.raw)}
        <span class="chip">{r.name || r.number}<button aria-label={`Remove ${r.name || r.number}`} onclick={() => recipients.splice(i, 1)}><X size={12} strokeWidth={2.4} aria-hidden="true" /></button></span>
      {/each}
      <input bind:this={input} bind:value={query} onkeydown={onKey} placeholder={recipients.length ? '' : 'Name or number'} aria-label="Name or number" spellcheck="false" />
    </div>
  </div>
  {#if error}<Notice tone="error">{error}</Notice>{/if}
  <div class="contacts gk-scroll" role="listbox" aria-label="Contacts">
    {#if !loaded}
      <p class="quiet"><Spinner /> Loading contacts…</p>
    {:else if contactsError}
      <p class="quiet">{contactsError} You can still type a number.</p>
    {:else if !matches.length}
      <p class="quiet">{query.trim() ? 'No contact matches. Press Enter to use the number you typed.' : 'No contacts.'}</p>
    {:else}
      <VirtualList bind:this={list} items={matches} rowHeight={48} overscan={6} key={(c) => c.raw}>
        {#snippet row(c, i)}
          <div class="slot"><ListRow title={c.name} subtitle={c.number} selected={i === chosen} onclick={() => add(c)}>
            {#snippet leading()}<Avatar name={c.name} size={30} />{/snippet}
          </ListRow></div>
        {/snippet}
      </VirtualList>
    {/if}
  </div>
  {#snippet actions()}
    <Button onclick={() => (open = false)}>Cancel</Button>
    <Button variant="primary" disabled={busy || (!recipients.length && digits(query).length < 3)} onclick={start}>{busy ? 'Starting…' : 'Start'}</Button>
  {/snippet}
</Dialog>

<style>
  .to { display: flex; align-items: flex-start; gap: var(--space-4); padding: var(--space-3) var(--space-4); border: 1px solid var(--field-border); border-radius: var(--radius-md); background: var(--field); margin-bottom: var(--space-4); }
  .to:focus-within { border-color: var(--accent-text); }
  .label { color: var(--text-2); padding-top: 3px; }
  .chips { flex: 1; display: flex; flex-wrap: wrap; gap: var(--space-2); min-width: 0; align-items: center; }
  .chip { display: inline-flex; align-items: center; gap: var(--space-2); background: var(--fill); border-radius: var(--radius-full); padding: 1px var(--space-3) 1px var(--space-4); font-size: var(--text-md); }
  .chip button { border: none; background: none; color: var(--text-2); display: grid; place-items: center; padding: 2px; border-radius: var(--radius-full); cursor: pointer; }
  .chip button:hover { background: var(--pressed); }
  input:focus, input:focus-visible { outline: none; box-shadow: none; }
  input { flex: 1; min-width: 120px; border: none; outline: none; background: none; color: var(--text); font: inherit; padding: 3px 0; }
  input::placeholder { color: var(--placeholder); }
  .contacts { height: 280px; overflow-y: auto; margin: 0 calc(-1 * var(--space-3)); padding: 0 var(--space-3); }
  .slot { height: 48px; box-sizing: border-box; padding: 1px 0; }
  .slot :global(.gk-list-row) { height: 100%; }
  .quiet { color: var(--text-2); display: flex; align-items: center; gap: var(--space-4); margin: var(--space-6) var(--space-3); }
</style>
