import { t } from './i18n.svelte'
import { ClipboardGetText, EventsOn } from '../../wailsjs/runtime/runtime'
import { main, project, scan } from '../../wailsjs/go/models'
import { ImportCandidates, PreviewTrack, StopSide, TrimSilence } from '../../wailsjs/go/main/App'

export interface JobProgress {
  kind: 'import' | 'saveAs' | 'trim'
  done: number
  total: number
  label: string
}
export interface QuitRequest {
  dirty: boolean
  playing: boolean
  job: boolean
}
export interface SideEnd {
  kind: 'side' | 'preview' | 'tone'
  cassetteId: string
  side: string
  finished: boolean
  posMs: number
  error: string
}

export interface AskButton {
  id: string
  label: string
  kind?: 'primary' | 'danger'
}
export interface AskRequest {
  title: string
  message: string
  buttons: AskButton[]
  // Chosen on Escape and when another question is already open; also focused first.
  cancel: string
}

export const ui = $state({
  ask: null as AskRequest | null,
  project: null as main.ProjectView | null,
  error: '',
  // Import, Save As or Trim silence progress; null when no such job runs.
  job: null as JobProgress | null,
  saveAsOpen: false,
  // Candidates waiting in the import dialog, or null.
  importing: null as scan.Candidate[] | null,
  // Side the pending import was dropped on; null places tracks as usual.
  importTarget: null as project.Location | null,
  normalizeOpen: false,
  // Track open in the trim dialog, or ''.
  trim: '',
  exportOpen: false,
  timingOpen: false,
  // Side shown in the record window, or null.
  record: null as { cassetteId: string; side: 'A' | 'B' } | null,
  // Track being previewed (single-track playback), or ''.
  preview: '',
  // The last track started for listening; the player replays it when idle.
  lastPreview: '',
  startCreating: false,
  quit: null as QuitRequest | null,
  // The last end of side playback, for the record window.
  sideEnd: null as SideEnd | null,
  warning: '',
  // One-time messages shown as dismissable banners on the board.
  notices: [] as string[],
  // The Unassigned panel is folded to a strip (saved in the settings).
  unassignedCollapsed: false,
})

export const SIDES = ['A', 'B'] as const

let wired = false

export function wireEvents() {
  if (wired) return
  wired = true
  EventsOn('error', (m: string) => {
    ui.error = m
  })
  EventsOn('warning', (m: string) => {
    ui.warning = m
  })
  EventsOn('monitor-stopped', (m: string) => {
    ui.warning = m
  })
  EventsOn('progress', (j: JobProgress) => {
    ui.job = j
  })
  EventsOn('side-end', (e: SideEnd) => {
    if (e.kind === 'preview') {
      ui.preview = ''
      if (e.error) ui.error = e.error
      else if (e.finished) hooks.previewFinished?.()
    }
    ui.sideEnd = e
  })
  EventsOn('menu:new', () => hooks.newProject?.())
  EventsOn('menu:open', () => hooks.openProject?.())
  EventsOn('menu:save', () => hooks.save?.())
  EventsOn('menu:close', () => hooks.close?.())
  EventsOn('menu:importFiles', () => hooks.importFiles?.())
  EventsOn('menu:importFolder', () => hooks.importFolder?.())
  EventsOn('menu:redistribute', () => hooks.redistribute?.())
  EventsOn('menu:export', () => hooks.exportTracks?.())
  EventsOn('menu:undo', () => stepEdit(true))
  EventsOn('menu:redo', () => stepEdit(false))
  EventsOn('menu:cut', () => document.execCommand('cut'))
  EventsOn('menu:copy', () => document.execCommand('copy'))
  EventsOn('menu:selectAll', () => document.execCommand('selectAll'))
  EventsOn('menu:paste', () => {
    if (!textField()) return
    ClipboardGetText()
      .then((s) => document.execCommand('insertText', false, s))
      .catch(() => {})
  })
  EventsOn('menu:saveAs', () => {
    if (ui.project && !ui.job) ui.saveAsOpen = true
  })
  EventsOn('quit-request', (q: QuitRequest) => {
    ui.quit = q
  })
}

// previewTrack starts listening to a track from fromMs into its play range;
// any running preview is replaced. A trim overrides the saved one.
export async function previewTrack(id: string, fromMs = 0, trim: project.Trim | null = null): Promise<boolean> {
  try {
    // A null trim is accepted by the Go *Trim parameter.
    await PreviewTrack(id, fromMs, trim as project.Trim)
    ui.preview = id
    ui.lastPreview = id
    return true
  } catch (e) {
    ui.error = errText(e)
    return false
  }
}

