<script lang="ts">
  import { t } from './i18n.svelte'
  import { CancelJob } from '../../wailsjs/go/main/App'
  import { scan } from '../../wailsjs/go/models'
  import { formatDuration, runImport, ui } from './store.svelte'

  let picked: Record<string, boolean> = $state({})
  let busy = $state(false)

  $effect(() => {
    const cs = ui.importing
    if (!cs) return
    const next: Record<string, boolean> = {}
    for (const c of cs) next[c.key] = !c.error && !c.inProject
    picked = next
  })

  type Group = { name: string; items: scan.Candidate[] }
  const groups = $derived.by(() => {
    const out: Group[] = []
    for (const c of ui.importing ?? []) {
      const last = out[out.length - 1]
      if (last && last.name === c.group) last.items.push(c)
      else out.push({ name: c.group, items: [c] })
    }
    return out
  })
  const usable = $derived((ui.importing ?? []).filter((c) => !c.error))
  const chosen = $derived(usable.filter((c) => picked[c.key]))
  const chosenMs = $derived(chosen.reduce((s, c) => s + c.durationMs, 0))
  const pct = $derived(ui.job && ui.job.total > 0 ? Math.min(100, Math.round((ui.job.done / ui.job.total) * 100)) : null)

  function setAll(v: boolean, items: scan.Candidate[] = usable) {
    for (const c of items) if (!c.error) picked[c.key] = v
  }

  async function start(all: boolean) {
    const list = all ? usable : chosen
    if (!list.length) return
    busy = true
    await runImport(list)
    busy = false
    ui.importing = null
  }

  function onKey(e: KeyboardEvent) {
    if (ui.importing && !busy && !ui.ask && e.key === 'Escape') ui.importing = null
  }
</script>

<svelte:window onkeydown={onKey} />

{#if ui.importing}
  <div class="backdrop" role="presentation">
    <div class="island dialog" role="dialog" aria-modal="true" aria-labelledby="imp-title">
      <h2 id="imp-title">{t('imp.title')}</h2>
      <div class="row">
        <span class="muted grow">{t('imp.summary', { chosen: chosen.length, total: usable.length, time: formatDuration(chosenMs) })}</span>
        <button disabled={busy} onclick={() => setAll(true)}>{t('imp.all')}</button>
        <button disabled={busy} onclick={() => setAll(false)}>{t('imp.none')}</button>
      </div>
      <div class="list">
        {#each groups as g, gi (gi)}
          <div class="group">
            <div class="row ghead">
              <strong class="grow gname" title={g.name}>{g.name}</strong>
              {#if g.items.length > 1}
                <button class="link small" disabled={busy} onclick={() => setAll(true, g.items)}>{t('imp.all')}</button>
                <button class="link small" disabled={busy} onclick={() => setAll(false, g.items)}>{t('imp.none')}</button>
              {/if}
            </div>
            <table>
              <tbody>
                {#each g.items as c (c.key)}
                  <tr class:bad={!!c.error}>
                    <td class="chk"><input type="checkbox" id={'imp-' + c.key} bind:checked={picked[c.key]} disabled={busy || !!c.error} /></td>
                    <td class="num">{c.trackNo || c.cueTrack || ''}</td>
                    <td>
                      <label for={'imp-' + c.key}>{c.title}</label>
                      {#if c.inProject}<span class="badge small" title={t('imp.inProjectHint')}>{t('imp.inProject')}</span>{/if}
                      {#if c.error}<div class="error small">{c.error}</div>{/if}
                    </td>
                    <td class="muted">{c.artist}</td>
                    <td class="dur">{c.durationMs ? formatDuration(c.durationMs) : ''}</td>
                  </tr>
                {/each}
              </tbody>
            </table>
          </div>
        {/each}
      </div>
      {#if busy && ui.job?.kind === 'import'}
        <progress max="100" value={pct ?? undefined}></progress>
        <p class="muted small">{t('board.importing', { title: ui.job.label })} {pct !== null ? `${pct}%` : ''}</p>
      {/if}
      <div class="row actions">
        {#if busy}
          <button class="danger" onclick={() => CancelJob()}>{t('cancel')}</button>
        {:else}
          <button onclick={() => (ui.importing = null)}>{t('cancel')}</button>
          <button onclick={() => start(true)} disabled={usable.length === 0}>{t('imp.importAll')}</button>
          <button class="primary" onclick={() => start(false)} disabled={chosen.length === 0}>{t('imp.importSelected', { count: chosen.length })}</button>
        {/if}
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
    width: min(760px, 92vw);
    max-height: 90vh;
    padding: 20px 24px;
    display: flex;
    flex-direction: column;
    gap: 8px;
    border: 1px solid var(--control-border);
  }
  .list {
    flex: 1;
    min-height: 120px;
    overflow: auto;
    display: flex;
    flex-direction: column;
    gap: 12px;
  }
  .ghead {
    gap: 8px;
  }
  .gname {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  table {
    width: 100%;
    border-collapse: collapse;
  }
  td {
    padding: 2px 4px;
    vertical-align: top;
  }
  td label {
    margin: 0;
    color: var(--text);
  }
  .chk {
    width: 1.8em;
  }
  .num,
  .dur {
    white-space: nowrap;
    font-variant-numeric: tabular-nums;
    color: var(--text-muted);
  }
  .num {
    width: 2.5em;
    text-align: right;
  }
  .dur {
    text-align: right;
  }
  tr.bad {
    opacity: 0.7;
  }
  .grow {
    flex: 1;
    min-width: 0;
  }
  .actions {
    justify-content: flex-end;
    margin-top: 12px;
  }
  .small {
    font-size: calc(12px * var(--font-scale, 1));
  }
  progress {
    width: 100%;
  }
  .badge {
    margin-left: 6px;
    padding: 0 6px;
    border-radius: 8px;
    border: 1px solid var(--border, currentColor);
    opacity: 0.75;
    white-space: nowrap;
  }
</style>
