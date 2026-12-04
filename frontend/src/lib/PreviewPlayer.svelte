<script lang="ts">
  import { onMount } from 'svelte'
  import { t } from './i18n.svelte'
  import { GetSettings, PauseSide, PlaybackDevices, ResumeSide, SeekSide, SetPreviewDevice, SideState } from '../../wailsjs/go/main/App'
  import { audio, main } from '../../wailsjs/go/models'
  import { SIDES, errText, formatClock, hooks, previewTrack, stopPreview, ui } from './store.svelte'

  let devices: audio.Device[] = $state([])
  let previewDev = $state('')
  let st = $state<main.SideState | null>(null)
  // Slider value while the user drags it; null otherwise.
  let drag = $state<number | null>(null)

  const p = $derived(ui.project!)
  const busy = $derived(!!ui.job)
  const blocked = $derived(busy || !!ui.record)
  // The last previewed track, while it is still in the project.
  const last = $derived(ui.lastPreview && p.tracks[ui.lastPreview] ? ui.lastPreview : '')
  const current = $derived(ui.preview || last)
  const tr = $derived(current ? p.tracks[current] : null)
  const live = $derived(!!ui.preview && st?.kind === 'preview' && st.trackId === ui.preview)
  const paused = $derived(live && !!st?.paused)
  const posMs = $derived(live ? st!.posMs : 0)
  const totalMs = $derived(live ? st!.totalMs : (tr?.durationMs ?? 0))

  // Board order: cassettes in order, side A then B, then Unassigned.
  const order = $derived.by(() => {
    const ids: string[] = []
    for (const c of p.cassettes) for (const s of SIDES) ids.push(...(s === 'A' ? c.A : c.B).trackIds)
    ids.push(...p.unassigned)
    return ids
  })
  const prevId = $derived(neighbour(-1))
  const nextId = $derived(neighbour(1))

  // neighbour finds the next playable track in board order; within keeps the
  // walk inside the current track's group (cassettes or Unassigned).
  function neighbour(dir: 1 | -1, within = false): string {
    const i = order.indexOf(current)
    if (i < 0) return ''
    const onTape = order.length - p.unassigned.length
    const [lo, hi] = !within ? [0, order.length] : i < onTape ? [0, onTape] : [onTape, order.length]
    for (let j = i + dir; j >= lo && j < hi; j += dir) {
      const x = p.tracks[order[j]]
      if (x && !x.missing) return order[j]
    }
    return ''
  }

  const where = $derived.by(() => {
    if (!current) return ''
    if (p.unassigned.includes(current)) return t('board.unassigned')
    for (const [ci, c] of p.cassettes.entries())
      for (const s of SIDES)
        if ((s === 'A' ? c.A : c.B).trackIds.includes(current)) return `${c.label || t('board.cassetteN', { n: ci + 1 })} · ${t('board.side', { side: s })}`
    return ''
  })

  // A finished track starts the next one of its group; the end of the
  // cassettes or of Unassigned stops playback.
  function advance() {
    if (blocked || ui.preview) return
    void go(neighbour(1, true))
  }

  onMount(() => {
    hooks.previewFinished = advance
    void loadDevices()
    return () => {
      if (hooks.previewFinished === advance) hooks.previewFinished = null
    }
  })

  async function loadDevices() {
    try {
      const [ds, s] = await Promise.all([PlaybackDevices(), GetSettings()])
      devices = ds
      previewDev = ds.some((d) => d.name === s.previewDeviceName) ? s.previewDeviceName : ''
    } catch (e) {
      ui.error = errText(e)
    }
  }

  async function poll() {
    try {
      st = await SideState()
    } catch {
      st = null
    }
  }

  $effect(() => {
    if (!ui.preview || ui.record) {
      st = null
      return
    }
    void poll()
    const timer = setInterval(poll, 200)
    return () => clearInterval(timer)
  })

  async function playPause() {
    try {
      if (!live) {
        if (current) await previewTrack(current)
      } else if (paused) await ResumeSide()
      else await PauseSide()
    } catch (e) {
      ui.error = errText(e)
    }
    await poll()
  }

  async function go(id: string) {
    if (id && (await previewTrack(id))) await poll()
  }

  async function seekEnd() {
    const v = drag
    drag = null
    if (v === null || !live) return
    try {
      await SeekSide(Math.round(v))
    } catch (e) {
      ui.error = errText(e)
    }
    await poll()
  }

  async function refreshDevices() {
    try {
      devices = await PlaybackDevices()
    } catch (e) {
      ui.error = errText(e)
    }
  }

  async function changeDevice(el: HTMLSelectElement) {
    try {
      await SetPreviewDevice(el.value)
      previewDev = el.value
    } catch (e) {
      ui.error = errText(e)
      el.value = previewDev
    }
  }
