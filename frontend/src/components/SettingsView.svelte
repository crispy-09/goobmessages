<!--
  Settings as a full view over the content (Cmd+,): its panes listed on the left, the chosen pane on the right.
  Escape closes it. In narrow windows the list shows icons only.
-->
<script>
  import { SidebarItem, IconButton, tooltip } from '@goobkit/ui'
  import X from '@lucide/svelte/icons/x'
  import UserRound from '@lucide/svelte/icons/user-round'
  import MessageSquare from '@lucide/svelte/icons/message-square'
  import Bell from '@lucide/svelte/icons/bell'
  import Palette from '@lucide/svelte/icons/palette'
  import Settings from '@lucide/svelte/icons/settings'
  import Keyboard from '@lucide/svelte/icons/keyboard'
  import Account from '../panes/Account.svelte'
  import Messages from '../panes/Messages.svelte'
  import Notifications from '../panes/Notifications.svelte'
  import Appearance from '../panes/Appearance.svelte'
  import General from '../panes/General.svelte'

  let { pane = $bindable('account'), onshortcuts = undefined, onclose = undefined } = $props()

  const panes = [
    { id: 'account', label: 'Account', icon: UserRound },
    { id: 'messages', label: 'Messages', icon: MessageSquare },
    { id: 'notifications', label: 'Notifications', icon: Bell },
    { id: 'appearance', label: 'Appearance', icon: Palette },
    { id: 'general', label: 'General', icon: Settings },
  ]
  let width = $state(1000)
  const compact = $derived(width <= 640)
</script>

<section class="settings" aria-label="Settings" bind:clientWidth={width}>
  <nav class="list gk-scroll" aria-label="Settings">
    {#each panes as p}
      <span class="item" use:tooltip={compact ? p.label : ''}>
        <SidebarItem icon={p.icon} label={p.label} selected={pane === p.id} onclick={() => (pane = p.id)} />
      </span>
    {/each}
    <span class="grow"></span>
    {#if onshortcuts}
      <span class="item" use:tooltip={compact ? 'Keyboard shortcuts' : ''}>
        <SidebarItem icon={Keyboard} label="Keyboard shortcuts" onclick={onshortcuts} />
      </span>
    {/if}
  </nav>
  <div class="pane">
    {#if onclose}<div class="close"><IconButton icon={X} label="Close settings" onclick={onclose} /></div>{/if}
    {#key pane}
      {#if pane === 'account'}<Account />
      {:else if pane === 'messages'}<Messages />
      {:else if pane === 'notifications'}<Notifications />
      {:else if pane === 'appearance'}<Appearance />
      {:else}<General {onshortcuts} />{/if}
    {/key}
  </div>
</section>

<style>
  .settings { position: absolute; inset: 0; z-index: 10; display: flex; background: var(--surface); container: settings / inline-size; }
  .list { width: 200px; flex: none; display: flex; flex-direction: column; gap: 1px; padding: var(--space-7) var(--space-4) var(--space-6); border-right: 0.5px solid var(--separator); background: var(--surface); }
  :global(html[data-titlebar='inset']) .list { padding-top: 52px; }
  .item { display: block; flex: none; }
  .grow { flex: 1; min-height: var(--space-6); }
  .pane { flex: 1; min-width: 0; min-height: 0; position: relative; }
  .close { position: absolute; top: var(--space-5); right: var(--space-6); z-index: 2; }
  :global(html[data-titlebar='inset']) .close { top: var(--space-4); }
  @container settings (max-width: 640px) {
    .list { width: 56px; padding-left: var(--space-3); padding-right: var(--space-3); }
    .list :global(.gk-sidebar-item) { justify-content: center; padding: 0; }
    .list :global(.gk-sidebar-item .label) { position: absolute; width: 1px; height: 1px; overflow: hidden; clip: rect(0 0 0 0); white-space: nowrap; }
  }
</style>
