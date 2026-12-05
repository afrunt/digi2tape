<script lang="ts">
  import { onDestroy } from 'svelte'
  import { t } from './i18n.svelte'
  import {
    GetSettings,
    MarkSideRecorded,
    PauseSide,
    PlaySide,
    PlayTone,
    PlaybackDevices,
    ResumeSide,
    SeekSide,
    SetMonitor,
    SetCalibration,
    SetCountdown,
    SetMonitorDevice,
    SetOutputDevice,
    SideState,
    StopSide,
  } from '../../wailsjs/go/main/App'
  import { audio, main } from '../../wailsjs/go/models'
  import PlayerMeters from './PlayerMeters.svelte'
  import { apply, ask, errText, formatClock, formatDuration, ui } from './store.svelte'

  const PREROLL_MIN = 1
  const PREROLL_MAX = 30
  const PREROLL_DEFAULT = 5

  let devices: audio.Device[] = $state([])
  let output = $state('')
  let monitorDev = $state('')
  let playState = $state<main.SideState | null>(null)
  let error = $state('')
  let countdownOn = $state(false)
  let preroll = $state(PREROLL_DEFAULT)
  // Last saved length; an invalid entry reverts to it.
  let savedPreroll = PREROLL_DEFAULT
  let countdown = $state(0)
  let finished = $state(false)
  // Written by the poll, read by the meters every frame.
  const levels: { v: { peakDb: number; clip: boolean }[] } = { v: [] }

  let timer: ReturnType<typeof setInterval> | undefined
  let countTimer: ReturnType<typeof setInterval> | undefined
  let polling = false

  const rec = $derived(ui.record)
  const cassette = $derived(rec && ui.project ? ui.project.cassettes.find((c) => c.id === rec.cassetteId) : undefined)
  const cIndex = $derived(cassette && ui.project ? ui.project.cassettes.indexOf(cassette) + 1 : 0)
  const side = $derived(cassette && rec ? (rec.side === 'A' ? cassette.A : cassette.B) : undefined)

  const tracks = $derived.by(() => {
    const p = ui.project
    if (!p || !side) return []
    let at = p.timing.leadInMs
    return side.trackIds.map((id, i) => {
      const tr = p.tracks[id]
      const row = { id, i, title: tr?.title ?? '', artist: tr?.artist ?? '', playMs: tr?.playMs ?? 0, startMs: at }
      at += row.playMs + p.timing.gapMs
      return row
    })
  })
  type Next = { cassetteId: string; side: 'A' | 'B'; label: string; flip: boolean }
  // The next side in board order with tracks; unrecordable ones are skipped
  // and listed with their reason.
  const upcoming = $derived.by(() => {
    const p = ui.project
    const skipped: { label: string; reason: string }[] = []
    if (!p || !rec) return { next: null as Next | null, skipped }
    const order = p.cassettes.flatMap((c, ci) => (['A', 'B'] as const).map((s) => ({ c, ci, s, v: s === 'A' ? c.A : c.B })))
    const at = order.findIndex((o) => o.c.id === rec.cassetteId && o.s === rec.side)
    for (const o of order.slice(at + 1)) {
      if (!o.v.trackIds.length) continue
      const label = `${o.c.label || t('board.cassetteN', { n: o.ci + 1 })} · ${t('board.side', { side: o.s })}`
      const reason = o.v.over ? t('board.recordOver') : o.v.missing > 0 ? t('board.recordMissing') : ''
      if (reason) {
        skipped.push({ label, reason })
        continue
      }
      return { next: { cassetteId: o.c.id, side: o.s, label, flip: o.c.id === rec.cassetteId }, skipped }
    }
    return { next: null, skipped }
  })

  function goNext() {
    const n = upcoming.next
    if (!n || active) return
    ui.record = { cassetteId: n.cassetteId, side: n.side }
  }

  const programMs = $derived(tracks.length ? tracks[tracks.length - 1].startMs + tracks[tracks.length - 1].playMs : 0)

  const sidePlaying = $derived(!!playState && playState.playing && playState.kind === 'side')
  const tonePlaying = $derived(!!playState && playState.playing && playState.kind === 'tone')
  const active = $derived(sidePlaying || tonePlaying || countdown > 0)
  const posMs = $derived(sidePlaying ? playState!.posMs : 0)
  const totalMs = $derived(sidePlaying ? playState!.totalMs : programMs)
  const current = $derived(sidePlaying ? (playState!.position?.index ?? -1) : -1)

  $effect(() => {
    if (rec) void open()
    else shut()
  })
  onDestroy(shut)

  // Side playback ended (finished, stopped or the device was lost).
  $effect(() => {
    const e = ui.sideEnd
    if (!e || !rec || e.kind !== 'side') return
    if (e.cassetteId !== rec.cassetteId || e.side !== rec.side) return
    finished = e.finished
    if (e.error) error = e.error
    ui.sideEnd = null
  })

  async function open() {
    error = ''
    finished = false
    countdown = 0
    // Switching to the next side keeps the devices and settings already loaded.
    if (timer) return void poll()
    if (ui.preview) {
      await StopSide().catch(() => {})
      ui.preview = ''
    }
    try {
      const [ds, s] = await Promise.all([PlaybackDevices(), GetSettings()])
      devices = ds
      output = known(s.outputDeviceName)
      monitorDev = known(s.monitorDeviceName)
      countdownOn = s.countdownOn
      preroll = savedPreroll = s.countdownSec || PREROLL_DEFAULT
      toneHz = s.toneHz
      toneDbfs = s.toneDbfs
      trimDb = s.outputTrimDb
    } catch (e) {
      error = errText(e)
    }
    if (!timer) timer = setInterval(poll, 50)
    await poll()
  }

  function known(name: string): string {
    return devices.some((d) => d.name === name) ? name : ''
  }

  function shut() {
    if (timer) clearInterval(timer)
    if (countTimer) clearInterval(countTimer)
    timer = countTimer = undefined
    countdown = 0
    levels.v = []
  }

  async function poll() {
    if (polling) return
    polling = true
    try {
      playState = await SideState()
      levels.v = playState.playing && !playState.paused ? (playState.levels ?? []) : []
    } catch {
      // Best effort; the next tick retries.
    } finally {
      polling = false
    }
  }

  async function refreshDevices() {
    try {
      devices = await PlaybackDevices()
    } catch (e) {
      error = errText(e)
    }
  }

  async function changeOutput(name: string) {
    try {
      await SetOutputDevice(name)
      output = name
      error = ''
    } catch (e) {
      error = errText(e)
    }
  }

  async function changeMonitorDevice(name: string) {
    try {
      await SetMonitorDevice(name)
      monitorDev = name
      error = ''
    } catch (e) {
      error = errText(e)
    }
  }

  async function toggleMonitor(on: boolean) {
    try {
      await SetMonitor(on)
      error = ''
    } catch (e) {
      error = errText(e)
    }
    await poll()
  }

  function start() {
    if (!rec || active) return
    error = ''
    finished = false
    if (!countdownOn) return void play()
    countdown = preroll
    countTimer = setInterval(() => {
      countdown--
      if (countdown <= 0) {
        clearInterval(countTimer)
        countTimer = undefined
        void play()
      }
    }, 1000)
  }

  async function saveCountdown() {
    const n = Number(preroll)
    if (!Number.isInteger(n) || n < PREROLL_MIN || n > PREROLL_MAX) preroll = savedPreroll
    try {
      await SetCountdown(countdownOn, preroll)
      savedPreroll = preroll
    } catch (e) {
      error = errText(e)
    }
  }

  function cancelCountdown() {
    if (countTimer) clearInterval(countTimer)
    countTimer = undefined
    countdown = 0
  }

  async function play() {
    if (!rec) return
    try {
      playState = await PlaySide(rec.cassetteId, rec.side, 0)
    } catch (e) {
      error = errText(e)
    }
  }

  async function togglePause() {
    if (!playState?.playing) return
    try {
      if (playState.paused) await ResumeSide()
      else await PauseSide()
    } catch (e) {
      error = errText(e)
    }
    await poll()
  }

  async function stop(confirm = true) {
    if (countdown > 0) return cancelCountdown()
    if (!playState?.playing) return
    if (confirm && sidePlaying) {
      const choice = await ask({
        title: t('recw.stopTitle'),
        message: t('recw.stopText'),
        buttons: [
          { id: 'cancel', label: t('cancel') },
          { id: 'stop', label: t('recw.stop'), kind: 'danger' },
        ],
        cancel: 'cancel',
      })
      if (choice !== 'stop') return
    }
    await StopSide()
    await poll()
  }

  const TONE_FREQS = [400, 1000, 10000]
  const TONE_LEVELS = [-20, -10, 0]
  const TRIM_MIN = -20
  const TRIM_MAX = 6
  let toneHz = $state(1000)
  let toneDbfs = $state(-10)
  let trimDb = $state(0)

  async function saveCalibration() {
    const v = Number(trimDb)
    trimDb = Number.isFinite(v) ? Math.min(TRIM_MAX, Math.max(TRIM_MIN, Math.round(v * 2) / 2)) : 0
    try {
      await SetCalibration(toneHz, toneDbfs, trimDb)
    } catch (e) {
      error = errText(e)
    }
  }

  async function tone() {
    try {
      if (tonePlaying) await StopSide()
      else playState = await PlayTone(toneHz, toneDbfs)
      error = ''
    } catch (e) {
      error = errText(e)
    }
    await poll()
  }

  async function seek(ms: number) {
    if (!sidePlaying) return
    try {
      await SeekSide(Math.max(0, ms))
    } catch (e) {
      error = errText(e)
    }
  }

  function seekBar(e: MouseEvent) {
    const r = (e.currentTarget as HTMLElement).getBoundingClientRect()
    void seek(((e.clientX - r.left) / r.width) * totalMs)
  }

  async function mark(recorded: boolean) {
    if (!rec) return
    if (await apply(MarkSideRecorded(rec.cassetteId, rec.side, recorded))) finished = false
  }

  function close() {
    if (active) return
    ui.record = null
  }

  function onKey(e: KeyboardEvent) {
    if (!rec || ui.ask) return
    const tg = e.target as HTMLElement
    if (tg instanceof HTMLInputElement || tg instanceof HTMLSelectElement) {
      if (e.key !== 'Escape') return
    }
    if (e.key === ' ') {
      e.preventDefault()
      void togglePause()
    } else if (e.key === 'Escape') {
      e.preventDefault()
      if (active) void stop()
      else close()
    }
  }
