<script lang="ts">
  import { onMount } from 'svelte'
  import { CurrentProject, GetSettings } from '../wailsjs/go/main/App'
  import { applyLanguage, normalizeLanguage } from './lib/i18n.svelte'
  import { ui, wireEvents } from './lib/store.svelte'
  import StartScreen from './screens/StartScreen.svelte'
  import BoardScreen from './screens/BoardScreen.svelte'
  import Dialogs from './lib/Dialogs.svelte'
  import ImportDialog from './lib/ImportDialog.svelte'
  import NormalizeDialog from './lib/NormalizeDialog.svelte'
  import TrimDialog from './lib/TrimDialog.svelte'
  import ExportDialog from './lib/ExportDialog.svelte'
  import RecordSide from './lib/RecordSide.svelte'
  import BottomBar from './lib/BottomBar.svelte'
  import { applyTheme, normalizeTheme } from './lib/theme.svelte'
  import { applyFontScale, normalizeFontScale } from './lib/fontscale.svelte'

  onMount(async () => {
    wireEvents()
    GetSettings()
      .then((s) => {
        applyLanguage(normalizeLanguage(s.language))
        applyTheme(normalizeTheme(s.theme))
        applyFontScale(normalizeFontScale(s.fontScale))
        ui.unassignedCollapsed = !!s.unassignedCollapsed
      })
      .catch(() => {})
    // Never auto-open: a project is only active if one was opened this session.
    const p = await CurrentProject()
    ui.project = p.open ? p : null
  })
</script>

{#if ui.project}
  <BoardScreen />
{:else}
  <StartScreen />
{/if}

<BottomBar />
<ImportDialog />
<NormalizeDialog />
<TrimDialog />
<ExportDialog />
<RecordSide />
<Dialogs />
