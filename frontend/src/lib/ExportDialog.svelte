<script lang="ts">
  import { t } from './i18n.svelte'
  import { ExportText, GetSettings, JCardHTML, OpenFile, SaveExportText, SaveJCard } from '../../wailsjs/go/main/App'
  import { ClipboardSetText } from '../../wailsjs/runtime/runtime'
  import { jcard, tracklist } from '../../wailsjs/go/models'
  import { errText, ui } from './store.svelte'

  let opts = $state({ includeArtist: false, numbering: 'continuous', header: true, labels: true, trackDurations: true, trackNumbers: true })
  let loaded = $state(false)
  let text = $state('')
  let mode = $state<'text' | 'jcard'>('text')
  let tapeType = $state(true)
  let html = $state('')
  let status = $state('')
  let error = $state('')
  let busy = $state(false)
  let seq = 0

  // Load the remembered options each time the dialog opens.
  $effect(() => {
    if (!ui.exportOpen) {
      loaded = false
      return
    }
    status = ''
    error = ''
    mode = 'text'
    GetSettings()
      .then((s) => {
        tapeType = s.jcardTapeType ?? false
        if (s.export) opts = { includeArtist: s.export.includeArtist, numbering: s.export.numbering || 'continuous', header: s.export.header, labels: s.export.labels, trackDurations: s.export.trackDurations ?? true, trackNumbers: s.export.trackNumbers ?? true }
      })
      .catch(() => {})
      .finally(() => (loaded = true))
  })

  // The preview follows the options and the project.
  $effect(() => {
    if (!ui.exportOpen || !loaded || !ui.project) return
    const o = tracklist.Options.createFrom({ ...opts })
    const n = ++seq
    const jc = mode === 'jcard' ? jcard.Options.createFrom({ tracklist: o, tapeType }) : null
    ExportText(o)
      .then(async (s) => {
        const h = jc ? await JCardHTML(jc) : ''
        if (n === seq) {
          text = s
          html = h
        }
      })
      .catch((e) => (error = errText(e)))
  })

  async function copy() {
    error = ''
    status = ''
    try {
      if (!(await ClipboardSetText(text))) throw new Error(t('export.copyFailed'))
      status = t('export.copied')
    } catch (e) {
      error = errText(e) || t('export.copyFailed')
    }
  }

  async function save() {
    busy = true
    error = ''
    status = ''
    try {
      const path = await SaveExportText(tracklist.Options.createFrom({ ...opts }))
      if (path) status = t('export.saved', { path })
    } catch (e) {
      error = errText(e)
    }
    busy = false
  }

  async function saveJCard() {
    busy = true
    error = ''
    status = ''
    try {
      const path = await SaveJCard(jcard.Options.createFrom({ tracklist: tracklist.Options.createFrom({ ...opts }), tapeType }))
      if (path) {
        status = t('export.saved', { path })
        await OpenFile(path)
      }
    } catch (e) {
      error = errText(e)
    }
    busy = false
  }

  function onKey(e: KeyboardEvent) {
    if (ui.exportOpen && !busy && !ui.ask && e.key === 'Escape') ui.exportOpen = false
  }
</script>

<svelte:window onkeydown={onKey} />

