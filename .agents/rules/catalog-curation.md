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
        matter. This covers vanilla, limit-removing, Boom, MBF, MBF21, and ID24 releases.
    *   Representative presets include *Alien Vendetta*, *Ancient Aliens*, *AUGER;ZENITH*, *BTSX*, *Eviternity II*,
        *Going Down Turbo*, *Legacy of Rust*, *Overboard*, and *Sigil*. Challenge sets include *Sunder*, *Sunlust*, and
        *Valiant*.
    *   OTEX is a standard-resolution, 8-bit paletted texture pack and runs natively in DSDA-Doom.
*   **UZDoom exceptions**:
    *   Reserve `uzdoom` for ZScript or UDMF scripting (*MyHouse.pk3*) and Raven or Rogue games (*Heretic*, *Hexen*,
        *Strife*).
    *   Also use `uzdoom` for pre-`UMAPINFO` mapsets relying on `ZMAPINFO` and `ACS` (*Eviternity*). It still declares
        `"complevel": 11` for `-e dsda-doom` or `-e woof` overrides.
*   **Explicit Boom compatibility levels**: `configs/dsda-doom/dsda-doom.cfg` sets `default_compatibility_level 21`.
    Older mapsets without a `COMPLVL` lump would run under MBF21 physics if unset, so every `dsda-doom` preset and
    Boom-compatible `uzdoom` preset must declare `"complevel"`:
    *   `2`: Doom v1.9 and Doom II.
    *   `3`: The Ultimate Doom and *Sigil*.
    *   `4`: Final Doom (*TNT: Evilution* and *The Plutonia Experiment*).
    *   `9`: Boom 2.02.
    *   `11`: MBF.
    *   `21`: MBF21 and ID24.

## Three-tier declarative launch configuration

*   **Typed domain fields over flag-stripping heuristics**: Separate preset launch configuration into three orthogonal
    fields rather than embedding port-specific flags in universal slices and scraping strings at runtime:
    1. `complevel` (`*int`): Emitted as `-complevel <N>` on `boom` engines unless already present, and omitted on
       `zdoom`. Uses `ComplevelUnset = -1` to clear.
    2. `engine-args` (map keyed by engine ID): Port-specific flags set via `OverrideSet.EngineArgs` or
       `--engine-args`. Normalized by `ResolveEngineAlias`.
    3. `args` (string slice): Universal flags such as `-skill`, `-warp`, `-fast`, `-nomonsters`, and `-respawn`.

## IWAD separation, game classification, and edition policy

*   **No duplicate IWADs and DRY game inference**:
    *   Never place a base game IWAD inside `files`; specify it only in `iwad`.
    *   Doom-family IWADs (`DOOM.WAD`, `DOOM2.WAD`, `TNT.WAD`, `PLUTONIA.WAD`) infer `"doom"` automatically. Omit
        `"game"` on Doom presets for single-file promotion.
    *   Non-Doom presets (`HERETIC.WAD`, `HEXEN.WAD`, `STRIFE1.WAD`) must declare `"game"` explicitly.
*   **Curated edition policy and taxonomy metadata**:
    *   Every `LayerCurated` preset in `catalog/preset.<id>.json` must declare `author`, `release-date`, `category`,
        and a unique positive `sort` integer spaced by 10.
    *   Each curated preset must also declare `genre`, `difficulty`, `quality`, and `links` (with `PrimaryURL()`
        rendered as a clickable title in [docs/reference.md](../../docs/reference.md)).
    *   When an author releases a sanctioned update, curate the definitive edition instead of keeping older mirrors.
        Examples include *Going Down Turbo* (`gdturbo.wad`) and `Veddge`'s April 2025 *MyHouse.pk3*.
    *   Route legacy shorthand queries (`doom gd`, `doom going-down`) to the canonical preset via
        `NormalizePresetQuery`.

## Filenames, aliases, load ordering, and soundtrack hygiene

*   **Canonical archive filenames and single-source aliases**:
    *   `files[].name` must match the exact filename inside the upstream `.zip` archive, such as `Eviternity II.wad`,
        `Sunder 2512.wad`, or `SODfinal.wad`.
    *   Reserve `files[].aliases` strictly for external distribution or rerelease stems (`sigil.wad`, `sigil2.wad`,
        `sigil_ii.wad`, `sunder.wad`). Never add variants that `catalog.NormalizeFilename` already resolves.
    *   Both `catalog.DirIndex` and `steam.DefaultTargetPatterns()` derive lookup tables directly from
        `files[].aliases`.
*   **DeHackEd extraction, load ordering, and README normalization**:
    *   Order `.deh` and `.bex` patches after map `.wad` files. `runner.go` splits them into `-deh` on Boom ports
        while preserving relative order.
    *   When a direct `.wad` embeds a `DEHACKED` lump (such as `DoomZero.wad`), `wad.Downloader` extracts it via
        `internal/wadfmt`.
    *   During `.zip` extraction, `orderReadmeCandidates` ranks `.txt` manuals by stem, alias, and name. It skips
        `license.txt` and renames `readme.txt` fallbacks to `<primaryWadStem>.txt`.
    *   `DirIndex.ResolveReadme` matches versioned suffixes via `IsReadmeSuffix`. It avoids matching sequel numbers or
        borrowing base IWAD `.txt` files.
*   **Soundtrack and subset WAD hygiene**:
    *   **Default-on soundtrack**: Attach `idkfa 2024.wad` (optional, enabled) to presets using stock `D_*` MIDI
        slots. Examples: `doom`, `doom-ii`, `master-levels`, `doom-the-way-id-did`.
    *   **Default-off soundtrack**: Attach `idkfa 2024.wad` (optional, disabled) to presets with custom music, such as
        `tnt-evilution`, `the-plutonia-experiment`, `deathless`, and `nostalgia`. Opt in via `--include-file`.
    *   **Excluded soundtracks**: Never attach `idkfa 2024.wad` to mapsets with bespoke scores, such as
        `legacy-of-rust`, `sigil`, `ancient-aliens`, or `eviternity-ii`.
    *   **Subset WADs**: Never list standalone subset WADs (`id1-res.wad`, `id1-weap.wad`) alongside full archives
        (`id24res.wad`, `id1.wad`). Never add `extras.wad` to preset `files`.
    *   **Soundtrack synthesis**: `TargetPatternsForCatalog` adds `extras.wad` automatically for `idkfa 2024.wad`. It
        ranks `rerelease/` ahead of `base/` and synthesizes the WAD via `SynthesizeIDKFAWAD`.

## Verified sources and synchronization workflow

*   **HTTPS URLs and SHA-256 digests**:
    *   Every `sources[].url` must use `https://` and end in `.zip`, `.wad`, or `.pk3`. Prefer `.zip` archives with
        manuals, and place Doomworld pages in `links[]` (`"rel": "idgames"`).
    *   Every `LayerCurated` source requires a lowercase 64-character hex `sha256` digest; `sha256` stays optional in
        `catalog.d/`.
*   **Build and lint parity**: After editing any file in `catalog/`, run `go run ./cmd/doom-dev build .` to regenerate
    the preset table in [docs/reference.md](../../docs/reference.md). Then run `go run ./cmd/doom-dev lint .` to verify
    schema, engine reference, digest, and table parity invariants.
