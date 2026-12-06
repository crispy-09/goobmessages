<!-- Picks the time for Send Later; with `showText` it also edits the message (for a scheduled message already waiting). -->
<script>
  import { Dialog, Button } from '@goobkit/ui'
  import { toField, fromField } from '../lib/when.js'

  let { open = $bindable(false), title = 'Send later', text = '', at = 0, showText = false, confirm = 'Schedule', onsubmit } = $props()

  let body = $state('')
  let when = $state('')
  let error = $state('')
  $effect(() => {
    if (open) { body = text; when = toField(at || Date.now() + 3600_000); error = '' }
  })
  function submit() {
    const ms = fromField(when)
    if (Number.isNaN(ms) || ms <= Date.now()) { error = 'Pick a time in the future.'; return }
    if (showText && !body.trim()) { error = 'The message is empty.'; return }
    open = false
    onsubmit(showText ? body : text, ms)
  }
</script>

<Dialog bind:open {title} width={400}>
  <div class="form">
    {#if showText}<label>Message<textarea rows="3" bind:value={body}></textarea></label>{/if}
    <label>Send at<input type="datetime-local" bind:value={when} onkeydown={(e) => e.key === 'Enter' && !showText && submit()} /></label>
    <p class="note">It is sent from this computer, only while GoobMessages is open and connected.</p>
    {#if error}<p class="err" role="alert">{error}</p>{/if}
  </div>
  {#snippet actions()}<Button onclick={() => (open = false)}>Cancel</Button><Button variant="primary" onclick={submit}>{confirm}</Button>{/snippet}
</Dialog>

<style>
  .form { display: flex; flex-direction: column; gap: var(--space-5); }
  label { display: flex; flex-direction: column; gap: var(--space-2); font-size: var(--text-sm); color: var(--text-2); }
  input, textarea {
    font: inherit; font-size: var(--text-base); color: var(--text); background: var(--field); border: 1px solid var(--field-border);
    border-radius: var(--radius-md); padding: var(--space-3) var(--space-4); resize: vertical; outline: none;
  }
  input:focus, textarea:focus { border-color: var(--accent-text); box-shadow: none; }
  .note { margin: 0; font-size: var(--text-sm); color: var(--text-2); }
  .err { margin: 0; font-size: var(--text-sm); color: var(--danger-text); }
</style>
