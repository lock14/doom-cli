# Repository guidelines for doom-cli

## Commands and workflow

*   **Verify before completion**: Run `make format-check`, `make tidy-check`, `make lint`, `make docs-lint`, and
    `make check`. `make lint` runs `golangci-lint` (`.golangci.yml`) with `go vet` and `revive` fallback;
    `make check` adds `go test -v -race -shuffle=on ./...`, doc parity, path audits, and optional `tw-lint docs .`.
    Also run `govulncheck ./...` when installed.
*   **Catalog and template maintenance**: After editing `catalog/*.json`, run `go run ./cmd/doom-dev build .` (or
    `make build-docs`) to regenerate the preset table in `docs/reference.md`. Run `make docs-lint`
    (`go run ./cmd/doom-dev lint .` plus optional `tw-lint` with `.tw-lint.yaml`) to verify schemas, digests, docs,
    frontmatter, and import boundaries. Use `go run ./cmd/doom-dev cfg sync` for template syncing; keep `cmd/doom` free
    of hidden maintainer commands and `go/*` AST dependencies.
*   **PR and learning hygiene**: Follow imperative Chris Beams commit rules and ensure `git diff` adds zero personal
    paths. Complete `.github/PULL_REQUEST_TEMPLATE.md` and update PR descriptions with `gh pr edit` on follow-up
    commits. Keep user docs (`README.md`, `docs/`, `skills/`) synchronized with contributor and agent files
    (`CONTRIBUTING.md`, `AGENTS.md`, `.agents/`, and `llms.txt`) in the same PR. Encode user corrections into
    `AGENTS.md` or `.agents/rules/*.md` right away.

## Scoped domain rules and skills

Keep `AGENTS.md` as the single root entry point without `.agents/AGENTS.md` copies or `CLAUDE.md` symlinks. Read the
matching domain file before editing its area:

*   **Catalog and WAD curation**: [catalog-curation.md](.agents/rules/catalog-curation.md) covers `dsda-doom` versus
    `uzdoom` pairing, the explicit `complevel` matrix, edition and taxonomy rules, `files[].aliases`, DeHackEd
    ordering, and `idkfa 2024.wad` soundtrack hygiene.
