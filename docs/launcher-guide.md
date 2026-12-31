# Launcher and TUI guide

Use this guide for day-to-day setup, commercial game discovery, community megawad management, interactive terminal
launching, shell completion, and AI agent skill installation. See the [CLI and catalog reference](reference.md) for
complete command, flag, and keybinding tables.

## Automated setup and game-file discovery

Configure engines, port templates, MIDI audio, and official Doom IWADs in one command with `doom setup`. Customize the
run using `--wads`, `--games`, `--from`, or `--force`:

```bash
# Core 4-step setup (configs, engines, SoundFont, and Steam or GOG Doom IWADs)
doom setup

# Include community megawads and optional non-Doom id Tech 1 games
doom setup --wads all
doom setup --wads eviternity-ii,ancient-aliens --games heretic,hexen

# Scan a custom backup or storefront folder instead of default locations
doom setup --from "D:\Backups\Doom"
```

By default (`--wads none`), `doom setup` runs four core steps scoped to classic Doom plus any optional id Tech 1 games
(`heretic`, `hexen`, `strife`) whose base IWAD already exists on disk:

1. **Deploy engine configurations**: Installs curated UZDoom and DSDA-Doom configurations with automatic monitor
   resolution and refresh-rate detection. Existing configuration files stay untouched unless you pass `--force`.
2. **Install source ports**: Downloads portable UZDoom and DSDA-Doom binaries into your local binary directory.
3. **Install MIDI SoundFont**: Downloads the Roland SC-55 SoundFont (`GeneralUser-GS.sf2`) for FluidSynth playback.
4. **Extract official game files**: Imports commercial IWADs, official expansions, and the `idkfa 2024.wad` soundtrack
   (synthesized from `extras.wad`) into your primary WAD directory.
   - Searches Steam (`steamapps/common` and Proton `compatdata`), GOG, Xbox (`XboxGames`), and Epic libraries by
     default. Also checks Linux launchers (Heroic, Lutris, Bottles, CrossOver, Whisky) and explicit `--from` folders.
   - Targets *Doom* and *Doom II* (2024 rerelease) by default. Includes *Heretic*, *Hexen*, or *Strife* when already
     installed or requested with `--games`.
   - Prioritizes Nightdive `rerelease/` widescreen IWADs over legacy `base/` files. Skips filesystem walks once all
     target files exist unless you pass `--force`.

Pass `--wads all` or `--wads <name[,name...]>` to add a fifth step that fetches SHA-256 verified community megawads and
DeHackEd patches from idgames, DSDA, and community mirrors. Bulk runs skip presets whose base IWAD is missing.

## Direct game launching

Launch any preset directly from your shell with `doom [wad] [flags]`. Omitting `<wad>` launches *The Ultimate Doom*.

- **Flexible WAD lookup**: `doom [wad]` matches preset IDs, unquoted titles, Roman or Arabic numerals, filenames, and
  acronyms. Examples include `doom Doom II`, `doom 2`, `doom av`, `doom btsx1`, and `doom nrftl`.
- **Launch flags**: Pass `-e` or `--engine` to override the source port, `--dry-run` to preview the command, or `-v`
  and `--version` to print build metadata.
- **Pass-through engine arguments**: Remaining flags such as `-skill 4`, `-warp 15`, or `+map MAP01` pass straight to
  the selected source port.

```bash
# Preview the launch command without starting the game
doom "Eviternity II" --dry-run

# Launch with an alternate source port and skill level
doom "Eviternity" -e dsda-doom -skill 4
```

## Managing your WAD library

The `doom wads` command family manages curated presets, storefront scanning, community downloads, and cleanup.

- **Browse and inspect**:
  - Run `doom wads` for the interactive browser or `doom wads list` for plain output (pass `--json` for structured
    data). Both default to installed presets and accept `--all` to show all 37 curated presets.
  - Run `doom wads show <name>` (or add `--json`) to inspect resolved files, sources, metadata, and the launch command
    preview.
- **Scan commercial libraries**:
  - Run `doom wads scan` to import commercial IWADs, `VOICES.WAD`, and `idkfa 2024.wad`. It also imports official
    expansions: *Legacy of Rust*, *No Rest for the Living*, *Master Levels*, *Sigil*, and *Sigil II*.
  - Scope discovery with `--games <list|all>`, target explicit folders with `--from <dir[,dir...]>`, or overwrite
    existing files with `--force`.
- **Fetch community megawads**: Download verified community WADs by name (`doom wads fetch eviternity-ii,sunlust`) or
  in bulk (`doom wads fetch all`). Combine with `--games`, `--from`, or `--force` as needed.
- **Uninstall and validate**:
  - Remove preset-exclusive PWAD, PK3, DeHackEd, and `.txt` files with `doom wads uninstall <name[,name...]>`. Base
    IWADs, shared assets (`idkfa 2024.wad` and `VOICES.WAD`), and secondary read-only roots stay protected.
  - Validate user catalog entities in `catalog.d/` with `doom wads lint [catalog-dir]`.

