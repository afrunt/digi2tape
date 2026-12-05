<script lang="ts">
  import { onDestroy, onMount, untrack } from 'svelte'
  import { OnFileDrop, OnFileDropOff } from '../../wailsjs/runtime/runtime'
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
    FillSide,
    MoveTrack,
    MoveTracks,
    OpenProject,
    PauseSide,
    Redistribute,
    ResumeSide,
    Redo,
    RemoveCassette,
    RemoveTrack,
    RemoveTracks,
    SortList,
    UnassignTrack,
    UnassignTracks,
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
  import { SIDES, apply, ask, errText, formatDuration, formatGain, hooks, previewTrack, runImport, runTrimSilence, stopPreview, ui } from '../lib/store.svelte'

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
  const usedSides = $derived(p.cassettes.flatMap((c) => [c.A, c.B]).filter((s) => s.trackIds.length > 0))
  const sidesWithTracks = $derived(usedSides.length)
  const recordedSides = $derived(usedSides.filter((s) => s.recordedAt).length)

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
    return !!(ui.ask || ui.saveAsOpen || ui.importing || ui.normalizeOpen || ui.trim || ui.record || ui.quit)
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

  async function importPaths(paths: string[], folder: boolean, target: project.Location | null = null) {
    if (!paths.length) return
    ui.importTarget = target
    try {
      const cands = await ScanSources(paths)
      // Plain files the user picked one by one import directly; a folder, a
      // cue sheet, a playlist or a source already in the project opens the picker.
      if (!folder && cands.every((c) => !c.cuePath && !c.playlist && !c.inProject && !c.folder)) await runImport(cands)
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

  // Files dropped from the OS: a drop on an unlocked side appends there,
  // anywhere else (Unassigned, a locked side) imports as usual.
  function onFileDrop(x: number, y: number, paths: string[]) {
    if (!paths.length) return
    if (blocked || dialogOpen()) {
      ui.error = t('board.dropBusy')
      return
    }
    const el = document.elementFromPoint(x, y)?.closest<HTMLElement>('[data-drop-side]')
    const cid = el?.dataset.dropCassette ?? ''
    const side = el?.dataset.dropSide ?? ''
    const c = cid ? p.cassettes.find((v) => v.id === cid) : undefined
    const sv = c && (side === 'A' || side === 'B') ? sideOf(c, side) : undefined
    const target = sv && !sv.locked ? project.Location.createFrom({ cassetteId: cid, side, index: -1 }) : null
    void importPaths(paths, false, target)
  }
  onMount(() => OnFileDrop(onFileDrop, true))
  onDestroy(() => OnFileDropOff())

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
  const onRedistribute = () => {
    if (!blocked && !dialogOpen() && p.cassettes.length) void apply(Redistribute())
  }
  const onExport = () => {
    if (!blocked && !dialogOpen() && p.cassettes.length) ui.exportOpen = true
  }
  Object.assign(hooks, { newProject: onNew, openProject: onOpen, save: onSave, close: onClose, importFiles, importFolder, undo: onUndo, redo: onRedo, redistribute: onRedistribute, exportTracks: onExport })
  onDestroy(() => {
    for (const k of ['newProject', 'openProject', 'save', 'close', 'importFiles', 'importFolder', 'undo', 'redo', 'redistribute', 'exportTracks'] as const) hooks[k] = null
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
  let dragMany: string[] = $state([])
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
    dragMany = isSel.has(id) && selected.length > 1 ? [...selected] : []
    ev.dataTransfer?.setData('text/plain', id)
    if (ev.dataTransfer) ev.dataTransfer.effectAllowed = 'move'
  }

  function dragEnd() {
    dragId = ''
    dragMany = []
    dropAt = null
  }

  function overRow(ev: DragEvent, cassetteId: string, side: string, index: number) {
    if (!dragId || lockedAt(cassetteId, side)) return
    ev.preventDefault()
    ev.stopPropagation()
    // A filtered Unassigned list only accepts drops at its end.
    if (!cassetteId && filter.trim()) {
      dropAt = { cassetteId, side, index: p.unassigned.length }
      return
    }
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
    const many = dragMany
    const to = dropAt
    dragEnd()
    if (!id || !to) return
    if (many.length) await moveMany(many, to)
    else await moveTo(id, to)
  }

  async function moveTo(id: string, to: Target) {
    const from = listOf(to.cassetteId, to.side).indexOf(id)
    let index = to.index
    // The index counts positions after the track left its own list; -1 appends.
    if (from >= 0 && from < index) index--
    if (from === index) return
    await apply(MoveTrack(id, project.Location.createFrom({ cassetteId: to.cassetteId, side: to.side, index })))
  }

  // The index counts positions after the moved tracks left the target list.
  async function moveMany(ids: string[], to: Target) {
    const list = listOf(to.cassetteId, to.side)
    const moving = new Set(ids)
    const index = to.index < 0 ? -1 : to.index - list.slice(0, to.index).filter((x) => moving.has(x)).length
    await apply(MoveTracks(ids, project.Location.createFrom({ cassetteId: to.cassetteId, side: to.side, index })))
  }

  // Keyboard alternative to dragging: "Move to…" appends to the chosen list.
  async function moveMenu(id: string, value: string, el: HTMLSelectElement) {
    el.value = ''
    if (!value) return
    if (value === 'trim') {
      ui.trim = id
      return
    }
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

  // ---- selection ----

  let selected: string[] = $state([])
  let anchor = ''
  const isSel = $derived(new Set(selected))

  // Ids that left the project drop out of the selection.
  $effect(() => {
    const tracks = p.tracks
    untrack(() => {
      if (selected.some((id) => !tracks[id])) selected = selected.filter((id) => tracks[id])
    })
  })

  function rowClick(ev: MouseEvent, id: string, rows: string[]) {
    if (blocked) return
    const el = ev.target as HTMLElement
    if (!el.closest('.sel') && el.closest('button, input, select, label')) return
    if (ev.shiftKey && anchor && rows.includes(anchor)) {
      const a = rows.indexOf(anchor)
      const b = rows.indexOf(id)
      selected = rows.slice(Math.min(a, b), Math.max(a, b) + 1)
      return
    }
    anchor = id
    if (ev.metaKey || ev.ctrlKey) selected = isSel.has(id) ? selected.filter((x) => x !== id) : [...selected, id]
    else selected = selected.length === 1 && selected[0] === id ? [] : [id]
  }

  const clearSelection = () => {
    selected = []
    anchor = ''
  }
  const selOnSide = $derived(selected.filter((id) => locate(id)?.cassetteId))

  async function selMove(value: string, el: HTMLSelectElement) {
    el.value = ''
    if (!value || !selected.length) return
    const [cassetteId, side] = value === 'none' ? ['', ''] : value.split(':')
    if (await apply(MoveTracks(selected, project.Location.createFrom({ cassetteId, side, index: -1 })))) clearSelection()
  }

  async function selAside() {
    if (selOnSide.length && (await apply(UnassignTracks(selOnSide)))) clearSelection()
  }

  async function selRemove(ids: string[] = selected) {
    if (!ids.length) return
    const choice = await ask({
      title: t('board.removeTracksTitle'),
      message: t('board.removeTracksText', { count: ids.length }),
      buttons: [
        { id: 'cancel', label: t('cancel') },
        { id: 'remove', label: t('remove'), kind: 'danger' },
      ],
      cancel: 'cancel',
    })
    if (choice === 'remove' && (await apply(RemoveTracks(ids)))) clearSelection()
  }

  // ---- sort, filter, fill ----

  let filter = $state('')
  const visibleUnassigned = $derived.by(() => {
    const q = filter.trim().toLowerCase()
    if (!q) return p.unassigned
    return p.unassigned.filter((id) => {
      const tr = p.tracks[id]
      return !!tr && [tr.title, tr.artist, tr.album].some((v) => (v || '').toLowerCase().includes(q))
    })
  })

  const SORT_KEYS = ['title', 'artist', 'album', 'duration', 'source'] as const

  async function sortMenu(cassetteId: string, side: string, el: HTMLSelectElement) {
    const v = el.value
    el.value = ''
    if (!v) return
    const [key, dir] = v.split(':')
    await apply(SortList(cassetteId, side, key, dir === 'desc'))
  }

  // Same rule as layout.FillSide: pending Unassigned tracks, first fit.
  function fitCount(sv: main.SideView): number {
    let free = sv.freeMs
    let empty = sv.trackIds.length === 0
    let n = 0
    for (const id of p.unassigned) {
      const tr = p.tracks[id]
      if (!tr || tr.aside) continue
      const cost = (empty ? p.timing.leadInMs : p.timing.gapMs) + tr.playMs
      if (cost <= free) {
        free -= cost
        empty = false
        n++
      }
    }
    return n
  }

  async function fill(cassetteId: string, side: string) {
    if (blocked) return
    try {
      const r = await FillSide(cassetteId, side)
      ui.project = r.project
      ui.error = ''
      ui.notices = [...ui.notices, t('board.filled', { count: r.added })]
    } catch (e) {
      ui.error = errText(e)
    }
  }

  function startMs(list: string[], i: number): number {
    let ms = p.timing.leadInMs
    for (let k = 0; k < i; k++) ms += (p.tracks[list[k]]?.playMs ?? 0) + p.timing.gapMs
    return ms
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
    if (dialogOpen() || editing) return
    const tgt = ev.target as HTMLElement
    if (tgt instanceof HTMLInputElement || tgt instanceof HTMLTextAreaElement || tgt instanceof HTMLSelectElement) return
    if (ui.preview && ev.key === ' ') {
      ev.preventDefault()
      void togglePause()
    } else if (ev.key === 'Escape' && ui.preview) {
      ev.preventDefault()
      void stopPreview()
    } else if (ev.key === 'Escape' && selected.length) {
      ev.preventDefault()
      clearSelection()
    } else if ((ev.key === 'Delete' || ev.key === 'Backspace') && selected.length && !blocked) {
      ev.preventDefault()
      if (selOnSide.length) void selAside()
      else void selRemove()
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
  <span class="muted">{t('board.summary', { tracks: allTracks, time: formatDuration(p.totalMs), cassettes: p.cassettes.length })}{#if sidesWithTracks}{t('board.recordedSides', { done: recordedSides, total: sidesWithTracks })}{/if}</span>
</div>

{#if ui.job?.kind === 'import' || ui.job?.kind === 'trim'}
  <div class="island banner">
    <div class="grow">
      {t(ui.job.kind === 'trim' ? 'trim.progress' : 'board.importing', { title: ui.job.label })} {jobPct !== null ? `${jobPct}%` : ''}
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

{#snippet trackRow(id: string, i: number, cassetteId: string, side: string, locked: boolean, rows: string[])}
  {@const tr = p.tracks[id]}
  {#if tr}
    <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
    <li
      class="track"
      class:selected={isSel.has(id)}
      class:dragging={dragId === id || (dragMany.length > 0 && isSel.has(id))}
      onclick={(e) => rowClick(e, id, rows)}
      class:drop-before={dropAt && dropAt.cassetteId === cassetteId && dropAt.side === side && dropAt.index === i}
      class:missing={tr.missing}
      draggable={!blocked && !locked}
      ondragstart={(e) => dragStart(e, id)}
      ondragend={dragEnd}
      ondragover={(e) => overRow(e, cassetteId, side, i)}
      ondrop={drop}
    >
      <button class="sel num" aria-pressed={isSel.has(id)} title={t('board.selectHint')} disabled={blocked}>{i + 1}</button>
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
      {#if tr.trimmed}<span class="badge" title={t('board.trimmedTitle', { time: formatDuration(tr.durationMs) })}>{t('board.trimmed')}</span>{/if}
      {#if tr.tooLong}<span class="badge danger" title={t('board.tooLongTitle')}>{t('board.tooLong')}</span>{/if}
      {#if p.normalize.enabled}<span class="gain muted" class:capped={tr.capped} title={tr.capped ? t('norm.cappedTitle') : t('norm.gain')}>{formatGain(tr.gainDb)}</span>{/if}
      <span class="dur" title={cassetteId ? t('board.startsAt', { time: formatDuration(startMs(rows, i)) }) : undefined}>{formatDuration(tr.playMs)}</span>
      <select class="move" aria-label={t('board.moveTo')} title={t('board.moveTo')} disabled={blocked || locked} onchange={(e) => moveMenu(id, (e.currentTarget as HTMLSelectElement).value, e.currentTarget as HTMLSelectElement)}>
        <option value="">⋯</option>
        <option value="up">{t('board.moveUp')}</option>
        <option value="down">{t('board.moveDown')}</option>
        <option value="trim">{t('trim.open')}</option>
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

{#snippet sortSelect(cassetteId: string, side: string, disabled: boolean)}
  <select class="sort" aria-label={t('board.sort')} title={t('board.sort')} {disabled} onchange={(e) => sortMenu(cassetteId, side, e.currentTarget as HTMLSelectElement)}>
    <option value="">⇅</option>
    {#each SORT_KEYS as k}
      <option value={`${k}:asc`}>{t(`board.sortBy.${k}`)} ↑</option>
      <option value={`${k}:desc`}>{t(`board.sortBy.${k}`)} ↓</option>
    {/each}
  </select>
{/snippet}

{#if selected.length}
  <div class="island banner selbar" role="toolbar" aria-label={t('board.selection')}>
    <strong>{t('board.selected', { count: selected.length })}</strong>
    <div class="grow"></div>
    <select aria-label={t('board.moveTo')} disabled={blocked} onchange={(e) => selMove((e.currentTarget as HTMLSelectElement).value, e.currentTarget as HTMLSelectElement)}>
      <option value="">{t('board.moveTo')}</option>
      <option value="none">{t('board.unassigned')}</option>
      {#each p.cassettes as c, ci (c.id)}
        {#each SIDES as s}
          {#if !sideOf(c, s).locked}<option value={`${c.id}:${s}`}>{c.label || t('board.cassetteN', { n: ci + 1 })} · {t('board.side', { side: s })}</option>{/if}
        {/each}
      {/each}
    </select>
    <button disabled={blocked} title={t('trim.silenceHint')} onclick={() => runTrimSilence([...selected])}>{t('trim.silence')}</button>
    {#if selOnSide.length}<button disabled={blocked} onclick={selAside}>{t('board.setAside')}</button>{/if}
    <button class="danger" disabled={blocked} onclick={() => selRemove()}>{t('board.removeSelected')}</button>
    <button onclick={clearSelection}>{t('board.clearSelection')}</button>
  </div>
{/if}

<div class="board">
  <section
    class="island unassigned"
    class:collapsed={ui.unassignedCollapsed}
    class:drop-target={ui.unassignedCollapsed && !!dragId && dropAt?.cassetteId === ''}
    ondragover={(e) => overList(e, '', '')}
    ondrop={drop}
    style="--wails-drop-target: drop"
    data-drop-side=""
    data-drop-cassette=""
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
        <div class="grow"></div>
        {@render sortSelect('', '', blocked || p.unassigned.length < 2)}
        <button class="icon" aria-expanded="true" aria-label={t('board.collapseUnassigned')} title={t('board.collapseUnassigned')} onclick={toggleUnassigned}>◂</button>
      </div>
      {#if p.unassigned.length === 0}
        <p class="muted small">{allTracks === 0 ? t('board.emptyProject') : t('board.allAssigned')}</p>
      {:else}
        <input class="filter" type="search" bind:value={filter} placeholder={t('board.filter')} aria-label={t('board.filter')} />
      {/if}
      <ol class="tracks" class:drop-end={dropAt && dropAt.cassetteId === '' && dropAt.index === p.unassigned.length}>
        {#each visibleUnassigned as id (id)}
          {@render trackRow(id, p.unassigned.indexOf(id), '', '', false, visibleUnassigned)}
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
            <div class="side" class:over={sv.over} class:locked={sv.locked} style="--wails-drop-target: drop" data-drop-cassette={c.id} data-drop-side={s} ondragover={(e) => overList(e, c.id, s)} ondrop={drop} role="group" aria-label={t('board.side', { side: s })}>
              <div class="row shead">
                <strong>{t('board.side', { side: s })}</strong>
                <span class="muted small cap">{formatDuration(sv.usedMs)} / {formatDuration(sv.capacityMs)}</span>
                <div class="grow"></div>
                {@render sortSelect(c.id, s, blocked || sv.locked || sv.trackIds.length < 2)}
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
                  {@render trackRow(id, i, c.id, s, sv.locked, sv.trackIds)}
                {/each}
              </ol>
              {#if sv.trackIds.length === 0}<p class="muted small empty">{t('board.dropHere')}</p>{/if}
              <div class="row sfoot">
                <button class="primary" disabled={!canRecord(sv)} title={recordTitle(sv)} onclick={() => (ui.record = { cassetteId: c.id, side: s })}>● {t('board.record')}</button>
                {#if sv.recordedAt}<span class="ok small" title={when(sv.recordedAt)}>✓ {t('board.recorded')}</span>{/if}
                <div class="grow"></div>
                {#if !sv.locked && sv.freeMs > 0}
                  {@const n = fitCount(sv)}
                  {#if n > 0}<button class="small" disabled={blocked} title={t('board.fillTitle', { count: n })} onclick={() => fill(c.id, s)}>{t('board.fill')}</button>{/if}
                {/if}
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
  :global(.wails-drop-target-active) {
    outline: 2px dashed var(--accent);
    outline-offset: -2px;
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
  .sel {
    padding: 0 2px;
    border: none;
    background: none;
    color: inherit;
    font: inherit;
    cursor: pointer;
  }
  .track.selected {
    background: color-mix(in srgb, var(--accent) 22%, transparent);
  }
  .sort {
    width: auto;
  }
  .filter {
    margin-bottom: 6px;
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