// runTrimSilence trims the leading and trailing silence of the tracks in the
// background. Skipped tracks and a cancel are reported as notices.
export async function runTrimSilence(ids: string[]) {
  ui.job = { kind: 'trim', done: 0, total: ids.length, label: '' }
  try {
    const r = await TrimSilence(ids)
    ui.project = r.project
    ui.error = ''
    ui.notices = [...ui.notices, t('trim.done', { count: r.trimmed }), ...r.messages]
  } catch (e) {
    ui.error = errText(e)
  } finally {
    ui.job = null
  }
}

export async function stopPreview() {
  await StopSide()
  ui.preview = ''
}

// Set by the screens; menu events call them.
export const hooks: {
  newProject: (() => void) | null
  openProject: (() => void) | null
  save: (() => void) | null
  close: (() => void) | null
  importFiles: (() => void) | null
  importFolder: (() => void) | null
  undo: (() => void) | null
  redo: (() => void) | null
  redistribute: (() => void) | null
  exportTracks: (() => void) | null
  // Called when a preview plays to its end.
  previewFinished: (() => void) | null
} = { newProject: null, openProject: null, save: null, close: null, importFiles: null, importFolder: null, undo: null, redo: null, redistribute: null, exportTracks: null, previewFinished: null }

const typedInputs = new Set(['text', 'search', 'number', 'email', 'url', 'tel', 'password'])

function textField(): boolean {
  const e = document.activeElement
  return e instanceof HTMLTextAreaElement || (e instanceof HTMLInputElement && typedInputs.has(e.type))
}

// A text field keeps its own undo history only after its value changed since it
// got focus; otherwise (and when the native undo does nothing) the project steps.
const focusValue = new WeakMap<Element, string>()
if (typeof document !== 'undefined') {
  document.addEventListener('focusin', (ev) => {
    const t = ev.target
    if (t instanceof HTMLInputElement || t instanceof HTMLTextAreaElement) focusValue.set(t, t.value)
  })
}

function fieldEdited(): boolean {
  const e = document.activeElement
  return textField() && (e as HTMLInputElement).value !== focusValue.get(e as Element)
}

function stepEdit(undo: boolean) {
  if (fieldEdited() && document.execCommand(undo ? 'undo' : 'redo')) return
  ;(undo ? hooks.undo : hooks.redo)?.()
}

let askResolve: ((id: string) => void) | null = null

// window.confirm shows nothing in the macOS webview, so confirmations use an
// in-app modal. A second question while one is open resolves to its cancel id.
export function ask(req: AskRequest): Promise<string> {
  if (ui.ask) return Promise.resolve(req.cancel)
  return new Promise((resolve) => {
    askResolve = resolve
    ui.ask = req
  })
}

export function answerAsk(id: string) {
  const r = askResolve
  askResolve = null
  ui.ask = null
  r?.(id)
}

export function errText(e: unknown): string {
  if (typeof e === 'string') return e
  if (e instanceof Error) return e.message
  return String(e)
}

// apply runs a binding that returns the project view and shows its error.
// The view is applied even when the call failed, so the board stays current.
export async function apply(call: Promise<main.ProjectView>): Promise<boolean> {
  try {
    ui.project = await call
    ui.error = ''
    return true
  } catch (e) {
    ui.error = errText(e)
    return false
  }
}

// formatClock is HH:mm:SS with hours always shown.
export function formatClock(ms: number): string {
  const total = Math.floor(Math.max(0, ms) / 1000)
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${pad(Math.floor(total / 3600))}:${pad(Math.floor((total % 3600) / 60))}:${pad(total % 60)}`
}

export function formatDuration(ms: number): string {
  const neg = ms < 0
  const total = Math.floor(Math.abs(ms) / 1000)
  const h = Math.floor(total / 3600)
  const m = Math.floor((total % 3600) / 60)
  const s = total % 60
  const pad = (n: number) => String(n).padStart(2, '0')
  return (neg ? '−' : '') + (h > 0 ? `${h}:${pad(m)}:${pad(s)}` : `${pad(m)}:${pad(s)}`)
}

export function formatGain(db: number): string {
  const v = Math.round(db * 10) / 10
  return (v > 0 ? '+' : v < 0 ? '−' : '±') + Math.abs(v).toFixed(1) + ' ' + t('unit.db')
}

// runImport converts the candidates in the background. Failures and a cancel
// are reported as notices; the tracks already converted stay.
export async function runImport(cands: scan.Candidate[]): Promise<boolean> {
  ui.job = { kind: 'import', done: 0, total: 1, label: '' }
  try {
    // A null target is accepted by the Go *Location parameter.
    const r = await ImportCandidates(cands, ui.importTarget as project.Location)
    ui.project = r.project
    ui.error = ''
    ui.notices = [...ui.notices, ...r.messages]
    return true
  } catch (e) {
    ui.error = errText(e)
    return false
  } finally {
    ui.job = null
  }
}
