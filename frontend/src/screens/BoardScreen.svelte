<script lang="ts">
  import { onDestroy, onMount, untrack } from 'svelte'
  import { t } from '../lib/i18n.svelte'
  import {
    AddCassette,
    AddCassettes,
    CancelJob,
    ChooseFolder,
    ChooseImportFiles,
    ChooseImportFolder,
    CloseProject,
    DiscardChanges,
    MoveTrack,
    OpenProject,
    PauseSide,
    Redistribute,
    ResumeSide,
    Redo,
    RemoveCassette,
    RemoveTrack,
    UnassignTrack,
    SaveProject,
    ScanSources,
    SetCassetteLabel,
    SetCassetteType,
    SetDefaultTape,
    SetSideLocked,
    SetTiming,
    SetTrackMeta,
    SetUnassignedCollapsed,
    SideState,
    SuggestCassettes,
    TapeTypes,
    Undo,
  } from '../../wailsjs/go/main/App'
  import { main, project } from '../../wailsjs/go/models'
  import PreviewPlayer from '../lib/PreviewPlayer.svelte'
  import { SIDES, apply, ask, errText, formatDuration, formatGain, hooks, previewTrack, runImport, stopPreview, ui } from '../lib/store.svelte'

  type SideKey = 'A' | 'B'

  let types: main.TapeInfo[] = $state([])
  let addType = $state('C90')
  let suggestType = $state('')
  let suggestion: main.Suggestion | null = $state(null)
  let flow = false

  // Text being edited: a cassette label or a track's title/artist.
  let editing: { kind: 'label' | 'title' | 'artist'; id: string; value: string } | null = $state(null)
  let timingDraft = $state({ leadIn: 3, gap: 2, tail: 10, balance: false })

  const p = $derived(ui.project!)
  const busy = $derived(!!ui.job)
  const blocked = $derived(busy || !!ui.record)

  onMount(async () => {
    try {
      types = await TapeTypes()
    } catch (e) {
      ui.error = errText(e)
    }
  })

  // One-time notices from opening (repaired descriptor, cleaned staging).
  $effect(() => {
    const n = ui.project?.notices ?? []
    if (n.length) untrack(() => (ui.notices = [...ui.notices, ...n]))
  })

  // The banner suggestion follows the project; another type is asked for on demand.
  $effect(() => {
    const s = ui.project?.suggestion ?? null
    untrack(() => {
      if (!s) {
        suggestion = null
        suggestType = ''
      } else if (!suggestType || suggestType === s.type) {
        suggestion = s
        suggestType = s.type
      } else {
        SuggestCassettes(suggestType)
          .then((r) => (suggestion = r))
          .catch(() => (suggestion = s))
      }
    })
  })

  async function changeSuggestType(v: string) {
    suggestType = v
    try {
      suggestion = await SuggestCassettes(v)
      await SetDefaultTape(v)
    } catch (e) {
      ui.error = errText(e)
    }
  }

  async function addSuggested() {
    if (!suggestion) return
    await apply(AddCassettes(suggestion.minType, suggestion.count))
  }

  // ---- project ----

  async function leave(): Promise<boolean> {
    if (ui.job) {
      ui.error = t('board.waitImport')
      return false
    }
    if (ui.preview) await stopPreview()
    if (ui.project?.dirty) {
      const choice = await ask({
        title: t('board.unsavedTitle'),
        message: t('board.unsavedText'),
        buttons: [
          { id: 'cancel', label: t('cancel') },
          { id: 'discard', label: t('dontSave'), kind: 'danger' },
          { id: 'save', label: t('save'), kind: 'primary' },
        ],
        cancel: 'cancel',
      })
      if (choice === 'cancel') return false
      try {
        if (choice === 'save') await SaveProject()
        else await DiscardChanges()
      } catch (e) {
        ui.error = errText(e)
        return false
      }
    }
    return true
  }

  function dialogOpen() {
    return !!(ui.ask || ui.saveAsOpen || ui.importing || ui.normalizeOpen || ui.record || ui.quit)
  }

  async function close(create = false) {
    if (flow || dialogOpen()) return
    flow = true
    try {
      if (!(await leave())) return
      await CloseProject()
      ui.startCreating = create
      ui.project = null
      ui.error = ''
      ui.notices = []
    } catch (e) {
      ui.error = errText(e)
    } finally {
      flow = false
    }
  }

  async function openOther() {
    if (flow || dialogOpen()) return
    flow = true
    try {
      const dir = await ChooseFolder(t('start.chooseOpenTitle'), 'project')
      if (!dir || !(await leave())) return
      ui.notices = []
      await apply(OpenProject(dir))
    } finally {
      flow = false
    }
  }

  async function save() {
    if (busy) return
    await apply(SaveProject())
  }

  async function discard() {
    const choice = await ask({
      title: t('board.discardTitle'),
      message: t('board.discardText'),
      buttons: [
        { id: 'cancel', label: t('cancel') },
        { id: 'discard', label: t('discard'), kind: 'danger' },
      ],
      cancel: 'cancel',
    })
    if (choice === 'discard') await apply(DiscardChanges())
  }

  // ---- import ----

  async function importPaths(paths: string[], folder: boolean) {
    if (!paths.length) return
    try {
      const cands = await ScanSources(paths)
      // Plain files the user picked one by one import directly; a folder or a
      // cue sheet opens the picker.
      if (!folder && cands.every((c) => !c.cuePath)) await runImport(cands)
      else ui.importing = cands
    } catch (e) {
      ui.error = errText(e)
    }
  }

  async function importFiles() {
    if (blocked || dialogOpen()) return
    try {
      await importPaths(await ChooseImportFiles(), false)
    } catch (e) {
      ui.error = errText(e)
    }
  }

  async function importFolder() {
    if (blocked || dialogOpen()) return
    try {
      const dir = await ChooseImportFolder()
      if (dir) await importPaths([dir], true)
    } catch (e) {
      ui.error = errText(e)
    }
  }

  // ---- menu hooks ----

  const onNew = () => void close(true)
  const onOpen = () => void openOther()
  const onSave = () => void save()
  const onClose = () => void close()
  const onUndo = () => {
    if (!blocked && !dialogOpen() && p.canUndo) void apply(Undo())
  }
  const onRedo = () => {
    if (!blocked && !dialogOpen() && p.canRedo) void apply(Redo())
  }
  Object.assign(hooks, { newProject: onNew, openProject: onOpen, save: onSave, close: onClose, importFiles, importFolder, undo: onUndo, redo: onRedo })
  onDestroy(() => {
    for (const k of ['newProject', 'openProject', 'save', 'close', 'importFiles', 'importFolder', 'undo', 'redo'] as const) hooks[k] = null
  })

  // ---- cassettes ----

  async function removeCassette(c: main.CassetteView) {
    if (c.A.trackIds.length + c.B.trackIds.length > 0) {
      const choice = await ask({
        title: t('board.removeCassetteTitle'),
        message: t('board.removeCassetteText', { name: cassetteName(c) }),
        buttons: [
          { id: 'cancel', label: t('cancel') },
          { id: 'remove', label: t('remove'), kind: 'danger' },
        ],
        cancel: 'cancel',
      })
      if (choice !== 'remove') return
    }
    await apply(RemoveCassette(c.id))
  }

  function cassetteName(c: main.CassetteView): string {
    const i = p.cassettes.findIndex((x) => x.id === c.id) + 1
    return c.label || t('board.cassetteN', { n: i })
  }

  async function removeTrack(id: string) {
    const tr = p.tracks[id]
    const choice = await ask({
      title: t('board.removeTrackTitle'),
      message: t('board.removeTrackText', { title: tr?.title || t('board.untitled') }),
      buttons: [
        { id: 'cancel', label: t('cancel') },
        { id: 'remove', label: t('remove'), kind: 'danger' },
      ],
      cancel: 'cancel',
    })
    if (choice === 'remove') await apply(RemoveTrack(id))
  }

  // ---- inline edit ----

  function startEdit(kind: 'label' | 'title' | 'artist', id: string, value: string) {
    if (blocked) return
    editing = { kind, id, value }
  }

  async function commitEdit() {
    const e = editing
    if (!e) return
    editing = null
    if (e.kind === 'label') {
      const c = p.cassettes.find((x) => x.id === e.id)
      if (c && c.label !== e.value.trim()) await apply(SetCassetteLabel(e.id, e.value))
      return
    }
    const tr = p.tracks[e.id]
    if (!tr) return
    const title = e.kind === 'title' ? e.value : tr.title
    const artist = e.kind === 'artist' ? e.value : tr.artist
    if (title.trim() !== tr.title || artist.trim() !== tr.artist) await apply(SetTrackMeta(e.id, title, artist))
  }

  function editKey(ev: KeyboardEvent) {
    if (ev.key === 'Enter' && !ev.isComposing) {
      ev.preventDefault()
      void commitEdit()
    } else if (ev.key === 'Escape') {
      ev.stopPropagation()
      editing = null
    }
  }

  function focusInput(node: HTMLInputElement) {
    node.focus()
    node.select()
  }

  // ---- drag and drop ----

  type Target = { cassetteId: string; side: string; index: number }
  let dragId = $state('')
  let dropAt: Target | null = $state(null)

  function listOf(cassetteId: string, side: string): string[] {
    if (!cassetteId) return p.unassigned
    const c = p.cassettes.find((x) => x.id === cassetteId)
    return c ? (side === 'A' ? c.A : c.B).trackIds : []
  }

  function lockedAt(cassetteId: string, side: string): boolean {
    if (!cassetteId) return false
    const c = p.cassettes.find((x) => x.id === cassetteId)
    return !!c && (side === 'A' ? c.A : c.B).locked
  }

  function dragStart(ev: DragEvent, id: string) {
    if (blocked) return ev.preventDefault()
    dragId = id
    ev.dataTransfer?.setData('text/plain', id)
    if (ev.dataTransfer) ev.dataTransfer.effectAllowed = 'move'
  }

  function dragEnd() {
    dragId = ''
    dropAt = null
  }

  function overRow(ev: DragEvent, cassetteId: string, side: string, index: number) {
    if (!dragId || lockedAt(cassetteId, side)) return
    ev.preventDefault()
    ev.stopPropagation()
    const r = (ev.currentTarget as HTMLElement).getBoundingClientRect()
    dropAt = { cassetteId, side, index: ev.clientY > r.top + r.height / 2 ? index + 1 : index }
  }

  function overList(ev: DragEvent, cassetteId: string, side: string) {
    if (!dragId || lockedAt(cassetteId, side)) return
    ev.preventDefault()
    if (!dropAt || dropAt.cassetteId !== cassetteId || dropAt.side !== side) dropAt = { cassetteId, side, index: listOf(cassetteId, side).length }
  }

  function toggleUnassigned() {
    ui.unassignedCollapsed = !ui.unassignedCollapsed
    SetUnassignedCollapsed(ui.unassignedCollapsed).catch((e) => (ui.error = errText(e)))
  }

  async function drop(ev: DragEvent) {
    ev.preventDefault()
    const id = dragId || ev.dataTransfer?.getData('text/plain') || ''
    const to = dropAt
    dragEnd()
    if (!id || !to) return
    await moveTo(id, to)
  }

  async function moveTo(id: string, to: Target) {
    const from = listOf(to.cassetteId, to.side).indexOf(id)
    let index = to.index
    // The index counts positions after the track left its own list; -1 appends.
    if (from >= 0 && from < index) index--
    if (from === index) return
    await apply(MoveTrack(id, project.Location.createFrom({ cassetteId: to.cassetteId, side: to.side, index })))
  }

  // Keyboard alternative to dragging: "Move to…" appends to the chosen list.
  async function moveMenu(id: string, value: string, el: HTMLSelectElement) {
    el.value = ''
    if (!value) return
    if (value === 'up' || value === 'down') {
      const loc = locate(id)
      if (!loc) return
      const index = loc.index + (value === 'up' ? -1 : 2)
      if (index < 0 || index > listOf(loc.cassetteId, loc.side).length) return
      await moveTo(id, { ...loc, index })
      return
    }
    const [cassetteId, side] = value === 'none' ? ['', ''] : value.split(':')
    await moveTo(id, { cassetteId, side, index: -1 })
  }

  function locate(id: string): Target | null {
    const u = p.unassigned.indexOf(id)
    if (u >= 0) return { cassetteId: '', side: '', index: u }
    for (const c of p.cassettes)
      for (const s of SIDES) {
        const i = (s === 'A' ? c.A : c.B).trackIds.indexOf(id)
        if (i >= 0) return { cassetteId: c.id, side: s, index: i }
      }
    return null
  }

  // ---- preview ----

  async function preview(id: string) {
    if (ui.preview === id) await stopPreview()
    else await previewTrack(id)
  }

  async function togglePause() {
    try {
      const st = await SideState()
      if (st.kind !== 'preview') return
      if (st.paused) await ResumeSide()
      else await PauseSide()
    } catch (e) {
      ui.error = errText(e)
    }
  }

  function onKey(ev: KeyboardEvent) {
    if (!ui.preview || dialogOpen()) return
    const tgt = ev.target as HTMLElement
    if (tgt instanceof HTMLInputElement || tgt instanceof HTMLTextAreaElement || tgt instanceof HTMLSelectElement) return
    if (ev.key === ' ') {
      ev.preventDefault()
      void togglePause()
    } else if (ev.key === 'Escape') {
      ev.preventDefault()
      void stopPreview()
    }
  }

  // ---- timing ----

  function openTiming() {
    timingDraft = { leadIn: p.timing.leadInMs / 1000, gap: p.timing.gapMs / 1000, tail: p.timing.tailMarginMs / 1000, balance: p.balanceSides }
    ui.timingOpen = !ui.timingOpen
  }

  async function saveTiming() {
    const ms = (v: number) => Math.round((Number(v) || 0) * 1000)
    const ok = await apply(SetTiming({ leadInMs: ms(timingDraft.leadIn), gapMs: ms(timingDraft.gap), tailMarginMs: ms(timingDraft.tail) }, timingDraft.balance))
    if (ok) ui.timingOpen = false
  }

  // ---- helpers ----

  const sideOf = (c: main.CassetteView, s: SideKey) => (s === 'A' ? c.A : c.B)
  const pctUsed = (s: main.SideView) => (s.capacityMs > 0 ? Math.min(100, (s.usedMs / s.capacityMs) * 100) : 0)
  const when = (v: unknown) => (v ? new Date(String(v)).toLocaleString() : '')
  const jobPct = $derived(ui.job && ui.job.total > 0 ? Math.min(100, Math.round((ui.job.done / ui.job.total) * 100)) : null)
  const allTracks = $derived(Object.keys(p.tracks).length)

  function canRecord(s: main.SideView): boolean {
    return !blocked && !s.over && s.missing === 0 && s.trackIds.length > 0
  }

  function recordTitle(s: main.SideView): string {
    if (s.trackIds.length === 0) return t('board.recordEmpty')
    if (s.over) return t('board.recordOver')
    if (s.missing > 0) return t('board.recordMissing')
    return t('board.recordTitle')
  }
