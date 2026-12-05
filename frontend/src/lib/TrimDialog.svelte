<script lang="ts">
  import { t } from './i18n.svelte'
  import { DetectSilence, SetTrackTrim } from '../../wailsjs/go/main/App'
  import { project } from '../../wailsjs/go/models'
  import { apply, errText, formatDuration, previewTrack, stopPreview, ui } from './store.svelte'

  const FIELDS = ['trimStartMs', 'trimEndMs', 'fadeInMs', 'fadeOutMs'] as const
  type Field = (typeof FIELDS)[number]
  const MIN_PLAY_MS = 1000
  const LISTEN_END_MS = 10_000

  let text: Record<Field, string> = $state({ trimStartMs: '', trimEndMs: '', fadeInMs: '', fadeOutMs: '' })
  let busy = $state(false)
  let note = $state('')
  let error = $state('')
  let opened = ''

  const tr = $derived(ui.trim && ui.project ? ui.project.tracks[ui.trim] : null)

  $effect(() => {
    if (!ui.trim) {
      opened = ''
      return
    }
    if (!tr) {
      ui.trim = ''
      return
    }
    if (opened === ui.trim) return
    opened = ui.trim
    for (const f of FIELDS) text[f] = fmt(tr[f] ?? 0)
    note = ''
    error = ''
  })

  // fmt shows milliseconds as m:ss.s.
  function fmt(ms: number): string {
    const tenths = Math.round(ms / 100)
    const m = Math.floor(tenths / 600)
    const s = (tenths % 600) / 10
    return `${m}:${s.toFixed(1).padStart(4, '0')}`
  }

  // parse reads m:ss.s, ss.s or an empty field (0); NaN when invalid.
  function parse(s: string): number {
    const v = s.trim()
    if (!v) return 0
    const m = /^(?:(\d+):)?(\d+(?:[.,]\d+)?)$/.exec(v)
    if (!m) return NaN
    return Math.round((Number(m[1] ?? 0) * 60 + Number(m[2].replace(',', '.'))) * 1000)
  }

  const values = $derived(Object.fromEntries(FIELDS.map((f) => [f, parse(text[f])])) as Record<Field, number>)
  const parsed = $derived(FIELDS.every((f) => Number.isFinite(values[f])))
  const playMs = $derived(tr ? tr.durationMs - values.trimStartMs - values.trimEndMs : 0)
  // Mirrors Trim.Validate.
  const problem = $derived(
    !parsed ? t('trim.badTime') : playMs < MIN_PLAY_MS ? t('trim.tooShort') : values.fadeInMs + values.fadeOutMs > playMs ? t('trim.fadeTooLong') : '',
  )
  const trim = $derived(project.Trim.createFrom(values))
  const changed = $derived(!!tr && FIELDS.some((f) => values[f] !== (tr[f] ?? 0)))
  const listening = $derived(!!ui.preview && ui.preview === ui.trim)

  async function findSilence() {
    busy = true
    try {
      const r = await DetectSilence(ui.trim)
      if (r.silent) note = t('trim.allSilent')
      else {
        text.trimStartMs = fmt(r.trimStartMs)
        text.trimEndMs = fmt(r.trimEndMs)
        note = t('trim.found')
      }
      error = ''
    } catch (e) {
      error = errText(e)
    }
    busy = false
  }

  function reset() {
    for (const f of FIELDS) text[f] = fmt(0)
    note = ''
  }

  async function listen(end: boolean) {
    if (problem) return
    await previewTrack(ui.trim, end ? Math.max(playMs - LISTEN_END_MS, 0) : 0, trim)
  }

  async function close() {
    if (listening) await stopPreview()
    ui.trim = ''
  }

  async function save() {
    busy = true
    if (await apply(SetTrackTrim(ui.trim, trim))) await close()
    busy = false
  }

  function onKey(e: KeyboardEvent) {
    if (ui.trim && !busy && !ui.ask && e.key === 'Escape') void close()
  }
</script>

<svelte:window onkeydown={onKey} />

{#if ui.trim && tr}
  <div class="backdrop" role="presentation">
    <div class="island dialog" role="dialog" aria-modal="true" aria-labelledby="trim-title">
      <h2 id="trim-title">{t('trim.title')}</h2>
      <p class="muted name" title={tr.title}>{tr.title || t('board.untitled')}{#if tr.artist}{` · ${tr.artist}`}{/if}</p>
      <div class="grid">
        {#each FIELDS as f (f)}
          <label for={`trim-${f}`}>{t(`trim.${f}`)}</label>
          <input id={`trim-${f}`} type="text" inputmode="decimal" placeholder="0:00.0" bind:value={text[f]} disabled={busy} class:bad={!Number.isFinite(values[f])} />
        {/each}
      </div>
      <p class="muted small">{t('trim.format')}</p>
      <div class="sums">
        <span>{t('trim.original')}: <b>{formatDuration(tr.durationMs)}</b></span>
        <span>{t('trim.removed')}: <b>{parsed ? formatDuration(Math.max(tr.durationMs - playMs, 0)) : '—'}</b></span>
        <span>{t('trim.result')}: <b>{parsed && playMs > 0 ? formatDuration(playMs) : '—'}</b></span>
      </div>
      {#if problem}<p class="error small">{problem}</p>{/if}
      {#if error}<p class="error small">{error}</p>{/if}
      {#if note}<p class="muted small">{note}</p>{/if}
      <div class="row tools">
        <button onclick={findSilence} disabled={busy || tr.missing}>{t('trim.find')}</button>
        <button onclick={reset} disabled={busy}>{t('trim.reset')}</button>
        <div class="grow"></div>
        {#if listening}
          <button onclick={() => stopPreview()}>■ {t('trim.stopListen')}</button>
        {:else}
          <button onclick={() => listen(false)} disabled={busy || !!problem || tr.missing || !!ui.record}>▶ {t('trim.listenStart')}</button>
          <button onclick={() => listen(true)} disabled={busy || !!problem || tr.missing || !!ui.record}>▶ {t('trim.listenEnd')}</button>
        {/if}
      </div>
      <div class="row actions">
        <button onclick={close} disabled={busy}>{t('cancel')}</button>
        <button class="primary" onclick={save} disabled={busy || !!problem || !changed}>{t('apply')}</button>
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
    width: min(480px, 92vw);
    padding: 20px 24px;
    display: flex;
    flex-direction: column;
    gap: 8px;
    border: 1px solid var(--control-border);
  }
  .name {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    margin: 0;
  }
  .grid {
    display: grid;
    grid-template-columns: auto 8em;
    gap: 6px 12px;
    align-items: center;
  }
  .grid label {
    margin: 0;
  }
  .grid input {
    font-variant-numeric: tabular-nums;
    text-align: right;
  }
  .grid input.bad {
    border-color: var(--danger);
  }
  .sums {
    display: flex;
    gap: 16px;
    flex-wrap: wrap;
    font-variant-numeric: tabular-nums;
  }
  p {
    margin: 0;
  }
  .tools {
    gap: 8px;
    margin-top: 4px;
  }
  .actions {
    justify-content: flex-end;
    margin-top: 12px;
  }
  .small {
    font-size: calc(12px * var(--font-scale, 1));
  }
</style>
