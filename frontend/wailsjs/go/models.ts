export namespace audio {
	
	export class ChannelLevel {
	    peakDb: number;
	    rmsDb: number;
	    clip: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ChannelLevel(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.peakDb = source["peakDb"];
	        this.rmsDb = source["rmsDb"];
	        this.clip = source["clip"];
	    }
	}
	export class Device {
	    id: string;
	    name: string;
	    isDefault: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Device(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.isDefault = source["isDefault"];
	    }
	}

}

export namespace convert {
	
	export class Range {
	    StartFrame: number;
	    EndFrame: number;
	
	    static createFrom(source: any = {}) {
	        return new Range(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.StartFrame = source["StartFrame"];
	        this.EndFrame = source["EndFrame"];
	    }
	}

}

export namespace jcard {
	
	export class Options {
	    tracklist: tracklist.Options;
	    tapeType: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Options(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.tracklist = this.convertValues(source["tracklist"], tracklist.Options);
	        this.tapeType = source["tapeType"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace main {
	
	export class SideView {
	    trackIds: string[];
	    locked: boolean;
	    // Go type: time
	    recordedAt?: any;
	    usedMs: number;
	    capacityMs: number;
	    freeMs: number;
	    over: boolean;
	    missing: number;
	
	    static createFrom(source: any = {}) {
	        return new SideView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.trackIds = source["trackIds"];
	        this.locked = source["locked"];
	        this.recordedAt = this.convertValues(source["recordedAt"], null);
	        this.usedMs = source["usedMs"];
	        this.capacityMs = source["capacityMs"];
	        this.freeMs = source["freeMs"];
	        this.over = source["over"];
	        this.missing = source["missing"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class CassetteView {
	    id: string;
	    label: string;
	    type: string;
	    A: SideView;
	    B: SideView;
	
	    static createFrom(source: any = {}) {
	        return new CassetteView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.label = source["label"];
	        this.type = source["type"];
	        this.A = this.convertValues(source["A"], SideView);
	        this.B = this.convertValues(source["B"], SideView);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Suggestion {
	    tracks: number;
	    ms: number;
	    count: number;
	    type: string;
	    ok: boolean;
	    minType: string;
	
	    static createFrom(source: any = {}) {
	        return new Suggestion(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.tracks = source["tracks"];
	        this.ms = source["ms"];
	        this.count = source["count"];
	        this.type = source["type"];
	        this.ok = source["ok"];
	        this.minType = source["minType"];
	    }
	}
	export class TrackView {
	    id: string;
	    file: string;
	    title: string;
	    artist: string;
	    album: string;
	    durationMs: number;
	    // Go type: project
	    source: any;
	    // Go type: project
	    loudness: any;
	    aside?: boolean;
	    trimStartMs?: number;
	    trimEndMs?: number;
	    fadeInMs?: number;
	    fadeOutMs?: number;
	    missing: boolean;
	    tooLong: boolean;
	    gainDb: number;
	    capped: boolean;
	    playMs: number;
	    trimmed: boolean;
	
	    static createFrom(source: any = {}) {
	        return new TrackView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.file = source["file"];
	        this.title = source["title"];
	        this.artist = source["artist"];
	        this.album = source["album"];
	        this.durationMs = source["durationMs"];
	        this.source = this.convertValues(source["source"], null);
	        this.loudness = this.convertValues(source["loudness"], null);
	        this.aside = source["aside"];
	        this.trimStartMs = source["trimStartMs"];
	        this.trimEndMs = source["trimEndMs"];
	        this.fadeInMs = source["fadeInMs"];
	        this.fadeOutMs = source["fadeOutMs"];
	        this.missing = source["missing"];
	        this.tooLong = source["tooLong"];
	        this.gainDb = source["gainDb"];
	        this.capped = source["capped"];
	        this.playMs = source["playMs"];
	        this.trimmed = source["trimmed"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ProjectView {
	    open: boolean;
	    dir: string;
	    name: string;
	    dirty: boolean;
	    canUndo: boolean;
	    canRedo: boolean;
	    timing: tape.Timing;
	    balanceSides: boolean;
	    normalize: project.Normalize;
	    tracks: Record<string, TrackView>;
	    cassettes: CassetteView[];
	    unassigned: string[];
	    totalMs: number;
	    suggestion?: Suggestion;
	    notices: string[];
	
	    static createFrom(source: any = {}) {
	        return new ProjectView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.open = source["open"];
	        this.dir = source["dir"];
	        this.name = source["name"];
	        this.dirty = source["dirty"];
	        this.canUndo = source["canUndo"];
	        this.canRedo = source["canRedo"];
	        this.timing = this.convertValues(source["timing"], tape.Timing);
	        this.balanceSides = source["balanceSides"];
	        this.normalize = this.convertValues(source["normalize"], project.Normalize);
	        this.tracks = this.convertValues(source["tracks"], TrackView, true);
	        this.cassettes = this.convertValues(source["cassettes"], CassetteView);
	        this.unassigned = source["unassigned"];
	        this.totalMs = source["totalMs"];
	        this.suggestion = this.convertValues(source["suggestion"], Suggestion);
	        this.notices = source["notices"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class FillResult {
	    project: ProjectView;
	    added: number;
	
	    static createFrom(source: any = {}) {
	        return new FillResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.project = this.convertValues(source["project"], ProjectView);
	        this.added = source["added"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ImportResult {
	    project: ProjectView;
	    imported: number;
	    messages: string[];
	
	    static createFrom(source: any = {}) {
	        return new ImportResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.project = this.convertValues(source["project"], ProjectView);
	        this.imported = source["imported"];
	        this.messages = source["messages"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class NormalizeLimits {
	    min: number;
	    max: number;
	    default: number;
	    peakCeiling: number;
	
	    static createFrom(source: any = {}) {
	        return new NormalizeLimits(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.min = source["min"];
	        this.max = source["max"];
	        this.default = source["default"];
	        this.peakCeiling = source["peakCeiling"];
	    }
	}
	
	export class SideState {
	    kind: string;
	    playing: boolean;
	    paused: boolean;
	    posMs: number;
	    totalMs: number;
	    position: sideplayer.Position;
	    levels: audio.ChannelLevel[];
	    underruns: number;
	    monitor: boolean;
	    trackId: string;
	    monitorUnderruns: number;
	    cassetteId: string;
	    side: string;
	
	    static createFrom(source: any = {}) {
	        return new SideState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.playing = source["playing"];
	        this.paused = source["paused"];
	        this.posMs = source["posMs"];
	        this.totalMs = source["totalMs"];
	        this.position = this.convertValues(source["position"], sideplayer.Position);
	        this.levels = this.convertValues(source["levels"], audio.ChannelLevel);
	        this.underruns = source["underruns"];
	        this.monitor = source["monitor"];
	        this.trackId = source["trackId"];
	        this.monitorUnderruns = source["monitorUnderruns"];
	        this.cassetteId = source["cassetteId"];
	        this.side = source["side"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class SilenceResult {
	    trimStartMs: number;
	    trimEndMs: number;
	    silent: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SilenceResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.trimStartMs = source["trimStartMs"];
	        this.trimEndMs = source["trimEndMs"];
	        this.silent = source["silent"];
	    }
	}
	
	export class TapeInfo {
	    type: string;
	    sideMs: number;
	
	    static createFrom(source: any = {}) {
	        return new TapeInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.type = source["type"];
	        this.sideMs = source["sideMs"];
	    }
	}
	
	export class TrimResult {
	    project: ProjectView;
	    trimmed: number;
	    messages: string[];
	
	    static createFrom(source: any = {}) {
	        return new TrimResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.project = this.convertValues(source["project"], ProjectView);
	        this.trimmed = source["trimmed"];
	        this.messages = source["messages"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace project {
	
	export class Location {
	    cassetteId: string;
	    side: string;
	    index: number;
	
	    static createFrom(source: any = {}) {
	        return new Location(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cassetteId = source["cassetteId"];
	        this.side = source["side"];
	        this.index = source["index"];
	    }
	}
	export class Normalize {
	    enabled: boolean;
	    targetLufs: number;
	
	    static createFrom(source: any = {}) {
	        return new Normalize(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.targetLufs = source["targetLufs"];
	    }
	}
	export class RecentEntry {
	    path: string;
	    name: string;
	    // Go type: time
	    lastOpened: any;
	    available: boolean;
	
	    static createFrom(source: any = {}) {
	        return new RecentEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.name = source["name"];
	        this.lastOpened = this.convertValues(source["lastOpened"], null);
	        this.available = source["available"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Trim {
	    trimStartMs?: number;
	    trimEndMs?: number;
	    fadeInMs?: number;
	    fadeOutMs?: number;
	
	    static createFrom(source: any = {}) {
	        return new Trim(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.trimStartMs = source["trimStartMs"];
	        this.trimEndMs = source["trimEndMs"];
	        this.fadeInMs = source["fadeInMs"];
	        this.fadeOutMs = source["fadeOutMs"];
	    }
	}

}

export namespace scan {
	
	export class Candidate {
	    key: string;
	    path: string;
	    cuePath: string;
	    cueTrack: number;
	    title: string;
	    artist: string;
	    album: string;
	    trackNo: number;
	    durationMs: number;
	    range: convert.Range;
	    group: string;
	    error: string;
	    playlist: string;
	    order: number;
	    inProject: boolean;
	    folder: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Candidate(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.path = source["path"];
	        this.cuePath = source["cuePath"];
	        this.cueTrack = source["cueTrack"];
	        this.title = source["title"];
	        this.artist = source["artist"];
	        this.album = source["album"];
	        this.trackNo = source["trackNo"];
	        this.durationMs = source["durationMs"];
	        this.range = this.convertValues(source["range"], convert.Range);
	        this.group = source["group"];
	        this.error = source["error"];
	        this.playlist = source["playlist"];
	        this.order = source["order"];
	        this.inProject = source["inProject"];
	        this.folder = source["folder"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace settings {
	
	export class Window {
	    x: number;
	    y: number;
	    w: number;
	    h: number;
	    maximised: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Window(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.x = source["x"];
	        this.y = source["y"];
	        this.w = source["w"];
	        this.h = source["h"];
	        this.maximised = source["maximised"];
	    }
	}
	export class Settings {
	    outputDeviceName: string;
	    monitorDeviceName: string;
	    previewDeviceName: string;
	    language: string;
	    theme: string;
	    fontScale: number;
	    window?: Window;
	    lastImportDir?: string;
	    lastProjectDir?: string;
	    defaultTape: string;
	    countdownOn: boolean;
	    countdownSec: number;
	    unassignedCollapsed?: boolean;
	    export: tracklist.Options;
	    jcardTapeType: boolean;
	    toneHz: number;
	    toneDbfs: number;
	    outputTrimDb: number;
	
	    static createFrom(source: any = {}) {
	        return new Settings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.outputDeviceName = source["outputDeviceName"];
	        this.monitorDeviceName = source["monitorDeviceName"];
	        this.previewDeviceName = source["previewDeviceName"];
	        this.language = source["language"];
	        this.theme = source["theme"];
	        this.fontScale = source["fontScale"];
	        this.window = this.convertValues(source["window"], Window);
	        this.lastImportDir = source["lastImportDir"];
	        this.lastProjectDir = source["lastProjectDir"];
	        this.defaultTape = source["defaultTape"];
	        this.countdownOn = source["countdownOn"];
	        this.countdownSec = source["countdownSec"];
	        this.unassignedCollapsed = source["unassignedCollapsed"];
	        this.export = this.convertValues(source["export"], tracklist.Options);
	        this.jcardTapeType = source["jcardTapeType"];
	        this.toneHz = source["toneHz"];
	        this.toneDbfs = source["toneDbfs"];
	        this.outputTrimDb = source["outputTrimDb"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace sideplayer {
	
	export class Position {
	    index: number;
	    inTrack: boolean;
	    offsetMs: number;
	    trackLeftMs: number;
	    leftMs: number;
	
	    static createFrom(source: any = {}) {
	        return new Position(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.index = source["index"];
	        this.inTrack = source["inTrack"];
	        this.offsetMs = source["offsetMs"];
	        this.trackLeftMs = source["trackLeftMs"];
	        this.leftMs = source["leftMs"];
	    }
	}

}

export namespace tape {
	
	export class Timing {
	    leadInMs: number;
	    gapMs: number;
	    tailMarginMs: number;
	
	    static createFrom(source: any = {}) {
	        return new Timing(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.leadInMs = source["leadInMs"];
	        this.gapMs = source["gapMs"];
	        this.tailMarginMs = source["tailMarginMs"];
	    }
	}

}

export namespace tracklist {
	
	export class Options {
	    includeArtist: boolean;
	    numbering: string;
	    header: boolean;
	    labels: boolean;
	    trackDurations: boolean;
	    trackNumbers: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Options(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.includeArtist = source["includeArtist"];
	        this.numbering = source["numbering"];
	        this.header = source["header"];
	        this.labels = source["labels"];
	        this.trackDurations = source["trackDurations"];
	        this.trackNumbers = source["trackNumbers"];
	    }
	}

}

