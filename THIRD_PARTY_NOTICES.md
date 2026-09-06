# Third-party notices and catalog provenance

## Classic item decoder
`third_party/d2s` contains Go sources from [nokka/d2s](https://github.com/nokka/d2s), commit `426ae713940b7474a5f7872f16dddb02ced8a241`.
Copyright (c) 2017 Stefan Konno; MIT license retained in `third_party/d2s/LICENSE`. The core decoder is unmodified; application normalization and error handling live outside it.

Fyne is distributed under its upstream BSD 3-Clause license. Dependency versions and hashes are pinned in go.mod/go.sum; each dependency retains its upstream license. fsnotify is BSD-3-Clause.

## File format references
- [PlugY source](https://github.com/ChaosMarc/PlugY)
- [d2itemreader PlugY format documentation](https://squeek502.github.io/d2itemreader/formats/plugy.html)

## Catalog
Name-to-binary-ID maps come from the pinned MIT-licensed decoder. Availability was cross-checked against the classic [UniqueItems table](https://github.com/fabd/diablo2/blob/master/code/d2_113_data/UniqueItems.txt) for enabled rows, ignoring the non-record Expansion divider. Only factual identity and availability metadata was used; the raw game table and gameplay property data were not added to the project catalog.

The LoD 1.13 content list is used for the 1.14d catalog. It includes Annihilus, Gheed's Fortune, and Hellfire Torch. D2R additions are absent. Disabled old Azurewrath and Constricting Ring entries are excluded, as are unused rows. Disabled runewords Winter (124) and Plague (131) are excluded. Harmony and Hsarus/Milabrega display spellings were corrected. Facets 392–395 are lightning/cold/fire/poison on death; 396–399 are the corresponding level-up variants.

Catalog totals: 375 uniques, 127 set pieces, 77 runewords. It is a game-version catalog, not a guarantee that every entry can drop under every PlugY configuration.

Diablo II and item names identify the game and factual items. No Blizzard artwork, sound, logos, fonts, or other media assets are shipped. Synthetic test records were created solely to exercise parsers and are not intended as playable saves.

The six quest unique records (123–128) are excluded from grail completion. Facets retain binary IDs in decoded items, but IDs 396–399 map to 392–395 for progress and historical tracking. This yields 375 unique entries + 127 set pieces = 502 items, with 77 runewords tracked separately.
