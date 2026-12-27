---
trigger: glob
description: "Curated WAD and engine catalog rules, complevels, aliases, load ordering, and soundtrack hygiene."
globs: "catalog/*.json, internal/catalog/**/*.go, internal/repolint/**/*.go, internal/engine/runner.go, internal/wad/**/*.go, internal/steam/**/*.go"
---

# Curated catalog and WAD hygiene rules

Follow these rules when adding, modifying, linting, extracting, or launching curated presets and engines. They apply to
`catalog/*.json`, `internal/catalog/`, `internal/repolint/`, `internal/engine/runner.go`, `internal/wad/`, and
`internal/steam/`. See [AGENTS.md](../../AGENTS.md) for repository-wide invariants.

## Engine selection and compatibility levels

*   **DSDA-Doom default**:
    *   Assign `dsda-doom` to Doom presets where demo accuracy, authentic physics, and 256-color software palettes
        matter. This covers vanilla (`2` to `4`), limit-removing (`2` and `3`), Boom (`9`), MBF (`11`), and MBF21 or
        ID24 (`21`) releases.
    *   Representative presets include *Alien Vendetta*, *Ancient Aliens*, *AUGER;ZENITH*, *BTSX*, and *Eviternity II*.
        It also covers *Going Down Turbo*, *Legacy of Rust*, *Overboard*, and *Sigil*. Challenge mapsets such as
        *Sunder*, *Sunlust*, and *Valiant* use it too.
    *   OTEX is a standard-resolution, 8-bit paletted texture pack and runs natively in DSDA-Doom.
*   **UZDoom exceptions**: Reserve `uzdoom` for mapsets requiring ZScript or UDMF scripting (*MyHouse.pk3*) and Raven
    Software or Rogue Entertainment games (*Heretic*, *Hexen*, *Strife*). Also use `uzdoom` for pre-`UMAPINFO` mapsets
    relying on `ZMAPINFO` and `ACS` for episode menus, episode pistol starts, and weather effects (*Eviternity*, which
    still declares `"complevel": 11` for `-e dsda-doom` or `-e woof` overrides).
*   **Explicit Boom compatibility levels**: `configs/dsda-doom/dsda-doom.cfg` sets `default_compatibility_level 21`, so
    older mapsets without a `COMPLVL` lump would run under MBF21 physics if left unset. Every `dsda-doom` preset (and
    any Boom-compatible `uzdoom` preset such as `eviternity`) must declare an explicit `"complevel"` integer:
    *   `2`: Doom v1.9 and Doom II.
    *   `3`: The Ultimate Doom and *Sigil*.
    *   `4`: Final Doom (*TNT: Evilution* and *The Plutonia Experiment*).
    *   `9`: Boom 2.02.
    *   `11`: MBF.
    *   `21`: MBF21 and ID24.

## Three-tier declarative launch configuration

*   **Typed domain fields over flag-stripping heuristics**: Separate preset launch configuration into three orthogonal
    fields rather than embedding port-specific flags in universal slices and scraping strings at runtime:
    1. `complevel` (`*int` `0..17` or `21`; `ComplevelUnset = -1` in `OverrideSet.Complevel`): Synthesized automatically
       as `-complevel <N>` by `buildEngineArgs` (`internal/engine/runner.go`) on `args-style: "boom"` engines unless
       `-complevel` already appears in `engine-args`, `args`, or CLI extra arguments. Omitted naturally on
       `args-style: "zdoom"`.
    2. `engine-args` (`map[string][]string` keyed by canonical engine ID, plus `OverrideSet.EngineArgs`,
       `Override.AppendEngineArgs`, and repeatable `--engine-args <engine>=<flags>`): Port-specific launch flags
       normalized through `ResolveEngineAlias` and validated against registered engines by `LintCatalog`.
    3. `args` (`[]string`, plus `append-args` and `--args`): Universal engine-agnostic flags (`-skill`, `-warp`,
       `-fast`, `-nomonsters`, `-respawn`).

## IWAD separation, game classification, and edition policy

*   **No duplicate IWADs and DRY game inference**: Never place a base game IWAD inside `files`; specify it only in
    `iwad`. Doom-family IWADs (`DOOM.WAD`, `DOOM2.WAD`, `TNT.WAD`, `PLUTONIA.WAD`) infer `"doom"` (`catalog.CoreGame`)
    via `catalog.InferGameFromIWAD` so Doom presets omit `"game"` (preserving single-file `cp` promotion from
    `<ConfigDir>/catalog.d/`). Curated non-Doom presets (`HERETIC.WAD`, `HEXEN.WAD`, `STRIFE1.WAD`) must explicitly
    declare `"game"` (`"heretic"`, `"hexen"`, or `"strife"`), validated by `LintCatalog`.