*   **Markdown and documentation**: [documentation-style.md](.agents/rules/documentation-style.md) defines the
    progressive Diátaxis split (`README.md` and `docs/`), player-only boundaries, multi-doc parity checks, and
    `.tw-lint.yaml` integration with `technical-writing` from
    [lock14/agent-skills](https://github.com/lock14/agent-skills) plus a standalone fallback baseline.
*   **Terminal UI**: [monospace-tui.md](.agents/rules/monospace-tui.md),
    [mono-tui-design](.agents/skills/mono-tui-design/SKILL.md), and
    [mono-tui-audit](.agents/skills/mono-tui-audit/SKILL.md) cover `mono-tui v0.2.5` overrides, `80x24` and `90`-column
    responsive geometry, emoji- and PUA-free default glyphs (`nerd-fonts` opt-in), and footer key parity.

## Architecture and schema invariants

*   **Two-layer catalog and baseline isolation**:
    *   `catalog/*.json` (`LayerCurated`, embedded via root `embed.go`) and `<ConfigDir>/catalog.d/*.json` (`LayerUser`
        entities and `override.*`) share an identical schema for single-file `cp` promotion.
    *   `<ConfigDir>/portcfg/{dsda-doom.cfg,autoexec.cfg}` layers portable user keybinds and CVARs onto curated
        `configs/` templates (`doom engines cfg save` and `reset`, stripped during maintainer `sync`), while
        `config.json` stores CLI settings only.
    *   `LoadCurated`, `LoadLayered`, and `MergeUserDir` must deep-copy slices and maps and reset
        `loadEmbeddedCurated` baselines before merging `catalog.d` so reloads stay idempotent.
    *   Quarantine malformed `catalog.d` files without breaking siblings, and block shadowing curated engine IDs or
        aliases or deleting `LayerCurated` entities.
*   **Typed domain fields over string-scraping heuristics**:
    *   Never overload untyped flag slices or scrape and rewrite CLI strings across engine families at runtime.
    *   Model compatibility as typed `complevel` (`*int` `0..17` or `21`), synthesized as `-complevel <N>` on
        `args-style: "boom"` and omitted on `"zdoom"`.
    *   Scope port-specific flags in `engine-args` keyed by canonical engine ID (`ResolveEngineAlias`), and keep `args`
        universal.
    *   Preserve tri-state semantics across `OverrideSet`, `OverridePatchRequest`, and `PresetConfigOptions`: unchanged
        (`nil`), cleared (`ComplevelUnset = -1` or empty slice or map pointer), and replaced values.
*   **Strict kebab-case and zero legacy shims**:
    *   Use hyphenated `kebab-case` across all `doom-cli`-owned JSON files (`config.json`, `catalog`, `catalog.d`,
        `themes`), CLI flags, and `doom config` keys.
    *   Enforce `DisallowUnknownFields()` and reject trailing tokens on entity and theme decoders (`config.json`
        preserves unknown top-level keys while deduplicating case variants on save).
    *   Only structs decoding external APIs (such as GitHub Releases in `internal/engine/installer.go`) mirror upstream
        casing.
    *   Never add deprecated flag aliases, env fallbacks, shorthand key shims, or single-root wrapper functions; make
        clean breaks and update callers directly.
*   **Two-tier settings, disk-as-state, and lookup safety**:
    *   Resolve CLI settings strictly as `config.json` over platform defaults, with `DOOM_CONFIG_DIR` as the sole app
        environment variable and zero global persistent flags or per-setting `DOOM_*` variables.
    *   Never store installed-game state in `config.json`; derive optional games from on-disk IWADs via
        `InstalledOptionalGames`.
    *   Default `doom setup` to 4 core steps (`--wads none`), require an explicit target or `all` on `doom wads fetch`,
        and skip presets missing their base IWAD during bulk `DownloadAll`.
    *   Default `doom wads` and `doom wads list` to `LibraryPresets`, toggling the full catalog via `--all`, `F3`, or
        `Ctrl+T` (auto-falling back when zero presets exist). On non-TTY stdout, `doom wads` falls back to `wads list`.
    *   Use `Catalog.Find` for read and launch commands, and `Catalog.FindExact` or `FindEngine` for mutating or
        destructive commands (`set`, `reset`, `remove`, `uninstall`).
*   **Five-pillar CLI and unified launch synthesis**:
    *   Organize commands around `doom [wad] [flags]`, `doom wads`, `doom engines`, `doom config`, and `doom setup`,
        paired with helpers `doom completion` and `doom skill` (embedding player-only [SKILL.md](skills/doom-cli/SKILL.md)
        separately from contributor `.agents/skills/`).
    *   Restrict `DisableFlagParsing: true` and `UnknownFlags: true` to root `doom` with zero `reflect` on unexported
        Cobra or pflag fields.
    *   Enforce `cobra.NoArgs` on non-positional commands, enforce `exactArgsWithHint` on positional subcommands, and
        wire `signal.NotifyContext` into `ExecuteContext`.
    *   Share `resolveEngineConfig` and `buildEngineArgs` across `PrepareLaunch` (`filepath.Abs` canonicalization) and
        pure zero-I/O `FormatLaunchPreview`, routing readiness checks through `DirIndex.ResolveFileSpec`.

## Safety, portability, and code boundaries

*   **Portability and Windows locality**:
    *   Never commit personal paths, resolutions, or refresh rates. Use `__RESOLUTION__`, `__REFRESH_RATE__`, and
        `__SOUNDFONT__` tokens in `configs/`, preserving UZDoom's Nightdive "Software-Plus" profile (`F5`, `F6`, `F9`
        only) and DSDA-Doom's software lightmaps and WASD Profile 0 defaults.
    *   On Windows, deploy `dsda-doom.cfg` and `autoexec.cfg` directly to `BinDir` (`$PROGDIR` portable locality).
    *   Bound OS display probes to `1500ms` (`display.DetectDisplay()`), probing once per diff, deploy, or TUI session.
        Skip existing binaries and `.cfg` files without `--force`.
    *   Check all `WadRoots` (`WadsDir` and read-only `WadsDirs`) before downloading or walking game libraries. Narrow
        Steam roots to `steamapps/common`, support `--from` directories, and resolve Steam symlinks up to depth 15 with
        cycle guards.
*   **Atomic writes, verified downloads, and OS confinement**:
    *   Route config and catalog writes through `fsutil` post-validation atomic rename (`writeReaderTempAndRename`) with
        bounded backups (`MaxBackupsPerFile = 3`, cleaned via `RemoveBackups`) while preserving untouched fields.
    *   `wad.UninstallPreset` deletes only preset-exclusive files in primary `WadsDir`, protecting base IWADs, shared
        assets (`idkfa 2024.wad`, `VOICES.WAD`), escaping symlinks, and secondary `WadsDirs`.
    *   Route outbound HTTP downloads through `fsutil.DownloadVerifiedContext` (mandatory curated `sha256`, HTTPS
        downgrade rejection, bounded reads).
    *   Sanitize paths via `fsutil.CleanRel` and `fsutil.SafeJoin`, and confine engine binary and `.app` extraction via
        `os.OpenRoot` with post-extraction symlink-chain verification.
*   **Package boundaries, Go discipline, and CI security**:
    *   Sibling runtime packages under `internal/` and `cmd/doom` must never import maintainer-only `internal/repolint`.
    *   Use singular domain package names (`portcfg`, `wadfmt`, `fsutil`), and share binary `IWAD` and `PWAD` lump
        parsing and building in `internal/wadfmt` (`MaxLumps = 65536`, `io.ReaderAt`).
    *   Split `.go` and co-located `*_test.go` files before roughly `900` to `1,000` lines, wrap Go comments at 80
        columns, and enforce the 120-column code limit (`.golangci.yml`, `revive.toml`) without shadowing Go built-ins.
    *   `doom-dev lint .` enforces AST test-hygiene checks across `*_test.go` files.
    *   Keep native `Fuzz*` suites with seed-reachability tests for parsers and containment invariants.
    *   Calibrated mutation floors live in `.gremlins.yaml` and run via `.github/workflows/mutation.yml`.
    *   Stop clean-room audits once Critical and High findings hit zero.
    *   Never combine `t.Parallel()` with `t.Setenv`, and bind untrusted `${{ github.event.* }}` values through `env:`
        in `.github/workflows/*.yml`.
