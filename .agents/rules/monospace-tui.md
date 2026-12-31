---
trigger: glob
description: "Monospace Design TUI (mono-tui v0.2.5) specification overrides, layout geometry, and glyph hygiene."
globs: "internal/tui/**/*.go, cmd/doom/wads.go, cmd/doom/engines.go, cmd/doom/config.go"
---

# Monospace TUI design standard and project rules

Follow the embedded Monospace Design TUI (`mono-tui v0.2.5`) specification and these project rules when modifying TUI
code. They govern `internal/tui/`, `cmd/doom/wads.go`, `cmd/doom/engines.go`, and `cmd/doom/config.go`.

## Reference hierarchy

Consult these documents in precedence order (higher overrides lower when rules conflict):

1. **Project overrides and conventions**: The `[OVERRIDE]`, `[WAIVE]`, and `[P#]` entries in this file.
2. **Design and interaction standard**: [standard.md](../skills/mono-tui-design/references/standard.md) for screen
   and workflow archetypes, keyboard ergonomics, focus navigation, elevation, layout responsiveness, and content
   formatting.
3. **Rendering and implementation reference**: [rendering.md](../skills/mono-tui-design/references/rendering.md) for
   Unicode box-drawing tables, layout geometry, ANSI color tiers, component measurements, and color capability
   degradation.
4. **Canonical pattern library**: [patterns.md](../skills/mono-tui-design/references/patterns.md) for reusable
   interaction patterns and audit checklists: `Footer Command Bar`, `Focused Surface`, `Master-Detail`,
   `Expand-to-Focus`, and `Search/Select Set`.
5. **Skill workflows**: [mono-tui-design](../skills/mono-tui-design/SKILL.md) for designing and implementing TUI
   features, and [mono-tui-audit](../skills/mono-tui-audit/SKILL.md) for auditing existing TUI views.

## Screen and workflow archetype mapping

The `doom wads`, `doom engines`, and `doom config` interactive TUI views (`internal/tui/`) map to these `mono-tui`
archetypes:

*   **Screen archetype**:
    *   `§11.5` fuzzy finder (`model` in `launcher.go`) paired with a `Master-Detail` split view: installed or catalog
        list left, preset details right.
    *   `Expand-to-Focus` full-pane views host the README viewer, launch options, configuration manager, diff viewer,
        and contextual help.
*   **Workflow archetype** (`§12.4` search-act and `§12.2` inspect-configure):
    *   **Library defaults**: Defaults to installed and `LayerUser` presets (`Installed (N • F3: +M)`). Opens
        `Catalog (N • 0 ready)` automatically when zero presets exist on disk.
    *   **Live fuzzy search**: Filters across name, game, engine, category, and compatibility. Also matches genre,
        difficulty, quality, PWAD filenames, and readiness.
    *   **Preview metadata**: Highlighting a row displays game taxonomy, IWAD, PWADs, and DeHackEd patches. It also
        shows `Complevel:`, `Launch Args:`, primary `Link:`, and README availability.
    *   **Browser actions**:
        *   `Enter` launches, `F3` or `Ctrl+T` toggles the full catalog, and `Ctrl+F` fetches missing WADs.
        *   `Ctrl+O` or `F4` opens launch options, `Ctrl+G` or `F2` opens configuration manager, and `Tab` or `F1`
            opens the README or help.

## Project overrides and conventions

### [OVERRIDE] §6.1 single-line rounded Lipgloss borders across panes

<!-- markdownlint-disable-next-line MD013 -->
*   **Original**: Applications MUST NOT use double-line borders for Level 0–2 elements. Applications MUST NOT use single-line borders for Level 3–4 elements.
*   **Project rule**:
    *   Non-overlapping Level 1 split panes (`Presets`, `Preset Details`) and expanded views use single-line `─│` edges
        per `§6.2` and `§5.5`.
    *   `renderBoxWithTitle` in `internal/tui/render.go` overrides sharp `┌┐└┘` corners with `lipgloss.RoundedBorder()`
        (`╭╮╰╯`).
    *   Theme tokens distinguish focus levels instead of double-line frames (`BorderFgActive` and bold `TitleActive`
        versus inactive equivalents). Uniform 4-edge styling lets `.Faint(true)` dim inactive frames in
        `MonochromeTheme`.
*   **Reason**: Single-line borders on non-overlapping Level 1 panes already comply with `§6.2` and `§5.5`. This
    override specifically covers `lipgloss.RoundedBorder()` (`╭╮╰╯`) corners across interactive Level 1 panes while
    4-edge color tokens, bold titles, and `SGR 2` dim attributes communicate active focus.

