# Architecture

```text
CLI / Fyne UI
      |
tracker.Scan ---- configuration
      |
PlugY container -> classic item adapter -> normalized item tree
      |                                      |
      +-------------------- catalog matching +
                                |
                   scoped owned / ever history
                                |
                       atomic JSON persistence

fsnotify -> debounce / retry -> tracker.Scan
```

## Boundaries
- `internal/bits`: independent, bounds-checked LSB-first bit reader, with transactional reads and explicit alignment. Provides the foundation for future project-owned parsing.
- `internal/d2`: normalized item model and adapter around the pinned MIT-licensed nokka/d2s decoder. The upstream decoder currently uses its own bit reader; the project's independent reader is tested but does not replace it yet. Quality and numeric IDs identify items. Socket children remain nested.
- `internal/plugy`: bounded SSS header/page parsing. Honors item counts and lets the decoder consume variable-length records; it never searches raw item payloads for JM/ST delimiters. Page name/header probing follows classic PlugY compatibility behavior.
- `internal/grail`: embedded, explicit `lod-1.14d` catalog and set-based matching. Unsupported game versions fail. Item availability filtering removes disabled classic entries; no D2R catalog is shipped.
- `internal/config`: validation, defaults, and config-relative paths.
- `internal/state`: versioned JSON, profiles, writer lock, durable temporary file replacement. A missing state file creates an empty store; malformed JSON is an error.
- `internal/tracker`: orchestrates one complete scan before acquiring the history lock and merging/saving. Failed scans retain the last snapshot and history.
- `internal/watch`: directory-level fsnotify subscriptions handle in-place writes and renamed/recreated files. A resettable timer coalesces bursts; scan failures retry after the debounce interval. Watch infrastructure errors are surfaced and require restarting Watch.
- `internal/ui`: Fyne presentation only. Parsing runs in a worker; UI updates marshal through `fyne.Do`. Scan/watch operations cannot overlap within a window. Settings lock during work; Stop cancels watching after the current synchronous scan. Closing cancels the watcher.
- `cmd/d2grail`: scan, status, watch; JSON output with nonzero exit for command failures.
- `cmd/d2grail-desktop`: native Fyne app and remembered settings.

## Catalog identity
Stable keys are `unique:<binary ID>`, `set:<binary ID>`, `runeword:<binary ID>`. Display names never drive matching. Membership, not item count, determines completion. Runes are decoded but excluded from the catalog and tracking. Total items combines uniques and sets; runewords have a separate count. Legacy rune history is ignored without deleting it. History separates directories as well as HC/SC, so switching saves does not inherit another grail.

Catalog metadata is limited to names, identifiers, and categories. The eight binary Rainbow Facet variants map to four element entries. Legacy history is folded into those entries without deleting it. Quest uniques 123–128 are excluded. See provenance in THIRD_PARTY_NOTICES.md.

## Parsing constraints
The upstream decoder is adapted rather than rewritten; its license is retained. The adapter catches malformed-input panics and returns errors. Truncation and trailing bytes fail the entire stash. This is structural validation, not a proof that an item is legitimately obtainable or a game-authored save.

A successful scan starts a new owned snapshot and merges into ever-found. Ever-found tracks observations, not all historical gameplay. No operation writes to a game save. Real-save acceptance testing remains outstanding.

## Next milestone
1. Validate real PlugY 1.14d fixtures, especially socketed equipment, personalized items, ears, and large paginated stashes.
2. Add explicit personal .d2x and character .d2s readers with HC/SC validation and complete all-save coverage.
3. Add a source inventory per file and completeness reporting before enabling all-save owned snapshots.
4. Improve item details and packaging on each OS.
5. Add D2R only through a separate decoder/catalog/version profile.
