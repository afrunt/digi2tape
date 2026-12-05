<img src="build/appicon.png" alt="digi2tape icon" width="96">

# digi2tape

**Record your digital music onto audio cassettes.**

**[⬇ Download](https://github.com/afrunt/digi2tape/releases)** for macOS, Windows and Linux.

English (US) · [Українська](#digi2tape-українська)

![digi2tape main window](docs/screenshot.png)

## Make a mixtape again

Remember picking songs for a tape, timing every side so the last song would not be cut off, and setting the level so it would not hiss or distort? digi2tape does the arithmetic for you. Pick the music from your files, choose the cassettes, and digi2tape lays the tracks out over side A and side B, evens out their loudness and plays each side to your deck from start to finish while you press REC.

digi2tape is the sibling of [tape2digi](https://github.com/afrunt/tape2digi), which goes the other way: from cassettes to digital files. It is free, needs no account and keeps everything on your computer.

## What you need

* A cassette deck that records, with a **line in** (two RCA sockets) or a microphone/line socket.
* A cable from your computer's **line out** or **headphone** socket to the deck, or a small **USB audio interface**.
* Headphones on a second output if you want to listen along while recording (optional).
* digi2tape for your computer: macOS, Windows or Linux, from the [Releases page](https://github.com/afrunt/digi2tape/releases).

Tip: play the **Test tone** in the record window and set the deck's recording level so its meters show about 0 dB (or the mark your deck recommends). Then every side is recorded at the same level.

## How it works

1. **Start a project** for your tape set: give it a name and a folder.
2. **Import the music**: files or a whole folder. For a CUE sheet or a FLAC album with an embedded cue, choose the tracks you want.
3. **Add cassettes** (C46, C60, C90, C100 or C110). digi2tape fills side A and side B in order; if the music does not fit, it suggests how many more cassettes to add.
4. **Arrange** the sides: drag tracks, rename them, lock a finished side; **Loudness** (on in new projects) makes all tracks sound equally loud.
5. **Record**: open a side, choose the output to the deck, press REC on the deck, then **Start** (or switch on the countdown and press REC while it runs), and wait. digi2tape plays the lead-in silence, the tracks with gaps between them and stops at the end of the side.

## What digi2tape does for you

* **Imports what you have**: MP3, WAV, FLAC, Ogg Vorbis, CUE + audio and FLAC albums with an embedded cue sheet, single files or whole folders.
* **Keeps one clean format**: every track is converted once to WAV 44.1 kHz / 16-bit, so playback to tape is simple and gapless.
* **Fits the music to the tape**: knows the length of each cassette type, keeps a lead-in, gaps between tracks and spare tape at the end, and shows how full every side is.
* **Splits tracks over sides by itself**, keeping your order and filling each side before moving on to the next, and offers to add cassettes when the tracks do not fit.
* **Evens out loudness** across all tracks on all cassettes, without changing your files.
* **Plays a side to the deck** with an optional countdown, level meters, a test tone and an optional monitor on headphones.
* **Lets you change your mind**: nearly every edit can be undone, and nothing is written until you press **Save**.

## Why digi2tape

* **Made for cassettes**: side lengths, leader tape, gaps and tape margin are built in, so a side never runs out before the last song ends.
* **Non-destructive**: loudness is applied while playing; the imported tracks stay as they are.
* **Private**: no account, no network access, everything stays on your computer.
* **Works the same on macOS, Windows and Linux**, in a dark or light look, in English or Ukrainian.

## Using digi2tape

### Projects

* On launch choose **New project** (a name and a new or empty folder), **Open project** or a project from the recent list. In a project, **Home** returns to the start screen.
* **File** menu: **New project** (`Cmd/Ctrl+N`), **Open project…** (`Cmd/Ctrl+O`), **Save** (`Cmd/Ctrl+S`), **Save As…** (`Cmd/Ctrl+Shift+S`, copies the project to a new folder and continues there), **Close** (`Cmd/Ctrl+W`), **Import files…** (`Cmd/Ctrl+I`), **Import folder…** (`Cmd/Ctrl+Shift+I`), **Redistribute tracks** (`Cmd/Ctrl+Shift+R`) and **Export…** (`Cmd/Ctrl+E`). The last two do nothing while a dialog is open, the project is busy or there are no cassettes.
* **Discard changes** returns to the last saved state, imported tracks included. Leaving a project or quitting with unsaved changes asks first.
* **Undo** and **Redo** are in the bottom bar and the Edit menu (`Cmd/Ctrl+Z`, `Cmd/Ctrl+Shift+Z`, `Ctrl+Y` on Windows and Linux).

### Importing music

* **Import files…** adds the chosen files right away.
* **Import folder…** scans the folder and its subfolders and lists everything it finds, grouped by folder or album. CUE sheets are split into their tracks; the audio file a cue sheet points to is not listed again. The same list opens when you import a cue sheet or a FLAC album.
* In the list, tick the tracks you want (**Select all**/**Select none** for everything or per group) and press **Import selected**, or **Import all**.
* A progress bar shows the import; **Cancel** keeps the tracks already converted. Files that cannot be read are reported and skipped.
* Titles and artists come from the tags or the cue sheet, or the file name when there are none.
* **Playlists**: `.m3u`, `.m3u8` and `.pls` open the same list with the entries in playlist order. Relative paths, `file://` URIs and Latin-1 files work; missing entries are shown as errors, and web streams are skipped with a notice.
* **Drag and drop**: drop files, folders or playlists from Finder/Explorer onto the window. Dropped on an unlocked side, the tracks are added to the end of that side (one undo step; the side may become too long). Dropped elsewhere, they are imported as usual. Anything that contains a folder opens the list first.
* Tracks that are already in the project (same source file and cue track) are marked **In project** in the list and left unticked, so an album is not imported twice.
* New tracks are placed on the cassettes at once (see below).

### Cassettes and sides

* Choose the type next to **Cassette** and press **Add**. Each cassette has a label (click to rename), a type you can change and a **×** to remove it (its tracks become unassigned).
* Each side shows its used and total time, a fill bar and how much tape is left, or by how much it is too long.
* **Automatic layout**: imported tracks, a changed cassette type or timing, and **Redistribute** fill the unlocked sides in board order: side A, then B, then the next cassette, keeping the order of the tracks. A side takes tracks until the next one would not fit; only then does the layout move on to the next side. With **Balance sides A and B** switched on (in **Timing…**), each cassette is instead split as evenly as possible between A and B. A **locked** side keeps its tracks. Tracks you took off a side (marked **set aside** in Unassigned) are not placed again until you move them to a side, and the overflow banner does not count them.
* When tracks do not fit, a banner tells how many and how long they are and offers **Add N × type**. If a track is longer than one side of the chosen type, a longer type is suggested. A track longer than a side of a C110 is marked **too long** and stays unassigned.
* **Edit tracks**: drag a track to another place or side, use **⋯** to move it up, down, to Unassigned or to another side, **✕** on a side to move it to Unassigned (set aside, no question asked), **✕** in Unassigned to remove it from the project (after a confirmation), double-click or `F2` to edit the title and artist, **▶** to listen (`Space` pauses or resumes, `Esc` stops).
* **Select several tracks**: click a row (its number or an empty spot), `Cmd/Ctrl+click` to add or remove one, `Shift+click` for a range in the same list. The selection bar moves them all to a side or Unassigned, sets them aside, trims their silence or removes them from the project; dragging a selected row moves the whole selection. `Delete`/`Backspace` sets the selected side tracks aside (or asks to remove selected Unassigned tracks); `Esc` clears the selection.
* **⇅** on a side or Unassigned sorts that list by title, artist, album, duration or source file, ascending or descending (one undo step; not on locked sides). The filter above Unassigned shows only the tracks whose title, artist or album matches.
* **Fill** on a side with free time adds the first Unassigned tracks that fit, in their order; its tooltip tells how many. Hovering a track's duration on a side shows when it starts on the tape.
* **Trim & fade…** in a track's **⋯** menu cuts time from the start and end and adds a fade-in and fade-out. **Find silence** suggests the cuts (anything at or below −50 dBFS, keeping 100 ms), and **Listen to start/end** plays the unsaved values. Trimmed tracks are marked **trimmed**, and the side times, layout, player, export and recording use the trimmed length. The WAV file is not changed. **Trim silence** in the selection bar does the same for many tracks at once in the background (one undo step, cancellable).
* The toolbar summary shows the tracks, the total time, the cassettes and how many sides with tracks are recorded.
* **◂** in the Unassigned header folds the panel into a narrow strip on the left so the cassettes get the space; **▸** (or a click on the strip) opens it again. The strip shows the number of unassigned tracks, highlighted when there are any, stays folded when tracks arrive and still accepts dragged tracks. The choice is remembered for all projects.
* **Player** above the first cassette: **⏮ ▶/❚❚ ⏭ ■**, the track and where it sits, the time and a seek slider. **⏮/⏭** go through the board in order (cassettes, side A then B, then Unassigned) and skip missing files; when idle, **▶** plays the last track again. When a track ends, the next one starts in the same order; playback stops after the last track of the last cassette and does not go on into Unassigned (a track played from Unassigned goes on to the next unassigned one) or back to the first track. **Listen on** picks the output for listening: the system default or a chosen device, remembered by name (a missing device falls back to the default); **↻** refreshes the list. It is separate from the deck output, so you can listen on headphones while the deck stays connected to the interface. Changing it moves a playing track to the new output without stopping it. Editing the board (locking a side, moving, renaming, changing timing or normalization) does not interrupt listening; only removing the playing track from the project (from Unassigned) stops it.
* **Timing…** sets the lead-in silence (0–60 s, 3 s by default), the gap between tracks (0–30 s, 2 s) and the spare tape at the end of a side (0–5 min, 10 s), and switches **Balance sides A and B** (off by default; saved in the project). The defaults apply to new projects; an existing project keeps its saved timing. Applying redistributes the unlocked sides.

### Export

**Export…** in the toolbar (or `Cmd/Ctrl+E`) opens a dialog with a live preview of the cassettes as plain text, in the format of [mixtape](https://github.com/afrunt/mixtape)'s `mixtape.txt` (always in English):

```
Tape 1 — Summer
Length: 90
Duration: 01:27:41
Sides: 00:44:03/00:43:38

Side A
01. 4:12. Song title
...
```

* Options: cassette labels in the heading, the **Length/Duration/Sides** header, track numbers (on or off; across all cassettes or from 1 on each side), the duration of each track, the artist before the title.
* Durations count only the music, without the lead-in and gaps. Empty cassettes are skipped but keep their number; Unassigned tracks are not included.
* **Copy** puts the text on the clipboard; **Save…** writes a `.txt` file (the project folder is offered first). The options are remembered for all projects.
* **Cassette labels** shows a hint when no cassette has a name yet: name them on the board.
* **J-card (print)** previews printable cassette inserts with the same options: per cassette, a flap with the side times, a spine with the title, the project name and optionally the tape type, and the front with both side lists. The font gets smaller for long lists. **Save & open…** writes `<project> J-card.html` and opens it in the browser; print it at 100% scale and cut along the dashed lines.

### Loudness

* **Loudness…** switches normalization on or off (**Even out the loudness of all tracks**, on in new projects; saved in the project) and sets the target from −23 to −9 LUFS (−18 by default).
* Each track gets its own gain so that its loudness reaches the target; the gain is lowered when the track's peak would go above −1 dBFS (marked in the table and on the board).
* The table shows the measured loudness, peak and gain of each track and updates as you move the slider. The tracks themselves are not changed; the gain is applied while playing.

### Recording a side

* **Record** on a side opens the record window. It is disabled for an empty side, a side that is too long or one with missing track files.
* **Output to the deck**: the system default or a chosen device, remembered by name (a missing device falls back to the default). **↻** refreshes the list.
* **Monitor on** plays the same signal on a second output, for example headphones. It must be a different device than the deck output; the choice of device is remembered, the switch is off at launch.
* **Calibration** (folded by default): a test tone of 400 Hz, 1 kHz or 10 kHz at −20, −10 or 0 dBFS for setting the deck's recording level and checking azimuth and treble, and an **Output trim** from −20 to +6 dB added to every side and to the tone. The trim and the last tone are remembered for all projects; a positive trim warns that loud tracks may clip.
* **Countdown** is off by default: **Start** plays at once, and the lead-in silence covers the leader tape. Tick its checkbox to get 1–30 s (5 s by default) to press REC first; the choice and the length are remembered. Then digi2tape plays the lead-in, the tracks and the gaps, and shows the elapsed and remaining time, the current track and the level meters.
* `Space` pauses or resumes, `Esc` stops (after a confirmation, because the recording on tape would be cut off). During playback you can click a track or the progress bar to jump.
* At the end, tick **Side recorded**; the board marks the side as recorded, with the date in its tooltip. The computer does not go to sleep while a side is playing.
* Playback dropouts (for example on a busy computer) are counted and shown.
* When a side is finished or marked recorded, the window names the next side to record (flip to side B or insert the next cassette), skipping recorded and empty sides. **Next: <side> →** switches the window without closing it, keeping the devices and the countdown.

### Language, theme and font size

* English (default) or Ukrainian (Українська): choose it in the bottom bar on any screen; the change applies at once, the menus included.
* The bottom bar also switches between Islands Dark (default) and Islands Light and makes all text larger or smaller with the font size `-`/`+`.
* The window reopens with the size and position you left it in.

## Technical details

Built with Go and [Wails v2](https://wails.io) (Svelte + TypeScript UI). Targets: macOS, Windows, Linux on amd64 and arm64. Audio output uses [malgo](https://github.com/gen2brain/malgo) (miniaudio).

### Specifications

* **Cassettes**: C46, C60, C90, C100, C110, with 23, 30, 45, 50 and 55 minutes per side.
* **Import**: MP3, WAV (PCM and float), FLAC, Ogg Vorbis, CUE sheets (separate files or embedded in FLAC), M3U/M3U8/PLS playlists. Every track is stored as WAV 44.1 kHz, 16-bit, stereo: other sample rates are converted with a windowed-sinc resampler, mono is duplicated, more than two channels are mixed down, and reduced bit depth gets TPDF dither. Loudness (EBU R 128 / BS.1770 integrated) and peak are measured during the import.
* **Layout**: a side holds lead-in + tracks + gaps between them; the spare tape at the end must stay free. Redistribution keeps the track order across unlocked sides and fills each side before the next one; with balancing on, it splits each cassette evenly between A and B.
* **Loudness**: gain = target − track loudness, limited so the peak stays at or below −1 dBFS; silent tracks get no gain.
* **Playback**: the side is rendered on the fly in 44.1 kHz/16-bit stereo to the chosen output, with the monitor fed the same signal. Trims and linear fades are applied while rendering, together with the loudness gain and the output trim. Sleep is prevented while playing (`caffeinate` on macOS, the system's execution state on Windows, `systemd-inhibit` on Linux).
* **Limits**: project name up to 200 characters, track title and artist up to 200 characters each, cassette label up to 100 characters, undo up to 200 steps.

### Data

* Settings and local data: `~/.digi2tape/` (`settings.json`, `recent-projects.json`; on Windows also `webview/`).
* `settings.json` stores `language` (`en`/`uk`), `theme` (`dark`/`light`), `fontScale` (percent), the window size and position, `outputDeviceName`, `monitorDeviceName`, `previewDeviceName`, `countdownOn`, `countdownSec`, `defaultTape`, `unassignedCollapsed`, the export options (`export`), `jcardTapeType`, the calibration tone (`toneHz`, `toneDbfs`), the output trim (`outputTrimDb`) and the folders the pickers open in.
* A project is a directory with `digi2tape.json` (schema v1) and a `tracks/` folder with one WAV file per track. The descriptor holds the name, timing, loudness settings, the tracks with their source, duration, measured loudness and optional trim (`trimStartMs`, `trimEndMs`, `fadeInMs`, `fadeOutMs`), and the cassettes with their sides, lock and recorded date.
* Imported tracks wait in the project's hidden `.staging` folder until **Save** moves them into `tracks/`; **Discard changes** drops them. Tracks removed from the project are deleted from `tracks/` on Save.
* Limitation: the File menu is native on macOS; on Windows and Linux it appears in the window menu bar, and the same actions are available as buttons in the project header.

### Build

Run on a Mac; one command builds all six platforms into `dist/`:

```
make doctor   # check prerequisites
make dist     # digi2tape-<version>-<os>-<arch>.{zip,tar.gz} for all targets
make dist-linux-arm64   # a single target (dist-<os>-<arch>)
make clean
```

The same through a script: `./build-dist.sh [--clean] [--skip-doctor] [target ...]` (all targets when none is given; `VERSION=<v>` overrides the version). The script first deletes everything in `dist/`.

Prerequisites: Go 1.26+, Node.js 20+, `zip`, Wails CLI (`go install github.com/wailsapp/wails/v2/cmd/wails@latest`), Xcode command line tools, [llvm-mingw](https://github.com/mstorsjo/llvm-mingw/releases) (ucrt, macOS universal) unpacked in `~/.local/toolchains/` (or `LLVM_MINGW=<dir>`), and a running Docker Desktop for the Linux targets. Version comes from `git describe`.

Development: `wails dev`. Tests: `go test ./...` and `cd frontend && npm run check`.

### Manual verification matrix

Automated tests cover the tape arithmetic, the layout, the project and its undo history, cue parsing, scanning, conversion, loudness and side rendering with a fake device. These need a human with hardware:

| Check | macOS arm64 | Other platforms |
| --- | --- | --- |
| App launches from the `dist/` artifact | required | smoke test (artifacts are compile-verified only) |
| Start screen: new with name, open, recent, stale recent entry, non-empty folder refused | required | smoke test |
| Import files (mp3, wav, flac, ogg), a folder with albums, a cue + audio, a FLAC with an embedded cue: picker, progress, cancel | required | smoke test |
| Layout: tracks fill each side before the next (A/B balanced when switched on), overflow banner and **Add N × type**, too-long track, locked side kept | required | smoke test |
| Drag and drop between sides and Unassigned, **⋯** menu, rename, **✕** on a side (to Unassigned, set aside, not placed by **Redistribute**) and in Unassigned (removed from the project); Undo/Redo of each; folding Unassigned (**◂/▸**, drop on the strip, remembered after restart) | required | smoke test |
| Player: play, pause, seek, ⏮/⏭; a finished track starts the next one (side A → B → next cassette), stops after the last cassette track; **Listen on** switch keeps the track playing; locking, moving and renaming keep it playing; removing the track stops it | required | smoke test |
| Export text: preview follows the options, **Copy** pastes the same text elsewhere, **Save…** writes the `.txt`, options remembered after restart | required | smoke test |
| J-card: preview, **Save & open…** opens the browser, printed at 100% the card fits a cassette case | required | smoke test |
| Drag files, a folder and a playlist from Finder/Explorer onto a side and onto Unassigned; row dragging still works | required | smoke test |
| Multi-select (click, `Cmd/Ctrl`, `Shift`), selection bar, sort, filter, **Fill** | required | smoke test |
| Trim & fade dialog, **Find silence**, **Trim silence** on a selection; fades audible on the deck | required | smoke test |
| Calibration tones and output trim on the deck's meters; **Next** side flow; menu `Cmd/Ctrl+E` and `Cmd/Ctrl+Shift+R` | required | smoke test |
| Save, Discard changes, Save As, quit with unsaved changes; tracks moved from `.staging` to `tracks/` | required | smoke test |
| Loudness: tracks of very different levels sound equal on the deck; capped tracks marked | required | smoke test |
| Test tone and a full C60 side recorded to a real deck: lead-in, gaps, end of side, no dropouts | required | smoke test |
| Monitor on headphones while recording; same device refused; device unplugged during playback shows an error | required | smoke test |
| Pause/resume, Stop confirmation, seek by track and progress bar | required | smoke test |
| Computer does not sleep during a 45-minute side | required | smoke test |
| Theme Dark/Light, font size 100–150%, both languages: no clipped controls on the board and the record window | required | smoke test |

Record results per OS/arch in the pull request or release notes; none of the hardware checks have been run yet.

---

<img src="build/appicon.png" alt="digi2tape icon" width="96">

# digi2tape (Українська)

**Запишіть свою цифрову музику на аудіокасети.**

**[⬇ Завантажити](https://github.com/afrunt/digi2tape/releases)** для macOS, Windows і Linux.

[English (US)](#digi2tape) · Українська

![Головне вікно digi2tape](docs/screenshot.png)

## Знову зробіть власну збірку на касеті

Пам'ятаєте, як підбирали пісні для касети, рахували час кожної сторони, щоб остання пісня не обірвалася, і виставляли рівень, щоб не було ні шуму, ні спотворень? digi2tape рахує за вас. Оберіть музику з файлів, оберіть касети, а digi2tape розкладе треки на сторони A і B, вирівняє їхню гучність і відтворить кожну сторону на дек від початку до кінця, поки ви натискаєте REC.

digi2tape — «брат» [tape2digi](https://github.com/afrunt/tape2digi), який працює у зворотному напрямку: з касет у цифрові файли. Програма безкоштовна, не потребує облікового запису й зберігає все на вашому комп'ютері.

## Що потрібно

* Касетна дека із записом, з **лінійним входом** (два гнізда RCA) або гніздом мікрофона/лінії.
* Кабель від **лінійного виходу** чи гнізда **навушників** комп'ютера до деки або невеликий **USB-аудіоінтерфейс**.
* Навушники на другому виході, якщо хочете слухати під час запису (необов'язково).
* digi2tape для вашого комп'ютера: macOS, Windows або Linux, зі [сторінки релізів](https://github.com/afrunt/digi2tape/releases).

Порада: увімкніть **Тестовий тон** у вікні запису й виставте рівень запису деки так, щоб її індикатори показували приблизно 0 дБ (або позначку, яку радить виробник деки). Тоді всі сторони будуть записані з однаковим рівнем.

## Як це працює

1. **Створіть проєкт** для своїх касет: дайте йому назву й теку.
2. **Імпортуйте музику**: файли або цілу теку. Для CUE або FLAC-альбому з вбудованим cue оберіть потрібні треки.
3. **Додайте касети** (C46, C60, C90, C100 або C110). digi2tape заповнює сторони A і B по порядку; якщо музика не вміщається, програма підкаже, скільки касет додати.
4. **Упорядкуйте** сторони: перетягуйте треки, перейменовуйте їх, закріпіть готову сторону; **Гучність** (увімкнена в нових проєктах) робить усі треки однаково гучними.
5. **Записуйте**: відкрийте сторону, оберіть вихід на дек, натисніть REC на деці, потім **Почати** (або увімкніть відлік і натисніть REC під час нього) й чекайте. digi2tape відтворює тишу на початку, треки з паузами між ними і зупиняється в кінці сторони.

## Що digi2tape робить для вас

* **Імпортує те, що у вас є**: MP3, WAV, FLAC, Ogg Vorbis, CUE + аудіо та FLAC-альбоми з вбудованим cue, окремі файли або цілі теки.
* **Зберігає один чистий формат**: кожен трек один раз перетворюється у WAV 44,1 кГц / 16 біт, тож відтворення на касету просте й без пропусків.
* **Вміщує музику на стрічку**: знає тривалість кожного типу касет, залишає тишу на початку, паузи між треками й запас стрічки в кінці та показує заповненість кожної сторони.
* **Сама розподіляє треки по сторонах**, зберігаючи ваш порядок і заповнюючи кожну сторону, перш ніж перейти до наступної, та пропонує додати касети, коли треки не вміщаються.
* **Вирівнює гучність** усіх треків на всіх касетах, не змінюючи ваші файли.
* **Відтворює сторону на дек** з необов'язковим відліком, індикаторами рівня, тестовим тоном і необов'язковим моніторингом у навушниках.
* **Дозволяє передумати**: майже кожну зміну можна скасувати, і нічого не записується, доки ви не натиснете **Зберегти**.

## Чому digi2tape

* **Створено для касет**: тривалість сторін, ракорд, паузи й запас стрічки враховано, тож сторона не закінчиться раніше за останню пісню.
* **Без руйнування**: гучність застосовується під час відтворення, імпортовані треки лишаються незмінними.
* **Приватно**: без облікового запису й без доступу до мережі, усе залишається на вашому комп'ютері.
* **Працює однаково на macOS, Windows і Linux**, у темному чи світлому оформленні, англійською чи українською.

## Використання

### Проєкти

* Після запуску оберіть **Новий проєкт** (назва й нова або порожня тека), **Відкрити проєкт** або проєкт зі списку нещодавніх. У проєкті **Головна** повертає на стартовий екран.
* Меню **File**: новий проєкт (`Cmd/Ctrl+N`), відкрити (`Cmd/Ctrl+O`), зберегти (`Cmd/Ctrl+S`), зберегти як (`Cmd/Ctrl+Shift+S`, копіює проєкт у нову теку й продовжує там), закрити (`Cmd/Ctrl+W`), імпорт файлів (`Cmd/Ctrl+I`), імпорт теки (`Cmd/Ctrl+Shift+I`), перерозподіл треків (`Cmd/Ctrl+Shift+R`) та експорт (`Cmd/Ctrl+E`). Останні два нічого не роблять, поки відкрито діалог, проєкт зайнятий або касет немає.
* **Скасувати зміни** повертає до останнього збереженого стану разом з імпортованими треками. Вихід із проєкту чи з програми з незбереженими змінами спершу запитує.
* **Скасувати** і **Повторити** — у нижній панелі та меню Edit (`Cmd/Ctrl+Z`, `Cmd/Ctrl+Shift+Z`, `Ctrl+Y` у Windows і Linux).

### Імпорт музики

* **Імпорт файлів…** одразу додає обрані файли.
* **Імпорт теки…** переглядає теку з підтеками й показує все знайдене, згруповане за текою чи альбомом. CUE розбивається на треки; аудіофайл, на який посилається cue, окремо не показується. Той самий список відкривається під час імпорту CUE або FLAC-альбому.
* У списку позначте потрібні треки (**Вибрати все**/**Зняти вибір** для всього або для групи) і натисніть **Імпортувати вибрані** або **Імпортувати все**.
* Імпорт показує поступ; **Скасувати** зберігає вже перетворені треки. Файли, які не вдалося прочитати, пропускаються з повідомленням.
* Назви й виконавці беруться з тегів або cue, а за їх відсутності — з назви файлу.
* **Плейлисти**: `.m3u`, `.m3u8` і `.pls` відкривають той самий список із записами в порядку плейлиста. Підтримуються відносні шляхи, `file://` URI та файли в Latin-1; відсутні записи показуються як помилки, інтернет-потоки пропускаються з повідомленням.
* **Перетягування**: перетягніть файли, теки чи плейлисти з Finder/Провідника у вікно. На незакріплену сторону треки додаються в її кінець (один крок скасування; сторона може стати задовгою). В інше місце — імпортуються як звичайно. Якщо серед перетягнутого є тека, спершу відкривається список.
* Треки, що вже є в проєкті (той самий файл джерела й трек cue), позначаються в списку **Вже в проєкті** і не вибираються, тож альбом не імпортується двічі.
* Нові треки одразу розміщуються на касетах (див. нижче).

### Касети і сторони

* Оберіть тип поруч із **Касета** і натисніть **Додати**. Кожна касета має назву (натисніть, щоб перейменувати), тип, який можна змінити, і **×**, щоб прибрати її (треки стають нерозподіленими).
* Кожна сторона показує зайнятий і загальний час, смугу заповнення та скільки стрічки лишилося або на скільки вона задовга.
* **Автоматичне розміщення**: імпорт, зміна типу касети чи таймінгу та **Перерозподілити** заповнюють незакріплені сторони по порядку: сторона A, потім B, потім наступна касета, зберігаючи порядок треків. Сторона приймає треки, доки наступний не перестане вміщатися; лише тоді розміщення переходить на наступну сторону. Якщо увімкнути **Врівноважувати сторони A і B** (у **Таймінг…**), кожна касета натомість ділиться якомога рівніше між A і B. **Закріплена** сторона зберігає свої треки. Треки, які ви прибрали зі сторони (позначені **відкладено** серед нерозподілених), не розміщуються знову, доки ви не перенесете їх на сторону, і банер переповнення їх не враховує.
* Коли треки не вміщаються, банер показує, скільки їх і якої тривалості, та пропонує **Додати N × тип**. Якщо трек довший за сторону обраного типу, пропонується довший тип. Трек, довший за сторону C110, позначається **задовгий** і лишається нерозподіленим.
* **Редагування треків**: перетягніть трек в інше місце чи на іншу сторону, **⋯** — перемістити вище, нижче, до нерозподілених або на іншу сторону, **✕** на стороні — перенести до нерозподілених (відкладено, без запитання), **✕** серед нерозподілених — прибрати з проєкту (після підтвердження), подвійне клацання чи `F2` — змінити назву й виконавця, **▶** — прослухати (`Пробіл` ставить на паузу чи продовжує, `Esc` зупиняє).
* **Виділення кількох треків**: клацніть рядок (номер чи порожнє місце), `Cmd/Ctrl+клацання` додає чи прибирає один, `Shift+клацання` виділяє діапазон у тому самому списку. Панель виділення переносить їх на сторону чи до нерозподілених, відкладає, обрізає тишу або прибирає з проєкту; перетягування виділеного рядка переносить усе виділення. `Delete`/`Backspace` відкладає виділені треки зі сторін (або запитує видалення виділених нерозподілених); `Esc` знімає виділення.
* **⇅** на стороні чи в нерозподілених сортує список за назвою, виконавцем, альбомом, тривалістю чи файлом джерела, за зростанням або спаданням (один крок скасування; не на закріплених сторонах). Фільтр над нерозподіленими показує лише треки, назва, виконавець чи альбом яких збігається.
* **Заповнити** на стороні з вільним часом додає перші нерозподілені треки, що вміщаються, у їх порядку; підказка показує скільки. Наведення на тривалість треку на стороні показує, коли він починається на стрічці.
* **Обрізка та згасання…** в меню **⋯** треку відрізає час на початку й у кінці та додає наростання й згасання. **Знайти тишу** пропонує обрізку (усе на рівні −50 dBFS і нижче, із запасом 100 мс), а **Прослухати початок/кінець** відтворює незбережені значення. Обрізані треки позначаються **обрізано**, і час сторін, розміщення, плеєр, експорт і запис використовують обрізану тривалість. WAV-файл не змінюється. **Обрізати тишу** на панелі виділення робить те саме для багатьох треків у фоні (один крок скасування, можна скасувати).
* Підсумок на панелі інструментів показує треки, загальний час, касети та скільки сторін із треками записано.
* **◂** у заголовку панелі нерозподілених згортає її у вузьку смугу ліворуч, і касети отримують більше місця; **▸** (або клацання по смузі) розгортає знову. Смуга показує кількість нерозподілених треків (підсвічену, якщо вони є), не розгортається сама, коли треки додаються, і так само приймає перетягнуті треки. Вибір запам'ятовується для всіх проєктів.
* **Плеєр** над першою касетою: **⏮ ▶/❚❚ ⏭ ■**, трек і його місце, час і повзунок перемотування. **⏮/⏭** ідуть дошкою по порядку (касети, сторона A, потім B, далі нерозподілені) і пропускають відсутні файли; коли нічого не грає, **▶** знову вмикає останній трек. Коли трек догрів, вмикається наступний у тому самому порядку; після останнього треку останньої касети відтворення зупиняється і не переходить ні до нерозподілених (трек із нерозподілених переходить до наступного нерозподіленого), ні на перший трек. **Слухати на** вибирає вихід для прослуховування: системний типовий або обраний пристрій, запам'ятовується за назвою (відсутній пристрій замінюється типовим); **↻** оновлює список. Він не залежить від виходу на дек, тож можна слухати в навушниках, поки дек під'єднано до інтерфейсу. Зміна виходу переносить трек, що грає, на новий вихід без зупинки. Редагування дошки (закріплення сторони, переміщення, перейменування, зміна таймінгу чи нормалізації) не перериває прослуховування; зупиняє його лише видалення треку, що грає, з проєкту (з нерозподілених).
* **Таймінг…** задає тишу на початку (0–60 с, типово 3 с), паузу між треками (0–30 с, 2 с) і запас стрічки в кінці сторони (0–5 хв, 10 с), а також вмикає **Врівноважувати сторони A і B** (типово вимкнено; зберігається в проєкті). Типові значення діють для нових проєктів; наявний проєкт зберігає свій таймінг. Застосування перерозподіляє незакріплені сторони.

### Експорт

**Експорт…** на панелі інструментів (або `Cmd/Ctrl+E`) відкриває діалог із живим попереднім переглядом касет у текстовому вигляді, у форматі `mixtape.txt` з [mixtape](https://github.com/afrunt/mixtape) (завжди англійською):

```
Tape 1 — Summer
Length: 90
Duration: 01:27:41
Sides: 00:44:03/00:43:38

Side A
01. 4:12. Song title
...
```

* Налаштування: назви касет у заголовку, рядки **Length/Duration/Sides**, номери треків (увімкнені чи вимкнені; наскрізна нумерація через усі касети або з 1 на кожній стороні), тривалість кожного треку, виконавець перед назвою.
* Тривалість враховує лише музику, без тиші на початку й пауз. Порожні касети пропускаються, але зберігають свій номер; нерозподілені треки не включаються.
* **Копіювати** кладе текст у буфер обміну; **Зберегти…** записує файл `.txt` (спершу пропонується тека проєкту). Налаштування запам'ятовуються для всіх проєктів.
* **Назви касет** показує підказку, коли жодна касета ще не має назви: назвіть їх на дошці.
* **Вкладиш (друк)** показує вкладиші для касет із тими самими налаштуваннями: для кожної касети — клапан із часом сторін, корінець із назвою, назвою проєкту й за бажанням типом касети, та лицьова частина зі списками обох сторін. Для довгих списків шрифт зменшується. **Зберегти й відкрити…** записує `<проєкт> J-card.html` і відкриває його в браузері; друкуйте в масштабі 100% і ріжте по пунктирних лініях.

### Гучність

* **Гучність…** вмикає чи вимикає нормалізацію (**Вирівняти гучність усіх треків**, увімкнена в нових проєктах; зберігається в проєкті) і задає ціль від −23 до −9 LUFS (типово −18).
* Кожен трек отримує власне підсилення, щоб його гучність досягла цілі; підсилення зменшується, якщо пік треку перевищив би −1 dBFS (позначається в таблиці й на дошці).
* Таблиця показує виміряну гучність, пік і підсилення кожного треку та оновлюється під час руху повзунка. Самі треки не змінюються; підсилення застосовується під час відтворення.

### Запис сторони

* **Запис** на стороні відкриває вікно запису. Кнопка недоступна для порожньої сторони, задовгої сторони або сторони з відсутніми файлами треків.
* **Вихід на дек**: системний типовий або обраний пристрій, запам'ятовується за назвою (відсутній пристрій замінюється типовим). **↻** оновлює список.
* **Моніторинг на** відтворює той самий сигнал на другому виході, наприклад у навушниках. Це має бути інший пристрій, ніж вихід на дек; вибір пристрою запам'ятовується, перемикач після запуску вимкнений.
* **Калібрування** (типово згорнуте): тестовий тон 400 Гц, 1 кГц або 10 кГц на −20, −10 чи 0 dBFS для налаштування рівня запису деки й перевірки азимуту та верхніх частот, а також **Корекція виходу** від −20 до +6 дБ, що додається до кожної сторони й тону. Корекція та останній тон запам'ятовуються для всіх проєктів; додатна корекція попереджає про можливе перевантаження гучних треків.
* **Відлік** типово вимкнено: **Почати** запускає відтворення одразу, а тиша на початку покриває ракорд. Позначте його чекбокс, щоб мати 1–30 с (типово 5 с) на натискання REC; вибір і тривалість запам'ятовуються. Потім digi2tape відтворює тишу на початку, треки й паузи та показує минулий і залишковий час, поточний трек та індикатори рівня.
* `Пробіл` ставить на паузу чи продовжує, `Esc` зупиняє (після підтвердження, бо запис на касеті обірветься). Під час відтворення можна клацнути трек або смугу поступу, щоб перейти.
* Наприкінці позначте **Сторону записано**; дошка позначить сторону як записану, з датою в підказці. Комп'ютер не засинає, поки відтворюється сторона.
* Пропуски відтворення (наприклад, на завантаженому комп'ютері) підраховуються й показуються.
* Коли сторону завершено чи позначено записаною, вікно називає наступну сторону для запису (перевернути на сторону B чи вставити наступну касету), пропускаючи записані й порожні. **Далі: <сторона> →** перемикає вікно без закриття, зберігаючи пристрої та відлік.

### Мова, тема та розмір шрифту

* Англійська (типово) або українська: оберіть у нижній панелі на будь-якому екрані; зміна діє одразу, разом із меню.
* Нижня панель також перемикає Islands Dark (типово) та Islands Light і збільшує чи зменшує весь текст кнопками розміру шрифту `-`/`+`.
* Вікно відкривається з тим самим розміром і положенням, у яких ви його залишили.

## Технічні подробиці

Створено на Go та [Wails v2](https://wails.io) (інтерфейс на Svelte + TypeScript). Платформи: macOS, Windows, Linux на amd64 та arm64. Виведення звуку — [malgo](https://github.com/gen2brain/malgo) (miniaudio).

### Специфікації

* **Касети**: C46, C60, C90, C100, C110 — 23, 30, 45, 50 і 55 хвилин на сторону.
* **Імпорт**: MP3, WAV (PCM і float), FLAC, Ogg Vorbis, CUE (окремі файли або вбудовані у FLAC), плейлисти M3U/M3U8/PLS. Кожен трек зберігається як WAV 44,1 кГц, 16 біт, стерео: інші частоти перетворюються ресемплером із віконною sinc-функцією, моно дублюється, понад два канали зводяться, а зменшення розрядності отримує TPDF-дизеринг. Гучність (EBU R 128 / BS.1770, інтегральна) і пік вимірюються під час імпорту.
* **Розміщення**: сторона вміщує тишу на початку + треки + паузи між ними; запас стрічки в кінці має лишатися вільним. Перерозподіл зберігає порядок треків на незакріплених сторонах і заповнює кожну сторону перед наступною; з увімкненим врівноваженням ділить кожну касету порівну між A і B.
* **Гучність**: підсилення = ціль − гучність треку, обмежене так, щоб пік не перевищував −1 dBFS; тихі треки підсилення не отримують.
* **Відтворення**: сторона формується на льоту в 44,1 кГц / 16 біт стерео на обраний вихід, монітор отримує той самий сигнал. Обрізка й лінійні наростання/згасання застосовуються під час формування разом із підсиленням гучності та корекцією виходу. Під час відтворення сон заборонено (`caffeinate` у macOS, стан виконання системи у Windows, `systemd-inhibit` у Linux).
* **Обмеження**: назва проєкту до 200 символів, назва треку та виконавець до 200 символів (кожне поле), назва касети до 100 символів, до 200 кроків скасування.

### Дані

* Налаштування й локальні дані: `~/.digi2tape/` (`settings.json`, `recent-projects.json`; у Windows також `webview/`).
* `settings.json` зберігає `language` (`en`/`uk`), `theme` (`dark`/`light`), `fontScale` (відсотки), розмір і положення вікна, `outputDeviceName`, `monitorDeviceName`, `previewDeviceName`, `countdownOn`, `countdownSec`, `defaultTape`, `unassignedCollapsed`, налаштування експорту (`export`), `jcardTapeType`, тон калібрування (`toneHz`, `toneDbfs`), корекцію виходу (`outputTrimDb`) та теки, у яких відкриваються діалоги вибору.
* Проєкт — це тека з `digi2tape.json` (схема v1) і підтекою `tracks/` з одним WAV-файлом на трек. Дескриптор містить назву, таймінг, налаштування гучності, треки з джерелом, тривалістю, виміряною гучністю й необов'язковою обрізкою (`trimStartMs`, `trimEndMs`, `fadeInMs`, `fadeOutMs`) та касети зі сторонами, закріпленням і датою запису.
* Імпортовані треки чекають у прихованій теці проєкту `.staging`, доки **Зберегти** не перенесе їх у `tracks/`; **Скасувати зміни** їх відкидає. Треки, прибрані з проєкту, видаляються з `tracks/` під час збереження.
* Обмеження: меню File у macOS нативне; у Windows і Linux воно в рядку меню вікна, а ті самі дії доступні кнопками в заголовку проєкту.

### Збірка

Запускайте на Mac; одна команда збирає всі шість платформ у `dist/`:

```
make doctor   # перевірити передумови
make dist     # digi2tape-<version>-<os>-<arch>.{zip,tar.gz} для всіх платформ
make dist-linux-arm64   # одна платформа (dist-<os>-<arch>)
make clean
```

Те саме скриптом: `./build-dist.sh [--clean] [--skip-doctor] [target ...]` (усі платформи, якщо не вказано жодної; `VERSION=<v>` задає версію). Скрипт спочатку видаляє все з `dist/`.

Передумови: Go 1.26+, Node.js 20+, `zip`, Wails CLI (`go install github.com/wailsapp/wails/v2/cmd/wails@latest`), Xcode command line tools, [llvm-mingw](https://github.com/mstorsjo/llvm-mingw/releases) (ucrt, macOS universal), розпакований у `~/.local/toolchains/` (або `LLVM_MINGW=<dir>`), і запущений Docker Desktop для Linux. Версія береться з `git describe`.

Розробка: `wails dev`. Тести: `go test ./...` і `cd frontend && npm run check`.

### Матриця ручної перевірки

Автотести покривають арифметику стрічки, розміщення, проєкт та історію скасувань, розбір cue, сканування, перетворення, гучність і формування сторони з фіктивним пристроєм. Для цього потрібна людина з обладнанням:

| Перевірка | macOS arm64 | Інші платформи |
| --- | --- | --- |
| Програма запускається з артефакту в `dist/` | обов'язково | швидка перевірка (артефакти лише скомпільовано) |
| Стартовий екран: новий з назвою, відкрити, нещодавні, застарілий запис, непорожня тека відхиляється | обов'язково | швидка перевірка |
| Імпорт файлів (mp3, wav, flac, ogg), теки з альбомами, cue + аудіо, FLAC з вбудованим cue: список, поступ, скасування | обов'язково | швидка перевірка |
| Розміщення: треки заповнюють кожну сторону перед наступною (A/B врівноважено, якщо увімкнено), банер переповнення і **Додати N × тип**, задовгий трек, закріплена сторона зберігається | обов'язково | швидка перевірка |
| Перетягування між сторонами й нерозподіленими, меню **⋯**, перейменування, **✕** на стороні (до нерозподілених, відкладено, **Перерозподілити** його не чіпає) і серед нерозподілених (видалення з проєкту); скасування й повтор кожної дії; згортання нерозподілених (**◂/▸**, перетягування на смугу, запам'ятовується після перезапуску) | обов'язково | швидка перевірка |
| Плеєр: відтворення, пауза, перемотування, ⏮/⏭; після кінця треку вмикається наступний (сторона A → B → наступна касета), після останнього треку касет відтворення зупиняється; зміна **Слухати на** не зупиняє трек; закріплення, переміщення й перейменування не зупиняють трек; видалення треку зупиняє його | обов'язково | швидка перевірка |
| Експорт тексту: перегляд змінюється з налаштуваннями, **Копіювати** вставляє той самий текст деінде, **Зберегти…** записує `.txt`, налаштування зберігаються після перезапуску | обов'язково | швидка перевірка |
| Вкладиш: перегляд, **Зберегти й відкрити…** відкриває браузер, надрукований у 100% вкладиш пасує до коробки касети | обов'язково | швидка перевірка |
| Перетягування файлів, теки й плейлиста з Finder/Провідника на сторону та до нерозподілених; перетягування рядків працює далі | обов'язково | швидка перевірка |
| Виділення кількох треків (клацання, `Cmd/Ctrl`, `Shift`), панель виділення, сортування, фільтр, **Заповнити** | обов'язково | швидка перевірка |
| Діалог обрізки, **Знайти тишу**, **Обрізати тишу** для виділення; згасання чути на деці | обов'язково | швидка перевірка |
| Тони калібрування й корекція виходу на індикаторах деки; перехід до **наступної** сторони; меню `Cmd/Ctrl+E` і `Cmd/Ctrl+Shift+R` | обов'язково | швидка перевірка |
| Зберегти, Скасувати зміни, Зберегти як, вихід із незбереженими змінами; треки переносяться з `.staging` у `tracks/` | обов'язково | швидка перевірка |
| Гучність: треки з дуже різним рівнем звучать на деці однаково; обмежені треки позначено | обов'язково | швидка перевірка |
| Тестовий тон і повна сторона C60 на справжню деку: тиша на початку, паузи, кінець сторони, без пропусків | обов'язково | швидка перевірка |
| Моніторинг у навушниках під час запису; той самий пристрій відхиляється; від'єднання пристрою під час відтворення показує помилку | обов'язково | швидка перевірка |
| Пауза/продовження, підтвердження зупинки, перехід за треком і смугою поступу | обов'язково | швидка перевірка |
| Комп'ютер не засинає під час 45-хвилинної сторони | обов'язково | швидка перевірка |
| Тема темна/світла, шрифт 100–150%, обидві мови: елементи на дошці й у вікні запису не обрізаються | обов'язково | швидка перевірка |

Записуйте результати для кожної ОС/архітектури в pull request або нотатки до релізу; жодну апаратну перевірку ще не виконано.
