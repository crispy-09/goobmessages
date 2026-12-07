<script>
  import { SettingsPane, SettingsGroup, SettingsRow, Switch, Button, toast } from '@goobkit/ui'
  import { System } from '@wailsio/runtime'
  import Keyboard from '@lucide/svelte/icons/keyboard'
  import { ui, savePrefs } from '../lib/state.svelte.js'
  import { settings, setSetting, launchAtLogin } from '../lib/settings.svelte.js'

  let { onshortcuts = undefined } = $props()
  const mac = System.IsMac()
  let atLogin = $state(false)
  launchAtLogin.get().then((v) => (atLogin = v)).catch(() => {})

  // The GoobLink command must be a file named GoobLink (settings.go refuses anything else).
  async function setLinkPath(input) {
    const prev = settings.gooblinkPath
    try {
      await setSetting('gooblinkPath', input.value.trim())
    } catch (e) {
      settings.gooblinkPath = prev
      input.value = prev
      toast(String(e?.message ?? e), { tone: 'error' })
    }
  }

  async function setAtLogin(on) {
    try {
      await launchAtLogin.set(on)
    } catch {
      atLogin = !on
      toast("Couldn't change this setting", { tone: 'error' })
    }
  }
</script>

<SettingsPane title="General">
  <SettingsGroup title={mac ? 'Menu bar' : 'Tray'} footer={mac ? 'The icon opens a small panel with your recent conversations. A chat you click there opens in the panel, with a button to open it in the window.' : 'Click the icon to show the window.'}>
    <SettingsRow title={mac ? 'Show in the menu bar' : 'Show in the tray'}>
      <Switch checked={settings.tray} onchange={(on) => setSetting('tray', on)} />
    </SettingsRow>
    {#if mac}<SettingsRow title="Show in the Dock" description="Off: GoobMessages lives in the menu bar, and is in the Dock only while its window is open. The unread badge on the Dock icon then shows only while the window is open."><Switch checked={settings.dock} disabled={!settings.tray} onchange={(on) => setSetting('dock', on)} /></SettingsRow>{/if}
    {#if mac}<SettingsRow title="Open chats in the panel"><Switch checked={settings.panelChat} disabled={!settings.tray} onchange={(on) => setSetting('panelChat', on)} /></SettingsRow>{/if}
    {#if mac}<SettingsRow title="Quick reply in the panel"><Switch checked={settings.panelReply} disabled={!settings.tray} onchange={(on) => setSetting('panelReply', on)} /></SettingsRow>{/if}
  </SettingsGroup>

  <SettingsGroup title="Window" footer="With this on, closing the window leaves the app running, so notifications keep coming. Quit from the menu bar icon, the app menu or with the quit shortcut.">
    <SettingsRow title="Keep running when the window is closed">
      <Switch checked={ui.prefs.keepRunning} onchange={(on) => savePrefs({ ...ui.prefs, keepRunning: on })} />
    </SettingsRow>
  </SettingsGroup>

  <SettingsGroup title="Startup">
    <SettingsRow title="Open at login"><Switch bind:checked={atLogin} onchange={setAtLogin} /></SettingsRow>
  </SettingsGroup>

  <SettingsGroup title="GoobLink" footer="With the GoobLink app running and linked to your phone: a call button in one-to-one chats, and the phone's camera in the attach menu. GoobLink must offer the --dial and --photo commands (see docs/feedback.md).">
    <SettingsRow title="Use GoobLink"><Switch checked={settings.gooblink} onchange={(on) => setSetting('gooblink', on)} /></SettingsRow>
    {#if settings.gooblink}
      <SettingsRow title="GoobLink command" description="Leave empty to find GoobLink on the PATH.">
        <input class="path" value={settings.gooblinkPath} placeholder="GoobLink" aria-label="GoobLink command" onchange={(e) => setLinkPath(e.currentTarget)} />
      </SettingsRow>
    {/if}
  </SettingsGroup>

  {#if onshortcuts}
    <SettingsGroup title="Keyboard">
      <SettingsRow title="Keyboard shortcuts"><Button size="sm" icon={Keyboard} onclick={onshortcuts}>Show</Button></SettingsRow>
    </SettingsGroup>
  {/if}
</SettingsPane>

<style>
  .path { font: inherit; font-size: var(--text-md); color: var(--text); background: var(--field); border: 1px solid var(--field-border); border-radius: var(--radius-md); padding: var(--space-2) var(--space-4); width: 220px; outline: none; }
  .path:focus { border-color: var(--accent-text); box-shadow: none; }
</style>