### [OVERRIDE] §6.3 left-aligned panel titles in top border

*   **Original**: Window and panel titles MUST be centered in the top border row:
*   **Project rule**: `renderBoxWithTitle` in `internal/tui/render.go` left-aligns panel titles immediately after the
    top-left border corner (`╭── Installed (12 • F3: +25) ──...──╮`, `╭── Catalog (37 • F3: ready) ──...──╮`, and
    `╭── Preset Details ──...──╮`), truncating long titles with `…` when the panel width is narrow.
*   **Reason**: Left-aligned panel titles keep scan lines anchored to the left margin of preset rows and metadata
    labels across wide and narrow terminal widths.

### [OVERRIDE] §6.6 rounded corners for interactive launcher panes

<!-- markdownlint-disable-next-line MD013 -->
*   **Original**: Rounded corner characters (`╭╮╰╯`) MAY be used for cosmetic, non-interactive containers (e.g., decorative cards, informational callouts). Rounded corners MUST NOT be used for interactive windows, dialogs, or panels that participate in the elevation system.
*   **Project rule**: Interactive Level 1 launcher and configuration panes use `lipgloss.RoundedBorder()` (`╭╮╰╯`)
    instead of sharp `┌┐└┘` corners (`§6.2`). This applies to split panes and all `Expand-to-Focus` full-pane views.
*   **Reason**: Single-line borders on non-overlapping Level 1 panes already comply with `§6.2` and `§5.5`. Using
    `lipgloss.RoundedBorder()` (`╭╮╰╯`) keeps framing consistent across the Lipgloss component ecosystem in
    `internal/tui/`.

### [OVERRIDE] §1.6 90-column side-by-side split breakpoint

<!-- markdownlint-disable-next-line MD013 -->
*   **Original**: | Compact | 40–79 | Region A collapses; Region C hidden or stacked below B; footer reduces to single row |
*   **Project rule**:
    *   `computeLayout` (`internal/tui/layout.go`) switches to side-by-side split at `sideBySideMinWidth = 90` instead
        of `80` columns.
    *   It budgets `availHeight := m.height - 6` for a 2-row header, 1 blank line, 2-row footer, and 1 status row.
    *   `renderFooter` shares the `90`-column breakpoint; stacked mode (`m.width < 90`) condenses metadata rows so
        `IWAD:` and `Files:` stay visible.
*   **Reason**: The left `Presets` pane needs 44 columns plus 4 border columns and a 2-column gutter (50 total). Stacking
    below 90 columns gives `Preset Details` a full 78-column width at 80×24 instead of cramping it into 30 columns.

### [OVERRIDE] §7.2 and §8.1 left quarter-block cursor bar and bold highlight for list selection

*   **Original**: - Focused text MUST use reverse video (SGR 7).
*   **Project rule**: `renderListLines`, `renderLaunchOptionsView`, and `renderConfigManagerView` mark active rows
    with `▎ ` and bold text instead of reverse video (`SGR 7`).
    *   In `Launch Options`, `Complevel` binds to `OverrideSet.Complevel`, and `Solo-Net` binds to `dsda-doom` engine
        args. Both dim and skip focus on ZDoom engines.
*   **Reason**: Preserves clean horizontal scan lines, right-aligned `[DSDA]` and `[UZDoom]` engine badges, and form
    value readability without full-row background blocks overpowering the `60-30-10` palette while maintaining a
    non-color glyph indicator (`▎ `) for accessibility (`§5.3` and `§9.6`).

### [OVERRIDE] §4.4 and §R4.2 frameless filter prompt without underscore fill

*   **Original**: - Empty entry fields MUST display fill characters (underscores `_` or dots `·`) to indicate their width.
*   **Project rule**: `renderHeader` and `initialModel` render the search bar as a frameless `  Filter: ` prompt
    followed by `m.input`, without brackets or fill characters.
*   **Reason**: Matches the header bar conventions of modern terminal fuzzy finders (`§11.5`) and avoids visual noise in
    the top brand and stats bar.

### [OVERRIDE] §1.4 and §R4.11 bullet-separated footer key strip

<!-- markdownlint-disable-next-line MD013 -->
*   **Original**: Format: `F1 Help  F5 Refresh  / Filter  q Quit` — key name followed by action label, separated by 2+ spaces. (CUA §1 function key area, Norton Commander F-key bar)
*   **Project rule**:
    *   `ThemeStyles.FormatKeyHelp` in `internal/tui/theme.go` joins `keyHelp` pairs with `"  •  "` (`U+2022`).
    *   All six footer renderers use this helper: launcher, README, help, launch options, config manager, and diff.
    *   Each footer clamps lines with `truncateANSI(..., m.width)` so `80`-column terminals never wrap onto a third row.
