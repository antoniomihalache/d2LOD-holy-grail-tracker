# Validation
Performed on Windows amd64 with Go 1.27.1 and a checksum-verified LLVM-MinGW 20260826 compiler.

## Passed
- `go test -tags ci ./...`: bit-reader boundaries; configuration validation; classic catalog identity/exclusions; PlugY 01/02 and legacy/modern page formats; every truncation of the multi-page fixture; unique/set/runeword decoding and socket children; history merge/isolation; corrupt-state handling; writer locking; debounce, unrelated-file filtering, file replacement, cancellation; Fyne window construction and software rendering.
- `go vet -tags ci ./...`.
- `go test ./internal/plugy -fuzz FuzzParse -fuzztime 10s`: 830,278 executions, no failure.
- Native Windows CLI and Fyne desktop builds.
- CLI scan of generated `testdata/demo.sss`: one page, Hsarus' Iron Fist, El Rune, Tir Rune; 1/127 set pieces and 2/33 runes.
- Visual inspection of software-rendered desktop preview. Replaced unsupported status glyphs with ASCII completion markers.
- Desktop executable imports checked: Windows system/OpenGL/UCRT DLLs; no extra MinGW runtime DLL required.

## Not yet validated
- A real user's LoD 1.14d + PlugY shared stash; none was provided.
- Actual desktop window execution against the user's graphics driver.
- Linux/macOS native builds or remote CI execution.
- .d2s/.d2x parsing or all-save scanning (explicitly deferred, returns error).

The synthetic fixture checks binary structure; it does not represent a playable save or prove game-level legitimacy of constructed items. The decoder is a pinned third-party implementation, not a newly completed in-house parser.
