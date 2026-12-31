# CLI and catalog reference

Complete lookup tables for `doom-cli` commands, flags, TUI keybindings, and themes. Also covers `config.json` keys,
environment variables, platform paths, and all 37 curated presets. For step-by-step workflows, see the
[launcher guide](launcher-guide.md) and [customization guide](customization.md).

## CLI commands

### Core commands

| Command | Description |
| :--- | :--- |
| `doom [wad] [flags]` | Directly launches a WAD preset (defaults to *The Ultimate Doom* without `<wad>`) |
| `doom [wad] -e <engine>` | Launches a WAD preset with an explicit engine override (`--engine` or `-e`) |
| `doom [wad] --dry-run` | Prints the synthesized launch command without starting the game |
| `doom --version` | Prints build version, commit SHA, and build timestamp (`--version` or `-v`) |
| `doom wads [--all]` | Opens the interactive TUI WAD browser (or lists presets on non-TTY stdout; `--all` shows full catalog) |
| `doom engines` | Opens the interactive TUI engine manager (or lists engines when piped on non-TTY stdout) |
| `doom config` | Opens the interactive TUI CLI settings editor (or displays settings on non-TTY stdout) |
| `doom setup` | Runs 4-step turnkey core installation of configurations, engines, SoundFont, and Doom game files |
| `doom setup --wads <none\|all\|names>` | Controls community megawad downloads during setup (`none` by default, `all`, or preset names) |
| `doom setup --games <list\|all>` | Includes optional non-Doom games (`heretic`, `hexen`, `strife`, or `all`) during setup |
| `doom setup --from <dir[,dir...]>` | Scans custom game or storefront directories instead of default locations |
| `doom setup --latest` | Installs latest GitHub Release engine builds instead of pinned releases (fails closed if digest missing) |
| `doom setup --force` | Re-downloads and overwrites existing engines, configurations, SoundFont, and game files |
| `doom completion <shell>` | Generates shell completion scripts for `bash`, `zsh`, `fish`, or `powershell` |

### WADs and preset management

| Command | Description |
| :--- | :--- |
| `doom wads [--all]` | Opens the interactive TUI WAD browser (or lists presets on non-TTY stdout; `--all` shows full catalog) |
| `doom wads list [--all] [--json]` | Lists installed presets by default with canonical IDs (`--all` full catalog, `--json` JSON output) |
| `doom wads show <name> [--json]` | Displays resolved game, engine, WAD files, `Launch Cmd:` preview, sources, and readiness (`--json` JSON output) |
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
| `doom wads lint [catalog-dir]` | Validates user catalog entities and schema invariants in `catalog.d/` |

### Engine management

| Command | Description |
| :--- | :--- |
| `doom engines` | Opens the interactive TUI engine manager (or lists engines on non-TTY stdout) |
| `doom engines list [--json]` | Lists all configured engines (built-in and custom) with binary status (`--json` JSON output) |
| `doom engines install [engine\|all]` | Installs pinned, SHA-256-verified binaries (`uzdoom`, `dsda-doom`), `.cfg` templates, and SC-55 SoundFont |
| `doom engines install --latest` | Installs latest GitHub Release instead of pinned release (fails closed if digest missing) |
| `doom engines install --force` | Re-downloads and overwrites existing engine binaries, `.cfg` templates, and SoundFont |
| `doom engines add <name> [flags]` | Registers a custom source port engine in `catalog.d/engine.<id>.json` |
| `doom engines set <name> [flags]` | Sets per-engine overrides in `catalog.d/override.engine.<id>.json` |
| `doom engines reset <name>` | Clears custom engine overrides, reverting to base engine defaults |
| `doom engines remove <name>` | Removes a custom engine from your user catalog |
| `doom engines cfg [diff] [--exit-code]` | Shows differences between rendered templates and live configs (`--exit-code` exits 1 on drift) |
| `doom engines cfg install` | Deploys curated and personal `portcfg/` configuration files with display auto-detection and backups |
| `doom engines cfg save [engine\|all]` | Captures personal in-game keybinds and tweaks from live configs into `<config-dir>/portcfg/` |
| `doom engines cfg reset [engine\|all]` | Clears saved personal port-configuration overrides from `<config-dir>/portcfg/` |

