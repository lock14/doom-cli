# doom-cli

[![Go Version](https://img.shields.io/github/go-mod/go-version/lock14/doom-cli)](https://go.dev/)
[![CI](https://img.shields.io/github/actions/workflow/status/lock14/doom-cli/ci.yml?branch=main&label=CI)](https://github.com/lock14/doom-cli/actions/workflows/ci.yml)
[![Benchmarks](https://img.shields.io/github/actions/workflow/status/lock14/doom-cli/benchmark.yml?branch=main&label=Benchmarks)](https://github.com/lock14/doom-cli/actions/workflows/benchmark.yml)
[![Security](https://img.shields.io/github/actions/workflow/status/lock14/doom-cli/security.yml?branch=main&label=Security)](https://github.com/lock14/doom-cli/actions/workflows/security.yml)
[![Coverage](https://img.shields.io/codecov/c/github/lock14/doom-cli)](https://codecov.io/gh/lock14/doom-cli)
[![License](https://img.shields.io/badge/License-Apache_2.0-blue.svg)](LICENSE)

A unified, cross-platform CLI tool and curated collection of configurations and launcher presets for classic Doom
source ports ([DSDA-Doom](https://github.com/dsda-org/dsda-doom) and [UZDoom](https://github.com/UZDoom/uzdoom)) across
Linux, macOS, and Windows.

## Table of contents

- [Quick start](#quick-start)
- [Installation](#installation)
  - [Linux and macOS](#linux-and-macos)
  - [Windows](#windows)
- [Automated setup (`doom setup`)](#automated-setup-doom-setup)
- [CLI command reference](#cli-command-reference)
  - [Core commands](#core-commands)
  - [WADs and preset management](#wads-and-preset-management)
  - [Engine management](#engine-management)
  - [Configuration and theme management](#configuration-and-theme-management)
  - [Shell autocompletion](#shell-autocompletion)
  - [AI agent skill](#ai-agent-skill)
- [Interactive TUI launcher](#interactive-tui-launcher)
  - [Main preset browser controls](#main-preset-browser-controls)
  - [Launch options and preset configuration controls](#launch-options-and-preset-configuration-controls)
  - [Configuration manager controls](#configuration-manager-controls)
  - [README document viewer controls](#readme-document-viewer-controls)
- [Themes and visual customization](#themes-and-visual-customization)
  - [Built-in themes](#built-in-themes)
  - [Custom JSON themes](#custom-json-themes)
  - [Nerd Fonts and capsule badges](#nerd-fonts-and-capsule-badges)
- [Extensibility](#extensibility)
  - [Add custom engines](#add-custom-engines)
  - [Configure engine overrides](#configure-engine-overrides)
  - [Save personal keybinds and port configurations](#save-personal-keybinds-and-port-configurations)
  - [Add custom WADs and presets](#add-custom-wads-and-presets)
  - [Configure per-WAD launch options](#configure-per-wad-launch-options)
- [Configuration and user catalog schema](#configuration-and-user-catalog-schema)
  - [CLI settings (`config.json`)](#cli-settings-configjson)
  - [Persistent directory overrides](#persistent-directory-overrides)
  - [User entity catalog (`catalog.d/*.json`)](#user-entity-catalog-catalogdjson)
- [Environment variables](#environment-variables)
- [Directory layouts](#directory-layouts)
- [Game files and content setup](#game-files-and-content-setup)
- [Preconfigured presets](#preconfigured-presets)
- [Engine profiles and customizations](#engine-profiles-and-customizations)
  - [UZDoom ("Software-Plus" profile)](#uzdoom-software-plus-profile)
  - [DSDA-Doom (speedrunning and demo accuracy)](#dsda-doom-speedrunning-and-demo-accuracy)
- [Source port packaging (Linux)](#source-port-packaging-linux)
- [Troubleshooting and FAQ](#troubleshooting-and-faq)
- [Contributing](#contributing)
- [Security](#security)
- [License](#license)

## Quick start

Get from zero to playing classic Doom in three commands:

```bash
# 1. Install doom CLI to ~/.local/bin/doom
make install

# 2. Run turnkey core setup (deploys configs, engines, soundfont, and Steam or GOG Doom IWADs)
doom setup

# 3. Play The Ultimate Doom immediately, open the WAD browser, or fetch community megawads
doom
doom wads
doom wads fetch eviternity-ii
```

## Installation

### Linux and macOS

```bash
# Clone the repository
git clone https://github.com/lock14/doom-cli.git
cd doom-cli

# Compile and install the static doom binary to ~/.local/bin/doom
make install
```

Alternatively, install directly via Go with `go install github.com/lock14/doom-cli/cmd/doom@latest`.

> [!TIP]
> Ensure `~/.local/bin` is in your `$PATH` (for example, in `~/.bashrc` or `~/.zshrc`):
>
> ```bash
> export PATH="$HOME/.local/bin:$PATH"
> ```

### Windows

In PowerShell or Windows Terminal:

```powershell
# Clone the repository
git clone https://github.com/lock14/doom-cli.git
cd doom-cli

# Compile doom.exe to your Go bin path
go install ./cmd/doom

# Or compile directly to a dedicated binary folder:
go build -o $HOME/bin/doom.exe ./cmd/doom
```

## Automated setup (`doom setup`)

Configure engines, templates, audio, and official Doom game files in a single step (with optional `--wads`, `--games`,
`--from`, and `--force` flags):

```bash
# Core 4-step setup (configs, engines, soundfont, and Steam or GOG Doom IWADs)
doom setup

# Include community megawads (--wads all or comma-separated preset names) and optional games
doom setup --wads all
doom setup --wads eviternity-ii,ancient-aliens --games heretic,hexen

# Scan a custom archive or storefront directory instead of default locations
doom setup --from "D:\Backups\Doom"
```

By default (`--wads none`), `doom setup` performs four core steps scoped to classic Doom plus any optional non-Doom
id Tech 1 games (`heretic`, `hexen`, `strife`) whose base IWAD is already present on disk:

1. **Deploys engine configurations**: Installs curated configurations for UZDoom and DSDA-Doom, auto-detecting your
   display resolution and native monitor refresh rate while preserving existing configuration files unless `--force` is
   passed.
2. **Installs source ports**: Downloads portable binaries for UZDoom and DSDA-Doom into your local binary path.
3. **Deploys MIDI SoundFont**: Downloads and installs the Roland SC-55 SoundFont (`GeneralUser-GS.sf2`) for FluidSynth
   MIDI playback.
4. **Extracts official game files**: Scans Steam (`steamapps/common` and Proton `compatdata`), GOG, GOG Galaxy, Xbox
   (`XboxGames`), Epic, Heroic, Lutris, Bottles, CrossOver, Whisky, and Linux system WAD directories across drives (or
   explicit `--from` directories) for *Doom* and *Doom II* (2024 rerelease), plus *Heretic*, *Hexen*, or *Strife* when
   already installed or requested via `--games`, skipping filesystem walks when all target files are already installed
   unless `--force` is passed, importing commercial IWADs and official expansions (prioritizing Nightdive `rerelease/`
   widescreen IWADs over legacy `base/` files), and synthesizing the `idkfa 2024.wad` soundtrack from `extras.wad` into
   your WADs directory.

Passing `--wads all` or `--wads <name[,name...]>` adds a fifth step that fetches and extracts SHA-256 verified community
megawads (*Eviternity* and *Eviternity II*, *Back to Saturn X*, *Ancient Aliens*, *Doom Zero*, *Sunder*, *Sunlust*, and
others) and DeHackEd patches from idgames, DSDA, and community mirrors (skipping presets whose base IWAD is missing
during bulk downloads).

## CLI command reference

The `doom` CLI is organized around five primary commands (`doom [wad]`, `doom wads`, `doom engines`, `doom config`, and
`doom setup`), plus `doom completion` for shell autocompletion and `doom skill` for AI agent integration. `doom [wad]`
accepts preset IDs, unquoted multi-word WAD names (`doom Doom II`, `doom Ancient Aliens -skill 4`), Roman or Arabic
numerals (`doom doom2`, `doom 2`, `doom sigil2`), WAD stems and filenames (`doom av`, `doom plutonia`,
`doom sunlust.wad`), and multi-word acronyms (`doom btsx1`, `doom d2twid`, `doom nrftl`). Pass `-e` or `--engine` to
override the source port, `--dry-run` to preview the resolved command without starting the game, or `-v` or `--version`
to print build metadata; other engine flags and console commands (such as `-skill 4`, `-warp 15`, or `+map MAP01`) pass
directly to the target source port engine. Preset browsers and listings (`doom wads` and `doom wads list`) show
installed presets by default and accept `--all` to display the full curated catalog, while `doom setup`,
`doom wads scan`, and `doom wads fetch` accept `--from <dir[,dir...]>` for custom search directories and
`--games <list|all>` (on `doom setup`, `doom wads scan`, and `doom wads fetch all`) to include optional non-Doom games
(`heretic`, `hexen`, `strife`):

### Core commands

| Command | Description |
| :--- | :--- |
| `doom [wad] [flags]` | Directly launches a WAD preset (defaults to *The Ultimate Doom* when `<wad>` is omitted) |
| `doom [wad] -e <engine>` | Launches a WAD preset with an explicit engine override (`--engine` or `-e`) |
| `doom [wad] --dry-run` | Prints the synthesized launch command without starting the game |
| `doom --version` | Prints build version, commit SHA, and build timestamp (`--version` or `-v`) |
| `doom wads [--all]` | Opens the interactive TUI WAD browser (installed library by default, or full catalog with `--all`) |
| `doom engines` | Opens the interactive TUI engine manager (or lists engines when piped on non-TTY stdout) |
| `doom config` | Opens the interactive TUI CLI settings editor (or displays settings on non-TTY stdout) |
| `doom setup` | Runs 4-step turnkey core installation of configurations, engines, SoundFont, and Doom game files |
| `doom setup --wads <none\|all\|names>` | Controls community megawad downloads during setup (`none` by default, `all`, or preset names) |
| `doom setup --games <list\|all>` | Includes optional non-Doom games (`heretic`, `hexen`, `strife`, or `all`) during setup |
| `doom setup --from <dir[,dir...]>` | Scans custom game or storefront directories instead of default locations |
| `doom setup --force` | Re-downloads and overwrites existing engines, configurations, SoundFont, and game files |
| `doom completion <shell>` | Generates shell completion scripts for `bash`, `zsh`, `fish`, or `powershell` |

### WADs and preset management

| Command | Description |
| :--- | :--- |
| `doom wads [--all]` | Opens the interactive TUI WAD browser (`--all` opens in full catalog mode) |
| `doom wads list [--all]` | Lists installed presets by default, or all curated and custom presets with `--all` |
| `doom wads show <name>` | Displays resolved game, engine, IWAD, PWADs, `Launch Cmd:` preview, sources, links, and status |
| `doom wads fetch <name[,name...]\|all>` | Downloads community megawads or extracts Steam and GOG files for named presets or `all` |
| `doom wads fetch <target> --games <list\|all>` | Scopes `doom wads fetch all` to include optional non-Doom games (`heretic`, `hexen`, `strife`, or `all`) |
| `doom wads fetch <target> --from <dir[,dir...]>` | Scans custom game or storefront directories when extracting missing commercial IWADs |
| `doom wads fetch <target> --force` | Re-downloads and overwrites existing WAD files for the specified target |
| `doom wads uninstall <name[,name...]>` | Removes preset-exclusive PWAD, PK3, DeHackEd, and `.txt` files from `wads-dir` (preserving base IWADs and shared assets) |
| `doom wads scan [--games <list\|all>]` | Imports commercial IWADs and expansions from Steam, GOG, Xbox, and Epic libraries, and synthesizes `idkfa 2024.wad` from `extras.wad` |
| `doom wads scan --from <dir[,dir...]>` | Scans explicit custom game or storefront directories instead of default locations |
| `doom wads scan --force` | Re-extracts and overwrites existing IWADs and expansions in the destination directory |
| `doom wads add <name> [flags]` | Registers a custom WAD or mapset preset in `catalog.d/preset.<id>.json` |
| `doom wads set <name> [flags]` | Sets per-WAD overrides in `catalog.d/override.preset.<id>.json` |
| `doom wads reset <name>` | Clears custom launch overrides, reverting to curated defaults |
| `doom wads remove <name>` | Removes a custom preset from the user catalog |
| `doom wads lint [root]` | Validates curated and user catalog entities and schema invariants |

### Engine management

| Command | Description |
| :--- | :--- |
| `doom engines` | Opens the interactive TUI engine manager (or lists engines on non-TTY stdout) |
| `doom engines list` | Lists all configured engines (built-in and custom) with binary status |
| `doom engines install [engine\|all]` | Installs portable binaries (`uzdoom`, `dsda-doom`), `.cfg` templates, and SC-55 SoundFont |
| `doom engines install --force` | Re-downloads and overwrites existing engine binaries, `.cfg` templates, and SoundFont |
| `doom engines add <name> [flags]` | Registers a custom source port engine in `catalog.d/engine.<id>.json` |
| `doom engines set <name> [flags]` | Sets per-engine overrides in `catalog.d/override.engine.<id>.json` |
| `doom engines reset <name>` | Clears custom engine overrides, reverting to base engine defaults |
| `doom engines remove <name>` | Removes a custom engine from your user catalog |
| `doom engines cfg [diff]` | Shows differences between rendered templates (including `portcfg/` overlays) and live configurations |
| `doom engines cfg install` | Deploys curated and personal `portcfg/` configuration files with display auto-detection and backups |
| `doom engines cfg save [engine\|all]` | Captures personal in-game keybinds and tweaks from live configs into `<config-dir>/portcfg/` |
| `doom engines cfg reset [engine\|all]` | Clears saved personal port-configuration overrides from `<config-dir>/portcfg/` |

### Configuration and theme management

| Command | Description |
| :--- | :--- |
| `doom config` | Opens the interactive TUI CLI settings editor (or shows settings on non-TTY stdout) |
| `doom config show` | Displays active CLI user configuration and source precedence |
| `doom config get [key]` | Retrieves an effective configuration value (or shows all settings when `<key>` is omitted) |
| `doom config set <key> <val>` | Sets a configuration value (such as `doom config set theme blood`) |
| `doom config themes` | Lists all built-in and custom themes with live ANSI color swatches |

### Shell autocompletion

Generate shell completion scripts dynamically for `bash`, `zsh`, `fish`, or `powershell` via `doom completion <shell>`:

```bash
# Bash
doom completion bash | sudo tee /etc/bash_completion.d/doom > /dev/null

# Zsh
doom completion zsh > "${fpath[1]}/_doom"

# Fish
doom completion fish > ~/.config/fish/completions/doom.fish

# PowerShell
doom completion powershell | Out-String | Invoke-Expression
```

### AI agent skill

The `doom` binary embeds a portable [Agent Skill](https://agentskills.io) (`SKILL.md`) so AI coding and desktop agents
can set up engines, scan Steam and GOG libraries, fetch megawads, and configure custom presets non-interactively. Run
`doom skill` to print `SKILL.md` to `stdout`, `doom skill install [agent]` to install it for a named agent harness or an
explicit `--dir <path>` root (passing `--force` to overwrite an existing copy with a backup), or
`doom skill uninstall [agent]` to remove it:

```bash
# Install to the cross-agent global skills directory (~/.agents/skills/doom-cli/SKILL.md)
doom skill install

# Or install for a specific agent harness (claude, codex, cursor, gemini, antigravity) or custom path
doom skill install claude
doom skill install --dir ~/.custom-agent/skills

# Overwrite an existing installed skill after upgrading doom, or remove it cleanly
doom skill install --force
doom skill uninstall

# Print the embedded SKILL.md directly to stdout (similar to 'doom completion')
doom skill
```

| Command | Description |
| :--- | :--- |
| `doom skill` | Prints the embedded `SKILL.md` directly to `stdout` |
| `doom skill install [agent]` | Installs `SKILL.md` for `agents`, `antigravity`, `claude`, `codex`, `cursor`, or `gemini` |
| `doom skill install --dir <path>` | Installs `<path>/doom-cli/SKILL.md` into an explicit skills root directory |
| `doom skill install --force` | Overwrites an existing `SKILL.md` atomically with a timestamped backup |
| `doom skill uninstall [agent]` | Removes an installed `doom-cli/SKILL.md` and its `.bak.*` backups (or `--dir`) |

## Interactive TUI launcher

The interactive launcher (`doom wads`, `doom engines`, or `doom config`) provides a responsive, split-pane terminal
interface powered by Bubble Tea:

![Interactive preset browser](assets/tui-presets.png)

- **Installed library and catalog toggle**: Shows installed presets (plus custom user presets) by default so unowned
  games and uninstalled megawads stay out of your way, automatically opens the full catalog (`Catalog (37 • 0 ready)`)
  when zero presets are installed on a fresh setup, dims uninstalled presets in catalog mode, and switches between
  `Installed` and `Catalog` views at any time with `F3` or `Ctrl+T` (or starts in catalog mode via `doom wads --all`).
- **Fuzzy search**: Type characters to filter presets immediately by name, WAD filename, game (`doom`, `heretic`,
  `hexen`, `strife`), engine, category, genre, difficulty, quality, compatibility (`MBF21`, `Boom`, `Vanilla`, `ID24`),
  or readiness (`ready`, `installed`, `missing`), use `Home` and `End` to move the filter text cursor, use `↑`,
  `Ctrl+P`, or `Ctrl+K` and `↓`, `Ctrl+N`, or `Ctrl+J` to move the selection cursor, page through the preset list with
  `PgUp` or `Ctrl+U` and `PgDn` or `Ctrl+D`, and press `Enter` to launch the selected preset.
- **Side-by-side preview pane**: Displays the required IWAD, PWAD file list, DeHackEd patches, launch arguments, genre,
  difficulty, quality rating, optional non-Doom game badge (`[Optional Game]`), documentation link, and release
  metadata.
- **File readiness indicators**: Displays `[✓ Found]` when files resolve on disk, `[✗ Missing]` when required files are
  absent, `[Optional]` when enabled optional files are absent, and `[Disabled]` when optional files default to off.
- **Launch options and preset configuration**: Press `Ctrl+O` or `F4` to configure target engine, skill level
  (`-skill`), map warp (`-warp`), gameplay flags (`-pistolstart`, `-fast`, `-nomonsters`, `-respawn`, `-solonet`),
  compatibility level (`-complevel`), optional WAD toggles (such as `idkfa 2024.wad`), and extra arguments with a live
  command preview.
- **In-app configuration manager**: Press `Ctrl+G` or `F2` (or run `doom config` or `doom engines` directly) to open a
  3-tab configuration manager for CLI settings, engine overrides, and source port configuration deployment and diffs.
- **In-app asset acquisition**: Press `Ctrl+F` to extract Steam and GOG IWADs or download community WADs for the
  selected preset asynchronously in the background (or press `Esc` to cancel an in-flight download) and refresh file
  readiness in place.
- **In-app README viewer**: Press `Tab` or `Ctrl+R` on any preset to read its bundled idgames `.txt` documentation in a
  scrollable viewport with automatic CP437 box-drawing decoding.
- **Contextual help**: Press `F1` or `Alt+?` from any view (or `?` on non-text fields and document or diff viewers) to
  inspect context-aware keybindings and search tokens, scroll with viewport keys (`g`, `Home`, `G`, `End`), and close
  help with `F1`, `Alt+?`, `?`, `Esc`, `q`, or `Q`.
- **Single-shot launch and readiness guard**: Launches the selected preset and exits when the game closes, or stays in
  the browser with an actionable prompt (`Ctrl+F`) if required WADs are missing, and exits cleanly with `Esc` or
  `Ctrl+C`. Configure color themes and Nerd Fonts badges via `doom config set theme <name>`,
  `doom config set nerd-fonts on`, or `doom config`.

### Main preset browser controls

| Key | Action |
| :--- | :--- |
| Character keys | Filter presets by name, WAD filename, game, engine, category, genre, difficulty, quality, compatibility, or readiness |
| `Home` or `End` | Move text cursor to start or end of filter input |
| `↑`, `Ctrl+P`, or `Ctrl+K` | Move selection up |
| `↓`, `Ctrl+N`, or `Ctrl+J` | Move selection down |
| `PgUp` or `Ctrl+U` | Move selection up one page or half page |
| `PgDn` or `Ctrl+D` | Move selection down one page or half page |
| `Enter` | Launch selected preset |
| `Ctrl+O` or `F4` | Open launch options and per-preset configuration |
| `Ctrl+G` or `F2` | Open 3-tab configuration manager |
| `Ctrl+F` | Fetch or extract missing WADs asynchronously for selected preset |
| `Tab` or `Ctrl+R` | Open bundled README in document viewer |
| `F3` or `Ctrl+T` | Toggle between installed library and full preset catalog |
| `F1` or `Alt+?` | Open contextual help |
| `Esc` or `Ctrl+C` | Cancel an active `Ctrl+F` download (`Esc`) or quit launcher |

### Launch options and preset configuration controls

When configuring a preset via `Ctrl+O` or `F4`, move between fields with `↑`, `↓`, `Tab`, `Shift+Tab`, `Ctrl+P`,
`Ctrl+N`, `Ctrl+K`, or `Ctrl+J` (Boom-only `-solonet` and `-complevel` rows are dimmed and skipped when a ZDoom-family
engine is selected), cycle spin selectors (`Engine`, `Skill`, `Complevel`) with `←` and `→`, toggle checkboxes
(`-pistolstart`, `-fast`, `-nomonsters`, `-respawn`, `-solonet`, and optional WADs) with `Space`, press `Enter` for an
ephemeral one-shot launch, press `Ctrl+S` to save persistent overrides to `catalog.d/override.preset.<id>.json`, press
`Ctrl+R` to reset overrides to catalog defaults, press `F1`, `Alt+?`, or `?` for help, or press `Esc` to return to the
browser:

| Key | Action |
| :--- | :--- |
| `↑`, `Ctrl+P`, `Ctrl+K`, or `Shift+Tab` | Move focus to previous option field |
| `↓`, `Ctrl+N`, `Ctrl+J`, or `Tab` | Move focus to next option field |
| `←` or `→` | Cycle spin selector values (`Engine`, `Skill`, `Complevel`) |
| `Space` | Toggle checkbox (`-pistolstart`, `-fast`, `-nomonsters`, `-respawn`, `-solonet`, optional WADs) |
| `Enter` | Launch preset immediately with current options (ephemeral one-shot launch) |
| `Ctrl+S` | Save current options persistently to `catalog.d/override.preset.<id>.json` |
| `Ctrl+R` | Reset persistent preset override back to catalog defaults |
| `F1`, `Alt+?`, or `?` | Open contextual help (`?` when not focused on a text input) |
| `Esc` | Cancel and return to preset browser |
| `Ctrl+C` | Quit launcher |

### Configuration manager controls

When managing settings via `Ctrl+G` or `F2`, switch between `1. CLI Settings`, `2. Engine Overrides`, and
`3. Port Configs` with `1`, `2`, `3`, `[`, or `]`. Move between fields with `↑`, `↓`, `Tab`, `Shift+Tab`, `Ctrl+P`,
`Ctrl+N`, `Ctrl+K`, or `Ctrl+J`, cycle spin selectors (`Theme`, `Engine`, `Args Style`) or Tab 3 action buttons
(`< View Diff >`, `< Deploy Configs >`, `< Save Personal Overrides >`) with `←` and `→`, and toggle checkboxes or run
Tab 3 actions with `Space` or `Enter`. Save the active tab (or personal port overrides on Tab 3) atomically with
`Ctrl+S`, reset engine or port overrides on Tab 2 and Tab 3 with `Ctrl+R`, press `F1`, `Alt+?`, or `?` for help, or
press `Esc` to close and revert unsaved live theme and Nerd Fonts previews. Inside the Configuration Diff viewer on
Tab 3, scroll with `↑`, `↓`, `PgUp`, `PgDn`, `g`, `Home`, `G`, or `End` and close the diff with `q`, `Q`, `Esc`, or
`Enter`:

| Key | Action |
| :--- | :--- |
| `1`, `2`, `3`, `[`, or `]` | Switch between `1. CLI Settings`, `2. Engine Overrides`, and `3. Port Configs` tabs |
| `↑`, `Ctrl+P`, `Ctrl+K`, or `Shift+Tab` | Move focus to previous setting field |
| `↓`, `Ctrl+N`, `Ctrl+J`, or `Tab` | Move focus to next setting field |
| `←` or `→` | Cycle spin selector values or Tab 3 action buttons |
| `Space` or `Enter` | Toggle checkbox or trigger Tab 3 `< View Diff >`, `< Deploy Configs >`, and `< Save Personal Overrides >` |
| `Ctrl+S` | Save active tab settings or Tab 3 personal port overrides atomically with backups |
| `Ctrl+R` | Reset selected engine override (Tab 2) or personal port overrides (Tab 3) |
| `g`, `Home`, `G`, or `End` | Jump to top or bottom inside the Tab 3 Configuration Diff viewer |
| `q`, `Q`, `Esc`, or `Enter` | Close the Tab 3 Configuration Diff viewer |
| `F1`, `Alt+?`, or `?` | Open contextual help (`?` on non-text rows and diff viewer) |
| `Esc` | Close configuration manager and revert unsaved live previews |
| `Ctrl+C` | Quit launcher |

### README document viewer controls

![Built-in README viewer](assets/tui-readme.png)

When viewing a preset's documentation via `Tab` or `Ctrl+R`, scroll line-by-line with `↑` or `k` and `↓` or `j`, page
through with `PgUp`, `b`, `u`, `Ctrl+U`, `PgDn`, `f`, `d`, `Space`, or `Ctrl+D`, jump to the top or bottom with `g`,
`Home`, `G`, or `End`, press `Enter` to launch the selected preset, press `F1`, `Alt+?`, or `?` for help, or press
`Tab`, `Ctrl+R`, `Esc`, `q`, or `Q` to return to the preset list:

| Key | Action |
| :--- | :--- |
| `↑` or `k` | Scroll up one line |
| `↓` or `j` | Scroll down one line |
| `PgUp`, `b`, `u`, or `Ctrl+U` | Scroll up one page or half page |
| `PgDn`, `f`, `d`, `Space`, or `Ctrl+D` | Scroll down one page or half page |
| `g` or `Home` | Jump to top of document |
| `G` or `End` | Jump to bottom of document |
| `Enter` | Launch selected preset |
| `F1`, `Alt+?`, or `?` | Open contextual help |
| `Tab`, `Ctrl+R`, `Esc`, `q`, or `Q` | Close document viewer and return to preset list |
| `Ctrl+C` | Quit launcher |

## Themes and visual customization

The interactive launcher uses a semantic color system adhering to the 60-30-10 terminal design principle (60% canvas
neutral, 30% structural framing, 10% focused accent) for contrast across dark and light terminals:

```bash
# List all themes with live terminal color swatches
doom config themes

# Persistently set default theme
doom config set theme blood
```

### Built-in themes

| Theme | Type | Description |
| :--- | :--- | :--- |
| `classic` | ANSI-16 | Classic Doom semantic ANSI palette that adapts to terminal colors (default) |
| `blood` | TrueColor | Gothic crimson (`#9B111E`) and bone white Nightdive software-plus palette |
| `toxic` | TrueColor | Radioactive nukage green (`#70E000`) and hazard amber (`#FFB703`) Phobos techbase palette |
| `inferno` | TrueColor | Volcanic molten magma (`#FF5400`) and charred basalt Episode 3 palette |
| `frost` | TrueColor | Glacial cyan (`#56CFE1`) and midnight polar navy Cocytus palette |
| `plasma` | TrueColor | Plasma rifle electric cyan (`#05D9E8`) and neon pink (`#FF2A6D`) |
| `heretic` | TrueColor | Raven Software dark fantasy amethyst (`#BD93F9`) and emerald (`#50FA7B`) |
| `amber` | TrueColor | Vintage 1980s DEC VT220 and Hercules warm amber phosphor CRT monitor (`#FFB000`) |
| `sigil` | TrueColor | Romero velvet maroon (`#5E0B15`) and pentagram red (`#D90429`) |
| `monochrome` | ANSI | High-contrast black and white for monochrome terminals |

### Custom JSON themes

Create custom themes in `<config-dir>/themes/<theme-name>.json` (for example,
`~/.config/doom-cli/themes/solarized.json`):

```json
{
  "name": "solarized",
  "description": "Solarized dark palette",
  "brand-cap": "#CB4B16",
  "brand-text": "#FDF6E3",
  "brand-bg": "#CB4B16",
  "stats-cap": "#073642",
  "stats-text": "#93A1A1",
  "stats-bg": "#073642",
  "prompt": "#268BD2",
  "cursor-bar": "#268BD2",
  "cursor-text": "#FDF6E3",
  "border-active": "#268BD2",
  "border-inactive": "#073642",
  "title-active": "#268BD2",
  "title-inactive": "#586E75",
  "label": "#2AA198",
  "keycap": "#B58900",
  "key-desc": "#586E75",
  "tag-dsda": "#859900",
  "tag-uzdoom": "#B58900",
  "status-ready": "#859900",
  "status-missing": "#DC322F",
  "muted": "#586E75"
}
```

Theme resolution follows a two-step precedence order:

1. `theme` setting in user configuration (`config.json`)
2. `classic` built-in theme

### Nerd Fonts and capsule badges

By default, the launcher uses universal rectangular badges (` DOOM `) and standard text prompts (`Filter: `), rendering
cleanly in standard terminal emulators without patched fonts.

If your terminal font includes Nerd Fonts glyphs (such as JetBrains Mono NF, MesloLGS NF, or FiraCode NF), you can
enable Powerlevel10k-style rounded capsule badges (` DOOM `) via `nerd-fonts: true`:

```bash
# Enable or disable in user configuration
doom config set nerd-fonts on
doom config set nerd-fonts off
```

## Extensibility

`doom-cli` uses a two-layer entity catalog: immutable curated defaults embedded from `catalog/*.json` and per-entity
user drop-in files in `<config-dir>/catalog.d/*.json`.

### Add custom engines

Register any source port installed on your system (such as Woof!, Crispy Doom, GZDoom, or PrBoom+) with `--id`,
`--binary`, `--style`, `--args`, `--prefix-args`, `--badge`, or `--description`:

```bash
# Add Woof! source port (Boom argument style with -file and -deh)
doom engines add "Woof!" --id woof --binary woof --style boom --description "Woof! MBF21 port"

# Add GZDoom pointing to an explicit binary path
doom engines add "GZDoom" --id gzdoom --binary /usr/bin/gzdoom --style zdoom --description "GZDoom OpenGL and Vulkan"

# List all available engines and verify binary availability
doom engines list
```

### Configure engine overrides

Customize binary paths (`--binary`), argument styles (`--style`), early prefix arguments (`--prefix-args`), badges
(`--badge`), display names (`--display-name`), or default flags (`--args`) for any built-in or custom engine
(`catalog.d/override.engine.<id>.json`), or clear overrides with `doom engines reset`, without modifying
curated engine definitions:

```bash
# Override DSDA-Doom binary path and launcher badge
doom engines set dsda-doom --binary /opt/doom/dsda-doom --badge "DSDA+"

# Set default flags for DSDA-Doom
doom engines set dsda-doom --args "-complevel 21"

# Pass early prefix arguments after the engine binary and before -iwad
doom engines set dsda-doom --prefix-args "-config /opt/doom/dsda-doom.cfg"

# Reset custom engine overrides back to base defaults
doom engines reset dsda-doom
```

| Flag | Commands | Description |
| :--- | :--- | :--- |
| `--id <slug>` | `engines add` | Explicit slug ID for the custom engine (defaults to slugified name) |
| `--binary <path>` | `engines add`, `engines set` | Executable binary name on `PATH` or explicit path |
| `--style <boom\|zdoom>` | `engines add`, `engines set` | Argument format (`boom` uses `-file` and `-deh`; `zdoom` uses `-file`) |
| `--args <flags>` | `engines add`, `engines set` | Default launch flags always appended for this engine |
| `--prefix-args <flags>` | `engines add`, `engines set` | Arguments placed immediately after the engine binary and before `-iwad` |
| `--badge <label>` | `engines add`, `engines set` | Short badge label shown in the TUI launcher |
| `--display-name <name>` | `engines set` | Override the human-readable engine display name |
| `--description <text>` | `engines add` | Short description of the custom engine |

### Save personal keybinds and port configurations

Bind keys, adjust mouse sensitivity, or tweak HUD and audio settings directly inside DSDA-Doom's in-game Options menu
(or append custom `bind` commands to UZDoom's `autoexec.cfg`), then capture your personal customizations into
`<config-dir>/portcfg/`:

```bash
# Save personal keybinds and tweaks from live dsda-doom.cfg and autoexec.cfg into <config-dir>/portcfg/
doom engines cfg save

# Re-deploy port configs after switching monitors or upgrading engines (preserving saved personal binds)
doom engines cfg install

# Inspect differences between rendered configs and live disk files, or clear saved personal overrides
doom engines cfg diff
doom engines cfg reset
```

`doom engines cfg save` strips machine-specific display resolutions, refresh rates, and SoundFont paths so
`<config-dir>/portcfg/dsda-doom.cfg` and `<config-dir>/portcfg/autoexec.cfg` stay portable across Linux, macOS, and
Windows and can be committed directly to a personal dotfiles repository alongside `config.json`, `catalog.d/`, and
`themes/`.

### Add custom WADs and presets

Add custom mapsets or community mods to your personal catalog (`catalog.d/preset.<id>.json`) with `--id`, `-e` or
`--engine`, `--iwad`, `--files`, `--complevel`, `--engine-args`, `--args`, and `--description`. They integrate into
`doom wads` fuzzy search and direct execution (`doom <wad>`):

```bash
# Add a custom mapset with required IWAD and PWADs
doom wads add "KDiZD" -e uzdoom --iwad DOOM.WAD --files "kdizd_12.pk3" --description "Knee-Deep in ZDoom"

# Inspect preset details, launch command preview, and missing file status
doom wads show "KDiZD"

# Launch your custom preset directly
doom "KDiZD"
```

### Configure per-WAD launch options

Customize engine (`-e` or `--engine`), compatibility level (`--complevel`), per-engine arguments (`--engine-args`),
IWAD (`--iwad`), additional files (`--files`), enabled or excluded optional files (`--include-file` or `--exclude-file`),
or universal launch arguments (`--args`) for any WAD (`catalog.d/override.preset.<id>.json`), or clear overrides with
`doom wads reset`, without modifying repository defaults:

```bash
# Always launch Sunlust in Woof! with ultra-violence skill (inherits complevel 9 automatically)
doom wads set "Sunlust" -e woof --args "-skill 4"

# Add DSDA-Doom specific flags or override complevel on a preset
doom wads set "Sunlust" --engine-args dsda-doom="-solonet" --complevel 9

# Enable a default-off optional soundtrack WAD or disable a default-on one
doom wads set "TNT: Evilution" --include-file "idkfa 2024.wad"
doom wads set "Doom II" --exclude-file "idkfa 2024.wad"

# Reset custom launch options back to curated defaults
doom wads reset "Sunlust"
```

| Flag | Commands | Description |
| :--- | :--- | :--- |
| `--id <slug>` | `wads add` | Explicit slug ID for the custom preset (defaults to slugified name) |
| `-e`, `--engine <id>` | `wads add`, `wads set` | Target source port engine (defaults to `dsda-doom` on `wads add`) |
| `--iwad <file>` | `wads add`, `wads set` | Base IWAD required by the preset (defaults to `DOOM2.WAD` on `wads add`) |
| `--files <list>` | `wads add`, `wads set` | Comma-separated PWAD, PK3, and DeHackEd files |
| `--complevel <value>` | `wads add`, `wads set` | Boom or MBF compatibility level (`0` to `17`, `21`, `default`, or `none`) |
| `--engine-args <k=v>` | `wads add`, `wads set` | Repeatable per-engine flags formatted as `<engine>=<flags>` |
| `--args <flags>` | `wads add`, `wads set` | Universal launch flags shared across engines |
| `--include-file <list>` | `wads set` | Enable default-off or excluded optional PWAD files (such as `idkfa 2024.wad`) |
| `--exclude-file <list>` | `wads set` | Exclude optional or default PWAD files from this preset |
| `--description <text>` | `wads add` | Short description of the custom mapset |

## Configuration and user catalog schema

### CLI settings (`config.json`)

User settings are persisted in `~/.config/doom-cli/config.json` (Linux),
`~/Library/Application Support/doom-cli/config.json` (macOS), or `%LOCALAPPDATA%\doom-cli\config.json` (Windows).
Configure `theme` for the TUI color palette, `nerd-fonts` for rounded Powerlevel10k capsule badges, `wads-dir` for the
primary writable WAD directory, `wads-dirs` for extra read-only WAD search roots, `bin-dir` for portable source port
binaries, and `soundfonts-dir` for FluidSynth MIDI SoundFonts:

| Key | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `theme` | String | `classic` | Built-in or custom JSON theme name for the interactive TUI |
| `nerd-fonts` | Boolean | `false` | Enables rounded Powerlevel10k capsule badges in the TUI |
| `wads-dir` | String | Platform WADs directory | Primary writable directory for IWADs, PWADs, and downloads |
| `wads-dirs` | String array | Empty | Additional read-only WAD search directories (comma-separated in `doom config set`) |
| `bin-dir` | String | Platform binary directory | Directory for portable source port binaries (and Windows `.cfg` files) |
| `soundfonts-dir` | String | Platform SoundFonts directory | Directory containing `GeneralUser-GS.sf2` |

```json
{
  "theme": "blood",
  "nerd-fonts": false,
  "wads-dir": "E:\\DOOM\\WADS",
  "wads-dirs": [
    "E:\\DOOM\\MEGAWADS"
  ],
  "bin-dir": "E:\\DOOM\\bin",
  "soundfonts-dir": "E:\\DOOM\\soundfonts"
}
```

### Persistent directory overrides

Set default directories permanently in `config.json` without needing CLI flags or environment variables:

```bash
# Set custom WADs directory permanently
doom config set wads-dir "E:\DOOM\WADS"

# Configure additional read-only WAD search roots
doom config set wads-dirs "E:\DOOM\MEGAWADS,E:\DOOM\MODS"

# Set custom engine binaries directory permanently
doom config set bin-dir "E:\DOOM\bin"

# Set custom SoundFonts directory permanently
doom config set soundfonts-dir "E:\DOOM\soundfonts"

# Display all current configuration settings
doom config show
```

### User entity catalog (`catalog.d/*.json`)

Custom engines, presets, and overrides are stored one entity per file inside `<config-dir>/catalog.d/`:

- `catalog.d/engine.woof.json`:
  ```json
  {
    "schema-version": 1,
    "kind": "engine",
    "id": "woof",
    "display-name": "Woof!",
    "description": "Woof! MBF21 port",
    "args-style": "boom",
    "binary": "woof"
  }
  ```
- `catalog.d/override.engine.dsda-doom.json`:
  ```json
  {
    "schema-version": 1,
    "kind": "override",
    "target": {
      "kind": "engine",
      "id": "dsda-doom"
    },
    "set": {
      "binary": "/opt/doom/dsda-doom",
      "badge": "DSDA+",
      "default-args": [
        "-complevel",
        "21"
      ]
    }
  }
  ```
- `catalog.d/preset.kdizd.json`:
  ```json
  {
    "schema-version": 1,
    "kind": "preset",
    "id": "kdizd",
    "name": "KDiZD",
    "engine": "uzdoom",
    "iwad": "DOOM.WAD",
    "files": [
      { "name": "kdizd_12.pk3" }
    ],
    "category": "Custom",
    "description": "Knee-Deep in ZDoom"
  }
  ```
- `catalog.d/override.preset.sunlust.json`:
  ```json
  {
    "schema-version": 1,
    "kind": "override",
    "target": {
      "kind": "preset",
      "id": "sunlust"
    },
    "set": {
      "engine": "woof"
    },
    "append-args": [
      "-skill",
      "4"
    ],
    "append-engine-args": {
      "woof": [
        "-solonet"
      ]
    },
    "exclude-files": [
      "idkfa 2024.wad"
    ]
  }
  ```

## Environment variables

`DOOM_CONFIG_DIR` is the sole app environment variable and overrides the directory used for `config.json`, `themes/`,
`portcfg/`, and `catalog.d/`. Standard OS environment variables (`XDG_CONFIG_HOME` and `XDG_DATA_HOME` on Linux,
`LOCALAPPDATA` on Windows, and `HOME` or `USERPROFILE` for user home fallbacks) control platform base directories:

| Variable | Description | Default |
| :--- | :--- | :--- |
| `DOOM_CONFIG_DIR` | Directory for `config.json`, `themes/`, `portcfg/`, and `catalog.d/` | Platform CLI config directory |
| `XDG_CONFIG_HOME` | Base configuration directory on Linux | `~/.config` |
| `XDG_DATA_HOME` | Base data directory on Linux | `~/.local/share` |
| `LOCALAPPDATA` | Base local app data directory on Windows | `%USERPROFILE%\AppData\Local` |
| `HOME` | Fallback user home directory on Linux and macOS | OS user home directory |
| `USERPROFILE` | Fallback user home directory on Windows | OS user home directory |

## Directory layouts

The `doom` CLI uses standard, platform-idiomatic paths:

| Component | Linux (XDG) | macOS | Windows |
| :--- | :--- | :--- | :--- |
| Binaries | `~/.local/bin/` | `~/.local/bin/` | `%USERPROFILE%\Games\Doom\bin\` |
| WADs and mods | `~/.local/share/games/doom/` | `~/Library/Application Support/games/doom/` | `%USERPROFILE%\Games\Doom\wads\` |
| UZDoom configuration | `~/.config/uzdoom/autoexec.cfg` | `~/Library/Application Support/uzdoom/autoexec.cfg` | `%USERPROFILE%\Games\Doom\bin\autoexec.cfg` |
| DSDA-Doom configuration | `~/.local/share/dsda-doom/dsda-doom.cfg` | `~/Library/Application Support/dsda-doom/dsda-doom.cfg` | `%USERPROFILE%\Games\Doom\bin\dsda-doom.cfg` |
| CLI configuration and themes | `~/.config/doom-cli/` | `~/Library/Application Support/doom-cli/` | `%LOCALAPPDATA%\doom-cli\` |
| User catalog | `~/.config/doom-cli/catalog.d/` | `~/Library/Application Support/doom-cli/catalog.d/` | `%LOCALAPPDATA%\doom-cli\catalog.d\` |
| Personal port overrides | `~/.config/doom-cli/portcfg/` | `~/Library/Application Support/doom-cli/portcfg/` | `%LOCALAPPDATA%\doom-cli\portcfg\` |
| SoundFonts | `~/.local/share/soundfonts/` | `~/Library/Application Support/soundfonts/` | `%USERPROFILE%\Games\Doom\soundfonts\` |

## Game files and content setup

> [!IMPORTANT]
> Commercial game files are not tracked in Git. This repository contains configuration files, launcher presets, and
> automated fetch tools. You must provide your own legally acquired game files:
>
> - **Commercial IWADs and official expansions**: Acquire `DOOM.WAD`, `DOOM2.WAD`, `PLUTONIA.WAD`, and `TNT.WAD` (plus
>   optional `HERETIC.WAD`, `HEXEN.WAD`, and `STRIFE1.WAD`) from digital storefronts, and run `doom wads scan` (or
>   `doom wads scan --games all` to include *Heretic*, *Hexen*, and *Strife*, and `--from <dir>` for custom archive or
>   drive folders) to auto-discover and import commercial IWADs, official expansions (*Legacy of Rust*, *No Rest for the
>   Living*, *Master Levels*, *Sigil*, *Sigil II*, and `VOICES.WAD` for *Strife*), and the synthesized `idkfa 2024.wad`
>   soundtrack (extracted from `extras.wad`) directly from your Steam, GOG, Xbox, and Epic libraries:
>   - *Doom* and *Doom II* (2024 rerelease): [Steam](https://store.steampowered.com/app/2280/DOOM_DOOM_II/) or
>     [GOG](https://www.gog.com/en/game/doom_doom_ii)
>   - *Heretic* and *Hexen*: [Steam](https://store.steampowered.com/app/3286930/Heretic__Hexen/) or
>     [GOG](https://www.gog.com/en/game/heretic_hexen)
>   - *The Original Strife: Veteran Edition*:
>     [Steam](https://store.steampowered.com/app/317040/The_Original_Strife_Veteran_Edition/) or
>     [GOG](https://www.gog.com/en/game/strife_veteran_edition)
> - **Community megawads and expansions**: Fetch *Ancient Aliens*, *Eviternity* and *Eviternity II*, *Back to Saturn X*,
>   *Sunlust*, *Sunder*, and other mapsets individually via `doom wads fetch <name>`, in bulk via `doom wads fetch all`,
>   or from the [Doomworld idgames archive](https://www.doomworld.com/idgames/), and remove installed PWAD files cleanly
>   with `doom wads uninstall <name>`.

## Preconfigured presets

All presets are declaratively managed in [`catalog/`](catalog/) with their paired engine, gameplay genre, difficulty
tier, quality rating, and primary documentation link. `doom wads` and `doom wads list` display installed presets by
default; pass `--all` or press `F3` in the TUI to browse all 37 curated presets (including optional non-Doom id Tech 1
games *Heretic*, *Hexen*, and *Strife: Quest for the Sigil*). *Going Down Turbo* (`gdturbo.wad`) is curated as the
canonical tenth-anniversary rebalanced edition of *Going Down*, and launching `doom gd` or `doom going-down` resolves
directly to `going-down-turbo`:

| Megawad or expansion | Engine | Genre | Difficulty | Quality | Compatibility and details |
| :--- | :--- | :--- | :--- | :--- | :--- |
| [Alien Vendetta](https://www.doomworld.com/idgames/levels/doom2/megawads/av) | DSDA-Doom | Run-and-Gun and Slaughter | Very Hard | S-Tier (9.5/10) | Classic limit-removing megawad with DeHackEd patch |
| [Ancient Aliens](https://www.doomworld.com/idgames/levels/doom2/Ports/megawads/aaliens) | DSDA-Doom | Sci-Fi Run-and-Gun | Hard | S-Tier (10/10) | Boom megawad with custom neon color palette |
| [AUGER;ZENITH](https://www.doomworld.com/idgames/levels/doom2/Ports/megawads/dbp37_augzen) | DSDA-Doom | Cyberpunk Adventure | Moderate | S-Tier (9.5/10) | Neon-soaked cyberpunk city megawad with custom palette |
| [Back to Saturn X: Episode 1](https://www.doomworld.com/idgames/levels/doom2/megawads/btsx_e1) | DSDA-Doom | Techbase Run-and-Gun | Hard | S-Tier (9.5/10) | Vanilla Doom II megawad with custom soundtrack and palettes |
| [Back to Saturn X: Episode 2](https://www.doomworld.com/idgames/levels/doom2/megawads/btsx_e2) | DSDA-Doom | Gothic Adventure | Hard | S-Tier (9.5/10) | Vanilla Doom II megawad with custom soundtrack and palettes |
| [Deathless](https://www.doomworld.com/idgames/levels/doom/Ports/megawads/deathless) | DSDA-Doom | Classic Run-and-Gun | Casual | A-Tier (8.5/10) | Modern Ultimate Doom episode replacement |
| [Doom](https://doomwiki.org/wiki/The_Ultimate_Doom) | DSDA-Doom | Classic Campaign | Casual | S-Tier (9.5/10) | Classic IWAD with modern MIDI audio |
| [Doom II](https://doomwiki.org/wiki/Doom_II) | DSDA-Doom | Classic Campaign | Moderate | S-Tier (9.5/10) | Classic IWAD with modern MIDI audio |
| [Doom Zero](https://www.doomworld.com/forum/topic/109216-doom-zero-launch-and-celebrating-25-years-of-doom-ii/) | DSDA-Doom | Puzzle Action | Moderate | B-Tier (7.5/10) | Anniversary megawad with DeHackEd modifications |
| [Doom: The Way ID Did](https://www.doomworld.com/idgames/levels/doom/megawads/dtwid) | DSDA-Doom | Classic id Homage | Casual | B-Tier (7.5/10) | Classic vanilla-style homage megawad |
| [Doom II: The Way ID Did](https://www.doomworld.com/idgames/levels/doom2/megawads/d2twid) | DSDA-Doom | Classic id Homage | Moderate | B-Tier (7.5/10) | Classic vanilla-style homage megawad |
| [Eviternity](https://www.doomworld.com/idgames/levels/doom2/Ports/megawads/eviternity) | UZDoom | Adventure and Run-and-Gun | Hard | S-Tier (10/10) | OTEX texture pack and custom monsters |
| [Eviternity II](https://www.doomworld.com/idgames/levels/doom2/Ports/megawads/eviternity2) | DSDA-Doom | Adventure and Run-and-Gun | Hard | S-Tier (10/10) | OTEX texture pack, MBF21 features, and custom monsters |
| [Going Down Turbo](https://www.doomworld.com/idgames/levels/doom2/Ports/megawads/gdturbo) | DSDA-Doom | Set-Piece Chaos | Hard | S-Tier (9.5/10) | Tenth-anniversary rebalanced edition of Going Down |
| [Heretic](https://doomwiki.org/wiki/Heretic) | UZDoom | Dark Fantasy FPS | Moderate | A-Tier (8.5/10) | Raven Software classic fantasy shooter |
| [Hexen](https://doomwiki.org/wiki/Hexen:_Beyond_Heretic) | UZDoom | Hub-Based Fantasy | Moderate | A-Tier (8.0/10) | Raven Software hub-based fantasy shooter |
| [Legacy of Rust](https://doomwiki.org/wiki/Legacy_of_Rust) | DSDA-Doom | Official ID24 Episode | Hard | A-Tier (8.5/10) | Official ID24 episode with custom weapons and monsters |
| [Master Levels](https://doomwiki.org/wiki/Master_Levels_for_Doom_II) | DSDA-Doom | 1990s Anthology | Moderate | C-Tier (6.0/10) | Full 20-level classic collection |
| [MyHouse.pk3](https://www.doomworld.com/forum/topic/134292-myhousewad/) | UZDoom | Psychological Horror | Casual | S-Tier (9.5/10) | Non-euclidean psychological horror showcase |
| [Nostalgia](https://www.doomworld.com/idgames/levels/doom2/Ports/megawads/nostalgia) | DSDA-Doom | Compact Run-and-Gun | Casual | A-Tier (8.5/10) | Limit-removing classic-style megawad |
| [No End In Sight](https://www.doomworld.com/idgames/levels/doom/Ports/megawads/neis) | DSDA-Doom | Atmospheric Adventure | Hard | A-Tier (8.5/10) | Classic 4-episode expansion for Ultimate Doom |
| [No Rest for the Living](https://doomwiki.org/wiki/No_Rest_for_the_Living) | DSDA-Doom | Classic Techbase and Hell | Moderate | A-Tier (8.5/10) | Official 9-level expansion for Doom II |
| [Overboard](https://www.doomworld.com/idgames/levels/doom2/Ports/megawads/overboard) | DSDA-Doom | Set-Piece Adventure | Moderate | S-Tier (9.0/10) | Island-hopping vacation episode with New Game+ remix |
| [Rowdy Rudy II: POWERTRIP!](https://www.doomworld.com/idgames/levels/doom2/megawads/rudy2) | DSDA-Doom | DeHackEd Action | Moderate | A-Tier (8.0/10) | 20-map vanilla action set with custom weapons and enemies |
| [Sigil](https://doomwiki.org/wiki/SIGIL) | DSDA-Doom | Gothic Hell | Moderate | A-Tier (8.0/10) | John Romero's unofficial fifth episode for Ultimate Doom |
| [Sigil II](https://doomwiki.org/wiki/SIGIL_II) | DSDA-Doom | Gothic Hell | Hard | A-Tier (8.5/10) | John Romero's unofficial sixth episode for Ultimate Doom |
| [Scythe](https://www.doomworld.com/idgames/levels/doom2/megawads/scythe) | DSDA-Doom | Speedrun Action | Hard | S-Tier (9.0/10) | Iconic fast-paced speedrunning megawad |
| [Scythe 2](https://www.doomworld.com/idgames/levels/doom2/Ports/megawads/scythe2) | DSDA-Doom | Adventure and Slaughter | Very Hard | S-Tier (9.5/10) | Erik Alm's legendary sequel with custom monsters |
| [Speed of Doom](https://www.doomworld.com/idgames/levels/doom2/Ports/megawads/sodfinal) | DSDA-Doom | Run-and-Gun and Slaughter | Very Hard | S-Tier (9.5/10) | 33-level intense challenge megawad |
| [Strife: Quest for the Sigil](https://doomwiki.org/wiki/Strife:_Quest_for_the_Sigil) | UZDoom | Hub-Based Action RPG | Moderate | A-Tier (8.5/10) | Rogue Entertainment sci-fi fantasy FPS and RPG hybrid |
| [Sunder](https://dsdarchive.com/wads/sunder) | DSDA-Doom | Architectural Slaughter | Extreme | S-Tier (9.5/10) | Monumental architectural slaughter megawad |
| [Sunlust](https://www.doomworld.com/idgames/levels/doom2/Ports/megawads/sunlust) | DSDA-Doom | Combat Puzzle and Slaughter | Extreme | S-Tier (10/10) | 32-level visual and gameplay masterpiece |
| [The Plutonia Experiment](https://doomwiki.org/wiki/The_Plutonia_Experiment) | DSDA-Doom | Tactical Combat | Hard | S-Tier (9.0/10) | Classic Final Doom IWAD with optional modern soundtrack |
| [Plutonia 2](https://www.doomworld.com/idgames/levels/doom2/megawads/pl2) | DSDA-Doom | Tactical and Slaughter | Very Hard | S-Tier (9.5/10) | Community sequel to The Plutonia Experiment |
| [TNT: Evilution](https://doomwiki.org/wiki/TNT:_Evilution) | DSDA-Doom | Adventure Techbase | Moderate | B-Tier (7.0/10) | Classic Final Doom IWAD with optional modern soundtrack |
| [TNT: Revilution](https://www.doomworld.com/idgames/levels/doom2/megawads/tntr) | DSDA-Doom | Sci-Fi Adventure | Moderate | A-Tier (8.5/10) | Community sequel to TNT: Evilution |
| [Valiant](https://www.doomworld.com/idgames/levels/doom2/Ports/megawads/valiant) | DSDA-Doom | DeHackEd Action | Hard | S-Tier (9.5/10) | MBF megawad with custom weapons and DeHackEd patch |

## Engine profiles and customizations

### UZDoom ("Software-Plus" profile)

Configured in [`configs/uzdoom/autoexec.cfg`](configs/uzdoom/autoexec.cfg) to reproduce the crisp Nightdive Remaster
aesthetic while leaving movement, weapon, and mouse sensitivity bindings to your personal `uzdoom.ini`:

- **Vulkan renderer and software sector lighting**: Vulkan backend preference (`vid_preferbackend 1`) and software light
  mode (`gl_lightmode 0`) with light stepping (`gl_bandedsw 1`).
- **Tonemapping**: 256-color palette tonemapping (`gl_tonemap 3`).
- **Nearest-neighbor filtering**: Crisp, unblurred pixels (`gl_texture_filter 0`) with 16x anisotropic filtering
  (`gl_texture_filter_aniso 16`).
- **Remaster HUD and crosshair**: Minimalist widescreen alternate HUD and classic Nightdive green crosshair (`#00FF00`).
- **Audio and quick saves**: High-definition 48 kHz audio sampling, FluidSynth MIDI backend, and `F5`, `F6`, and `F9`
  quick save and quick load utility bindings.

### DSDA-Doom (speedrunning and demo accuracy)

Configured in [`configs/dsda-doom/dsda-doom.cfg`](configs/dsda-doom/dsda-doom.cfg):

- **Compatibility**: Default `complevel 21` (MBF21 standard) with standard WASD movement, `E` and `Space` use, and `1`
  through `9` weapon slot defaults.
- **Video and lighting**: OpenGL mode with classic Doom software lightmaps (`render_doom_lightmaps 1`), banded sector
  fading (`gl_fade_mode 1`), VSync frame pacing, and uncapped high-refresh support (no artificial 60 FPS cap).
- **Widescreen status bar and extended HUD (exHUD)**: Classic textured widescreen status bar borders
  (`sts_solid_bg_color 0`) alongside in-game level splits, secret counters, and completion times.
- **Built-in capture**: Ready-to-use `ffmpeg` video recording commands.

## Source port packaging (Linux)

When running Doom source ports on Linux, standalone native binaries or AppImages in `~/.local/bin/` are recommended over
sandboxed Flatpaks.

Flatpaks isolate applications from the rest of the filesystem, preventing the launcher (`doom` or `doom wads`) from
discovering game engines or accessing WADs across custom paths without manual permission overrides. Running `doom setup`
or `doom engines install` automatically manages standalone binaries in your user path.

## Troubleshooting and FAQ

### "Base IWAD not found" error when launching

Ensure commercial IWADs (`DOOM2.WAD`, `DOOM.WAD`, and others) are in your WAD directory
(`~/.local/share/games/doom/` on Linux). If you own the game on Steam, GOG, Xbox, or Epic, run:

```bash
doom wads scan
doom wads scan --from /path/to/custom/library
```

Or configure a custom WAD directory with `doom config set wads-dir <path>`.

### "Engine binary not found in PATH"

Run `doom engines install` to download portable binaries for UZDoom and DSDA-Doom into `~/.local/bin/`, or verify
`~/.local/bin` is in your `$PATH`. You can also configure a custom engine with an absolute binary path using
`doom engines add <name> --binary /path/to/binary`.

### MIDI music is silent or failing to initialize

Verify FluidSynth SoundFont deployment:

```bash
doom engines install
```

Ensure `GeneralUser-GS.sf2` is present in `~/.local/share/soundfonts/`.

### Display resolution or refresh rate mismatch

When switching monitors, re-detect native display resolution and refresh rate by running:

```bash
doom engines cfg install
```

This updates `screen_resolution` in `dsda-doom.cfg` and `vid_maxfps` in `autoexec.cfg` while creating timestamped
backups of your prior configurations.

## Contributing

Review the [contributing guidelines](CONTRIBUTING.md) for architecture details, development setup, code style, and pull
request verification instructions.

## Security

Report security issues privately according to the [security policy](SECURITY.md).

## License

Apache 2.0. See [LICENSE](LICENSE).
