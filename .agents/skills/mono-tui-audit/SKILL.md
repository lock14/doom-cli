---
name: mono-tui-audit
description: Audit doom-cli terminal UI code against the Monospace Design TUI (mono-tui v0.2.5) specification and project rules in .agents/rules/monospace-tui.md. Use when reviewing TUI changes, checking layout and rendering compliance, or diagnosing visual and keyboard bugs in internal/tui/.
---

# Monospace TUI audit skill

Use this skill when auditing or reviewing `internal/tui/`, `cmd/doom/wads.go`, `cmd/doom/engines.go`, or
`cmd/doom/config.go` against the Monospace Design TUI (`mono-tui v0.2.5`) specification and `doom-cli`'s project rules.

## Audit reference order

1. [monospace-tui.md](../../rules/monospace-tui.md): Load all `[OVERRIDE]`, `[WAIVE]`, and `[P#]` entries first.
   Never flag an intentional project override or waiver as a violation; instead, verify the code follows the stated
   "Project rule" entry.
2. [standard.md](../mono-tui-design/references/standard.md): Check keyboard navigation, focus indicators, layout
   responsiveness, and content formatting rules not overridden by project rules.
3. [rendering.md](../mono-tui-design/references/rendering.md): Check `§R1` to `§R4` and `§R7` rendering rules (box
   alignment, SGR reset discipline, component measurements, and color capability degradation).
4. [patterns.md](../mono-tui-design/references/patterns.md): Compare against `Footer Command Bar`, `Focused Surface`,
   `Master-Detail`, `Expand-to-Focus`, and `Search/Select Set` checklists.
5. [AGENTS.md](../../../AGENTS.md): Verify repository-wide glyph hygiene, 80-column comment and 120-column code limits,
   and test coverage.

## Step-by-step audit checklist

1. **Glyph and badge hygiene**:
   * Confirm zero emojis or Unicode Private Use Area (PUA) characters appear when `m.nerdFonts` is `false` (`[P1]`).
   * Confirm `RenderBrandPill`, `RenderStatsPill`, and `RenderScrollPill` (`internal/tui/theme.go`) use rectangular
     badges by default. Verify the same default on `renderLaunchOptionsView` (`options.go`) and
     `renderConfigManagerView` (`config_view.go`), calling `renderCapsule` (`U+E0B6` and `U+E0B4`) only when
     `m.nerdFonts` is `true`.
2. **Container framing, focus clarity, and form cursors**:
   * Confirm panes render through `renderBoxWithTitle` with `lipgloss.RoundedBorder()` and left-aligned top-border
     titles (`[OVERRIDE] §6.1`, `§6.3`, and `§6.6`). Active focus must use `BorderFgActive` and bold `TitleActive`,
     while inactive focus applies `BorderFgInactive` and normal-weight `TitleInactive` across all four edges (`§5.5`
     and `§9.6`).
   * Confirm active list and form rows in `renderListLines`, `renderLaunchOptionsView`, and `renderConfigManagerView`
     use the `2`-column `▎ ` (`CursorBar`) and bold `CursorText` or `ValueBold` cursor (`[OVERRIDE] §7.2 and §8.1`).
     Verify inapplicable `(Boom)` fields (`-solonet` and `-complevel`) dim via `.Faint(true)` (`SGR 2`) whenever a
     ZDoom-family engine is active.
   * Confirm `Expand-to-Focus` full-pane views (`README Viewer`, `Launch Options — <Name>`,
     `Doom CLI & Engine Configuration`, `Configuration Diff`, and `Keybindings & Features`) render zero drop shadows
     (`░`) or modal scrims (`[WAIVE] §6.4` and `§6.5`).
3. **Theme and color token discipline**:
   * Confirm all styles in `internal/tui/render.go`, `internal/tui/modals.go`, `internal/tui/options.go`,
     `internal/tui/config_view.go`, and `internal/tui/config_tabs.go` derive from `ThemeStyles`
     (`internal/tui/theme.go`) and work across all 10 built-in palettes in `internal/tui/builtin_themes.go`
     (`[OVERRIDE] §R3.2`, including `classic` ANSI-16 and `monochrome`).
4. **Width math, truncation, and resize safety**:
   * Confirm `computeLayout` (`layout.go`, with `availHeight := m.height - 6` and `sideBySideMinWidth = 90`),
     `renderFooter` (using the same `90`-column breakpoint), and `renderPreviewLines` (`render.go`) preserve `IWAD:`
     and `Files:` visibility and exact 24-row parity at `80×24` (`§1.5` and `[OVERRIDE] §1.6`). Confirm dimensions clamp
     to non-negative values on tiny terminals (`width < 45` or `height < 12`, `[P2]`).
   * Confirm `padOrTruncateName`, `truncateANSI`, and all six footer renderers measure visible cell width via
     `lipgloss.Width` and append `…` (`U+2026`, `[OVERRIDE] §R1.7`) plus `\x1b[0m` when truncating. Check
     `renderFooter`, `renderReadmeFooter`, `renderHelpFooter`, `renderLaunchOptionsFooter`,
     `renderConfigManagerFooter`, and the inline `viewingDiff` footer.
5. **Keyboard bindings and footer parity**:
   * Confirm every active keybinding in `Update()` (`launcher.go`, `options.go`, and `config_view.go`) matches its
     footer key strip (`[OVERRIDE] §2.2`, `§1.4`, `§2.3`, and `§R4.11`):
     * Launcher mode: `F3` or `Ctrl+T` library toggle and `F1` or `Alt+?` help.
     * `Launch Options`: `!isTextField` gating on `Ctrl+K`, `Ctrl+J`, `←`, `→`, `Space`, and `?`.
     * `Configuration Manager`: unconditional `Ctrl+K` and `Ctrl+J` navigation, `confirmDiscardEng` unsaved-edit guard,
       and live preview rollback on `Esc`.
     * Viewport overlays: `m.viewingReadme`, `s.viewingDiff`, and `m.viewingHelp` (with `Alt+?` and `?` closing help).
6. **UI thread performance**:
   * Confirm rendering and refresh paths perform zero uncached filesystem walks, blocking downloads, or display
     subprocess spawns (`[P3]`). Check `View()`, `renderPreviewLines`, `renderLaunchOptionsView`,
     `renderConfigManagerView`, and `refreshPortConfigStatus`.
   * Verify views rely strictly on `m.dirIndex`, `m.readmeCache`, pure zero-I/O `engine.FormatLaunchPreview`, and
     cancellable `Ctrl+F` downloads (`context.WithCancel`). Verify port status renders from cached `s.detectedRes` and
     `s.detectedRate` (`portcfg.RenderAutoexecWithRate` and `portcfg.RenderDSDADoomWithRes`).
7. **Override freshness**:
   * Run `go test -v ./internal/repolint -run TestMonospaceTUIOverridesNotStale` to verify every `### [OVERRIDE]` and
     `### [WAIVE]` section in `.agents/rules/monospace-tui.md` includes a verbatim `- **Original**:` quote from
     `standard.md`, `rendering.md`, or `patterns.md`.

## Audit report format

Group findings by severity:

* **Blocking violations**: Rules broken in `monospace-tui.md`, `standard.md`, or `rendering.md` with path, line range,
  section reference, and concrete fix.
* **Non-blocking polish**: Minor layout, readability, or test coverage improvements prefixed with `Nit:`.
* **Verified compliant areas**: Summary of audited checks that passed.
