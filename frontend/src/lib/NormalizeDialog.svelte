<script lang="ts">
  import { t } from './i18n.svelte'
  import { GetNormalizeLimits, SetNormalize } from '../../wailsjs/go/main/App'
  import { main } from '../../wailsjs/go/models'
  import { apply, errText, formatGain, ui } from './store.svelte'

  let limits: main.NormalizeLimits = $state({ min: -23, max: -9, default: -18, peakCeiling: -1 })
  let enabled = $state(true)
  let target = $state(-18)
  let busy = $state(false)

  $effect(() => {
    if (!ui.normalizeOpen || !ui.project) return
    enabled = ui.project.normalize.enabled
    target = ui.project.normalize.targetLufs
    GetNormalizeLimits()
      .then((l) => (limits = l))
      .catch((e) => (ui.error = errText(e)))
  })

  // Mirrors Normalize.GainDB so the table follows the slider before Apply.
  function gainOf(tr: main.TrackView): { gain: number; capped: boolean } {
    const l = tr.loudness as { lufs: number; peak: number; silent: boolean }
    if (!enabled || !l || l.silent || l.peak <= 0) return { gain: 0, capped: false }
    const gain = target - l.lufs
    const room = limits.peakCeiling - 20 * Math.log10(l.peak)
    return gain > room ? { gain: room, capped: true } : { gain, capped: false }
  }

  const rows = $derived.by(() => {
    const p = ui.project
    if (!p) return []
    const order: string[] = []
    for (const c of p.cassettes) order.push(...c.A.trackIds, ...c.B.trackIds)
    order.push(...p.unassigned)
    return order.map((id) => p.tracks[id]).filter(Boolean)
  })
  const cappedCount = $derived(rows.filter((r) => gainOf(r).capped).length)
  const changed = $derived(!!ui.project && (enabled !== ui.project.normalize.enabled || target !== ui.project.normalize.targetLufs))

  const fmt = (v: number) => (Number.isFinite(v) ? v.toFixed(1) : '—')
  const peakDb = (peak: number) => (peak > 0 ? 20 * Math.log10(peak) : -Infinity)

  async function save() {
    busy = true
    if (await apply(SetNormalize(enabled, target))) ui.normalizeOpen = false
    busy = false
  }

  function onKey(e: KeyboardEvent) {
    if (ui.normalizeOpen && !busy && !ui.ask && e.key === 'Escape') ui.normalizeOpen = false
  }
</script>

<svelte:window onkeydown={onKey} />

{#if ui.normalizeOpen && ui.project}
  <div class="backdrop" role="presentation">
    <div class="island dialog" role="dialog" aria-modal="true" aria-labelledby="norm-title">
      <h2 id="norm-title">{t('norm.title')}</h2>
      <p class="muted">{t('norm.note')}</p>
      <label class="check">
        <input type="checkbox" bind:checked={enabled} disabled={busy} />
        {t('norm.enabled')}
      </label>
      <div class="row target">
        <label for="norm-target">{t('norm.target')}</label>
        <input id="norm-target" type="range" min={limits.min} max={limits.max} step="1" bind:value={target} disabled={busy || !enabled} />
        <span class="val">{target} LUFS</span>
        <button class="link small" disabled={busy || !enabled || target === limits.default} onclick={() => (target = limits.default)}>{t('norm.default', { value: limits.default })}</button>
      </div>
      {#if enabled && cappedCount > 0}
        <p class="warn small">{t('norm.cappedNote', { count: cappedCount, ceiling: limits.peakCeiling })}</p>
      {/if}
      <div class="list">
        <table>
          <thead>
            <tr>
              <th>{t('norm.track')}</th>
              <th class="n">LUFS</th>
              <th class="n">{t('norm.peak')}</th>
              <th class="n">{t('norm.gain')}</th>
            </tr>
          </thead>
          <tbody>
            {#each rows as r (r.id)}
              {@const g = gainOf(r)}
              {@const l = r.loudness as { lufs: number; peak: number; silent: boolean }}
              <tr>
                <td class="title" title={r.title}>{r.title || t('board.untitled')}{#if r.artist}<span class="muted">{` · ${r.artist}`}</span>{/if}</td>
                <td class="n">{l?.silent ? t('norm.silent') : fmt(l?.lufs)}</td>
                <td class="n">{fmt(peakDb(l?.peak ?? 0))}</td>
                <td class="n" class:warn={g.capped} title={g.capped ? t('norm.cappedTitle') : ''}>{formatGain(g.gain)}{g.capped ? ' ▲' : ''}</td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
      <div class="row actions">
        <button onclick={() => (ui.normalizeOpen = false)} disabled={busy}>{t('cancel')}</button>
        <button class="primary" onclick={save} disabled={busy || !changed}>{t('apply')}</button>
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
    width: min(720px, 92vw);
    max-height: 90vh;
    padding: 20px 24px;
    display: flex;
    flex-direction: column;
    gap: 8px;
    border: 1px solid var(--control-border);
  }
  .check {
    display: flex;
    align-items: center;
    gap: 6px;
    color: var(--text);
  }
  .target {
    gap: 10px;
    align-items: center;
  }
  .target label {
    margin: 0;
  }
  .target input {
    flex: 1;
  }
  .val {
    min-width: 6em;
    font-variant-numeric: tabular-nums;
  }
  .list {
    flex: 1;
    min-height: 120px;
    overflow: auto;
  }
  table {
    width: 100%;
    border-collapse: collapse;
  }
  th {
    text-align: left;
    font-weight: 600;
    color: var(--text-muted);
    padding: 0 4px 6px;
    white-space: nowrap;
    position: sticky;
    top: 0;
    background: var(--island-bg);
  }
  td {
    padding: 2px 4px;
  }
  .n {
    text-align: right;
    white-space: nowrap;
    font-variant-numeric: tabular-nums;
  }
  .title {
    max-width: 320px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .warn {
    color: var(--warning);
  }
  .actions {
    justify-content: flex-end;
    margin-top: 12px;
  }
  .small {
    font-size: calc(12px * var(--font-scale, 1));
  }
</style>
