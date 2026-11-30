---
name: mono-tui-design
description: Design and build terminal user interfaces for doom-cli following the Monospace Design TUI (mono-tui v0.2.5) specification and project rules. Use when adding, modifying, or styling TUI views, layouts, themes, or keybindings in internal/tui/ or cmd/doom/.
---

# Monospace TUI design skill

Use this skill when designing, implementing, or refactoring terminal UI views, layouts, themes, or keybindings. It
applies to `internal/tui/`, `cmd/doom/wads.go`, `cmd/doom/engines.go`, and `cmd/doom/config.go`.

## Reference reading order

Always resolve rules in this order (higher overrides lower):

1. [monospace-tui.md](../../rules/monospace-tui.md): Project-specific `[OVERRIDE]`, `[WAIVE]`, and `[P#]` rules for
   `doom-cli`.
2. [standard.md](references/standard.md): The Monospace Design TUI (`mono-tui v0.2.5`) interaction, layout, keyboard,
   and archetype specification.
3. [rendering.md](references/rendering.md): Character encodings, layout geometry, ANSI color palettes, component
   measurements, and color capability degradation (`§R1` to `§R4` and `§R7`).
4. [patterns.md](references/patterns.md): Canonical interaction patterns and audit checklists (`Footer Command Bar`,
   `Focused Surface`, `Master-Detail`, `Expand-to-Focus`, and `Search/Select Set`).
5. [AGENTS.md](../../../AGENTS.md): Repository-wide architecture, glyph hygiene, testing, and code style invariants.

## Design and implementation workflow

1. **Identify the screen and workflow archetype**:
   * Map changes in `doom wads`, `doom engines`, and `doom config` to the `§11.5` fuzzy finder and `Master-Detail`
     split view (`renderPanels`). Place the `Installed` or `Catalog` list on the left (falling back to `Catalog` when
     zero presets exist on disk) and `Preset Details` on the right (`§12.4` search-act and `§12.2` inspect-configure).
   * Place modal workflows inside `Expand-to-Focus` full-pane views (`README Viewer`, `Launch Options — <Name>`,
     `Doom CLI & Engine Configuration`, `Configuration Diff`, and `Keybindings & Features`).
2. **Apply project overrides and glyph hygiene**:
   * Frame panes via `renderBoxWithTitle` (`internal/tui/render.go`) using `lipgloss.RoundedBorder()` and left-aligned
     titles (`[OVERRIDE] §6.1`, `§6.3`, and `§6.6`). Pass `focused = true` on active panes (`Presets` and
     `Expand-to-Focus` views) and `focused = false` on inactive panes (`Preset Details`), applying `BorderFgInactive`
     across all four edges so `.Faint(true)` (`SGR 2`) dims the full frame in `MonochromeTheme`.
   * Render list and form cursors (`renderListLines`, `renderLaunchOptionsView`, and `renderConfigManagerView`) with
     the `2`-column left quarter-block bar (`▎ `, `CursorBar`) plus bold `CursorText` and `ValueBold` (`[OVERRIDE] §7.2
     and §8.1`). Bind `Complevel` to typed `OverrideSet.Complevel` and `-solonet` to `append-engine-args["dsda-doom"]`,
     dimming inapplicable `(Boom)` fields via `.Faint(true)` (`SGR 2`) when a ZDoom-family engine is active.
   * Keep default rendering 100% free of emojis and Unicode Private Use Area (PUA) glyphs (`[P1]`). Gate Nerd Font
     powerline capsule caps (`U+E0B6` and `U+E0B4`) strictly behind `m.nerdFonts` (`nerd-fonts: true` via
     `doom config set nerd-fonts on`) across `RenderBrandPill`, `RenderStatsPill`, `RenderScrollPill`,
     `renderLaunchOptionsView`, and `renderConfigManagerView`.
   * Use semantic `ThemeStyles` tokens from `internal/tui/theme.go` and `internal/tui/builtin_themes.go`
     (`[OVERRIDE] §R3.2`). Never hardcode raw ANSI codes or hex colors in view renderers.
