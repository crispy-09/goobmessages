<script>
  import { SettingsPane, SettingsGroup, SettingsRow, Switch } from '@goobkit/ui'
  import { System } from '@wailsio/runtime'
  import { ui, savePrefs } from '../lib/state.svelte.js'
  import { settings, setSetting } from '../lib/settings.svelte.js'

  const mac = System.IsMac()
  const set = (key, value) => savePrefs({ ...ui.prefs, [key]: value })
  const muted = $derived(Object.values(ui.prefs.hiddenAlerts ?? {}).filter(Boolean).length)
</script>

<SettingsPane title="Notifications">
  <SettingsGroup
    title="New messages"
    footer={`One notification per conversation, replaced by newer ones. ${mac ? 'The system asks for permission the first time; change it in System Settings > Notifications.' : ''}${muted ? ` Alerts are hidden for ${muted} conversation${muted === 1 ? '' : 's'}: right-click one in the list to show them again.` : ''}`}
  >
    <SettingsRow title="Show notifications"><Switch checked={ui.prefs.notifications} onchange={(on) => set('notifications', on)} /></SettingsRow>
    <SettingsRow title="Summary after waking" description="One notification for what arrived while the computer slept or was offline."><Switch checked={settings.sleepSummary} disabled={!ui.prefs.notifications} onchange={(on) => setSetting('sleepSummary', on)} /></SettingsRow>
    <SettingsRow title="Show the message text" description="Off: only who wrote."><Switch checked={ui.prefs.previews} disabled={!ui.prefs.notifications} onchange={(on) => set('previews', on)} /></SettingsRow>
  </SettingsGroup>
  <SettingsGroup title="Unread count" footer="The number of conversations with something unread.">
    <SettingsRow title={mac ? 'Badge on the Dock icon' : 'Badge on the taskbar icon'}><Switch checked={settings.dockBadge} onchange={(on) => setSetting('dockBadge', on)} /></SettingsRow>
    {#if mac}
      <SettingsRow title="Number beside the menu bar icon"><Switch checked={settings.trayCount} disabled={!settings.tray} onchange={(on) => setSetting('trayCount', on)} /></SettingsRow>
    {/if}
  </SettingsGroup>
</SettingsPane>
