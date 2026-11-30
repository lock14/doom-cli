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
   interaction patterns (`Footer Command Bar`, `Focused Surface`, `Master-Detail`, `Expand-to-Focus`, and
   `Search/Select Set`) and audit checklists.
5. **Skill workflows**: [mono-tui-design](../skills/mono-tui-design/SKILL.md) for designing and implementing TUI
   features, and [mono-tui-audit](../skills/mono-tui-audit/SKILL.md) for auditing existing TUI views.

## Screen and workflow archetype mapping

The `doom wads`, `doom engines`, and `doom config` interactive TUI views (`internal/tui/`) map to these `mono-tui`
archetypes:

*   **Screen archetype**: `§11.5` fuzzy finder (`model` in `internal/tui/launcher.go`) paired with a responsive
    `Master-Detail` split view (`renderPanels` in `internal/tui/render.go`). The split view places the `Installed` or
    `Catalog` preset list on the left and `Preset Details` on the right. `Expand-to-Focus` full-pane views host the
    CP437 document viewer (`viewingReadme` in `internal/tui/modals.go`), the `§11.2` launch options form
    (`viewingLaunchOpts` in `internal/tui/options.go`), the 3-tab configuration manager and diff viewer
    (`viewingConfigMgr` and `s.viewingDiff` in `config_view.go`, `config_actions.go`, and `config_tabs.go`), and
    contextual help (`viewingHelp` in `internal/tui/modals.go`).
*   **Workflow archetype** (`§12.4` search-act and `§12.2` inspect-configure):
    *   **Library defaults**: Defaults to installed and `LayerUser` presets (`Installed (N • F3: +M)`) and opens
        `Catalog (N • 0 ready)` automatically when zero presets exist on disk.
    *   **Live fuzzy search**: Filters across `Name`, `Game`, `Engine`, `Category`, and `Compatibility`. Also matches
        `Genre`, `Difficulty`, `Quality`, non-optional PWAD names, `complevel <N>` or `cl<N>`, and readiness.
    *   **Preview metadata**: Highlighting a row displays game taxonomy, IWAD, PWADs, and DeHackEd patches. It also
        shows `Complevel:`, `Launch Args:`, primary `Link:`, and README availability.
    *   **Browser actions**: `Enter` launches, `F3` or `Ctrl+T` toggles the full catalog (dimming uninstalled rows), and
        `Ctrl+O` or `F4` opens launch options. `Ctrl+G` or `F2` opens the configuration manager, `Ctrl+F` fetches
        missing WADs, `Tab` or `Ctrl+R` opens the README, and `F1` or `Alt+?` opens help.

## Project overrides and conventions

### [OVERRIDE] §6.1 single-line rounded Lipgloss borders across panes

<!-- markdownlint-disable-next-line MD013 -->
*   **Original**: Applications MUST NOT use double-line borders for Level 0–2 elements. Applications MUST NOT use single-line borders for Level 3–4 elements.
*   **Project rule**:
    *   Non-overlapping Level 1 split panes (`Presets` and `Preset Details`) and expanded views (`README Viewer`,
        `Launch Options — <Name>`, `Doom CLI & Engine Configuration`, `Configuration Diff`, and
        `Keybindings & Features`) use single-line `─│` edges in compliance with `§6.2` and `§5.5`.
    *   `renderBoxWithTitle` in `internal/tui/render.go` overrides sharp `┌┐└┘` corners with `lipgloss.RoundedBorder()`
        (`╭╮╰╯`).
    *   Theme border and title tokens distinguish focus levels (`BorderFgActive` and bold `TitleActive` versus
        `BorderFgInactive` and normal-weight `TitleInactive`) rather than double-line `╔╗╚╝═║` frames (`§5.5` and
        `§9.6`), applied uniformly across all four edges so `.Faint(true)` (`SGR 2`) dims inactive frames in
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
    instead of sharp `┌┐└┘` corners (`§6.2`) as their standard frame geometry. This applies to split panes (`Presets`
    and `Preset Details`) and expanded views (`README Viewer`, `Launch Options — <Name>`,
    `Doom CLI & Engine Configuration`, `Configuration Diff`, and `Keybindings & Features`).
*   **Reason**: Single-line borders on non-overlapping Level 1 panes already comply with `§6.2` and `§5.5`. Using
    `lipgloss.RoundedBorder()` (`╭╮╰╯`) keeps framing consistent across the Lipgloss component ecosystem in
    `internal/tui/`.

### [OVERRIDE] §1.6 90-column side-by-side split breakpoint