*   **Reason**: Clearly delineates compound key labels (such as `↑/↓/PgUp/PgDn Navigate` and `Esc/Ctrl+C Quit`) from
    adjacent action descriptions across all terminal widths while guaranteeing a strict 2-row footer height.

### [OVERRIDE] §2.2 direct common-key bindings and always-active fuzzy search input

<!-- markdownlint-disable-next-line MD013 -->
*   **Original**: All single-letter key bindings MUST be case-insensitive — `r` and `R` trigger the same action, `d` and `D` trigger the same action, etc. Applications MUST bind both cases but MUST display only the lowercase form in the footer key strip.
*   **Project rule**:
    *   **Primary launcher view**: Focus `m.input` by default (`§11.5`) so printable characters filter presets
        immediately. Keep movement, paging, and action shortcuts active (see table below and
        [docs/reference.md](../../docs/reference.md)).
    *   **Launch Options** (`m.viewingLaunchOpts`): Gate `Ctrl+K`, `Ctrl+J`, arrow keys, `Space`, and `?` behind
        `!isTextField`. That prevents text inputs from swallowing editing keys.
    *   **Configuration Manager** (`m.viewingConfigMgr`):
        *   Bind upward (`↑`, `Ctrl+P`, `Ctrl+K`, `Shift+Tab`) and downward focus keys unconditionally. Downward keys are
            `↓`, `Ctrl+N`, `Ctrl+J`, and `Tab`.
        *   Bind `Ctrl+S` and `Ctrl+R` across Tab 2 engine overrides and Tab 3 port-config overrides.
        *   Guard unsaved Tab 2 edits with `confirmDiscardEng`, and revert live theme previews on `Esc`.
    *   **Viewport overlays** (`m.viewingReadme`, `s.viewingDiff`, `m.viewingHelp`):
        *   Bind pager keys for scrolling: `j`, `k`, `d`, `u`, `f`, and `b`.
        *   Bind jump keys: `g`, `G`, `Home`, and `End`.
        *   Close overlays with `q` or `Esc`. Also close README on `Tab` or `Ctrl+R`, diff on `Enter`, and help on `F1`
            or `?`.
*   **Reason**: Matches `fzf` and Telescope ergonomics in the fuzzy finder, protects free-form text inputs in
    `Launch Options`, and preserves standard `less` and Vim navigation (`g` versus `G`) in document and diff readers.

| Launcher group | Keys |
| :--- | :--- |
| Movement | `↑`, `↓`, `Ctrl+P`, `Ctrl+N`, `Ctrl+K`, `Ctrl+J` |
| Paging and jump | `PgUp`, `PgDn`, `Ctrl+U`, `Ctrl+D`, `Home`, `End` |
| Views and overlays | `Ctrl+O` / `F4`, `Ctrl+G` / `F2`, `Tab` / `Ctrl+R`, `F1` / `Alt+?` |
| Actions and exit | `F3` / `Ctrl+T`, `Ctrl+F`, `Enter`, `Esc`, `Ctrl+C` |

### [OVERRIDE] §R3.2 curated 60-30-10 semantic theme palettes and custom JSON themes

*   **Original**: | Primary | 75 (light blue) | 17 (dark blue) | fg #5fafff, bg #00005f |
*   **Project rule**:
    *   `Theme` and `ThemeStyles` govern all TUI colors. Built-in 60-30-10 palettes:
        *   Default and dark accents: `classic` (ANSI-16 default), `blood`, `toxic`, `inferno`, and `frost`.
        *   Additional palettes: `plasma`, `heretic`, `amber`, `sigil`, and `monochrome`.
    *   Custom themes load from `<ConfigDir>/themes/<name>.json`.
    *   TrueColor text tokens meet `§9.5` WCAG AA contrast; `MonochromeTheme.StatusMissing` uses bold reverse video.
    *   Never hardcode raw ANSI color numbers or hex strings in view renderers.
*   **Reason**: Preserves Doom-inspired episode and source-port palettes alongside an ANSI-16 default (`classic`) and
    high-contrast accessibility (`monochrome`).

### [OVERRIDE] §R1.7 single-character horizontal ellipsis for truncation