### Configuration and theme management

| Command | Description |
| :--- | :--- |
| `doom config` | Opens the interactive TUI CLI settings editor (or shows settings on non-TTY stdout) |
| `doom config show [--json]` | Displays active CLI user configuration and source precedence (`--json` JSON output) |
| `doom config get [key]` | Retrieves an effective configuration value (or shows all settings without `<key>`) |
| `doom config set <key> <val>` | Sets a configuration value (such as `doom config set theme blood`) |
| `doom config themes` | Lists all built-in and custom themes with live ANSI color swatches |

### AI agent skill commands

| Command | Description |
| :--- | :--- |
| `doom skill` | Prints the embedded `SKILL.md` directly to `stdout` |
| `doom skill install [agent]` | Installs `SKILL.md` for `agents`, `antigravity`, `claude`, `codex`, `cursor`, or `gemini` |
| `doom skill install --dir <path>` | Installs `<path>/doom-cli/SKILL.md` into an explicit skills root directory |
| `doom skill install --force` | Overwrites an existing `SKILL.md` atomically with a timestamped backup |
| `doom skill uninstall [agent]` | Removes an installed `doom-cli/SKILL.md` and its `.bak.*` backups (or `--dir`) |

## Catalog command flags

### Engine flags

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

### WAD preset flags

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

## Interactive TUI keybindings

### Main preset browser controls

| Key | Action |
| :--- | :--- |
| Character keys | Filter presets by name, filename, game, engine, metadata, or readiness |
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

## Built-in themes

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

## CLI settings (`config.json`)

| Key | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `theme` | String | `classic` | Built-in or custom JSON theme name for the interactive TUI |
| `nerd-fonts` | Boolean | `false` | Enables rounded Powerlevel10k capsule badges in the TUI |
| `wads-dir` | String | Platform WADs directory | Primary writable directory for IWADs, PWADs, and downloads |
| `wads-dirs` | String array | Empty | Additional read-only WAD search directories (comma-separated in `doom config set`) |
| `bin-dir` | String | Platform binary directory | Directory for portable source port binaries (and Windows `.cfg` files) |
| `soundfonts-dir` | String | Platform SoundFonts directory | Directory containing `GeneralUser-GS.sf2` |

## Environment variables

| Variable | Description | Default |
| :--- | :--- | :--- |
| `DOOM_CONFIG_DIR` | Directory for `config.json`, `themes/`, `portcfg/`, and `catalog.d/` | Platform CLI config directory |
| `XDG_CONFIG_HOME` | Base configuration directory on Linux | `~/.config` |
| `XDG_DATA_HOME` | Base data directory on Linux | `~/.local/share` |
| `LOCALAPPDATA` | Base local app data directory on Windows | `%USERPROFILE%\AppData\Local` |
| `HOME` | Fallback user home directory on Linux and macOS | OS user home directory |
| `USERPROFILE` | Fallback user home directory on Windows | OS user home directory |

## Directory layouts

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

## Preconfigured presets

Curated presets live in [`catalog/`](../catalog/) with their paired engine, gameplay genre, difficulty tier, quality
rating, and primary documentation link. `doom wads` and `doom wads list` show installed presets by default; pass `--all`
or press `F3` in the TUI to browse all 37 curated presets. That includes optional non-Doom id Tech 1 games *Heretic*,
*Hexen*, and *Strife: Quest for the Sigil*. *Going Down Turbo* (`gdturbo.wad`) is the curated tenth-anniversary
rebalanced edition of *Going Down*, and launching `doom gd` or `doom going-down` resolves directly to
`going-down-turbo`:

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