## Interactive TUI launcher

Run `doom wads`, `doom engines`, or `doom config` on an interactive terminal to open the split-pane Bubble Tea
interface. On non-TTY streams, `doom wads`, `doom engines`, and `doom config` print plain text summaries (`wads list`,
`engines list`, and `config show`).

![Interactive preset browser](../assets/tui-presets.png)

### Preset browser workflow

- **Installed library and catalog toggle**: Defaults to installed and custom presets, opening the full catalog on a
  fresh setup (`Catalog (37 • 0 ready)`). Toggle views with `F3`, `Ctrl+T`, or `doom wads --all`.
- **Fuzzy search**: Type immediately to filter presets by name, filename, game, or engine. Queries also match genre,
  difficulty, quality rating, compatibility (`MBF21` or `Boom`), and readiness (`ready` or `missing`).
- **Side-by-side preview pane**: Displays required IWAD and PWAD files, DeHackEd patches, launch arguments, and
  documentation links. Also displays genre, difficulty, quality rating, release metadata, and optional game badges.
- **File readiness indicators**: Marks resolved files `[✓ Found]`, missing required files `[✗ Missing]`, absent enabled
  optional files `[Optional]`, and default-off optional files `[Disabled]`.
- **In-app asset fetching**: Press `Ctrl+F` to extract commercial IWADs or download community WADs in the background.
  Press `Esc` to cancel an active download without quitting; readiness refreshes in place when finished.
- **Single-shot launch and readiness guard**: Press `Enter` to launch the selected preset and exit when the game
  closes. If required files are missing, the browser prompts for `Ctrl+F`; press `Esc` or `Ctrl+C` to quit.

### Launch options, configuration manager, and README viewer

- **Launch options** (`Ctrl+O` or `F4`):
  - Customize engine, skill (`-skill`), warp (`-warp`), and compatibility level (`-complevel`) before launching.
  - Toggle gameplay flags (`-pistolstart`, `-fast`, `-nomonsters`, `-respawn`, `-solonet`) and optional WADs against a
    live preview. Boom-only rows dim and skip when a ZDoom-family engine is active.
  - Press `Enter` for a one-shot launch, `Ctrl+S` to save overrides to `catalog.d/override.preset.<id>.json`, or
    `Ctrl+R` to reset overrides.
- **Configuration manager** (`Ctrl+G` or `F2`): Open the 3-tab manager directly from the browser (or via `doom config`
  and `doom engines`) to edit settings, engine overrides, and port configs. Live theme and Nerd Fonts edits revert on
  `Esc`.
- **README document viewer** (`Tab` or `Ctrl+R`): Read a preset's bundled idgames `.txt` documentation in a scrollable
  viewport with automatic CP437 box-drawing decoding, or press `Enter` to launch directly from the viewer.
- **Contextual help** (`F1` or `Alt+?`): Inspect active keybindings and search tokens from any view (`?` also opens
  help outside text inputs).

![Built-in README viewer](../assets/tui-readme.png)

See [Interactive TUI keybindings](reference.md#interactive-tui-keybindings) in the reference for every shortcut across
all four views.

## Shell autocompletion

Generate completion scripts for `bash`, `zsh`, `fish`, or `powershell` with `doom completion <shell>`:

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

## AI agent skill

The `doom` binary embeds a portable [Agent Skill](https://agentskills.io) (`SKILL.md`) so AI coding and desktop agents
can install engines, scan game libraries, fetch megawads, and configure presets non-interactively.

- Run `doom skill` to print the embedded `SKILL.md` to `stdout`.
- Run `doom skill install [agent]` for a global agent directory or pass `--dir <path>`. Supported: `agents`,
  `antigravity`, `claude`, `codex`, `cursor`, `gemini`.
  - Add `--force` to overwrite an existing copy with a timestamped backup.
- Run `doom skill uninstall [agent]`, or pass `--dir <path>`, to remove the installed skill and its backups.

```bash
# Install to the cross-agent global directory (~/.agents/skills/doom-cli/SKILL.md)
doom skill install

# Target a specific agent harness or custom skills root
doom skill install claude
doom skill install --dir ~/.custom-agent/skills

# Update an existing installation after upgrading doom, or uninstall cleanly
doom skill install --force
doom skill uninstall
```

## Source port packaging on Linux

On Linux, prefer standalone native binaries or AppImages in `~/.local/bin/` over sandboxed Flatpaks. Flatpaks isolate
applications from the host filesystem, which blocks `doom` from discovering source port binaries or passing custom WAD
paths without manual permission overrides. Running `doom setup` or `doom engines install` manages standalone binaries
using pinned, SHA-256-verified releases by default. Pass `--latest` to opt into the latest GitHub Release; it fails
closed to the pinned release when an upstream digest is missing or invalid.
