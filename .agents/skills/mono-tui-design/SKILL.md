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
   * Map `doom wads`, `doom engines`, and `doom config` to the `§11.5` fuzzy finder and split view (`renderPanels`),
     defaulting to `Catalog` when empty.
   * Place modal workflows inside `Expand-to-Focus` full-pane views: README viewer, launch options, configuration
     manager, diff viewer, and help.
2. **Apply project overrides and glyph hygiene**:
   * Frame panes via `renderBoxWithTitle` with `lipgloss.RoundedBorder()` and left-aligned titles (`[OVERRIDE] §6.1`,
     `§6.3`). Pass `focused = false` on inactive panes so `BorderFgInactive` dims all edges in `MonochromeTheme`.
   * Render list and form cursors with `▎ ` (`CursorBar`) and bold text (`CursorText`, `ValueBold`) per
     `[OVERRIDE] §7.2` and `§8.1`.
   * Bind `Complevel` to `OverrideSet.Complevel` and `-solonet` to `append-engine-args["dsda-doom"]`, dimming Boom-only
     fields via `.Faint(true)` when a ZDoom engine is active.
   * Keep default rendering free of emojis and PUA glyphs (`[P1]`). Gate `U+E0B6` and `U+E0B4` caps behind `m.nerdFonts`
     across pill renderers, `renderLaunchOptionsView`, and `renderConfigManagerView`.
   * Use semantic `ThemeStyles` tokens from `theme.go` and `builtin_themes.go` (`[OVERRIDE] §R3.2`). Never hardcode raw
     ANSI codes or hex colors in view renderers.
3. **Preserve keyboard ergonomics**:
   * In the launcher view, printable characters feed the fuzzy search input (`m.input`) per `[OVERRIDE] §2.2`.
   * Keep navigation and action shortcuts active regardless of filter text (see
     [monospace-tui.md](../../rules/monospace-tui.md) for the full binding table).
   * Gate `Ctrl+K`, `Ctrl+J`, arrow keys, `Space`, and `?` behind `!isTextField` inside `Launch Options`.
   * In `Configuration Manager`, bind upward and downward focus keys unconditionally across rows. Guard Tab 2 edits with
     `confirmDiscardEng`, and revert live previews on `Esc`.
   * In viewport overlays, bind `g`, `Home`, `G`, and `End` for jumping. Close overlays with `q` or `Esc`.
     * Also close `viewingReadme` with `Tab`, `viewingDiff` with `Enter`, and `viewingHelp` with `?`.
   * Keep all six footer renderers synchronized with active bindings and clamped via `truncateANSI`.
4. **Enforce defensive rendering and responsive geometry**:
   * Update `computeLayout` (`availHeight := m.height - 6`, `sideBySideMinWidth = 90`) and `renderPreviewLines` when
     pane heights change (`[P2]` and `[P3]`). Clamp dimensions on small terminals so `IWAD:` and `Files:` stay visible.
   * Measure strings with `lipgloss.Width` (`padOrTruncateName`) and truncate with `truncateANSI` (`…`,
     `[OVERRIDE] §R1.7`).
   * Query WAD and README availability through `m.dirIndex` and `m.readmeCache`, and preview launches via zero-I/O
     `engine.FormatLaunchPreview`.
   * Render port status summaries using cached `s.detectedRes` and `s.detectedRate`, with zero uncached filesystem
     walks or display subprocess calls inside `View()`.
5. **Verify with tests and benchmarks**:
   * Add or update table-driven unit tests in `internal/tui/*_test.go` and benchmarks in
     `internal/tui/launcher_bench_test.go`.
   * Run `make check` to validate formatting, `revive` linting, race-enabled tests, and documentation invariants.
