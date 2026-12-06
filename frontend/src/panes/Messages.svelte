<script>
  import { SettingsPane, SettingsGroup, SettingsRow, Switch, Picker, Segmented } from '@goobkit/ui'
  import { ui, savePrefs } from '../lib/state.svelte.js'
  import { settings, setSetting } from '../lib/settings.svelte.js'
  import { formatShortcut } from '@goobkit/ui'

  const set = (key, value) => savePrefs({ ...ui.prefs, [key]: value })
</script>

<SettingsPane title="Messages">
  <SettingsGroup title="Writing">
    <SettingsRow title="Send with">
      <Segmented
        label="Send with"
        value={ui.prefs.enterToSend ? 'enter' : 'mod'}
        onchange={(v) => set('enterToSend', v === 'enter')}
        options={[{ value: 'enter', label: 'Enter' }, { value: 'mod', label: formatShortcut('Mod+Enter').replace('ENTER', '↵') }]}
      />
    </SettingsRow>
    <SettingsRow title="Check spelling while typing">
      <Switch checked={settings.spellcheck} onchange={(on) => setSetting('spellcheck', on)} />
    </SettingsRow>
  </SettingsGroup>

  <SettingsGroup title="Conversation" footer="Delivery state is Sending, Sent, Delivered or Read under your newest message. A message that failed always says so.">
    <SettingsRow title="Names above group messages"><Switch checked={settings.showSenderNames} onchange={(on) => setSetting('showSenderNames', on)} /></SettingsRow>
    <SettingsRow title="Pictures beside group messages"><Switch checked={settings.showGroupPhotos} onchange={(on) => setSetting('showGroupPhotos', on)} /></SettingsRow>
    <SettingsRow title="Delivery state"><Switch checked={settings.showReceipts} onchange={(on) => setSetting('showReceipts', on)} /></SettingsRow>
    <SettingsRow title="Large emoji"><Switch checked={settings.bigEmoji} onchange={(on) => setSetting('bigEmoji', on)} /></SettingsRow>
  </SettingsGroup>

  <SettingsGroup title="Tools" footer="Send Later waits on this computer: the message goes only while GoobMessages is open and connected, and one that came due while it wasn't asks before it is sent. HEIC pictures are converted on macOS.">
    <SettingsRow title="Send Later" description="Hold or right-click the Send button."><Switch checked={settings.sendLater} onchange={(on) => setSetting('sendLater', on)} /></SettingsRow>
    <SettingsRow title="Jump to date"><Switch checked={settings.jumpToDate} onchange={(on) => setSetting('jumpToDate', on)} /></SettingsRow>
    <SettingsRow title="Photos and files"><Switch checked={settings.mediaGallery} onchange={(on) => setSetting('mediaGallery', on)} /></SettingsRow>
    <SettingsRow title="Message info"><Switch checked={settings.messageInfo} onchange={(on) => setSetting('messageInfo', on)} /></SettingsRow>
    <SettingsRow title="Block and report spam"><Switch checked={settings.blocking} onchange={(on) => setSetting('blocking', on)} /></SettingsRow>
    <SettingsRow title="Send HEIC pictures as JPEG"><Switch checked={settings.convertHeic} onchange={(on) => setSetting('convertHeic', on)} /></SettingsRow>
  </SettingsGroup>

  <SettingsGroup title="Conversation list">
    <SettingsRow title="Compact rows" description="One line of the last message instead of two."><Switch checked={settings.compactList} onchange={(on) => setSetting('compactList', on)} /></SettingsRow>
  </SettingsGroup>

  <SettingsGroup title="Link previews" footer="Loading a preview contacts the linked site, which lets it see your IP address. Links you send always preview unless this is off.">
    <SettingsRow title="Show previews for links from">
      <Picker
        value={ui.prefs.linkPreviews ?? 'contacts'}
        onchange={(v) => set('linkPreviews', v)}
        options={[{ value: 'everyone', label: 'Everyone' }, { value: 'contacts', label: 'Saved contacts' }, { value: 'off', label: 'Nobody' }]}
      />
    </SettingsRow>
  </SettingsGroup>
</SettingsPane>