<!-- markdownlint-disable-next-line MD013 -->
*   **Original**: | Compact | 40–79 | Region A collapses; Region C hidden or stacked below B; footer reduces to single row |
*   **Project rule**: `computeLayout` in `internal/tui/layout.go` switches from stacked layout to side-by-side split
    (`Presets` left, `Preset Details` right) at `sideBySideMinWidth = 90` (`m.width >= 90`) rather than `80` columns.
    It budgets `availHeight := m.height - 6` (2-row header, 1 blank line, 2-row footer, and 1 status row) so both
    `80×24` stacked and `90+` split views fit cleanly in 24 rows without clipping. `renderFooter`
    (`internal/tui/render.go`) shares the same `m.width >= sideBySideMinWidth` (`90`) breakpoint. When stacked
    (`m.width < 90`), `renderPreviewLines` (`internal/tui/render.go`) condenses metadata rows so `IWAD:` and `Files:`
    remain visible (`§1.5`).
*   **Reason**: The left `Presets` pane requires `44` columns plus `4` border columns and a `2`-column gutter (`50`
    columns total), so stacking below `90` columns gives `Preset Details` a full `78`-column width at `80×24` instead
    of cramping it into `30` columns.

### [OVERRIDE] §7.2 and §8.1 left quarter-block cursor bar and bold highlight for list selection

*   **Original**: - Focused text MUST use reverse video (SGR 7).
*   **Project rule**:
    *   `renderListLines` (`internal/tui/render.go`), `renderLaunchOptionsView` (`internal/tui/options.go`), and
        `renderConfigManagerView` (`internal/tui/config_view.go`) mark the active preset or form row with a `2`-column
        left quarter-block cursor bar (`▎ `, `U+258E` via `CursorBar`) and bold accent typography (`CursorText` and
        `ValueBold`, `SGR 1`) instead of full-row reverse video (`SGR 7`) or `[▸ item ◂]` markers.
    *   In `Launch Options`, `Complevel` binds to typed `OverrideSet.Complevel` (`ComplevelUnset = -1` for `None`) and
        `Solo-Net (-solonet)` binds to `append-engine-args["dsda-doom"]`; whenever a ZDoom-family engine is active, both
        Boom-only fields dim via `.Faint(true)` (`SGR 2`), skip focus navigation (`isFieldDisabled`), and stay omitted
        from synthesized launch arguments.
*   **Reason**: Preserves clean horizontal scan lines, right-aligned `[DSDA]` and `[UZDoom]` engine badges, and form
    value readability without full-row background blocks overpowering the `60-30-10` palette while maintaining a
    non-color glyph indicator (`▎ `) for accessibility (`§5.3` and `§9.6`).

### [OVERRIDE] §4.4 and §R4.2 frameless filter prompt without underscore fill

*   **Original**: - Empty entry fields MUST display fill characters (underscores `_` or dots `·`) to indicate their width.
*   **Project rule**: `renderHeader` in `internal/tui/render.go` and `initialModel` in
    `internal/tui/launcher.go` render the search bar as a frameless `  Filter: ` prompt followed by `m.input`
    (`Type to search presets...` placeholder) without `[...]` brackets or `_` and `·` fill characters.
*   **Reason**: Matches the header bar conventions of modern terminal fuzzy finders (`§11.5`) and avoids visual noise in
    the top brand and stats bar.

### [OVERRIDE] §1.4 and §R4.11 bullet-separated footer key strip

<!-- markdownlint-disable-next-line MD013 -->
*   **Original**: Format: `F1 Help  F5 Refresh  / Filter  q Quit` — key name followed by action label, separated by 2+ spaces. (CUA §1 function key area, Norton Commander F-key bar)
*   **Project rule**: `ThemeStyles.FormatKeyHelp` in `internal/tui/theme.go` joins `keyHelp` pairs with a muted bullet
    separator (`"  •  "`, `U+2022` via `Bullet`) rather than whitespace alone. All six footer renderers use this
    helper: `renderFooter` (`render.go`), `renderReadmeFooter` and `renderHelpFooter` (`modals.go`),
    `renderLaunchOptionsFooter` (`options.go`), `renderConfigManagerFooter` (`config_tabs.go`), and the inline
    `viewingDiff` footer (`config_view.go`). Each footer clamps every line with `truncateANSI(..., m.width)` so narrow
    `80`-column terminals never wrap a footer onto a third row.
