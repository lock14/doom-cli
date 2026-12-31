# Contributing to doom-cli

This document outlines the repository standards, architectural guidelines, modular package layout, development
workflow, testing requirements, and pull request conventions for `github.com/lock14/doom-cli`.

## Repository design principles

All contributions must respect the core repository invariants:

*   **Declarative entity catalog and single source of truth**: Curated engine and preset definitions live one entity
    per file in [`catalog/`](catalog/) (`engine.<id>.json` and `preset.<id>.json`) and embed via root
    [`embed.go`](embed.go). Each file declares its IWAD mapping, PWAD list, DeHackEd order, metadata, and download URLs.
    Use `doom wads lint` to validate user `catalog.d/` files, `go run ./cmd/doom-dev lint .` for repository lint, and
    `go run ./cmd/doom-dev build .` to update `docs/reference.md`.
*   **Portability and path invariants**:
    *   **Never commit machine-specific settings**: Keep personal user paths (`/home/<username>/`), display
        resolutions, and refresh rates out of tracked configurations, presets, and code.
    *   **Use placeholder tokens**: Use `__RESOLUTION__`, `__REFRESH_RATE__`, and `__SOUNDFONT__` in
        engine configuration templates (`configs/dsda-doom/dsda-doom.cfg`, `configs/uzdoom/autoexec.cfg`). The CLI
        deployment tooling dynamically substitutes these based on runtime display and filesystem detection.
    *   **Standard directory structures**: Respect platform standard directories (XDG on Linux,
        `~/Library/Application Support/` on macOS, and `%LOCALAPPDATA%` and `%USERPROFILE%\Games\Doom\` on Windows).
*   **Destructive safety and backup policy**:
    *   **Atomic writes and bounded backups**: Every CLI and TUI configuration or catalog write creates a
        non-clobbering timestamped backup (`.bak.<timestamp>`, keeping at most `MaxBackupsPerFile = 3` per file) before
        overwriting an existing user file. `fsutil.RemoveBackups` cleans up orphaned backups on entity deletion,
        uninstall, in-TUI `Ctrl+R` resets, and `doom-dev cfg sync`.
    *   **Post-validation rename**: `fsutil.WriteFileAtomic`, `fsutil.WriteReaderAtomic`, `fsutil.CopyFileAtomic`, and
        `fsutil.DownloadVerified` share `writeReaderTempAndRename`. It streams to a same-directory `.doom-tmp-*` file,
        applies `Chmod`, `Sync`, and `Close`, and runs validation callbacks (including SHA-256 checks) before calling
        `fsutil.BackupFile` and `os.Rename` so failed writes never leave spurious `.bak.*` files.
    *   **Safe preset uninstallation**: `doom wads uninstall` (`wad.UninstallPreset`) removes only preset-exclusive
        files (PWAD, PK3, DeHackEd, companion `.txt`, and `.bak.*`) inside primary `wads-dir`. It protects base IWADs,
        shared files (`idkfa 2024.wad` and `VOICES.WAD`), escaping symlinks, and secondary read-only `wads-dirs`.
*   **Verified HTTP downloads and archive security**:
    *   All outbound HTTP downloads (`engine.Installer`, `wad.Downloader`, and `wad.InstallSoundFontContext`) must use
        `fsutil.DownloadVerified` or `fsutil.DownloadVerifiedContext` and `fsutil.UserAgent` (`"doom-cli/2.0"`),
        enforcing bounded stream sizes and rejecting `https://` to `http://` redirect downgrades.
    *   Every curated preset source in `catalog/preset.<id>.json` must include a verified 64-character hex `sha256`
        digest, and `DefaultSoundFontURL` pins an immutable commit paired with `DefaultSoundFontSHA256`.
    *   All archive extractions (`archive/zip`), direct downloads, and relative sub-path resolutions must sanitize entry
        paths via `fsutil.CleanRel` and `fsutil.SafeJoin` and verify containment before any filesystem write.
*   **Two-tier settings precedence and disk-as-state separation**:
    *   **Settings hierarchy**: CLI settings (`theme`, `nerd-fonts`, `wads-dir`, `wads-dirs`, `bin-dir`, and
        `soundfonts-dir`) resolve strictly as `config.json` over platform defaults. `DOOM_CONFIG_DIR` is the sole app
        environment variable, with zero global persistent flags or per-setting `DOOM_*` variables.
    *   **Disk-as-state game discovery**: Never store installed-game state in `config.json`. Derive optional games
        (`heretic`, `hexen`, `strife`) from IWADs on disk via `Catalog.InstalledOptionalGames`. Accept explicit
        `--games` and `--from` overrides on `doom setup`, `doom wads scan`, and `doom wads fetch`.
    *   **Scoped setup and library defaults**: Default `doom setup` to 4 core steps (`--wads none`), require an explicit
        target or `all` on `doom wads fetch`, and gate bulk `DownloadAll` runs on base IWAD presence. Default
        `doom wads` and `doom wads list` to installed and user presets (toggling the full catalog via `--all`, `F3`, or
        `Ctrl+T`), and guide omitted positional arguments with `exactArgsWithHint`.
*   **Doom engine selection and preset hygiene**:
    *   **DSDA-Doom**: Default for vanilla (`2` to `4`), limit-removing, Boom (`9`), MBF (`11`), MBF21 (`21`), and ID24
        (`21`) Doom presets where demo accuracy and 256-color software palettes matter. Examples include
        *Alien Vendetta*, *Ancient Aliens*, *BTSX*, *Eviternity II*, *Going Down Turbo*, and *Sunlust*. OTEX is an
        8-bit paletted texture pack and runs natively in DSDA-Doom.
    *   **UZDoom**: Reserved for mapsets needing ZScript or UDMF (*MyHouse.pk3*) and Raven or Rogue games (*Heretic*,
        *Hexen*, *Strife*). Also used for pre-`UMAPINFO` mapsets relying on `ZMAPINFO` and `ACS` for episode menus and
        weather effects (*Eviternity*, which still declares `"complevel": 11` for Boom-port overrides).
    *   **Hyphenated kebab-case JSON keys and typed launch fields**: Use hyphenated `kebab-case` across all `doom-cli`
        JSON files (`config.json`, `catalog/*.json`, `catalog.d/*.json`, and `themes/*.json`), with
        `DisallowUnknownFields()` on entity and theme decoders. Model launch options via typed `complevel` integers
        (`0..17` or `21`), per-engine `engine-args` maps, and universal `args` slices rather than scraping flag strings
        at runtime.
    *   **Lookup safety and soundtrack hygiene**: Read and launch commands (`doom <wad>`, `wads show`, `wads fetch`)
        use 4-tier `Catalog.Find`. Mutating or destructive commands (`set`, `reset`, `remove`, `uninstall`) must use
        `Catalog.FindExact` or `FindEngine` without substring guessing. Enable `idkfa 2024.wad` by default only on
        stock-MIDI presets, mark it `"disabled": true` when a preset supplies custom music, and omit it from
        bespoke-score megawads like `legacy-of-rust`.
    *   **Curated edition policy and taxonomy metadata**: Every curated preset must declare `genre`, `difficulty`,
        `quality`, and `links`. `PrimaryURL()` renders as a clickable `docs/reference.md` title link, while taxonomy
        fields surface in `doom wads list`, `doom wads show`, and the TUI browser and preview pane. When a mapset has an
        author-sanctioned update (such as *Going Down Turbo* or `Veddge`'s 2025 *MyHouse.pk3* release), curate the
        definitive edition and alias legacy queries via `NormalizePresetQuery`.
    *   **No duplicate IWADs and DRY game classification**: Never include the base game IWAD in `files`; specify it
        only in `iwad`. Doom-family IWADs (`DOOM.WAD`, `DOOM2.WAD`, `TNT.WAD`, `PLUTONIA.WAD`) infer `"doom"` via
        `catalog.InferGameFromIWAD` and omit `"game"`. Non-Doom presets must explicitly declare `"heretic"`, `"hexen"`,
        or `"strife"`.
    *   **Unified launch argument and preview synthesis**: `PrepareLaunch` and `FormatLaunchPreview` share
        `resolveEngineConfig` and `buildEngineArgs` so live execution, `doom wads show`, and the TUI command preview
        never diverge. Shared synthesis keeps argument ordering (prefix flags, WADs, engine defaults, and preset flags),
        `LoadMapsAfterMods` sorting, and missing optional file omission identical everywhere.
    *   **Four-tier preset readiness predicates**: Route every `FileSpec` lookup through `DirIndex.ResolveFileSpec`:
        *   `DirIndex.IsPresetInstalled`: Checks the base IWAD and required files for launch readiness and search.
        *   `DirIndex.ArePresetFilesInstalled`: Checks required files only for `wad.Downloader` (rebuilding the index
            only after an archive downloads).
        *   `DirIndex.NeedsSteamDiscovery`: Checks for missing download sources, IWADs, or optional files to gate
            Steam and GOG extraction during `doom wads fetch` and TUI `Ctrl+F`.
        *   `areAllPresetFilesPresent`: Checks IWAD, required, and optional files so TUI `Ctrl+F` triggers when only
            optional assets like `idkfa 2024.wad` are missing.
    *   **Filename normalization and declarative aliases**: Maintain case-insensitive, punctuation-tolerant file
        resolution (`catalog.NormalizeFilename`) across WAD roots, archive extraction, and storefront discovery. Pair
        it with tiered preset lookup (`Catalog.Find`, `Catalog.FindExact`, and `catalog.NormalizePresetQuery`) across
        WAD stems, Roman numerals, and initialisms. Declare alternate upstream filename stems once in `files[].aliases`
        so `catalog.DirIndex` and `steam.DefaultTargetPatterns()` stay in sync.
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
├── docs/                   # End-user How-to guides (launcher-guide.md, customization.md) and unified reference.md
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
│   ├── repolint/           # Maintainer catalog, documentation, and reference table synchronization tooling
│   │   ├── lint_catalog.go # Schema, reference, digest, personal-path, and template linter
│   │   ├── lint_docs.go    # Documentation typography, relative link, anchor, and JSON block linter
│   │   ├── lint_tests.go   # AST test-hygiene gate covering assertions, fuzzers, and examples
│   │   └── reference.go    # Synchronizes curated catalog/*.json into docs/reference.md (doom-dev build)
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
     Then populate metadata fields (`author`, `release-date`, `category`, and `links`). Also set `genre`, `difficulty`,
     `quality`, and a unique positive `sort` integer spaced by 10.
   - **IWAD separation and optional game metadata**: Omit the base game IWAD from `files`. Omit `"game"` on
     Doom-family presets (inferred automatically from `iwad` as `"doom"`), and set `"game"` explicitly (`"heretic"`,
     `"hexen"`, `"strife"`) on non-Doom id Tech 1 presets.
   - **Canonical archive filenames and aliases**: `files[].name` must match the exact filename inside the upstream
     `.zip` archive (such as `Eviternity II.wad`, `Sunder 2512.wad`, or `SODfinal.wad`). Reserve `files[].aliases`
     strictly for external distribution or rerelease filename stems (`sigil.wad`, `sigil2.wad`, `sunder.wad`).
   - **Source URLs and digests**: Every `sources[].url` must use `https://` and end in `.zip`, `.wad`, or `.pk3`.
     Curated sources in `catalog/preset.<id>.json` also require a lowercase 64-character hex `sources[].sha256` digest
     (`sha256` stays optional in `catalog.d/`). Place Doomworld web pages in `links[]` with `"rel": "idgames"`.
2. Synchronize the `docs/reference.md` preset table and run the repository linter:
   ```bash
   go run ./cmd/doom-dev build .
   go run ./cmd/doom-dev lint .
   ```
3. Verify catalog invariant tests pass:
   ```bash
   go test -v -race ./internal/catalog/... ./internal/repolint/...
   ```

### Adding or promoting a curated engine

1. Create `catalog/engine.<id>.json` (or copy from `~/.config/doom-cli/catalog.d/engine.<id>.json`) with
   `kind: "engine"`, `id`, `display-name`, `description`, and `family`. Also configure `args-style` (`"boom"` or
   `"zdoom"`), `binary`, `badge`, and an optional `install` recipe.
2. Run `go run ./cmd/doom-dev lint .` and `go test -v -race ./...`.

### Adding a built-in theme

1. Open `internal/tui/builtin_themes.go`.
2. Define a new `Theme` entry in `BuiltinThemes` and `ListBuiltinThemes`:
   - **60-30-10 design principle**:
     - **60% canvas neutral**: `Muted`, `KeyDesc`, and background surfaces.
     - **30% structural framing**: Borders (`BorderActive` and `BorderInactive`), titles (`TitleActive` and
       `TitleInactive`), `Label`, and engine tags (`TagDSDA` and `TagUZDoom`).
     - **10% focused accent**: Brand banner (`BrandCap`, `BrandText`, `BrandBg`), cursor (`CursorBar` and `CursorText`),
       `Prompt`, and `Keycap`.
   - Ensure high contrast for readability across dark terminal backgrounds.
3. Update the built-in theme list in `docs/reference.md` and `.agents/rules/monospace-tui.md`.
4. Test with:
   ```bash
   go run ./cmd/doom config themes
   go run ./cmd/doom config set theme <new_theme>
   go run ./cmd/doom wads
   ```

### Synchronizing engine configuration templates

When refining the curated engine configurations (`configs/uzdoom/autoexec.cfg` and `configs/dsda-doom/dsda-doom.cfg`)
after testing in-game settings on a local machine, use the maintainer command `doom-dev cfg sync`:

1. Inspect differences between the repository templates and your installed system configurations:
   ```bash
   go run ./cmd/doom engines cfg diff
   ```
2. Pull live tweaks back into `configs/uzdoom/autoexec.cfg` and `configs/dsda-doom/dsda-doom.cfg` (automatically
   restoring `__RESOLUTION__`, `__REFRESH_RATE__`, and `__SOUNDFONT__` placeholder tokens):
   ```bash
   go run ./cmd/doom-dev cfg sync
   ```
3. Verify the change introduces zero personal paths:
   ```bash
   go run ./cmd/doom-dev lint .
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
| `make lint` | `golangci-lint` (or `go vet` and `revive`) | Runs `.golangci.yml` checks with `go vet` and Revive fallback |
| `make docs-lint` | `doom-dev lint` and `tw-lint` | Runs repo lint plus optional `tw-lint docs .` using `.tw-lint.yaml` |
| `make build-docs` | `doom-dev build .` | Synchronizes curated `catalog/*.json` preset table into `docs/reference.md` |
| `make format` | `gofmt -s -w .` | Simplifies and formats all Go source files |
| `make format-check` | `gofmt -s -l .` | Verifies Go source formatting without modifying files |
| `make tidy` | `go mod verify && go mod download` | Verifies module checksums and downloads Go dependencies |
| `make tidy-check` | `go mod verify && go mod tidy && git diff` | Verifies `go.mod` and `go.sum` are tidy with zero diff |
| `make check` | Full test and lint pipeline | Runs formatting, tidy, linters, tests, path audit, and optional `tw-lint` |
| `make clean` | `rm -rf bin` | Cleans temporary build artifacts |
| `make help` | Target list | Displays available developer targets |

## Go code style and quality standards

*   **Formatting**: Always format code using `gofmt -s -w .` (simplifying slice and composite literal syntax).
*   **Maximum line length (120 columns for code, 80 for comments)**: Enforce a strict 120-character line limit on Go
    code via `.editorconfig` and Revive's `line-length-limit` rule in `revive.toml`, wrapping long strings, command
    invocations, and error messages cleanly. Wrap Go doc and implementation comments at 80 columns so they render
    cleanly in `go doc` and side-by-side pull request diffs.
*   **Receiver naming**: Use short (1 to 2 letters), mnemonic receiver names consistently across methods on a type.
    Never use `this` or `self`.
*   **Avoid identifier shadowing**: Never shadow Go built-in identifiers (such as `min`, `max`, `len`, `cap`, or
    `new`). Use descriptive identifiers such as `maxVal`, `count`, or `limit`.
*   **Documentation comments**: Start all exported package, type, interface, constant, and function doc comments with
    the symbol name in complete sentences, stating contracts and error behavior while explaining "why" in inline
    comments.
*   **Package boundaries and file-size discipline**: Keep player-facing runtime packages strictly separated from
    maintainer-only `internal/repolint`, use singular domain package names (`portcfg`, `wadfmt`, `fsutil`), and share
    binary WAD lump primitives via `internal/wadfmt`. Split `.go` and `*_test.go` files before they exceed roughly
    `900` to `1,000` lines.
*   **Static analysis**: Code must pass `golangci-lint run ./...` (configured in `.golangci.yml`) with zero warnings.
    Without `golangci-lint` installed, `make lint` falls back to `go vet ./...` and
    `revive -config revive.toml -formatter friendly -set_exit_status ./...`.

## Testing conventions

*   **Table-driven tests**: Use table-driven tests for unit testing with descriptive test case names.
*   **Hardened concurrency and randomization**: All tests must pass cleanly under `-race` (race detector) and
    `-shuffle=on` (test order randomization).
*   **Filesystem isolation**: File resolution, deployment, and extraction tests must execute within isolated
    temporary directories (`t.TempDir()` or `os.MkdirTemp`) and clean up completely.
*   **Test-hygiene AST gate**: Keep `internal/repolint` test-hygiene checks green via `doom-dev lint .`, using
    `// testlint:ignore <rule>: <reason>` only for justified exceptions.
*   **Native Go fuzzing and seed reachability**: Keep `Fuzz*` targets with seed-reachability tests in `*_fuzz_test.go`
    for parsers, path confinement, archive extraction, and argument round-trips. Run smoke checks with
    `go test -fuzz=<Name> -fuzztime=3s ./internal/<pkg>` and deeper runs with `-fuzztime=30s`.
*   **Calibrated mutation testing**: Per-package efficacy and mutant-coverage floors live in `.gremlins.yaml` and run
    via `.github/workflows/mutation.yml` (diff-scoped on PRs and weekly full suite). Ignore benign equivalent mutants
    and avoid overfitting tests to internal layout.
*   **Clean-room audit stopping rule**: Run one full repository audit plus at most one narrow diff-scoped verification
    pass on the resulting fixes, stopping once Critical and High findings reach zero.
*   **Catalog lint, doc parity, and path invariant tests**: Every test run includes automated validation that:
    1. Curated entities in `catalog/*.json` pass strict schema validation and synchronize with `docs/reference.md`.
    2. Public Cobra commands, flags, `config.json` keys, and built-in themes appear in `docs/reference.md` tables,
       user guide prose (`README.md` and `docs/`), and `llms.txt`. Hidden maintainer commands (`Hidden: true`) stay
       absent from all player-only docs (`cmd/doom/doc_parity_test.go`).
    3. Zero absolute personal user paths exist in configuration files, catalog entities, documentation, or test
       fixtures.

## Documentation boundaries and synchronization

*   **User-facing documentation**: Follow a progressive Diátaxis split across `README.md` (concise landing page and
    quick-start on-ramp), `docs/launcher-guide.md` and `docs/customization.md` (plain-English How-to guides), and
    `docs/reference.md` (unified lookup tables and generated preset catalog). Keep internal developer commands and
    compiler details out of all player docs.
*   **Contributor-facing documentation**: `CONTRIBUTING.md` covers developer setup, `make` targets, code style,
    modular package maps, how-to guides, and pull request guidelines.
*   **Agent and architectural invariants**: `AGENTS.md` encodes core architectural invariants, path tokens, safety
    rules, and verification checklists at the repository root. Glob-scoped rules live in `.agents/rules/`
    (`catalog-curation.md`, `documentation-style.md`, `monospace-tui.md`), contributor TUI skills live in
    `.agents/skills/`, and [`skills/doom-cli/SKILL.md`](skills/doom-cli/SKILL.md) provides the embedded player skill
    exposed via `doom skill`.
*   **Mandatory synchronization and linting**: Whenever presets, engine settings, build targets, or CLI mechanics
    change, update Go doc comments and coupled Markdown docs in the same pull request. Synchronize player docs
    (`README.md`, `docs/`, `skills/doom-cli/SKILL.md`) alongside contributor and index surfaces (`CONTRIBUTING.md`,
    `AGENTS.md`, `.agents/`, and `llms.txt`). Run `make docs-lint` to execute `go run ./cmd/doom-dev lint .` and
    optional `tw-lint` checks (from [lock14/agent-skills](https://github.com/lock14/agent-skills)) using
    [`.tw-lint.yaml`](.tw-lint.yaml).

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

## Releasing

Pushing an annotated `vX.Y.Z` tag on `main` triggers [`.github/workflows/release.yml`](.github/workflows/release.yml).
The workflow runs a pre-release `verify` gate (`golangci-lint`, `doom-dev lint`, `-race` tests, and `govulncheck`),
builds cross-platform archives (`linux`, `darwin`, and `windows` for `amd64` and `arm64`) with per-archive SPDX SBOMs
and `checksums.txt` via GoReleaser (`.goreleaser.yaml`) and Syft, and attaches GitHub build provenance attestations:

```bash
git checkout main && git pull --ff-only origin main
git tag -a v0.1.0 -m "Release v0.1.0"
git push origin v0.1.0
```