*   **Original**: | `⋯` | MIDLINE HORIZONTAL ELLIPSIS | U+22EF | Truncation indicator |
*   **Project rule**: `truncateANSI` and `renderBoxWithTitle` in `internal/tui/render.go` use the standard horizontal
    ellipsis `…` (`U+2026`, 1 display column) for single-line text and border title truncation.
*   **Reason**: `U+2026` has universal 1-column glyph metrics across standard monospace terminal fonts on Linux, macOS,
    and Windows.

### [WAIVE] §6.4 drop shadows on README viewer pane

<!-- markdownlint-disable-next-line MD013 -->
*   **Original**: Shadows at Levels 2–4 MUST be rendered as a 2-column × 1-row offset below and to the right of the bordered element.
*   **Project rule**: Omit `░` (`U+2591`) drop shadows around launcher panes and `Expand-to-Focus` views: README
    viewer, launch options, configuration manager, diff viewer, and help.
*   **Reason**: Full-pane views use the `Expand-to-Focus` pattern (`patterns.md`), replacing the split panes inside the
    main content region rather than floating a windowed dialog over background text.

### [WAIVE] §6.5 background scrims behind README viewer pane

<!-- markdownlint-disable-next-line MD013 -->
*   **Original**: Level 4 (modal overlay) MUST dim all background content behind the modal. The scrim MUST apply the dim attribute (SGR 2) to all non-modal cells while preserving their character content.
*   **Project rule**: Omit dimmed SGR 2 background scrims behind `Expand-to-Focus` full-pane views (`README Viewer`,
    `Launch Options — <Name>`, `Doom CLI & Engine Configuration`, `Configuration Diff`, and `Keybindings & Features`).
*   **Reason**: Because `Expand-to-Focus` views expand to fill the content frame, there is no partially occluded
    background text underneath them.

### [P1] universal rectangular badges by default and opt-in Nerd Fonts capsules

*   **Project rule**:
    *   Default badges use ASCII and Unicode (`•`, `✓`, `✗`, `…`) with zero PUA glyphs. Examples: ` DOOM `, `[DSDA]`,
        `[UZDoom]`, `[✓ Readme]`.
    *   Status markers use `[✓ Found]`, `[✗ Missing]`, `[Optional]`, and `[Disabled]`.
    *   `formatEngineTagWithCatalog` formats custom engine badges as 8-column bracketed tags, styling `boom` with
        `TagDSDA` and `zdoom` with `TagUZDoom`.
    *   Call `renderCapsule` (`U+E0B6` and `U+E0B4`) only when `m.nerdFonts` is enabled across pill renderers,
        `renderLaunchOptionsView`, and `renderConfigManagerView`.
*   **Reason**: Prevents missing-glyph tofu (`□` or `?`) across default system fonts while supporting opt-in powerline
    styling. See [AGENTS.md](../../AGENTS.md).

### [P2] ANSI-safe width math and responsive layout clamping

*   **Project rule**: Measure visible cell widths via `lipgloss.Width` in `computeLayout`, `padOrTruncateName`, and
    `truncateANSI`. Clamp dimensions on small terminals, and end truncated lines with `\x1b[0m` so styling never
    bleeds into borders.
*   **Reason**: Prevents right-border drift, UTF-8 byte-slicing corruption, and resize panics across narrow or rapidly
    resized terminal windows (`§1.5` and `§1.6`).

### [P3] cached multi-root directory index on the UI thread

*   **Project rule**:
    *   Resolve IWAD, PWAD, and README paths in `model` through cached `*catalog.DirIndex` (`m.dirIndex`) and
        `m.readmeCache`.
    *   Render `Launch Options` previews via zero-I/O `engine.FormatLaunchPreview`. Run `Ctrl+F` fetches
        asynchronously through a cancellable `tea.Cmd`.
    *   Render and deploy `Configuration Manager` port configs using cached `s.detectedRes` and `s.detectedRate` via
        `portcfg` helpers.
    *   Never run uncached `os.ReadDir` walks, blocking downloads, or display probes inside `View()` or per-keypress
        `Update()` cycles.
*   **Reason**: Keeps fuzzy filtering, form editing, and scrolling responsive without frame stutter on large
    multi-directory WAD collections.

### [P4] non-TTY fallback to plain text list output

*   **Project rule**: When standard input or output is non-interactive, `doom wads`, `doom engines`, and `doom config`
    fall back to their plain text list and show commands (`wads list`, `engines list`, `config show`) matching Unix
    piping conventions.
*   **Reason**: Keeps scripted and piped invocations non-blocking and consistent across all three interactive pillars.