*   **Reason**: Clearly delineates compound key labels (such as `↑/↓/PgUp/PgDn Navigate` and `Esc/Ctrl+C Quit`) from
    adjacent action descriptions across all terminal widths while guaranteeing a strict 2-row footer height.

### [OVERRIDE] §2.2 direct common-key bindings and always-active fuzzy search input

<!-- markdownlint-disable-next-line MD013 -->
*   **Original**: All single-letter key bindings MUST be case-insensitive — `r` and `R` trigger the same action, `d` and `D` trigger the same action, etc. Applications MUST bind both cases but MUST display only the lowercase form in the footer key strip.
*   **Project rule**:
    *   **Primary launcher view** (`!m.viewingReadme && !m.viewingHelp && !m.viewingLaunchOpts && !m.viewingConfigMgr`):
        Focus the fuzzy search `textinput.Model` (`m.input`) by default (`§11.5`) so printable characters filter presets
        immediately. Keep vertical movement (`↑`, `↓`, `Ctrl+P`, `Ctrl+N`, `Ctrl+K`, `Ctrl+J`) active regardless of
        filter text. Keep paging (`PgUp`, `PgDn`, `Ctrl+U`, `Ctrl+D`) and cursor keys (`Home` and `End`) active too.
        Bind action shortcuts globally: `Ctrl+O` or `F4`, `Ctrl+G` or `F2`, `Ctrl+F`, and `Tab` or `Ctrl+R`. Also bind
        `F3` or `Ctrl+T`, `F1` or `Alt+?`, `Enter`, `Esc` (cancels active `Ctrl+F` fetch or quits), and `Ctrl+C`.
    *   **Launch Options** (`m.viewingLaunchOpts`): Gate `Ctrl+K`, `Ctrl+J`, `←`, `→`, `Space`, and `?` behind
        `!isTextField`. That prevents text inputs (`-warp`, `-record`, `-playdemo`, `-timedemo`, `-loadgame`, and
        `Extra Args`) from swallowing editing keys.
    *   **Configuration Manager** (`m.viewingConfigMgr`): Bind upward focus keys (`↑`, `Ctrl+P`, `Ctrl+K`, `Shift+Tab`)
        unconditionally across selector and action rows. Bind downward focus keys (`↓`, `Ctrl+N`, `Ctrl+J`, `Tab`) the
        same way. Bind `Ctrl+S` and `Ctrl+R` across Tab 2 engine overrides and Tab 3 personal port-config overrides.
        Guard unsaved Tab 2 edits with a two-press confirmation (`confirmDiscardEng`) before switching engines on `←`,
        `→`, or `Space`. Revert unsaved live theme and Nerd Fonts previews (`m.theme`, `m.styles`, and `m.nerdFonts`) on
        `Esc`.
    *   **Viewport overlays** (`m.viewingReadme`, `s.viewingDiff`, and `m.viewingHelp`): Bind Vim and pager keys by
        case (`j` and `k`, `d` and `u`, `f` and `b`, `Space`). Bind `g` and `Home` for top, `G` and `End` for bottom,
        and `?` or `Alt+?` for help. Close `m.viewingReadme` on `q`, `Q`, `Esc`, `Tab`, or `Ctrl+R`. Close
        `s.viewingDiff` on `q`, `Q`, `Esc`, or `Enter`. Close `m.viewingHelp` on `q`, `Q`, `Esc`, `F1`, `Alt+?`, or `?`.
*   **Reason**: Matches `fzf` and Telescope ergonomics in the fuzzy finder, protects free-form text inputs in
    `Launch Options`, and preserves standard `less` and Vim navigation (`g` versus `G`) in document and diff readers.

### [OVERRIDE] §R3.2 curated 60-30-10 semantic theme palettes and custom JSON themes

