# D2 Grail
A read-only, local Holy Grail tracker in Go for **Diablo II: Lord of Destruction 1.14d + PlugY**, with a CLI and Fyne desktop UI. No Diablo artwork, icons, sounds, fonts, or extracted game assets are included.

## Milestone 1
- PlugY shared stash `.sss` versions 01 and 02; legacy and modern page headers.
- Classic variable-length item decoding, including sets, uniques, runewords, and socketed contents.
- Embedded version-specific catalog: 375 uniques, 127 set pieces, 77 runewords.
- Native directory notifications with configurable debounce, automatic retry after failed scans, and atomic file replacement support.
- HC/SC selection; currently owned and ever found tracking.
- JSON history, separated by version, HC/SC, scope, and save directory.
- Desktop catalog search, category filter, completion marks, progress, manual scan, and watch controls.
- Tests and a synthetic sample stash.

**Character `.d2s` and personal PlugY `.d2x` parsing remain deferred.** Selecting `scope: "all"` gives an explicit error and retains existing history. This milestone supports `scope: "shared"`.

## Try the Windows build
From this project's directory:
```powershell
.\bin\d2grail.exe scan .\testdata\demo.sss
.\bin\d2grail-desktop.exe
```
The demo reports one set item (Hsarus' Iron Fist), El Rune, and Tir Rune. It is a synthetic parser fixture: **do not copy it into your game save directory or load it in Diablo II**.

In the desktop app, enter your PlugY save directory, select HC or SC, then click Scan or Watch saves. Settings are remembered using Fyne preferences. The default desktop history file is under your operating system's user configuration directory, in `d2-grail/state.json`. A supplied configuration file overrides remembered settings:
```powershell
.\bin\d2grail-desktop.exe -config config.json
```
Windows desktop builds need graphics drivers supporting Fyne's OpenGL requirements. Native execution and your real stash still need validation on your machine; the supplied UI preview comes from Fyne's software test renderer.

## Build from source
Install Go 1.23 or newer. The desktop UI also requires a C compiler and platform graphics development libraries; consult [Fyne setup](https://docs.fyne.io/started/). Typical requirements: MinGW-w64 on Windows, Xcode command-line tools on macOS, and GCC plus OpenGL/X11 development packages on Linux.

```sh
go mod download
go build -o bin/d2grail ./cmd/d2grail
go build -o bin/d2grail-desktop ./cmd/d2grail-desktop
```
On Windows use `.exe` output names; add `-ldflags "-H=windowsgui"` to hide the desktop console. CLI builds do not require CGO. Fyne desktop builds should normally be made on the destination OS or with a suitable cross-compilation toolchain.

## Configure
Copy `config.example.json` to `config.json` and edit the save directory:
```json
{
  "version": "lod-1.14d",
  "save_dir": "C:/Games/Diablo II/Save",
  "mode": "hc",
  "scope": "shared",
  "tracking": "ever-found",
  "state_file": "state.json",
  "debounce_ms": 750
}
```
Relative paths resolve from the configuration file's directory.
- HC selects `_LOD_HC_SharedStashSave.sss`.
- SC selects `_LOD_SharedStashSave.sss`.
- This assumes PlugY separates HC and SC shared stashes. If your PlugY configuration uses a combined stash, mode cannot be inferred safely from the file. The standalone `scan` command can inspect its contents without updating history.
- `owned` reflects the latest complete successful scan.
- `ever-found` is the union of successful scans since tracking began. It cannot recover items lost before the tracker first observed them.
- Moving to another save directory starts a separate history profile.
- Runes are decoded but excluded from tracking. Total items and the progress bar combine uniques and sets (502); runewords are counted separately by decoded identity.
- Rainbow Facets count as four elements; death and level-up variants share completion. Other class variants, ethereal versions, and duplicate copies do not add catalog entries.
- Ladder runewords are included for PlugY; whether you can create them depends on your PlugY settings.

```sh
d2grail scan "/path/to/_LOD_HC_SharedStashSave.sss"
d2grail status -config config.json
d2grail watch -config config.json
```
`scan` prints JSON without changing history. `status` scans and saves history; `watch` does so continuously until Ctrl+C. Parse or persistence failures produce an error rather than silently returning partial progress.

## Tests
```sh
go test -tags ci ./...
go vet -tags ci ./...
go test ./internal/plugy -fuzz FuzzParse -fuzztime 10s
go run ./cmd/generate-fixture
```
The `ci` tag substitutes Fyne's software driver, so tests do not need a display or native graphics libraries. See [validation](docs/VALIDATION.md) for checks performed on this build. CI is configured for Windows, Linux, and macOS; remote CI has not run yet.

## Data safety and limitations
Game saves are opened read-only. An invalid/truncated stash, unsupported scope, missing stash, or corrupt history prevents a history update. History uses a temporary file, sync, and rename; a lock prevents cooperating app instances from overwriting each other. Keep history on a local filesystem. If an app crashes while holding the lock, confirm that no tracker is running, then remove the adjacent `state.json.lock` file to resume.

The decoder targets vanilla LoD item layouts, not D2R, PD2, or other mods. Save file size is capped at 64 MiB and page count at 100,000. Unknown item properties cause a failed scan rather than guessed item boundaries. An internally consistent but edited save is not authenticated.

A real, known-content PlugY stash is still required for acceptance testing. Use a backup copy containing a few known items. No real user stash was supplied during implementation.

See [architecture](docs/ARCHITECTURE.md) and [third-party notices](THIRD_PARTY_NOTICES.md).

## Updated desktop build
Use bin/d2grail-desktop-v3.exe for the 502-item total matching clean_grail.xlsx (375 uniques + 127 set pieces). Close the previous app before opening this build. Existing history and saved settings are reused.
