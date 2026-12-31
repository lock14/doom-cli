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
3. [rendering.md](../mono-tui-design/references/rendering.md): Check `§R1` to `§R4` and `§R7` rendering rules covering
   box alignment, SGR resets, measurements, and color degradation.
4. [patterns.md](../mono-tui-design/references/patterns.md): Compare against `Footer Command Bar`, `Focused Surface`,
   `Master-Detail`, `Expand-to-Focus`, and `Search/Select Set` checklists.
5. [AGENTS.md](../../../AGENTS.md): Verify repository-wide glyph hygiene, 80-column comment and 120-column code limits,
   and test coverage.

## Step-by-step audit checklist

1. **Glyph and badge hygiene**:
   * Confirm zero emojis or Unicode PUA characters appear when `m.nerdFonts` is `false` (`[P1]`).
   * Confirm `RenderBrandPill`, `RenderStatsPill`, and `RenderScrollPill` use rectangular badges by default.
   * Confirm `renderLaunchOptionsView` and `renderConfigManagerView` call `renderCapsule` only when `m.nerdFonts` is
     `true`.
2. **Container framing, focus clarity, and form cursors**:
   * Confirm panes use `renderBoxWithTitle` with `lipgloss.RoundedBorder()` and left-aligned titles (`[OVERRIDE] §6.1`,
     `§6.3`, `§6.6`). Active panes use `BorderFgActive` and bold `TitleActive`; inactive panes use `BorderFgInactive`
     across all four edges.
   * Confirm active rows use `▎ ` (`CursorBar`) and bold `CursorText` or `ValueBold`. Boom-only fields must dim via
     `.Faint(true)` on ZDoom engines.
   * Confirm `Expand-to-Focus` full-pane views render zero drop shadows or modal scrims (`[WAIVE] §6.4`, `§6.5`): README
     viewer, launch options, configuration manager, diff viewer, and help.
3. **Theme and color token discipline**:
   * Confirm all view files derive styles from `ThemeStyles` and work across all 10 palettes in `builtin_themes.go`
     (`[OVERRIDE] §R3.2`).
4. **Width math, truncation, and resize safety**:
   * Confirm `computeLayout`, `renderFooter`, and `renderPreviewLines` keep `IWAD:` and `Files:` visible at 80×24, with
     `sideBySideMinWidth = 90`. Dimensions must clamp non-negative (`[P2]`).
   * Confirm `padOrTruncateName`, `truncateANSI`, and all six footers measure width via `lipgloss.Width`. Truncated
     lines must append `…` and `\x1b[0m`.
5. **Keyboard bindings and footer parity**:
   * Confirm every active keybinding matches its footer key strip (`[OVERRIDE] §2.2`, `§1.4`, `§2.3`, `§R4.11`):
     * Launcher mode: `F3` or `Ctrl+T` library toggle and `F1` or `Alt+?` help.
     * `Launch Options`: `!isTextField` gating on `Ctrl+K`, `Ctrl+J`, arrow keys, `Space`, and `?`.
     * `Configuration Manager`: unconditional `Ctrl+K` and `Ctrl+J` navigation, `confirmDiscardEng` guard, and `Esc`
       rollback.
     * Viewport overlays: `m.viewingReadme`, `s.viewingDiff`, and `m.viewingHelp` (`Alt+?` and `?` close help).
6. **UI thread performance**:
   * Confirm rendering and refresh paths perform zero uncached filesystem walks, blocking downloads, or display
     subprocess spawns (`[P3]`).
   * Verify views rely strictly on `m.dirIndex`, `m.readmeCache`, zero-I/O `engine.FormatLaunchPreview`, and
     cancellable `Ctrl+F` downloads (`context.WithCancel`).
   * Verify port status renders from cached `s.detectedRes` and `s.detectedRate` via `portcfg.RenderAutoexecWithRate`
     and `portcfg.RenderDSDADoomWithRes`.
7. **Override freshness**:
   * Run `go test -v ./internal/repolint -run TestMonospaceTUIOverridesNotStale` to confirm every `[OVERRIDE]` and
     `[WAIVE]` section quotes upstream text verbatim in `- **Original**:`.

## Audit report format

Group findings by severity:

* **Blocking violations**: Rules broken in `monospace-tui.md`, `standard.md`, or `rendering.md` with path, line range,
  section reference, and concrete fix.
* **Non-blocking polish**: Minor layout, readability, or test coverage improvements prefixed with `Nit:`.
* **Verified compliant areas**: Summary of audited checks that passed.
