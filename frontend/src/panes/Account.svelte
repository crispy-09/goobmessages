<script>
  import { SettingsPane, SettingsGroup, SettingsRow, Button, Dialog, Notice, toast } from '@goobkit/ui'
  import { api } from '../lib/api.js'
  import { ui } from '../lib/state.svelte.js'
  import { errorText } from '../lib/util.js'

  let confirm = $state(false)
  let version = $state('')
  api.version().then((v) => (version = v ?? '')).catch(() => {})

  const phase = $derived(
    ui.status.phase === 'ready' ? (ui.status.banner ? 'Paired, not connected' : 'Connected to your phone')
      : ui.status.phase === 'connecting' ? 'Connecting…' : 'Not paired',
  )

  async function unpair() {
    confirm = false
    try {
      await api.logout()
      toast('Unpaired')
    } catch (e) {
      toast(errorText(e), { tone: 'error' })
    }
  }
</script>

<SettingsPane title="Account">
  {#if ui.status.banner}<Notice tone="warning">{ui.status.banner}</Notice>{/if}
  <SettingsGroup title="Phone" footer="Unpairing removes this computer from Google Messages on your phone and deletes the saved session and the cached messages from this Mac. You pair again with Google to use it later.">
    <SettingsRow title="Status"><span class="value">{phase}</span></SettingsRow>
    <SettingsRow title="Unpair this computer" description="Signs out of the phone connection.">
      <Button variant="danger" size="sm" disabled={ui.status.phase === 'login'} onclick={() => (confirm = true)}>Unpair…</Button>
    </SettingsRow>
  </SettingsGroup>
  <SettingsGroup title="About">
    <SettingsRow title="Version"><span class="value">{version === 'dev' ? 'Development build' : version}</span></SettingsRow>
  </SettingsGroup>
</SettingsPane>

<Dialog bind:open={confirm} title="Unpair this computer?">
  <p class="text">You will need to sign in with Google and confirm on your phone again.</p>
  {#snippet actions()}<Button onclick={() => (confirm = false)}>Cancel</Button><Button variant="danger" onclick={unpair}>Unpair</Button>{/snippet}
</Dialog>

<style>
  .value { color: var(--text-2); font-size: var(--text-md); }
  .text { margin: 0; color: var(--text-2); line-height: var(--leading); }
</style>