*   **Original**: | Primary | 75 (light blue) | 17 (dark blue) | fg #5fafff, bg #00005f |
*   **Project rule**:
    *   `Theme` and `ThemeStyles` in `internal/tui/theme.go` and `internal/tui/builtin_themes.go` govern all TUI colors.
        The CLI ships 10 built-in 60-30-10 palettes: `classic` (ANSI-16 default), `blood`, `toxic`, `inferno`, and
        `frost`. The remaining five are `plasma`, `heretic`, `amber`, `sigil`, and `monochrome`, alongside custom
        `<ConfigDir>/themes/<name>.json` files.
    *   TrueColor text tokens meet `§9.5` WCAG AA contrast thresholds while 30% structural border tokens
        (`BorderActive` and `BorderInactive`) use intentional atmospheric contrast, and `MonochromeTheme.StatusMissing`
        uses bold reverse video (`SGR 1;7`, `§R3.4`).
    *   Never hardcode raw ANSI color numbers or hex strings in `render.go`, `modals.go`, `options.go`,
        `config_view.go`, `config_tabs.go`, or `launcher.go`.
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
*   **Project rule**: Omit `░` (`U+2591`) drop shadows around launcher panes and `Expand-to-Focus` full-pane views
    (`README Viewer`, `Launch Options — <Name>`, `Doom CLI & Engine Configuration`, `Configuration Diff`, and
    `Keybindings & Features`).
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
    *   Default all badges and prompts to universal ASCII and standard Unicode glyphs (`•`, `✓`, `✗`, `…`) with zero
        Unicode Private Use Area (PUA) characters or emojis. Default badges include ` DOOM `, `[DSDA]`, `[UZDoom]`, and
        `[✓ Readme]`, plus `  Filter: ` and `  README Viewer`. Status markers use `[✓ Found]`, `[✗ Missing]`,
        `[Optional]`, and `[Disabled]`.
    *   `formatEngineTagWithCatalog` (`internal/tui/render.go`) formats custom engine badges
        (`EngineConfig.BadgeText()`) as 8-column bracketed tags (`"[" + padOrTruncateName(badge, 6) + "]"`) aligned with
        `[DSDA]  ` and `[UZDoom]`, styling `boom` engines with `TagDSDA` and `zdoom` engines with `TagUZDoom`.
    *   Only call `renderCapsule` (`internal/tui/render.go`) with rounded Powerlevel10k caps (`U+E0B6` and `U+E0B4`)
        when `m.nerdFonts` (`nerd-fonts: true` via `doom config set nerd-fonts on`) is active across `RenderBrandPill`,
        `RenderStatsPill`, `RenderScrollPill`, `renderLaunchOptionsView`, and `renderConfigManagerView`.
*   **Reason**: Prevents missing-glyph tofu (`□` or `?`) across default system fonts while supporting opt-in powerline
    styling. See [AGENTS.md](../../AGENTS.md).

### [P2] ANSI-safe width math and responsive layout clamping

*   **Project rule**: Measure visible cell widths via `lipgloss.Width` across layout geometry (`computeLayout` in
    `layout.go`), list row formatting (`padOrTruncateName` in `render.go`), and line clipping (`truncateANSI` in
    `render.go`). Clamp pane dimensions on small terminals to prevent negative padding panics, and end truncated lines
    with `\x1b[0m` so styling never bleeds into adjacent borders.
*   **Reason**: Prevents right-border drift, UTF-8 byte-slicing corruption, and resize panics across narrow or rapidly
    resized terminal windows (`§1.5` and `§1.6`).

### [P3] cached multi-root directory index on the UI thread

*   **Project rule**:
    *   Resolve IWAD, PWAD, and README paths in `model` (`internal/tui/launcher.go`) strictly through pre-constructed
        `*catalog.DirIndex` (`m.dirIndex`, including cached subdirectory entries) and `m.readmeCache`.
    *   Render the `Launch Options` preview via pure zero-I/O `engine.FormatLaunchPreview` (never
        `engine.PrepareLaunch`), and run `Ctrl+F` asset acquisition asynchronously through a cancellable `tea.Cmd`
        (`context.WithCancel`, `steam.DiscoverAndExtractContext`, and `wad.Downloader{Ctx: ctx}`).
    *   Render and deploy `Configuration Manager` port configs using cached `s.detectedRes` and `s.detectedRate`
        (`display.DetectDisplay()`) via `portcfg.RenderAutoexecWithRate`, `portcfg.RenderDSDADoomWithRes`,
        `portcfg.DiffConfigsWithDisplay`, and `portcfg.DeployConfigsWithDisplay`.
    *   Never run uncached `os.ReadDir` walks, blocking downloads, or display-detection subprocesses inside `View()` or
        per-keypress `Update()` cycles.
*   **Reason**: Keeps fuzzy filtering, form editing, and scrolling responsive without frame stutter on large
    multi-directory WAD collections.

### [P4] non-TTY and basic terminal numbered menu fallback

*   **Project rule**: When standard input or output is non-interactive or the fallback menu triggers, `RunNumberedMenu`
    in `internal/tui/menu.go` provides a numbered selection prompt with graceful `EOF` and interrupt handling.
*   **Reason**: Ensures `doom wads` remains usable in basic terminals, serial consoles, and non-fullscreen environments.
