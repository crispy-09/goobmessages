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
  <SettingsGroup title={mac ? 'Menu bar' : 'Tray'} footer={mac ? 'The icon opens a small panel with your recent conversations.' : 'Click the icon to show the window.'}>
    <SettingsRow title={mac ? 'Show in the menu bar' : 'Show in the tray'}>
      <Switch checked={settings.tray} onchange={(on) => setSetting('tray', on)} />
    </SettingsRow>
  </SettingsGroup>

  <SettingsGroup title="Window" footer="With this on, closing the window leaves the app running, so notifications keep coming. Quit from the menu bar icon, the app menu or with the quit shortcut.">
    <SettingsRow title="Keep running when the window is closed">
      <Switch checked={ui.prefs.keepRunning} onchange={(on) => savePrefs({ ...ui.prefs, keepRunning: on })} />
    </SettingsRow>
  </SettingsGroup>

  <SettingsGroup title="Startup">
    <SettingsRow title="Open at login"><Switch bind:checked={atLogin} onchange={setAtLogin} /></SettingsRow>
  </SettingsGroup>

  {#if onshortcuts}
    <SettingsGroup title="Keyboard">
      <SettingsRow title="Keyboard shortcuts"><Button size="sm" icon={Keyboard} onclick={onshortcuts}>Show</Button></SettingsRow>
    </SettingsGroup>
  {/if}
</SettingsPane>