</script>

<svelte:window onkeydown={onKey} />

<header class="island bar">
  <div class="grow">
    <strong>{p.name}</strong>
    <span class="muted path">{p.dir}</span>
  </div>
  <button onclick={() => close()} disabled={blocked}>{t('home')}</button>
  <button onclick={() => close(true)} disabled={blocked}>{t('newProject')}</button>
  <button onclick={openOther} disabled={blocked}>{t('openProject')}</button>
  <button onclick={save} disabled={!p.dirty || busy}>{t('save')}</button>
  <button onclick={discard} disabled={!p.dirty || blocked}>{t('discard')}</button>
  <button onclick={() => (ui.saveAsOpen = true)} disabled={busy}>{t('saveAs')}</button>
</header>

<div class="island bar tools">
  <button class="primary" onclick={importFiles} disabled={blocked}>{t('board.importFiles')}</button>
  <button onclick={importFolder} disabled={blocked}>{t('board.importFolder')}</button>
  <span class="sep"></span>
  <label class="inline">
    {t('board.addCassette')}
    <select bind:value={addType} disabled={blocked}>
      {#each types as ti (ti.type)}<option value={ti.type}>{ti.type}</option>{/each}
    </select>
  </label>
  <button onclick={() => apply(AddCassette(addType))} disabled={blocked}>{t('board.add')}</button>
  <span class="sep"></span>
  <button onclick={() => apply(Redistribute())} disabled={blocked || p.cassettes.length === 0} title={t('board.redistributeTitle')}>{t('board.redistribute')}</button>
  <div class="pop-wrap">
    <button onclick={openTiming} disabled={blocked} aria-expanded={ui.timingOpen}>{t('board.timing')}</button>
    {#if ui.timingOpen}
      <div class="island popover" role="dialog" aria-label={t('board.timing')}>
        <label>{t('board.leadIn')} <input type="number" min="0" max="60" step="1" bind:value={timingDraft.leadIn} /></label>
        <label>{t('board.gap')} <input type="number" min="0" max="30" step="0.5" bind:value={timingDraft.gap} /></label>
        <label>{t('board.tail')} <input type="number" min="0" max="300" step="5" bind:value={timingDraft.tail} /></label>
        <label class="check" title={t('board.balanceSidesTitle')}><input type="checkbox" bind:checked={timingDraft.balance} /> {t('board.balanceSides')}</label>
        <p class="muted small">{t('board.timingNote')}</p>
        <div class="row end">
          <button onclick={() => (ui.timingOpen = false)}>{t('cancel')}</button>
          <button class="primary" onclick={saveTiming}>{t('apply')}</button>
        </div>
      </div>
    {/if}
  </div>
  <button onclick={() => (ui.normalizeOpen = true)} disabled={blocked || allTracks === 0}>
    {t('board.normalize')}{p.normalize.enabled ? ` · ${p.normalize.targetLufs} LUFS` : ''}
  </button>
  <button onclick={() => (ui.exportOpen = true)} disabled={blocked || p.cassettes.length === 0}>{t('board.export')}</button>
  <div class="grow"></div>
  <span class="muted">{t('board.summary', { tracks: allTracks, time: formatDuration(p.totalMs), cassettes: p.cassettes.length })}</span>
</div>

{#if ui.job?.kind === 'import'}
  <div class="island banner">
    <div class="grow">
      {t('board.importing', { title: ui.job.label })} {jobPct !== null ? `${jobPct}%` : ''}
      <progress max="100" value={jobPct ?? undefined}></progress>
    </div>
    <button class="danger" onclick={() => CancelJob()}>{t('cancel')}</button>
  </div>
{/if}

{#if ui.error}
  <div class="island banner" role="alert">
    <div class="grow error">{ui.error}</div>
    <button onclick={() => (ui.error = '')}>{t('close')}</button>
  </div>
{/if}

{#if ui.notices.length}
  <div class="island banner">
    <div class="grow notices">
      {#each ui.notices as n}<div>{n}</div>{/each}
    </div>
    <button onclick={() => (ui.notices = [])}>{t('close')}</button>
  </div>
{/if}

{#if suggestion && suggestion.tracks > 0}
  <div class="island banner warnbar" role="status">
    <div class="grow">
      {t('board.overflow', { count: suggestion.tracks, time: formatDuration(suggestion.ms) })}
      {#if !suggestion.ok}<span class="muted">{t('board.overflowTooShort', { type: suggestType, minType: suggestion.minType })}</span>{/if}
    </div>
    <label class="inline">
      {t('board.type')}
      <select value={suggestType} onchange={(e) => changeSuggestType((e.currentTarget as HTMLSelectElement).value)} disabled={blocked}>
        {#each types as ti (ti.type)}<option value={ti.type}>{ti.type}</option>{/each}
      </select>
    </label>
    <button class="primary" onclick={addSuggested} disabled={blocked}>{t('board.addSuggested', { count: suggestion.count, type: suggestion.minType })}</button>
  </div>
{/if}

{#snippet trackRow(id: string, i: number, cassetteId: string, side: string, locked: boolean)}
  {@const tr = p.tracks[id]}
  {#if tr}
    <li
      class="track"
      class:dragging={dragId === id}
      class:drop-before={dropAt && dropAt.cassetteId === cassetteId && dropAt.side === side && dropAt.index === i}
      class:missing={tr.missing}
      draggable={!blocked && !locked}
      ondragstart={(e) => dragStart(e, id)}
      ondragend={dragEnd}
      ondragover={(e) => overRow(e, cassetteId, side, i)}
      ondrop={drop}
    >
      <span class="num">{i + 1}</span>
      <button class="icon play" class:on={ui.preview === id} aria-label={ui.preview === id ? t('board.stopPreview') : t('board.preview')} title={ui.preview === id ? t('board.stopPreview') : t('board.preview')} disabled={blocked || tr.missing} onclick={() => preview(id)}>
        {#if ui.preview === id}■{:else}▶{/if}
      </button>
      <span class="meta">
        {#if editing?.kind === 'title' && editing.id === id}
          <input type="text" use:focusInput bind:value={editing.value} onblur={commitEdit} onkeydown={editKey} aria-label={t('board.trackTitle')} />
        {:else}
          <button class="link title" disabled={blocked} ondblclick={() => startEdit('title', id, tr.title)} onkeydown={(e) => e.key === 'F2' && startEdit('title', id, tr.title)} title={t('board.editHint')}>{tr.title || t('board.untitled')}</button>
        {/if}
        {#if editing?.kind === 'artist' && editing.id === id}
          <input type="text" use:focusInput bind:value={editing.value} onblur={commitEdit} onkeydown={editKey} aria-label={t('board.trackArtist')} />
        {:else}
          <button class="link artist muted" disabled={blocked} ondblclick={() => startEdit('artist', id, tr.artist)} onkeydown={(e) => e.key === 'F2' && startEdit('artist', id, tr.artist)} title={t('board.editHint')}>{tr.artist || '—'}</button>
        {/if}
      </span>
      {#if tr.missing}<span class="badge danger" title={t('board.missingTitle')}>{t('board.missing')}</span>{/if}
      {#if !cassetteId && tr.aside}<span class="badge" title={t('board.asideTitle')}>{t('board.aside')}</span>{/if}
      {#if tr.tooLong}<span class="badge danger" title={t('board.tooLongTitle')}>{t('board.tooLong')}</span>{/if}
      {#if p.normalize.enabled}<span class="gain muted" class:capped={tr.capped} title={tr.capped ? t('norm.cappedTitle') : t('norm.gain')}>{formatGain(tr.gainDb)}</span>{/if}
      <span class="dur">{formatDuration(tr.durationMs)}</span>
      <select class="move" aria-label={t('board.moveTo')} title={t('board.moveTo')} disabled={blocked || locked} onchange={(e) => moveMenu(id, (e.currentTarget as HTMLSelectElement).value, e.currentTarget as HTMLSelectElement)}>
        <option value="">⋯</option>
        <option value="up">{t('board.moveUp')}</option>
        <option value="down">{t('board.moveDown')}</option>
        {#if cassetteId}<option value="none">{t('board.unassigned')}</option>{/if}
        {#each p.cassettes as c, ci (c.id)}
          {#each SIDES as s}
            {#if !(c.id === cassetteId && s === side) && !sideOf(c, s).locked}
              <option value={`${c.id}:${s}`}>{c.label || t('board.cassetteN', { n: ci + 1 })} · {t('board.side', { side: s })}</option>
            {/if}
          {/each}
        {/each}
      </select>
      {#if cassetteId}
        <button class="icon" aria-label={t('board.removeFromSide')} title={t('board.removeFromSide')} disabled={blocked || locked} onclick={() => apply(UnassignTrack(id))}>✕</button>
      {:else}
        <button class="icon" aria-label={t('board.removeTrack')} title={t('board.removeTrack')} disabled={blocked} onclick={() => removeTrack(id)}>✕</button>
      {/if}
    </li>
  {/if}
{/snippet}

<div class="board">
  <section
    class="island unassigned"
    class:collapsed={ui.unassignedCollapsed}
    class:drop-target={ui.unassignedCollapsed && !!dragId && dropAt?.cassetteId === ''}
    ondragover={(e) => overList(e, '', '')}
    ondrop={drop}
    aria-label={t('board.unassigned')}
  >
    {#if ui.unassignedCollapsed}
      <button class="strip" aria-expanded="false" aria-label={t('board.expandUnassigned')} title={t('board.expandUnassigned')} onclick={toggleUnassigned}>
        <span aria-hidden="true">▸</span>
        <span class="vtitle">{t('board.unassigned')}</span>
        <span class="count" class:has={p.unassigned.length > 0}>{p.unassigned.length}</span>
      </button>
    {:else}
      <div class="row uhead">
        <h2>{t('board.unassigned')} <span class="muted small">({p.unassigned.length})</span></h2>
        <button class="icon" aria-expanded="true" aria-label={t('board.collapseUnassigned')} title={t('board.collapseUnassigned')} onclick={toggleUnassigned}>◂</button>
      </div>
      {#if p.unassigned.length === 0}
        <p class="muted small">{allTracks === 0 ? t('board.emptyProject') : t('board.allAssigned')}</p>
      {/if}
      <ol class="tracks" class:drop-end={dropAt && dropAt.cassetteId === '' && dropAt.index === p.unassigned.length}>
        {#each p.unassigned as id, i (id)}
          {@render trackRow(id, i, '', '', false)}
        {/each}
      </ol>
    {/if}
  </section>

  <div class="cassettes">
    <PreviewPlayer />
    {#if p.cassettes.length === 0}
      <section class="island"><p class="muted">{t('board.noCassettes')}</p></section>
    {/if}
    {#each p.cassettes as c, ci (c.id)}
      <section class="island cassette" aria-label={c.label || t('board.cassetteN', { n: ci + 1 })}>
        <div class="row chead">
          {#if editing?.kind === 'label' && editing.id === c.id}
            <input type="text" class="label-input" use:focusInput bind:value={editing.value} maxlength="100" onblur={commitEdit} onkeydown={editKey} aria-label={t('board.label')} />
          {:else}
            <button class="link cname" disabled={blocked} onclick={() => startEdit('label', c.id, c.label)} title={t('board.renameHint')}>{c.label || t('board.cassetteN', { n: ci + 1 })}</button>
          {/if}
          <select value={c.type} disabled={blocked} aria-label={t('board.type')} onchange={(e) => apply(SetCassetteType(c.id, (e.currentTarget as HTMLSelectElement).value))}>
            {#each types as ti (ti.type)}<option value={ti.type}>{ti.type}</option>{/each}
          </select>
          <div class="grow"></div>
          <button class="icon" aria-label={t('board.removeCassette')} title={t('board.removeCassette')} disabled={blocked} onclick={() => removeCassette(c)}>✕</button>
        </div>
        <div class="sides">
          {#each SIDES as s}
            {@const sv = sideOf(c, s)}
            <div class="side" class:over={sv.over} class:locked={sv.locked} ondragover={(e) => overList(e, c.id, s)} ondrop={drop} role="group" aria-label={t('board.side', { side: s })}>
              <div class="row shead">
                <strong>{t('board.side', { side: s })}</strong>
                <span class="muted small cap">{formatDuration(sv.usedMs)} / {formatDuration(sv.capacityMs)}</span>
                <div class="grow"></div>
                <label class="check small" title={t('board.lockTitle')}>
                  <input type="checkbox" checked={sv.locked} disabled={blocked} onchange={(e) => apply(SetSideLocked(c.id, s, (e.currentTarget as HTMLInputElement).checked))} />
                  {t('board.lock')}
                </label>
              </div>
              <div class="capbar" role="meter" aria-valuemin="0" aria-valuemax={sv.capacityMs} aria-valuenow={sv.usedMs} aria-label={t('board.capacity')}>
                <div class="fill" style:width="{pctUsed(sv)}%"></div>
              </div>
              <div class="small" class:error={sv.over} class:muted={!sv.over}>
                {sv.over ? t('board.overBy', { time: formatDuration(-sv.freeMs) }) : t('board.free', { time: formatDuration(sv.freeMs) })}
              </div>
              <ol class="tracks" class:drop-end={dropAt && dropAt.cassetteId === c.id && dropAt.side === s && dropAt.index === sv.trackIds.length}>
                {#each sv.trackIds as id, i (id)}
                  {@render trackRow(id, i, c.id, s, sv.locked)}
                {/each}
              </ol>
              {#if sv.trackIds.length === 0}<p class="muted small empty">{t('board.dropHere')}</p>{/if}
              <div class="row sfoot">
                <button class="primary" disabled={!canRecord(sv)} title={recordTitle(sv)} onclick={() => (ui.record = { cassetteId: c.id, side: s })}>● {t('board.record')}</button>
                {#if sv.recordedAt}<span class="ok small" title={when(sv.recordedAt)}>✓ {t('board.recorded')}</span>{/if}
              </div>
            </div>
          {/each}
        </div>
      </section>
    {/each}
  </div>
</div>

<style>
  .bar,
  .banner {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 10px 20px;
    flex-shrink: 0;
  }
  .tools {
    flex-wrap: wrap;
    gap: 8px;
  }
  .grow {
    flex: 1;
    min-width: 0;
  }
  .path {
    margin-left: 8px;
    font-size: calc(12px * var(--font-scale, 1));
  }
  .sep {
    width: 1px;
    align-self: stretch;
    background: var(--control-border);
  }
  .inline {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    margin: 0;
  }
  .small {
    font-size: calc(12px * var(--font-scale, 1));
  }
  .warnbar {
    border: 1px solid var(--warning);
  }
  .notices {
    white-space: pre-line;
  }
  .ok {
    color: var(--meter-ok);
  }
  progress {
    width: 100%;
    margin-top: 6px;
  }
  .pop-wrap {
    position: relative;
  }
  .popover {
    position: absolute;
    top: calc(100% + 6px);
    left: 0;
    z-index: 5;
    width: 280px;
    display: flex;
    flex-direction: column;
    gap: 8px;
    border: 1px solid var(--control-border);
  }
  .popover label {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 8px;
  }
  .popover input {
    width: 6em;
  }
  .popover label.check {
    justify-content: flex-start;
  }
  .popover input[type='checkbox'] {
    width: auto;
  }
  .end {
    justify-content: flex-end;
  }
  .board {
    flex: 1;
    display: flex;
    gap: var(--island-gap);
    min-height: 0;
  }
  .unassigned {
    width: 24%;
    min-width: 220px;
    max-width: 360px;
    overflow-y: auto;
  }
  .unassigned.collapsed {
    width: auto;
    min-width: 0;
    padding: 0;
    overflow: hidden;
  }
  .unassigned.drop-target {
    box-shadow: inset 0 0 0 2px var(--accent);
  }
  .uhead {
    justify-content: space-between;
    align-items: flex-start;
  }
  .strip {
    height: 100%;
    width: 36px;
    padding: 10px 0;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 10px;
    background: transparent;
    border: none;
    border-radius: inherit;
    color: inherit;
    cursor: pointer;
  }
  .strip:hover {
    background: var(--control-hover-bg);
  }
  .vtitle {
    writing-mode: vertical-rl;
    font-weight: 600;
    white-space: nowrap;
  }
  .count {
    font-size: 0.85em;
    opacity: 0.7;
  }
  .count.has {
    opacity: 1;
    color: var(--on-accent);
    background: var(--accent);
    border-radius: 999px;
    padding: 1px 6px;
  }
  .cassettes {
    flex: 1;
    overflow-y: auto;
    display: flex;
    flex-direction: column;
    gap: var(--island-gap);
    min-width: 0;
  }
  .cassette {
    flex-shrink: 0;
  }
  .chead {
    margin-bottom: 8px;
  }
  .cname {
    font-weight: 600;
    font-size: calc(15px * var(--font-scale, 1));
  }
  .label-input {
    flex: 1;
  }
  .sides {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 12px;
  }
  .side {
    display: flex;
    flex-direction: column;
    gap: 4px;
    min-width: 0;
    padding: 8px;
    border: 1px solid var(--control-border);
    border-radius: var(--radius-control);
  }
  .side.over {
    border-color: var(--danger);
  }
  .side.locked {
    background: var(--placeholder-bg);
  }
  .shead {
    gap: 8px;
  }
  .cap {
    font-variant-numeric: tabular-nums;
  }
  .check {
    display: flex;
    align-items: center;
    gap: 4px;
    margin: 0;
  }
  .capbar {
    height: 6px;
    border-radius: 3px;
    background: var(--meter-track);
    overflow: hidden;
  }
  .fill {
    height: 100%;
    background: var(--meter-ok);
  }
  .over .fill {
    background: var(--danger);
  }
  .tracks {
    list-style: none;
    margin: 4px 0 0;
    padding: 0 0 8px;
    min-height: 24px;
    display: flex;
    flex-direction: column;
    gap: 2px;
  }
  .tracks.drop-end {
    box-shadow: inset 0 -2px 0 var(--accent);
  }
  .track {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 2px 4px;
    border-radius: 6px;
    min-width: 0;
  }
  .track[draggable='true'] {
    cursor: grab;
  }
  .track:hover {
    background: var(--control-hover-bg);
  }
  .track.dragging {
    opacity: 0.4;
  }
  .track.drop-before {
    box-shadow: inset 0 2px 0 var(--accent);
  }
  .track.missing .title {
    text-decoration: line-through;
  }
  .num,
  .dur,
  .gain {
    white-space: nowrap;
    font-variant-numeric: tabular-nums;
    color: var(--text-muted);
  }
  .num {
    width: 2em;
    text-align: right;
  }
  .gain.capped {
    color: var(--warning);
  }
  .meta {
    flex: 1;
    display: flex;
    flex-direction: column;
    min-width: 0;
  }
  .meta button.link {
    padding: 0;
    height: auto;
    min-width: 0;
    text-align: left;
    color: var(--text);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    max-width: 100%;
  }
  .meta button.artist {
    color: var(--text-muted);
    font-size: calc(12px * var(--font-scale, 1));
  }
  .meta input {
    width: 100%;
  }
  .icon {
    min-width: 0;
    width: var(--control-height);
    padding: 0;
    flex-shrink: 0;
  }
  .play.on {
    color: var(--accent);
  }
  .move {
    appearance: none;
    -webkit-appearance: none;
    background-image: none;
    width: var(--control-height);
    min-width: 0;
    padding: 0;
    text-align: center;
    text-align-last: center;
    flex-shrink: 0;
  }
  .badge {
    font-size: calc(11px * var(--font-scale, 1));
    padding: 0 6px;
    border-radius: 6px;
    border: 1px solid currentColor;
    white-space: nowrap;
  }
  .badge.danger {
    color: var(--danger);
  }
  .empty {
    margin: 0;
    text-align: center;
  }
  .sfoot {
    margin-top: auto;
    gap: 8px;
  }
</style>