</script>

<svelte:window onkeydown={onKey} />

{#if rec && cassette && side}
  <div class="backdrop" role="presentation">
    <div class="island window" role="dialog" aria-modal="true" aria-labelledby="rw-title">
      <div class="row head">
        <h2 id="rw-title" class="grow">
          {t('recw.title', { cassette: cassette.label || t('board.cassetteN', { n: cIndex }), side: rec.side })}
          <span class="muted small">{` · ${cassette.type}`}</span>
        </h2>
        <button onclick={close} disabled={active} title={active ? t('recw.stopFirst') : ''}>{t('close')}</button>
      </div>

      <div class="devices">
        <label for="rw-out">{t('recw.output')}</label>
        <div class="row">
          <select id="rw-out" class="grow" value={output} disabled={active} onchange={(e) => changeOutput((e.currentTarget as HTMLSelectElement).value)}>
            <option value="">{t('recw.systemDefault')}</option>
            {#each devices as d (d.id)}<option value={d.name}>{d.name}{d.isDefault ? ` (${t('recw.default')})` : ''}</option>{/each}
          </select>
          <button onclick={refreshDevices} disabled={active} title={t('recw.refresh')} aria-label={t('recw.refresh')}>↻</button>
        </div>
        <div class="row monitor">
          <label class="check">
            <input type="checkbox" checked={!!playState?.monitor} onchange={(e) => toggleMonitor((e.currentTarget as HTMLInputElement).checked)} />
            {t('recw.monitor')}
          </label>
          <select class="grow" value={monitorDev} aria-label={t('recw.monitorDevice')} onchange={(e) => changeMonitorDevice((e.currentTarget as HTMLSelectElement).value)}>
            <option value="">{t('recw.systemDefault')}</option>
            {#each devices as d (d.id)}<option value={d.name}>{d.name}{d.isDefault ? ` (${t('recw.default')})` : ''}</option>{/each}
          </select>
        </div>
        <p class="muted small">{t('recw.monitorNote')}</p>
      </div>

      <div class="main">
        <PlayerMeters channels={2} topPad={14} barHeight={180} {levels} />
        <div class="right">
          <div class="clock">
            <span class="timer">{formatClock(posMs)}</span>
            <span class="muted">/ {formatClock(totalMs)}</span>
            <span class="muted left">{t('recw.left', { time: formatDuration(Math.max(0, totalMs - posMs)) })}</span>
          </div>
          <div class="progress" class:seekable={sidePlaying} role="presentation" onclick={seekBar}>
            <div class="fill" style:width="{totalMs > 0 ? Math.min(100, (posMs / totalMs) * 100) : 0}%"></div>
          </div>
          {#if countdown > 0}
            <div class="countdown" role="status">
              <strong>{countdown}</strong>
              <span>{t('recw.pressRec')}</span>
            </div>
          {:else if sidePlaying && current < 0}
            <p class="muted">{t('recw.leadIn')}</p>
          {:else if sidePlaying && !playState?.position?.inTrack}
            <p class="muted">{t('recw.gap')}</p>
          {/if}
          <ol class="tracks">
            {#each tracks as tr (tr.id)}
              <li class:current={tr.i === current}>
                <button class="link row-btn" disabled={!sidePlaying} onclick={() => seek(tr.startMs)} title={sidePlaying ? t('recw.seekTrack') : ''}>
                  <span class="num">{tr.i + 1}</span>
                  <span class="t">{tr.title || t('board.untitled')}{#if tr.artist}<span class="muted">{` · ${tr.artist}`}</span>{/if}</span>
                  <span class="dur">{formatClock(tr.startMs)}</span>
                  <span class="dur">{formatDuration(tr.playMs)}</span>
                </button>
              </li>
            {/each}
          </ol>
        </div>
      </div>

      {#if error}<p class="error" role="alert">{error}</p>{/if}
      {#if playState && (playState.underruns > 0 || playState.monitorUnderruns > 0) && sidePlaying}
        <p class="warn small">{t('recw.underruns', { main: playState.underruns, monitor: playState.monitorUnderruns })}</p>
      {/if}
      {#if finished}
        <div class="row done" role="status">
          <span class="grow">{t('recw.finished')}</span>
          {#if !side.recordedAt}<button class="primary" onclick={() => mark(true)}>{t('recw.markRecorded')}</button>{/if}
        </div>
      {/if}

      {#if !active && (finished || side.recordedAt) && (upcoming.next || upcoming.skipped.length)}
        <div class="next" role="status">
          {#each upcoming.skipped as sk}
            <p class="muted small">{t('recw.skipped', { side: sk.label, reason: sk.reason })}</p>
          {/each}
          {#if upcoming.next}
            <div class="row">
              <span class="grow muted small">{upcoming.next.flip ? t('recw.flipHint') : t('recw.insertHint', { side: upcoming.next.label })}</span>
              <button class="primary" onclick={goNext}>{t('recw.next', { side: upcoming.next.flip ? t('board.side', { side: upcoming.next.side }) : upcoming.next.label })} →</button>
            </div>
          {/if}
        </div>
      {/if}

      <details class="calib">
        <summary>{t('recw.calib')}{#if trimDb}<span class="muted small"> · {t('recw.trim')} {trimDb > 0 ? '+' : ''}{trimDb} dB</span>{/if}</summary>
        <div class="row">
          <label>
            {t('recw.toneFreq')}
            <select bind:value={toneHz} disabled={active} onchange={saveCalibration}>
              {#each TONE_FREQS as f (f)}<option value={f}>{f >= 1000 ? `${f / 1000} kHz` : `${f} Hz`}</option>{/each}
            </select>
          </label>
          <label>
            {t('recw.toneLevel')}
            <select bind:value={toneDbfs} disabled={active} onchange={saveCalibration}>
              {#each TONE_LEVELS as l (l)}<option value={l}>{l} dBFS</option>{/each}
            </select>
          </label>
          <label title={t('recw.trimHint')}>
            {t('recw.trim')}
            <input type="number" min={TRIM_MIN} max={TRIM_MAX} step="0.5" bind:value={trimDb} disabled={active} onchange={saveCalibration} />
            dB
          </label>
        </div>
        <p class="muted small">{t('recw.trimHint')}</p>
        {#if trimDb > 0}<p class="warn small">{t('recw.trimClip')}</p>{/if}
      </details>

      <div class="row transport">
        <div class="check" title={t('recw.prerollTitle')}>
          <label class="check">
            <input type="checkbox" bind:checked={countdownOn} disabled={active} onchange={saveCountdown} />
            {t('recw.preroll')}
          </label>
          <input
            type="number"
            min={PREROLL_MIN}
            max={PREROLL_MAX}
            bind:value={preroll}
            disabled={active || !countdownOn}
            aria-label={t('recw.preroll')}
            onchange={saveCountdown}
          />
          {t('unit.s')}
        </div>
        <div class="grow"></div>
        <button onclick={tone} disabled={sidePlaying || countdown > 0} class:on={tonePlaying}>{tonePlaying ? t('recw.stopTone') : t('recw.tone')}</button>
        {#if sidePlaying || countdown > 0}
          <button onclick={togglePause} disabled={countdown > 0}>{playState?.paused ? t('recw.resume') : t('recw.pause')}</button>
          <button class="danger" onclick={() => stop()}>■ {t('recw.stop')}</button>
        {:else}
          <button class="primary" onclick={start} disabled={tonePlaying || side.over}>● {t('recw.start')}</button>
        {/if}
      </div>
      <div class="row foot">
        <label class="check">
          <input type="checkbox" checked={!!side.recordedAt} disabled={active} onchange={(e) => mark((e.currentTarget as HTMLInputElement).checked)} />
          {t('recw.recorded')}
        </label>
        {#if side.recordedAt}<span class="muted small">{new Date(String(side.recordedAt)).toLocaleString()}</span>{/if}
        <div class="grow"></div>
        <span class="muted small">{t('recw.keys')}</span>
      </div>
    </div>
  </div>
{/if}

<style>
  .calib summary {
    cursor: pointer;
    user-select: none;
  }
  .calib .row {
    gap: 12px;
    flex-wrap: wrap;
  }
  .calib input[type='number'] {
    width: 4.5em;
  }
  .calib p {
    margin: 4px 0 0;
  }
  .warn {
    color: var(--warning);
  }
  .backdrop {
    position: fixed;
    inset: 0;
    background: var(--backdrop);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 9;
  }
  .window {
    width: min(900px, 94vw);
    max-height: 94vh;
    overflow: auto;
    padding: 20px 24px;
    display: flex;
    flex-direction: column;
    gap: 10px;
    border: 1px solid var(--control-border);
  }
  .head h2 {
    margin: 0;
  }
  .grow {
    flex: 1;
    min-width: 0;
  }
  .devices {
    display: flex;
    flex-direction: column;
    gap: 6px;
  }
  .devices p {
    margin: 0;
  }
  .monitor {
    gap: 8px;
  }
  .check {
    display: flex;
    align-items: center;
    gap: 6px;
    margin: 0;
    color: var(--text);
    white-space: nowrap;
  }
  .check input[type='number'] {
    width: 4em;
  }
  .main {
    display: flex;
    gap: 12px;
    min-height: 0;
  }
  .right {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 8px;
  }
  .clock {
    display: flex;
    align-items: baseline;
    gap: 8px;
  }
  .timer {
    font: calc(24px * var(--font-scale, 1)) var(--font-mono);
  }
  .left {
    margin-left: auto;
  }
  .progress {
    height: 8px;
    border-radius: 4px;
    background: var(--meter-track);
    overflow: hidden;
  }
  .progress.seekable {
    cursor: pointer;
  }
  .progress .fill {
    height: 100%;
    background: var(--accent);
  }
  .countdown {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 8px 12px;
    border: 1px solid var(--warning);
    border-radius: var(--radius-control);
  }
  .countdown strong {
    font: calc(28px * var(--font-scale, 1)) var(--font-mono);
    color: var(--warning);
  }
  .tracks {
    list-style: none;
    margin: 0;
    padding: 0;
    max-height: 240px;
    overflow: auto;
  }
  .tracks li.current {
    background: var(--accent-ring);
    border-radius: 6px;
  }
  .row-btn {
    display: flex;
    width: 100%;
    gap: 8px;
    height: auto;
    padding: 3px 6px;
    text-align: left;
    color: var(--text);
  }
  .row-btn:disabled {
    opacity: 1;
    cursor: default;
  }
  .num,
  .dur {
    white-space: nowrap;
    font-variant-numeric: tabular-nums;
    color: var(--text-muted);
  }
  .num {
    width: 2em;
    text-align: right;
  }
  .t {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .warn {
    color: var(--warning);
  }
  .next {
    display: flex;
    flex-direction: column;
    gap: 4px;
    padding: 8px 12px;
    border: 1px solid var(--control-border);
    border-radius: var(--radius-control);
  }
  .next p {
    margin: 0;
  }
  .done {
    padding: 8px 12px;
    border: 1px solid var(--meter-ok);
    border-radius: var(--radius-control);
  }
  .transport,
  .foot {
    gap: 8px;
    align-items: center;
  }
  button.on {
    color: var(--warning);
  }
  .small {
    font-size: calc(12px * var(--font-scale, 1));
  }
</style>