{#if ui.exportOpen && ui.project}
  <div class="backdrop" role="presentation">
    <div class="island dialog" role="dialog" aria-modal="true" aria-labelledby="export-title">
      <h2 id="export-title">{t('export.title')}</h2>
      <p class="muted">{mode === 'jcard' ? t('export.jcardNote') : t('export.note')}</p>
      <div class="row modes" role="radiogroup" aria-label={t('export.mode')}>
        <label class="check"><input type="radio" bind:group={mode} value="text" /> {t('export.modeText')}</label>
        <label class="check"><input type="radio" bind:group={mode} value="jcard" /> {t('export.modeJCard')}</label>
      </div>
      <div class="body">
        <fieldset class="opts">
          <label class="check"><input type="checkbox" bind:checked={opts.labels} /> {t('export.labels')}</label>
          {#if opts.labels && !ui.project.cassettes.some((c) => c.label.trim())}<p class="muted small hint">{t('export.labelsHint')}</p>{/if}
          <label class="check"><input type="checkbox" bind:checked={opts.header} /> {t('export.header')}</label>
          <label for="export-numbering">{t('export.numbering')}</label>
          <select id="export-numbering" bind:value={opts.numbering} disabled={!opts.trackNumbers}>
            <option value="continuous">{t('export.continuous')}</option>
            <option value="perSide">{t('export.perSide')}</option>
          </select>
          <label class="check"><input type="checkbox" bind:checked={opts.trackNumbers} /> {t('export.numbers')}</label>
          <label class="check"><input type="checkbox" bind:checked={opts.trackDurations} /> {t('export.durations')}</label>
          <label class="check"><input type="checkbox" bind:checked={opts.includeArtist} /> {t('export.artist')}</label>
          {#if mode === 'jcard'}
            <label class="check"><input type="checkbox" bind:checked={tapeType} /> {t('export.tapeType')}</label>
          {/if}
        </fieldset>
        <div class="preview-wrap">
          <label for="export-preview">{t('export.preview')}</label>
          {#if !text}
            <p id="export-preview" class="muted preview empty">{t('export.empty')}</p>
          {:else if mode === 'jcard'}
            <iframe id="export-preview" class="preview card" sandbox="" srcdoc={html} title={t('export.preview')}></iframe>
          {:else}
            <textarea id="export-preview" class="preview" readonly value={text}></textarea>
          {/if}
        </div>
      </div>
      {#if error}<p class="error small" role="alert">{error}</p>{/if}
      {#if status}<p class="muted small" role="status">{status}</p>{/if}
      <div class="row actions">
        {#if mode === 'jcard'}
          <button onclick={saveJCard} disabled={busy || !text}>{t('export.saveOpen')}</button>
        {:else}
          <button onclick={copy} disabled={busy || !text}>{t('export.copy')}</button>
          <button onclick={save} disabled={busy || !text}>{t('export.save')}</button>
        {/if}
        <button class="primary" onclick={() => (ui.exportOpen = false)} disabled={busy}>{t('close')}</button>
      </div>
    </div>
  </div>
{/if}

<style>
  .backdrop {
    position: fixed;
    inset: 0;
    background: var(--backdrop);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 10;
  }
  .dialog {
    width: min(860px, 94vw);
    height: min(640px, 90vh);
    padding: 20px 24px;
    display: flex;
    flex-direction: column;
    gap: 8px;
    border: 1px solid var(--control-border);
  }
  .body {
    flex: 1;
    min-height: 0;
    display: flex;
    gap: 16px;
  }
  .opts {
    border: none;
    margin: 0;
    padding: 0;
    width: 240px;
    flex-shrink: 0;
    display: flex;
    flex-direction: column;
    gap: 8px;
  }
  .check {
    display: flex;
    align-items: center;
    gap: 6px;
    color: var(--text);
  }
  .check input {
    width: auto;
  }
  .preview-wrap {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 4px;
  }
  .preview {
    flex: 1;
    min-height: 0;
    margin: 0;
    resize: none;
    font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, 'Liberation Mono', monospace;
    font-size: calc(12px * var(--font-scale, 1));
    line-height: 1.45;
    white-space: pre;
    overflow: auto;
    background: var(--control-bg);
    color: var(--text);
    border: 1px solid var(--control-border);
    border-radius: var(--radius-control);
    padding: 8px 10px;
  }
  .hint {
    margin: -4px 0 0 22px;
  }
  .modes {
    gap: 16px;
  }
  .card {
    background: #fff;
    padding: 0;
  }
  .empty {
    display: flex;
    align-items: center;
    justify-content: center;
  }
  .error {
    color: var(--danger);
  }
  .actions {
    justify-content: flex-end;
    margin-top: 8px;
  }
  .small {
    font-size: calc(12px * var(--font-scale, 1));
  }
</style>