*   **Curated edition policy and taxonomy metadata**:
    *   Every `LayerCurated` preset in `catalog/preset.<id>.json` must declare `author`, `release-date`, `category`,
        and a unique positive `sort` integer spaced by 10.
    *   Each curated preset must also declare `genre`, `difficulty`, `quality`, and `links` (with `PrimaryURL()`
        rendered as a clickable title in [docs/reference.md](../../docs/reference.md)).
    *   When an author releases a sanctioned compatibility update or rebalanced edition, curate the definitive release
        instead of keeping broken older mirrors (such as *Going Down Turbo* via `gdturbo.wad` and `Veddge`'s April 2025
        update of *MyHouse.pk3*).
    *   Route legacy shorthand queries (`doom gd`, `doom going-down`) to the canonical preset via
        `NormalizePresetQuery`.

## Filenames, aliases, load ordering, and soundtrack hygiene

*   **Canonical archive filenames and single-source aliases**: `files[].name` must match the exact canonical filename
    inside the upstream `.zip` archive (`Eviternity II.wad`, `Sunder 2512.wad`, `SODfinal.wad`, `aaliens.wad`,
    `scythe.wad`, or `TNTR.WAD`). Reserve `files[].aliases` strictly for genuine external distribution or Steam and GOG
    rerelease stems (`sigil.wad`, `sigil2.wad`, `sigil_ii.wad`, `sunder.wad`). Never add case, space, dash, or
    underscore variants that `catalog.NormalizeFilename` already resolves. Both `catalog.DirIndex` and
    `steam.DefaultTargetPatterns()` derive lookup tables directly from `files[].aliases`.
*   **DeHackEd extraction, load ordering, and README normalization**:
    *   Order `.deh` and `.bex` patches after map `.wad` files (`runner.go` splits `.deh` and `.bex` into `-deh` on
        Boom ports while preserving relative order).
    *   When a preset declares both a `.wad` and `.deh` file and its direct `.wad` embeds a `DEHACKED` lump (such as
        `DoomZero.wad`), `wad.Downloader` extracts the lump atomically via `internal/wadfmt`.
    *   During `.zip` extraction, `orderReadmeCandidates` ranks companion `.txt` manuals by stem, alias, and preset
        name (skipping `license.txt`) and renames generic `readme.txt` fallbacks to `<primaryWadStem>.txt` so manuals
        never collide in `wads-dir`.
    *   `DirIndex.ResolveReadme` matches versioned suffixes via `IsReadmeSuffix` without matching sequel numbers (`2`)
        or borrowing base IWAD `.txt` files for PWAD presets.
*   **Soundtrack and subset WAD hygiene**:
    *   **Default-on soundtrack**: Attach `{"name": "idkfa 2024.wad", "optional": true}` to presets relying on stock
        Doom or Doom II `D_*` MIDI slots without custom music. This covers official releases (`doom`, `doom-ii`,
        `master-levels`, `no-rest-for-the-living`) and classic homages (`doom-the-way-id-did`,
        `doom-ii-the-way-id-did`, `no-end-in-sight`).
    *   **Default-off soundtrack**: Attach `{"name": "idkfa 2024.wad", "optional": true, "disabled": true}` to presets
        that support `D_*` slot replacement while supplying custom or remapped music (`tnt-evilution`,
        `the-plutonia-experiment`, `deathless`, `doom-zero`, `nostalgia`). Players can opt in via `include-files`
        (`doom wads set <name> --include-file "idkfa 2024.wad"` or TUI `Launch Options`).
    *   **Excluded soundtracks**: Never attach `idkfa 2024.wad` to expansions or megawads with bespoke scores
        (`legacy-of-rust`, `sigil`, `ancient-aliens`, `eviternity-ii`, and similar mapsets).
    *   **Subset WADs and soundtrack synthesis**: Never list modder-only standalone subset WADs (`id1-res.wad`,
        `id1-weap.wad`) alongside full runtime archives (`id24res.wad` and `id1.wad`), and never add `extras.wad` to
        preset `files`. `steam.TargetPatternsForCatalog` adds `extras.wad` automatically whenever a preset references
        `idkfa 2024.wad`, ranking Nightdive `rerelease/` paths ahead of `base/` and synthesizing
        `<WadsDir>/idkfa 2024.wad` via `steam.SynthesizeIDKFAWAD`.

## Verified sources and synchronization workflow

*   **HTTPS URLs and SHA-256 digests**: Every `sources[].url` must use `https://` and end in `.zip`, `.wad`, or `.pk3`.
    Prefer full `.zip` releases that bundle `.txt` manuals as the primary mirror, and place Doomworld web pages in
    `links[]` using `"rel": "idgames"`. Every `LayerCurated` source must declare a verified lowercase 64-character hex
    `sha256` digest (`sha256` stays optional on `LayerUser` presets in `catalog.d/`).
*   **Build and lint parity**: After editing any file in `catalog/`, run `go run ./cmd/doom-dev build .` to regenerate
    the preset table in [docs/reference.md](../../docs/reference.md). Then run `go run ./cmd/doom-dev lint .` to verify
    schema, engine reference, digest, and table parity invariants.
