<!--
  Connecting to your phone, in three steps: sign in with the Google account Google Messages uses (Google's own page
  opens in a separate window, and your password goes only to Google), confirm on the phone by tapping the emoji shown
  here, and wait while the conversations load. Shown whenever there is no pairing.
-->
<script>
  import { onMount, onDestroy } from 'svelte'
  import { Button, Notice } from '@goobkit/ui'
  import MessagesSquare from '@lucide/svelte/icons/messages-square'
  import Check from '@lucide/svelte/icons/check'
  import Spinner from './Spinner.svelte'
  import { api, on } from '../lib/api.js'
  import { ui } from '../lib/state.svelte.js'
  import { errorText } from '../lib/util.js'

  // step: idle | browser | starting | emoji | connecting | error
  let step = $state({ step: 'idle' })
  let off

  onMount(() => { off = on('signin', (s) => (step = s ?? { step: 'idle' })) })
  onDestroy(() => {
    off?.()
    if (step.step !== 'connecting') api.cancelPairing().catch(() => {})
  })

  function start() {
    step = { step: 'browser' }
    api.startPairing().catch((e) => (step = { step: 'error', error: errorText(e) }))
  }
  function cancel() {
    api.cancelPairing().catch(() => {})
    step = { step: 'idle' }
  }

  const order = ['browser', 'emoji', 'connecting']
  const at = $derived(step.step === 'starting' ? 1 : Math.max(0, order.indexOf(step.step)))
  const active = $derived(step.step !== 'idle' && step.step !== 'error')
  const steps = ['Sign in with Google', 'Confirm on your phone', 'Load your conversations']
</script>

<div class="wrap gk-drag">
  <div class="card">
    <MessagesSquare size={44} strokeWidth={1.25} aria-hidden="true" />
    <h1>Connect to your phone</h1>
    <p class="lead">GoobMessages shows the messages of Google Messages on your Android phone. It needs a one-time pairing.</p>

    {#if active}
      <ol class="steps" aria-label="Progress">
        {#each steps as s, i}
          <li class:done={i < at} class:now={i === at}>
            <span class="mark">{#if i < at}<Check size={13} strokeWidth={2.6} aria-hidden="true" />{:else}{i + 1}{/if}</span>
            <span>{s}</span>
          </li>
        {/each}
      </ol>
    {/if}

    {#if step.step === 'idle' || step.step === 'error'}
      {#if step.step === 'error'}<div class="notice"><Notice tone="error">{step.error}</Notice></div>
      {:else if ui.status.error}<div class="notice"><Notice tone="error">{ui.status.error}</Notice></div>{/if}
      <Button variant="primary" size="lg" onclick={start}>{step.step === 'error' ? 'Try again' : 'Sign in with Google'}</Button>
      <p class="hint">Google's sign-in page opens in a separate window. Then Google Messages on your phone asks you to confirm.</p>
    {:else if step.step === 'browser'}
      <p class="doing"><Spinner /> Finish signing in in the Google window.</p>
      <Button onclick={cancel}>Cancel</Button>
    {:else if step.step === 'starting'}
      <p class="doing"><Spinner /> Contacting your phone…</p>
      <Button onclick={cancel}>Cancel</Button>
    {:else if step.step === 'emoji'}
      <p class="lead">On your phone, Google Messages asks you to confirm. <b>Tap this emoji:</b></p>
      <div class="emoji" role="img" aria-label={`Tap this emoji on your phone: ${step.emoji}`}>
        {#if step.emojiUrl}<img src={step.emojiUrl} alt="" draggable="false" />{:else}{step.emoji}{/if}
      </div>
      <p class="hint">Keep your phone unlocked and online.</p>
      <Button onclick={cancel}>Cancel</Button>
    {:else}
      <p class="doing"><Spinner /> Paired. Loading your conversations…</p>
    {/if}
  </div>
</div>

<style>
  .wrap { height: 100%; display: grid; place-items: center; padding: var(--space-7); overflow: auto; }
  .card { max-width: 420px; display: flex; flex-direction: column; align-items: center; text-align: center; gap: var(--space-4); color: var(--text-2); --wails-draggable: no-drag; }
  h1 { margin: var(--space-3) 0 0; font-size: var(--text-2xl); font-weight: var(--weight-semibold); color: var(--text); }
  .lead { margin: 0; line-height: var(--leading); }
  .lead b { color: var(--text); }
  .hint { margin: var(--space-3) 0 0; font-size: var(--text-sm); color: var(--text-2); line-height: var(--leading); }
  .notice { width: 100%; text-align: left; }
  .doing { display: flex; align-items: center; gap: var(--space-4); margin: var(--space-3) 0; color: var(--text); }
  .steps { list-style: none; margin: var(--space-3) 0; padding: 0; display: flex; flex-direction: column; gap: var(--space-3); align-items: flex-start; }
  .steps li { display: flex; align-items: center; gap: var(--space-4); color: var(--text-2); }
  .steps .now { color: var(--text); font-weight: var(--weight-medium); }
  .mark { width: 20px; height: 20px; border-radius: var(--radius-full); display: grid; place-items: center; font-size: var(--text-xs); border: 1px solid var(--separator); flex: none; }
  .now .mark { border-color: var(--accent); color: var(--accent-text); }
  .done .mark { background: var(--accent); border-color: var(--accent); color: var(--on-accent); }
  .emoji { width: 140px; height: 140px; border-radius: var(--radius-xl); background: var(--card-group, var(--surface)); display: grid; place-items: center; font-size: 84px; line-height: 1; border: 0.5px solid var(--separator); }
  .emoji img { width: 92px; height: 92px; }
</style>
