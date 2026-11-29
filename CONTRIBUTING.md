# Contributing to doom-cli

This document outlines the repository standards, architectural guidelines, modular package layout, development
workflow, testing requirements, and pull request conventions for `github.com/lock14/doom-cli`.

## Repository design principles

All contributions must respect the core repository invariants:

*   **Declarative entity catalog and single source of truth**: All curated engine and preset definitions, IWAD
    mappings, PWAD file lists, DeHackEd orderings, metadata, and download URLs are defined one entity per file in
    [`catalog/`](catalog/) (`engine.<id>.json` and `preset.<id>.json`) and embedded directly via the root
    [`embed.go`](embed.go). Use `doom wads lint` to validate schema and invariants, and `doom wads build` to
    synchronize `README.md`.
*   **Portability and path invariants**:
    *   **Never commit personal user paths, display resolutions, or refresh rates**: Do not commit paths like
        `/home/<username>/`, hardcoded display resolutions, or fixed monitor refresh rates into configurations, presets,
        or code.
    *   **Use placeholder tokens**: Use `__RESOLUTION__`, `__REFRESH_RATE__`, and `__SOUNDFONT__` in
        engine configuration templates (`configs/dsda-doom/dsda-doom.cfg`, `configs/uzdoom/autoexec.cfg`). The CLI
        deployment tooling dynamically substitutes these based on runtime display and filesystem detection.
    *   **Standard directory structures**: Respect platform standard directories (XDG on Linux,
        `~/Library/Application Support/` on macOS, and `%LOCALAPPDATA%` and `%USERPROFILE%\Games\Doom\` on Windows).
*   **Destructive safety and backup policy**: Any configuration or catalog write (`doom engines cfg install`,
    `doom engines install`, `doom setup`, `doom config set`, `doom engines add`, `doom engines set`, `doom wads add`,
    `doom wads set`, and `Ctrl+S` in the TUI `Launch Options` and `Configuration Manager` views) must write atomically
    and generate non-clobbering timestamped backups (`.bak.<timestamp>`, retaining at most `MaxBackupsPerFile = 3` per
    file and cleaning up backups via `fsutil.RemoveBackups` on entity or override deletion, `doom wads uninstall`,
    in-TUI `Ctrl+R` resets, and repository templates during `doom engines cfg sync`) before overwriting any existing
    user file. `fsutil.WriteFileAtomic`, `fsutil.WriteReaderAtomic`, `fsutil.CopyFileAtomic`, and
    `fsutil.DownloadVerified` share `writeReaderTempAndRename`, which streams to a same-directory `.doom-tmp-*` file,
    applies `Chmod`, `Sync`, and `Close`, and runs any validation callback (including SHA-256 verification) before
    calling `fsutil.BackupFile` and `os.Rename` so failed or corrupt writes never create spurious `.bak.*` files.
    `doom wads uninstall` (`wad.UninstallPreset`) removes only preset-exclusive PWAD, PK3, DeHackEd, companion `.txt`,
    and `.bak.*` files inside primary `wads-dir`, refusing to delete base IWADs, shared files (`idkfa 2024.wad`,
    `VOICES.WAD`), symlinks escaping `wads-dir`, or files inside secondary read-only `wads-dirs`.
*   **Verified HTTP downloads and archive security**: All outbound HTTP downloads (`engine.Installer`,
    `wad.Downloader`, and `wad.InstallSoundFontContext`) must use `fsutil.DownloadVerified` or
    `fsutil.DownloadVerifiedContext` and `fsutil.UserAgent` (`"doom-cli/2.0"`), enforcing bounded stream sizes and
    rejecting `https://` to `http://` redirect downgrades. Every curated preset source in `catalog/preset.<id>.json`
    must include a verified 64-character hex `sha256` digest, and `DefaultSoundFontURL` is pinned to an immutable commit
    with `DefaultSoundFontSHA256`. All archive extractions (`archive/zip`), direct downloads, and relative sub-path
    resolutions must sanitize entry paths via `fsutil.CleanRel` and `fsutil.SafeJoin` and verify containment before any
    filesystem write.
*   **Two-tier settings precedence and disk-as-state separation**: CLI settings (`theme`, `nerd-fonts`, `wads-dir`,
    `wads-dirs`, `bin-dir`, and `soundfonts-dir`) resolve in a strict two-tier hierarchy (`config` in `config.json`
    takes precedence over platform `default` values), with `DOOM_CONFIG_DIR` as the sole app environment
    variable and zero global persistent flags or per-setting `DOOM_*` environment variables. Never store installed-game
    state in `config.json`; derive installed optional games (`heretic`, `hexen`, `strife`) directly from IWADs on disk
    via `Catalog.InstalledOptionalGames` (with explicit `--games` overrides on `doom setup`, `doom wads scan`, and
    `doom wads fetch all`, plus explicit `--from` directory overrides on `doom setup`, `doom wads scan`, and
    `doom wads fetch`), default `doom setup` to 4 core steps (`--wads none`), require an explicit preset target or
    `all` on `doom wads fetch`, gate bulk `DownloadAll` runs on base IWAD presence, default `doom wads` and
    `doom wads list` to installed presets (plus `LayerUser` custom presets, with `--all` and TUI `F3` or `Ctrl+T` for
    the full catalog), and provide actionable usage hints via `exactArgsWithHint` when positional arguments are omitted.
*   **Doom engine selection and preset hygiene**:
    *   **DSDA-Doom**: Default for all classic vanilla (`complevel` `2`, `3`, `4`), limit-removing (`2`, `3`), Boom
        (`9`), MBF (`11`), MBF21 (`21`), and ID24 (`21`) Doom presets where demo accuracy, standard physics, custom
        256-color software palettes, and speedrunning precision are desired (such as *Alien Vendetta*, *Ancient Aliens*,
        *AUGER;ZENITH*, *BTSX*, *Eviternity II*, *Going Down Turbo*, *Legacy of Rust*, *Overboard*, *Rowdy Rudy II*,
        *Sigil*, *Sunder*, *Sunlust*, and *Valiant*). OTEX is a standard-resolution, 8-bit paletted texture pack and
        runs natively in DSDA-Doom.
    *   **UZDoom**: Reserved for mapsets requiring ZScript or UDMF scripting (*MyHouse.pk3*), pre-`UMAPINFO` mapsets
        relying on ZDoom `ZMAPINFO` and `ACS` for chapter menus and weather effects (*Eviternity*, which also declares
        `"complevel": 11` for Boom-port overrides), and Raven Software or Rogue Entertainment games (*Heretic*, *Hexen*,
        *Strife*).
    *   **Hyphenated kebab-case JSON keys and three-tier launch model**: Standardize all `doom-cli` JSON keys across
        `config.json`, `catalog/*.json`, `<ConfigDir>/catalog.d/*.json`, and `themes/*.json` on hyphenated `kebab-case`
        (`schema-version`, `display-name`, `args-style`, `prefix-args`, `default-args`, `engine-args`, `release-date`,
        `load-maps-after-mods`, `append-files`, `append-args`, `append-engine-args`, `include-files`, `exclude-files`,
        `nerd-fonts`, `wads-dir`, `wads-dirs`, `bin-dir`, `soundfonts-dir`, and `brand-cap`) with
        `DisallowUnknownFields()` on entity and theme decoders, separating typed WAD `complevel` integers (`0..17` or
        `21`), per-engine `engine-args` maps, and universal `args` slices rather than scraping or stripping flag strings
        across engine families at runtime.
    *   **Exact versus fuzzy lookup safety and soundtrack hygiene**: Read and launch commands (`doom <wad>`, `wads show`,
        `wads fetch`) use 4-tier `Catalog.Find`, whereas mutating or destructive commands (`wads set`, `reset`,
        `remove`, `uninstall`, and `engines set`, `reset`, `remove`) must use `Catalog.FindExact` or `FindEngine`
        without substring guessing. Enable optional `idkfa 2024.wad` by default only on presets using stock Doom or Doom
        II MIDI slots, mark it `"disabled": true` (toggleable via `include-files`) on presets that support `D_*`
        replacement while supplying custom or remapped music, and omit it from bespoke-score megawads like
        `legacy-of-rust`.
    *   **Curated edition policy and taxonomy metadata**: Every curated preset in `catalog/preset.<id>.json` must
        declare `genre`, `difficulty`, `quality`, and `links` (with `PrimaryURL()` rendered as a clickable title link in
        `README.md` and surfaced alongside `Engine`, `Genre`, `Difficulty`, and `Quality` in `doom wads list`,
        `doom wads show`, and the interactive TUI preview pane and fuzzy filter). When a mapset has an author-sanctioned
        rebalanced or source-port compatibility edition (such as *Going Down Turbo* (`gdturbo.wad`), `mouldy`'s 2024
        tenth-anniversary remaster of *Going Down* (`gd.wad`), or `Veddge`'s April 2025 update of *MyHouse.pk3* for
        GZDoom 4.14 and UZDoom), curate the definitive edition rather than duplicating versions or keeping incompatible
        older mirrors, and route shorthand queries (`doom gd`, `doom going-down`) to the canonical preset via
        `NormalizePresetQuery`.
    *   **No duplicate IWADs and DRY game classification**: Never include the base game IWAD in `files`. The IWAD must
        only be specified in `iwad`. Doom-family IWADs (`DOOM.WAD`, `DOOM2.WAD`, `TNT.WAD`, `PLUTONIA.WAD`) infer
        `"doom"` automatically via `catalog.InferGameFromIWAD` and omit `"game"`, whereas non-Doom curated presets must
        explicitly declare `"game"` (`"heretic"`, `"hexen"`, `"strife"`).
    *   **Unified launch argument and preview synthesis**: `PrepareLaunch` and `FormatLaunchPreview` share
        `resolveEngineConfig` and `buildEngineArgs` so argument ordering (`PrefixArgs`, `-iwad`, `-file`, `-deh`,
        `DefaultArgs`, Boom `Complevel`, per-engine `EngineArgs`, preset `Args`, `ExtraArgs`), `LoadMapsAfterMods`
        sorting, and missing optional file omission (when `idx != nil`) never diverge between live execution,
        `doom wads show`, and the TUI `Launch Options` command preview.
    *   **Four-tier preset readiness and acquisition predicates**: `DirIndex.IsPresetInstalled` checks the base IWAD
        plus required files for launch readiness and search indexing; `DirIndex.ArePresetFilesInstalled` checks
        required files only for `wad.Downloader` (reusing a single `DirIndex` across `DownloadAll` and rebuilding only
        when an archive downloads); `DirIndex.NeedsSteamDiscovery` checks for no download sources, a missing IWAD, or
        missing optional files to gate Steam and GOG extraction during `doom wads fetch <name>` and TUI `Ctrl+F`; and
        `areAllPresetFilesPresent` checks the IWAD plus all required and optional files so TUI `Ctrl+F` runs when only
        optional assets like `idkfa 2024.wad` are missing, with all `FileSpec` lookups routed through
        `DirIndex.ResolveFileSpec`.
    *   **Filename and preset query normalization and declarative aliases**: Maintain case-insensitive and dash-,
        underscore-, and space-tolerant file resolution (`catalog.NormalizeFilename`) across WAD roots, archive
        extraction, and Steam and GOG discovery, alongside tiered preset query resolution (`Catalog.Find`,
        `Catalog.FindExact`, and `catalog.NormalizePresetQuery`) across WAD stems, Roman numerals, implicit `doom`
        prefixes, and multi-word initialisms. When an upstream archive or rerelease uses a distinct filename stem,
        declare `"aliases"` on the `FileSpec` in `catalog/preset.<id>.json` so both `catalog.DirIndex` and
        `steam.DefaultTargetPatterns()` derive from a single source of truth.
    *   **Two-layer catalog**: Curated defaults in `catalog/*.json` are immutable; user engines, presets, and overrides
        layer cleanly as individual drop-in files in `<ConfigDir>/catalog.d/*.json`, while `<ConfigDir>/config.json`
        stores CLI settings only.

## Architecture and modular package layout

```mermaid
flowchart TD
    subgraph CLI ["doom CLI (Single Static Binary)"]
        TUI["Interactive TUI Browser\n(doom wads / Bubble Tea)"]
        Setup["Turnkey Automated Setup\n(doom setup)"]
        Launch["Direct Game Launcher\n(doom [wad] [flags])"]
        ConfigMgr["CLI Settings & Themes\n(doom config)"]
        EngineMgr["Engine & Port Config Manager\n(doom engines)"]
    end

    subgraph Data ["Two-Layer Catalog & Storage"]
        CatalogDir["catalog/*.json\n(Embedded Curated Engines & Presets)"]
        UserCatalogDir["~/.config/doom-cli/catalog.d/*.json\n(User Engines, Presets & Overrides)"]
        UserConfig["~/.config/doom-cli/config.json\n(CLI Settings Only)"]
        WADsDir["WADs Root Directories\n(IWADs, PWADs, .deh/.bex Patches)"]
        SoundFontsDir["SoundFonts Directory\n(GeneralUser-GS.sf2)"]
    end

    subgraph External ["External Content Discovery"]
        Steam["Steam & GOG Libraries\n(IWADs, Expansions & idkfa 2024.wad)"]
        Mirrors["Doomworld / idgames Mirrors\n(SHA-256 Verified Community WADs)"]
    end

    subgraph Engines ["Target Source Ports"]
        DSDA["DSDA-Doom\n(MBF21 / Vanilla / Demo-Accurate)"]
        UZDoom["UZDoom\n(ZScript / UDMF / ZMAPINFO / Raven)"]
        CustomEngines["Custom Ports\n(Woof!, GZDoom, Crispy Doom)"]
    end

    Setup -->|Auto-Discover| Steam
    Setup -->|Multi-Mirror Fetch| Mirrors
    Steam -->|Extract IWADs & Expansions| WADsDir
    Mirrors -->|Extract PWADs| WADsDir

    CatalogDir --> CLI
    UserCatalogDir --> CLI
    UserConfig --> CLI
    WADsDir --> CLI
    SoundFontsDir --> CLI

    TUI -->|Launch| Engines
    Launch -->|Launch| Engines
```

The repository features a unified, zero-dependency Go CLI (`doom`) that compiles to a single static binary:

```text
doom-cli/
├── embed.go                # Single root embed.FS (catalog/*.json, configs/*/*.cfg, skills/doom-cli/SKILL.md)
├── catalog/                # One-entity-per-file curated catalog (engine.<id>.json, preset.<id>.json)
├── configs/                # Source port configuration templates with runtime placeholder tokens
│   ├── dsda-doom/          # DSDA-Doom configuration template (dsda-doom.cfg)
│   └── uzdoom/             # UZDoom autoexec configuration template (autoexec.cfg)
├── skills/                 # Distributable end-user Agent Skill embedded into the doom binary
│   └── doom-cli/           # Portable CLI operator skill (SKILL.md) installed via 'doom skill install'
├── cmd/doom/               # Command-line interface definitions using Cobra
│   ├── main.go             # Entrypoint, root direct game launcher, path and catalog helpers
│   ├── games.go            # Game-scope (--games), megawad (--wads), target list, and missing-arg hint helpers
│   ├── wads.go             # 'doom wads' TUI browser and subcommands (list, show, fetch, uninstall, scan, add, set)
│   ├── engines.go          # 'doom engines' TUI manager (list, install, add, set, reset, remove, cfg)
│   ├── config.go           # 'doom config' interactive TUI settings editor and subcommands (show, get, set, themes)
│   ├── setup.go            # 'doom setup' turnkey installation workflow
│   └── skill.go            # 'doom skill' embedded SKILL.md stdout emitter, installer, and uninstaller
├── internal/
│   ├── catalog/            # Runtime two-layer entity catalog, store, file resolver, and CP437 decoder
│   │   ├── entity.go       # EngineConfig, Preset, FileSpec, SourceSpec, LinkSpec, and Catalog models
│   │   ├── games.go        # Game inference (InferGameFromIWAD), optional game scoping, and LibraryPresets helpers
│   │   ├── codec.go        # Strict single-document JSON entity decoder and personal-path scanner
│   │   ├── loader.go       # Embedded curated loader, user catalog.d quarantine, and layered merge
│   │   ├── query.go        # Tiered preset and engine query normalization and lookup
│   │   ├── store.go        # User catalog.d write operations (AddEngine, ConfigEngine, AddPreset, ConfigPreset)
│   │   ├── resolve.go      # Multi-root DirIndex, relative sub-path, 1-level subdir, readiness, and README resolver
│   │   └── decode.go       # Robust text decoding with CP437 and DOS box-drawing character detection
│   ├── config/             # Platform path resolvers (paths.go) and settings-only config.json (settings.go)
│   ├── display/            # Native display resolution and refresh rate auto-detection
│   ├── engine/             # Source port runners, argument synthesis, declarative binary installers
│   │   ├── runner.go       # Launch synthesis (PrepareLaunch), zero-I/O preview (FormatLaunchPreview), and execution
│   │   ├── installer.go    # Declarative GitHub release and pinned fallback binary installer
│   │   └── macapp.go       # macOS .app bundle extraction and codesign helper
│   ├── fsutil/             # Atomic writes, backups, SHA-256 verified HTTP downloads (DownloadVerified), and SafeJoin
│   ├── portcfg/            # Two-layer source port configuration rendering, user overlays, diffing, and sync
│   │   ├── render.go       # Placeholder substitution and <ConfigDir>/portcfg/ user overlay application
│   │   ├── overlay.go      # Portable personal override capture (cfg save) and cleanup (cfg reset)
│   │   ├── deploy.go       # Atomic timestamped backup configuration deployment
│   │   └── sync.go         # LCS configuration diffing and maintainer template sync (stripping user overlays)
│   ├── repolint/           # Maintainer catalog, documentation, and README table synchronization tooling
│   │   ├── lint_catalog.go # Schema, reference, digest, personal-path, and template linter
│   │   ├── lint_docs.go    # Documentation typography, relative link, anchor, and JSON block linter
│   │   └── readme.go       # Synchronizes curated catalog/*.json into README.md (doom wads build)
│   ├── steam/              # Storefront discovery, catalog target synthesis, and idkfa 2024.wad synthesis
│   │   ├── vdf.go          # VDF, Windows Registry, Steam and Proton, GOG, Xbox, Epic, Flatpak, and macOS roots
│   │   ├── discover.go     # Pre-walk readiness checks, symlink-safe traversal, and rerelease-first extraction
│   │   └── idkfa.go        # Streaming idkfa 2024.wad soundtrack synthesis from extras.wad
│   ├── tui/                # Terminal user interface components powered by Bubble Tea and Lip Gloss
│   │   ├── launcher.go     # Bubble Tea state machine, update loop, in-TUI asset fetch, and message routing
│   │   ├── options.go      # Unified launch options view, key handling, and override actions (Ctrl+O or F4)
│   │   ├── options_state.go # Launch options form state, argument parsing, and preset synthesis helpers
│   │   ├── config_view.go  # 3-tab in-TUI configuration manager state, navigation, and diff viewport (Ctrl+G or F2)
│   │   ├── config_actions.go # Configuration manager persistence, override resets, and port config actions
│   │   ├── config_tabs.go  # Tab content and footer rendering for the 3-tab configuration manager
│   │   ├── layout.go       # Dynamic viewport and responsive pane geometry calculations
│   │   ├── render.go       # Split-pane UI rendering, badges, status lines, and ANSI truncation helpers
│   │   ├── modals.go       # Expanded CP437 README viewer (Tab or Ctrl+R) and contextual help (F1) modals
│   │   ├── menu.go         # Fallback numbered terminal menu for basic or non-TTY environments
│   │   ├── theme.go        # Theme loading, custom JSON theme decoding, and ANSI and TrueColor styles
│   │   └── builtin_themes.go # Curated color palettes adhering to the 60-30-10 design principle
│   ├── wad/                # WAD downloading, archive extraction, uninstallation, and SoundFont deployment
│   │   ├── downloader.go   # Multi-mirror SHA-256 verified downloader for community megawads
│   │   ├── extract.go      # Zip Slip hardened extractor, DEHACKED lump extractor, and ranked README extractor
│   │   ├── uninstall.go    # Safe preset PWAD uninstaller protecting base IWADs, shared files, and read-only roots
│   │   └── soundfont.go    # Roland SC-55 SoundFont installer
│   └── wadfmt/             # Shared binary Doom IWAD and PWAD lump container parser and streaming builder
└── .agents/                # Glob-scoped domain rules and mono-tui v0.2.5 design and audit skills
    ├── rules/              # Domain rules (catalog-curation.md, documentation-style.md, monospace-tui.md)
    └── skills/             # TUI design and audit skills (mono-tui-design/, mono-tui-audit/)
```

## Developer how-to guides

### Adding or promoting a curated preset

Because user entities in `<ConfigDir>/catalog.d/preset.<id>.json` share the exact same schema as curated entities in
`catalog/preset.<id>.json`, you can test a new preset locally and promote it directly into the repository:

1. Add and test the preset locally using the CLI, or create `catalog/preset.<id>.json` directly:
   ```json
   {
     "schema-version": 1,
     "kind": "preset",
     "id": "my-mapset",
     "name": "My Mapset",
     "engine": "dsda-doom",
     "iwad": "DOOM2.WAD",
     "files": [
       { "name": "mymap.wad" },
       { "name": "mymap.deh" },
       { "name": "idkfa 2024.wad", "optional": true }
     ],
     "complevel": 9,
     "category": "Community Megawad",
     "genre": "Run-and-Gun",
     "difficulty": "Hard",
     "quality": "S-Tier (9.5/10)",
     "compatibility": "Boom",
     "description": "Short description of the mapset and compatibility",
     "author": "Author Name",
     "release-date": "2024",
     "sources": [
       {
         "url": "https://youfailit.net/pub/idgames/levels/doom2/Ports/m-o/mymap.zip",
         "sha256": "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
       }
     ],
     "links": [
       {
         "url": "https://www.doomworld.com/idgames/levels/doom2/Ports/m-o/mymap",
         "rel": "idgames"
       }
     ],
     "sort": 330
   }
   ```
   - **Promote from user catalog**:
     ```bash
     cp ~/.config/doom-cli/catalog.d/preset.my-mapset.json catalog/preset.my-mapset.json
     ```
     Then ensure `author`, `release-date`, `category`, `genre`, `difficulty`, `quality`, `links`, and a unique positive
     `sort` integer (spaced in increments of 10 in display order) are set.
   - **IWAD separation and optional game metadata**: Do not include the base game IWAD in `files`. Omit `"game"` on
     Doom-family presets (inferred automatically from `iwad` as `"doom"`), and set `"game"` explicitly (`"heretic"`,
     `"hexen"`, `"strife"`) on non-Doom id Tech 1 presets.
   - **Canonical archive filenames and aliases**: `files[].name` must match the exact canonical filename inside the
     upstream `.zip` archive (`Eviternity II.wad`, `Sunder 2512.wad`, `SODfinal.wad`, `aaliens.wad`, `scythe.wad`,
     `TNTR.WAD`), while `files[].aliases` is reserved strictly for genuine external distribution or Steam and GOG
     rerelease filename stems (`sigil.wad`, `sigil2.wad`, `sigil_ii.wad`, `sunder.wad`).
   - **Source URLs and digests**: Every `sources[].url` must use `https://` and end in `.zip`, `.wad`, or `.pk3`, and
     every curated preset source in `catalog/preset.<id>.json` must include a lowercase 64-character hex
     `sources[].sha256` digest (`sha256` remains optional on personal presets in `catalog.d/`); Doomworld web pages
     belong in `links[]` with `"rel": "idgames"`.
2. Synchronize the `README.md` preset table and run the catalog linter:
   ```bash
   go run ./cmd/doom wads build
   go run ./cmd/doom wads lint
   ```
3. Verify catalog invariant tests pass:
   ```bash
   go test -v -race ./internal/catalog/... ./internal/repolint/...
   ```

### Adding or promoting a curated engine

1. Create `catalog/engine.<id>.json` (or copy from `~/.config/doom-cli/catalog.d/engine.<id>.json`) with
   `kind: "engine"`, `id`, `display-name`, `description`, `family`, `args-style` (`"boom"` or `"zdoom"`), `binary`,
   `badge`, and optional `install` recipe.
2. Run `go run ./cmd/doom wads lint` and `go test -v -race ./...`.

### Adding a built-in theme

1. Open `internal/tui/builtin_themes.go`.
2. Define a new `Theme` entry in `BuiltinThemes` and `ListBuiltinThemes`:
   - **60-30-10 design principle**:
     - **60% canvas neutral**: `Muted`, `KeyDesc`, and background surfaces.
     - **30% structural framing**: `BorderActive`, `BorderInactive`, `TitleActive`, `TitleInactive`, `Label`,
       `TagDSDA`, and `TagUZDoom`.
     - **10% focused accent**: `BrandCap`, `BrandText`, `BrandBg`, `Prompt`, `CursorBar`, `CursorText`, and `Keycap`.
   - Ensure high contrast for readability across dark terminal backgrounds.
3. Update the built-in theme list in `README.md` and `.agents/rules/monospace-tui.md`.
4. Test with:
   ```bash
   go run ./cmd/doom config themes
   go run ./cmd/doom config set theme <new_theme>
   go run ./cmd/doom wads
   ```

### Synchronizing engine configuration templates

When refining the curated engine configurations (`configs/uzdoom/autoexec.cfg` and `configs/dsda-doom/dsda-doom.cfg`)
after testing in-game settings on a local machine, use the hidden maintainer command `doom engines cfg sync`:

1. Inspect differences between the repository templates and your installed system configurations:
   ```bash
   go run ./cmd/doom engines cfg diff
   ```
2. Pull live tweaks back into `configs/uzdoom/autoexec.cfg` and `configs/dsda-doom/dsda-doom.cfg` (automatically
   restoring `__RESOLUTION__`, `__REFRESH_RATE__`, and `__SOUNDFONT__` placeholder tokens):
   ```bash
   go run ./cmd/doom engines cfg sync
   ```
3. Verify no personal paths were introduced:
   ```bash
   go run ./cmd/doom wads lint
   ```

### Archive security (Zip Slip and path containment)

When extracting archives (`archive/zip`) or joining relative paths under a root directory, always use
`fsutil.SafeJoin(root, rel)` or verify containment against `filepath.Clean(targetDir) + string(filepath.Separator)`
before any filesystem write.

## Development setup and Makefile targets

### Prerequisites

*   Go 1.27.0 or higher
*   GNU Make
*   Git

### Developer Makefile targets

The repository includes a `Makefile` for developer verification and local builds:

| Target | Command | Description |
| :--- | :--- | :--- |
| `make build` | `go build -o bin/doom ./cmd/doom` | Compiles the `bin/doom` static binary |
| `make install` | `cp bin/doom $(PREFIX)/doom` | Builds and installs binary to `~/.local/bin/doom` |
| `make test` | `go test -v -race -shuffle=on ./...` | Runs test suite under race detector with randomized order |
| `make bench` | `go test -bench=. -benchmem ./...` | Runs performance benchmarks with allocation tracking |
| `make lint` | `go vet && revive` | Performs static analysis via `go vet` and Revive |
| `make docs-lint` | `doom wads lint` and `tw-lint` | Runs catalog and doc lint plus optional `tw-lint docs .` using `.tw-lint.yaml` |
| `make format` | `gofmt -s -w .` | Simplifies and formats all Go source files |
| `make format-check` | `gofmt -s -l .` | Verifies Go source files are formatted without modifying files |
| `make tidy` | `go mod verify && go mod download` | Verifies module checksums and downloads Go dependencies |
| `make tidy-check` | `go mod verify && go mod tidy && git diff` | Verifies `go.mod` and `go.sum` are tidy with zero diff |
| `make check` | Full test and lint pipeline | Runs formatting, tidy, linters, tests, path audit, and optional `tw-lint` |
| `make clean` | `rm -rf bin` | Cleans temporary build artifacts |
| `make help` | Target list | Displays available developer targets |

## Go code style and quality standards

*   **Formatting**: Always format code using `gofmt -s -w .` (simplifying slice and composite literal syntax).
*   **Maximum line length (120 columns)**: Enforce a strict 120-character maximum line length limit across the
    repository via `.editorconfig` and Revive's `line-length-limit` rule in `revive.toml`. Long strings, command
    invocations, and error messages must be wrapped cleanly.
*   **Receiver naming**: Use short (1 to 2 letters), mnemonic receiver names consistently across methods on a type.
    Never use `this` or `self`.
*   **Avoid identifier shadowing**: Never shadow Go built-in identifiers (`min`, `max`, `len`, `cap`, `new`,
    `clear`, `copy`, `close`, `delete`). Use descriptive identifiers such as `maxVal`, `count`, or `limit`.
*   **Documentation comments**: All exported packages, types, interfaces, constants, and functions must have
    comprehensive Go doc comments starting with the symbol name and adhering to standard Go and `revive` conventions.
*   **Package boundaries and file-size discipline**: Keep player-facing runtime packages strictly separated from
    maintainer-only `internal/repolint` (runtime packages must never import `internal/repolint`), use singular domain
    package names (`portcfg`, `wadfmt`, `fsutil`), share binary WAD lump primitives via `internal/wadfmt`, and decompose
    `.go` and co-located `*_test.go` files before they exceed roughly `900` to `1,000` lines.
*   **Static analysis**: Code must pass `go vet ./...` and `revive -config revive.toml -formatter friendly ./...`
    with zero warnings.

## Testing conventions

*   **Table-driven tests**: Use table-driven tests for unit testing with descriptive test case names.
*   **Hardened concurrency and randomization**: All tests must pass cleanly under `-race` (race detector) and
    `-shuffle=on` (test order randomization).
*   **Filesystem isolation**: File resolution, deployment, and extraction tests must execute within isolated
    temporary directories (`t.TempDir()` or `os.MkdirTemp`) and clean up completely.
*   **Catalog lint, doc parity, and path invariant tests**: Every test run includes automated validation that:
    1. Curated entities in `catalog/*.json` pass strict schema validation and synchronize with `README.md`.
    2. Public Cobra commands, flags, `config.json` keys, and built-in themes appear in `README.md` and `llms.txt`,
       while `Hidden: true` maintainer commands stay absent from player-only `README.md` (`cmd/doom/doc_parity_test.go`).
    3. Zero absolute personal user paths exist in configuration files, catalog entities, documentation, or test
       fixtures.

## Documentation boundaries and synchronization

*   **User-facing documentation**: `README.md` focuses strictly on user-facing installation, directory layouts, preset
    catalogs, visual profiles, and `doom` CLI usage. Must not contain internal developer commands or compiler details.
*   **Contributor-facing documentation**: `CONTRIBUTING.md` covers developer setup, `make` targets, code style,
    modular package maps, how-to guides, and pull request guidelines.
*   **Agent and architectural invariants**: `AGENTS.md` encodes core architectural invariants, path tokens, safety
    rules, and automated verification checklists at the repository root alongside glob-scoped rules in `.agents/rules/`
    (`catalog-curation.md`, `documentation-style.md`, `monospace-tui.md`) and contributor TUI skills in
    `.agents/skills/`, while [`skills/doom-cli/SKILL.md`](skills/doom-cli/SKILL.md) supplies the embedded player-facing
    CLI operator skill exposed via `doom skill`.
*   **Mandatory synchronization and linting**: Whenever presets, engine settings, build targets, directory layouts, or
    CLI mechanics are modified, update all coupled surfaces (Go doc comments, `README.md`, `CONTRIBUTING.md`,
    `AGENTS.md`, `.agents/`, `skills/doom-cli/SKILL.md`, and `llms.txt`) in the same pull request. Run `make docs-lint`
    to execute `doom wads lint` and, when `tw-lint` from the `technical-writing` skill in
    [lock14/agent-skills](https://github.com/lock14/agent-skills) is installed on `PATH` (or set via `TW_LINT`), run
    full Markdown AST, Vale, and offline link checks using [`.tw-lint.yaml`](.tw-lint.yaml).

## Pre-completion verification checklist

Before opening a pull request or submitting code, verify that `make check` succeeds completely:

```bash
# 1. Format check
make format-check

# 2. Module hygiene check
make tidy-check

# 3. Static analysis and linting
make lint

# 4. Full validation suite (tests with -race and -shuffle=on, catalog lint, path invariants)
make check
```

## Pull request guidelines

1. **Descriptive commits**: Use clean, imperative commit messages
   (such as `Add Sigil II preset and configure DSDA-Doom mapping`).
2. **Path audit**: Verify `git diff` contains zero hardcoded personal user paths or usernames before committing.
3. **Pull request template**: Complete all sections of the [pull request template](.github/PULL_REQUEST_TEMPLATE.md)
   including the design and verification checklists.
