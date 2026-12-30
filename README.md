# doom-cli

[![Go Version](https://img.shields.io/github/go-mod/go-version/lock14/doom-cli)](https://go.dev/)
[![Release](https://img.shields.io/github/v/release/lock14/doom-cli?include_prereleases)](https://github.com/lock14/doom-cli/releases)
[![CI](https://img.shields.io/github/actions/workflow/status/lock14/doom-cli/ci.yml?branch=main&label=CI)](https://github.com/lock14/doom-cli/actions/workflows/ci.yml)
[![Benchmarks](https://img.shields.io/github/actions/workflow/status/lock14/doom-cli/benchmark.yml?branch=main&label=Benchmarks)](https://github.com/lock14/doom-cli/actions/workflows/benchmark.yml)
[![Security](https://img.shields.io/github/actions/workflow/status/lock14/doom-cli/security.yml?branch=main&label=Security)](https://github.com/lock14/doom-cli/actions/workflows/security.yml)
[![OpenSSF Scorecard](https://img.shields.io/ossf-scorecard/github.com/lock14/doom-cli?label=OpenSSF%20Scorecard)](https://scorecard.dev/viewer/?uri=github.com/lock14/doom-cli)
[![Coverage](https://img.shields.io/codecov/c/github/lock14/doom-cli)](https://codecov.io/gh/lock14/doom-cli)
[![License](https://img.shields.io/badge/License-Apache_2.0-blue.svg)](LICENSE)

`doom-cli` is a cross-platform command-line launcher and curated preset manager for classic Doom source ports
([DSDA-Doom](https://github.com/dsda-org/dsda-doom) and [UZDoom](https://github.com/UZDoom/uzdoom)). It runs on Linux,
macOS, and Windows to automate engine setup, storefront game imports, megawad downloads, and interactive terminal
launching.

![Interactive preset browser](assets/tui-presets.png)

## Quick start

Install `doom`, run turnkey setup, and start playing in three commands:

```bash
# 1. Install the doom CLI (requires Go 1.27 or higher)
go install github.com/lock14/doom-cli/cmd/doom@latest

# 2. Deploy configs, portable engines, MIDI SoundFont, and commercial Doom IWADs
doom setup

# 3. Play The Ultimate Doom, open the interactive WAD browser, or fetch a community megawad
doom
doom wads
doom wads fetch eviternity-ii
```

Ensure your Go binary directory (`$(go env GOPATH)/bin` or `~/go/bin`) is on your `PATH`, or download a prebuilt archive
for Linux, macOS, or Windows from [GitHub Releases](https://github.com/lock14/doom-cli/releases). On Linux and macOS,
you can also clone the repository and build directly to `~/.local/bin/doom` with `go build -o ~/.local/bin/doom ./cmd/doom`.
On Windows, run `go build -o $HOME/bin/doom.exe ./cmd/doom` in PowerShell.

## First five minutes

`doom setup` runs four core steps scoped to classic Doom plus any optional id Tech 1 games already on disk:

1. **Deploy engine configurations**: Installs curated UZDoom and DSDA-Doom configurations with automatic monitor
   resolution and refresh-rate detection, preserving existing files unless you pass `--force`.
2. **Install portable source ports**: Downloads standalone UZDoom and DSDA-Doom binaries into your user binary folder.
3. **Install MIDI SoundFont**: Downloads the Roland SC-55 SoundFont (`GeneralUser-GS.sf2`) for FluidSynth playback.
4. **Import commercial game files**: Scans Steam, GOG, Xbox, Epic, and Linux game-launcher libraries for official IWADs
   and expansions, and builds the `idkfa 2024.wad` soundtrack from `extras.wad`.

Add optional setup flags when you want community megawads or non-Doom games right away:

```bash
# Include community megawads and Raven Software or Rogue Entertainment games
doom setup --wads eviternity-ii,ancient-aliens --games heretic,hexen

# Scan a backup drive or custom storefront directory instead of default paths
doom setup --from "/mnt/backups/doom"
```

Once setup completes, launch presets directly from your shell or browse them in the interactive terminal launcher:

```bash
# Launch by preset ID, title, filename, or acronym, and pass engine flags directly
doom "Ancient Aliens" -skill 4
doom btsx1 --dry-run
doom eviternity -e dsda-doom

# Open the interactive TUI browser, list installed presets, or fetch more megawads
doom wads
doom wads list --all
doom wads fetch sunlust,valiant
```

> [!IMPORTANT]
> No commercial game files ship in this repository. Acquire official IWADs legally from digital storefronts,
> then run `doom wads scan` to import them automatically:
>
> - *Doom* and *Doom II* (2024 rerelease): [Steam](https://store.steampowered.com/app/2280/DOOM_DOOM_II/) or
>   [GOG](https://www.gog.com/en/game/doom_doom_ii)
> - *Heretic* and *Hexen*: [Steam](https://store.steampowered.com/app/3286930/Heretic__Hexen/) or
>   [GOG](https://www.gog.com/en/game/heretic_hexen)
> - *The Original Strife: Veteran Edition*:
>   [Steam](https://store.steampowered.com/app/317040/The_Original_Strife_Veteran_Edition/) or
>   [GOG](https://www.gog.com/en/game/strife_veteran_edition)

## Documentation

| Guide | Purpose |
| :--- | :--- |
| [Launcher and TUI guide](docs/launcher-guide.md) | Automated setup, game-file scanning, WAD management, TUI workflows, shell completion, and AI agent skill |
| [Customization guide](docs/customization.md) | Themes, Nerd Fonts badges, `config.json`, custom engines and presets, overrides, and port configs |
| [CLI and catalog reference](docs/reference.md) | Lookup tables for CLI commands and flags, TUI keybindings, themes, settings, paths, and all 37 curated presets |
| [Contributing guide](CONTRIBUTING.md) | Repository architecture, build targets, Go code style, testing conventions, and pull request workflow |
| [Security policy](SECURITY.md) | Supported versions and private vulnerability reporting |

## Troubleshooting

### "Base IWAD not found" when launching

Place commercial IWADs (`DOOM.WAD`, `DOOM2.WAD`, `PLUTONIA.WAD`, or `TNT.WAD`) in your WAD directory. If you own the
games on Steam, GOG, Xbox, or Epic, import them automatically:

```bash
doom wads scan
doom wads scan --from /path/to/custom/library
```

You can also point `doom-cli` at an existing WAD folder with `doom config set wads-dir <path>`.

### "Engine binary not found in PATH"

Run `doom engines install` to install standalone UZDoom and DSDA-Doom binaries into `~/.local/bin/`, and verify that
directory appears in your `PATH`. On Linux, prefer standalone native binaries or AppImages over sandboxed Flatpaks so
`doom` can discover binaries and pass custom WAD paths freely. To use an existing port elsewhere on disk, register its
path with `doom engines add <name> --binary /path/to/binary`.

### MIDI music is silent or fails to initialize

Run `doom engines install` and confirm `GeneralUser-GS.sf2` exists in your SoundFonts directory
(`~/.local/share/soundfonts/` on Linux).

### Display resolution or refresh rate mismatch

After switching monitors, re-detect your native resolution and refresh rate:

```bash
doom engines cfg install
```

This command updates `screen_resolution` in `dsda-doom.cfg` and `vid_maxfps` in `autoexec.cfg` while saving timestamped
backups of your prior files.

## License

Apache 2.0. See [LICENSE](LICENSE).