3. **Preserve keyboard ergonomics**:
   * In the primary launcher view (`!m.viewingReadme && !m.viewingHelp && !m.viewingLaunchOpts && !m.viewingConfigMgr`),
     all printable characters feed the live fuzzy search input (`m.input`) per `[OVERRIDE] §2.2`.
   * Keep vertical navigation (`↑`, `↓`, `Ctrl+P`, `Ctrl+N`, `Ctrl+K`, `Ctrl+J`) active regardless of filter text. Keep
     paging (`PgUp`, `PgDn`, `Ctrl+U`, `Ctrl+D`) and cursor movement (`Home` and `End`) active too. Keep action
     shortcuts active globally: `Ctrl+O` or `F4`, `Ctrl+G` or `F2`, `Ctrl+F`, and `Tab` or `Ctrl+R`. Also bind `F3` or
     `Ctrl+T`, `F1` or `Alt+?`, `Enter`, `Esc`, and `Ctrl+C`.
   * Gate `Ctrl+K`, `Ctrl+J`, `←`, `→`, `Space`, and `?` behind `!isTextField` inside `Launch Options`
     (`m.viewingLaunchOpts`). That prevents text inputs from swallowing cursor keys, spaces, or `?`.
   * In `Configuration Manager` (`m.viewingConfigMgr`), bind upward focus keys (`↑`, `Ctrl+P`, `Ctrl+K`, `Shift+Tab`)
     unconditionally across selector and action rows. Bind downward focus keys (`↓`, `Ctrl+N`, `Ctrl+J`, `Tab`) the same
     way. Guard unsaved Tab 2 engine edits with `confirmDiscardEng`, and restore unsaved live theme and Nerd Fonts
     previews on `Esc`.
   * Bind `g`, `Home`, `G`, and `End` across all viewport overlays. Close `m.viewingReadme` on `q`, `Q`, `Esc`, `Tab`,
     or `Ctrl+R`. Close `s.viewingDiff` on `q`, `Q`, `Esc`, or `Enter`. Close `m.viewingHelp` on `q`, `Q`, `Esc`, `F1`,
     `Alt+?`, or `?`.
   * Keep all six footer key strips (`renderFooter`, `renderReadmeFooter`, `renderHelpFooter`,
     `renderLaunchOptionsFooter`, `renderConfigManagerFooter`, and the inline `viewingDiff` footer) synchronized with
     active bindings for the current mode and clamped with `truncateANSI(..., m.width)`.
4. **Enforce defensive rendering and responsive geometry**:
   * Update `computeLayout` (`layout.go`, budgeting `availHeight := m.height - 6` for `80×24` parity and
     `sideBySideMinWidth = 90`) and `renderPreviewLines` (`render.go`) when pane heights or margins change (`[P2]` and
     `[P3]`). Clamp dimensions so small resize events never trigger negative width or height panics and never clip
     `IWAD:` or `Files:` rows.
   * Measure strings with `lipgloss.Width` (`padOrTruncateName`) and truncate with `truncateANSI` (`…`,
     `[OVERRIDE] §R1.7`).
   * Query WAD and README availability through `m.dirIndex` (`*catalog.DirIndex`) and `m.readmeCache`, and render the
     `Launch Options` preview via pure zero-I/O `engine.FormatLaunchPreview`. Render `Configuration Manager` port
     status summaries using cached `s.detectedRes` and `s.detectedRate` (`portcfg.RenderAutoexecWithRate` and
     `portcfg.RenderDSDADoomWithRes`) with zero uncached filesystem scans or display subprocess calls inside `View()`.
5. **Verify with tests and benchmarks**:
   * Add or update table-driven unit tests in `internal/tui/*_test.go` and benchmarks in
     `internal/tui/launcher_bench_test.go`.
   * Run `make check` to validate formatting, `revive` linting, race-enabled tests, and documentation invariants.