</script>

<section class="island player" aria-label={t('player.label')}>
  <div class="transport">
    <button class="icon" aria-label={t('player.prev')} title={t('player.prev')} disabled={blocked || !prevId} onclick={() => go(prevId)}>⏮</button>
    <button class="icon primary" aria-label={live && !paused ? t('player.pause') : t('player.play')} title={live && !paused ? t('player.pause') : t('player.play')} disabled={blocked || !current} onclick={playPause}>
      {#if live && !paused}❚❚{:else}▶{/if}
    </button>
    <button class="icon" aria-label={t('player.next')} title={t('player.next')} disabled={blocked || !nextId} onclick={() => go(nextId)}>⏭</button>
    <button class="icon" aria-label={t('player.stop')} title={t('player.stop')} disabled={!ui.preview} onclick={stopPreview}>■</button>
  </div>
  <div class="info">
    {#if tr}
      <div class="title">{tr.title || t('board.untitled')}{#if tr.artist}<span class="muted">{` · ${tr.artist}`}</span>{/if}</div>
      <div class="muted small where">{where}</div>
    {:else}
      <div class="muted small">{t('player.idle')}</div>
    {/if}
  </div>
  <span class="clock small">{formatClock(drag ?? posMs)}</span>
  <input
    type="range"
    class="seek"
    min="0"
    max={Math.max(totalMs, 1)}
    step="100"
    value={drag ?? posMs}
    disabled={!live}
    aria-label={t('player.seek')}
    oninput={(e) => (drag = Number((e.currentTarget as HTMLInputElement).value))}
    onchange={seekEnd}
  />
  <span class="clock small muted">{formatClock(totalMs)}</span>
  <label class="inline" title={t('board.previewOutputTitle')}>
    {t('board.previewOutput')}
    <select class="device" value={previewDev} disabled={busy} onchange={(e) => changeDevice(e.currentTarget as HTMLSelectElement)}>
      <option value="">{t('recw.systemDefault')}</option>
      {#each devices as d (d.id)}<option value={d.name}>{d.name}{d.isDefault ? ` (${t('recw.default')})` : ''}</option>{/each}
    </select>
  </label>
  <button class="icon" onclick={refreshDevices} disabled={busy} title={t('recw.refresh')} aria-label={t('recw.refresh')}>↻</button>
</section>

<style>
  .player {
    position: sticky;
    top: 0;
    z-index: 1;
    flex-shrink: 0;
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 10px 16px;
  }
  .transport {
    display: flex;
    gap: 4px;
    flex-shrink: 0;
  }
  .icon {
    min-width: 0;
    width: var(--control-height);
    padding: 0;
    flex-shrink: 0;
  }
  .info {
    flex: 1 1 8em;
    min-width: 4em;
    overflow: hidden;
  }
  .title,
  .where {
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .small {
    font-size: calc(12px * var(--font-scale, 1));
  }
  .clock {
    flex-shrink: 0;
    font-variant-numeric: tabular-nums;
  }
  .seek {
    flex: 0 1 12em;
    min-width: 5em;
    accent-color: var(--accent);
  }
  .inline {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    margin: 0;
    flex-shrink: 0;
    white-space: nowrap;
  }
  .device {
    max-width: 12em;
    text-overflow: ellipsis;
  }
</style>
