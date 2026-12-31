# Customization and extensibility guide

Customize TUI color themes, persistent directories, custom source ports, custom WAD presets, launch overrides, and
personal port keybinds without editing tracked repository files. See the [CLI and catalog reference](reference.md) for
complete flag, setting, theme, and path tables.

## Themes and visual customization

The interactive launcher uses a 60-30-10 semantic color palette designed for contrast across dark and light terminals:
60% canvas neutral, 30% structural framing, and 10% focused accent. Ten built-in palettes ship with `doom-cli` (see
[Built-in themes](reference.md#built-in-themes)).

```bash
# Preview built-in and custom themes with live ANSI swatches
doom config themes

# Persistently select a theme
doom config set theme blood
```

Theme resolution follows two tiers:

1. `theme` in user configuration (`config.json`).
2. `classic` built-in ANSI-16 theme.

### Custom JSON themes

Create custom palettes in `<config-dir>/themes/<theme-name>.json` (for example,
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

### Nerd Fonts and capsule badges

By default, the launcher draws universal rectangular badges (` DOOM `) and plain text prompts (`Filter: `) that render
cleanly in any terminal font. If your terminal uses a Nerd Fonts patched font (such as JetBrains Mono NF, MesloLGS NF,
or FiraCode NF), enable Powerlevel10k-style rounded capsules (` DOOM `) via `nerd-fonts`:

```bash
doom config set nerd-fonts on
doom config set nerd-fonts off
```

## Persistent CLI settings and directories

`doom-cli` stores CLI settings in `config.json` inside your platform configuration directory: `~/.config/doom-cli/` on
Linux, `~/Library/Application Support/doom-cli/` on macOS, or `%LOCALAPPDATA%\doom-cli\` on Windows. Manage all six
keys with `doom config`, `doom config show`, `doom config get [key]`, and `doom config set <key> <value>`:

- **Appearance**: Set `theme` for the TUI palette and `nerd-fonts` for rounded capsule badges.
- **Directories**: Set `wads-dir` for the primary writable WAD folder, `wads-dirs` for comma-separated extra read-only
  WAD search roots, `bin-dir` for portable engine binaries, and `soundfonts-dir` for FluidSynth MIDI SoundFonts.

```bash
# Override default storage paths permanently in config.json
doom config set wads-dir "E:\DOOM\WADS"
doom config set wads-dirs "E:\DOOM\MEGAWADS,E:\DOOM\MODS"
doom config set bin-dir "E:\DOOM\bin"
doom config set soundfonts-dir "E:\DOOM\soundfonts"

# Inspect effective values and source precedence
doom config show
```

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

`DOOM_CONFIG_DIR` is the sole app environment variable and relocates `config.json`, `themes/`, `portcfg/`, and
`catalog.d/`. Standard OS variables control platform defaults: `XDG_CONFIG_HOME` and `XDG_DATA_HOME` on Linux,
`LOCALAPPDATA` on Windows, and `HOME` or `USERPROFILE` for home fallbacks. See
[Environment variables](reference.md#environment-variables) and [Directory layouts](reference.md#directory-layouts) for
exact paths.

## Custom engines and overrides

`doom-cli` layers immutable curated definitions from `catalog/*.json` with personal drop-in files in
`<config-dir>/catalog.d/*.json`.

### Add custom engines

Register any installed source port with `doom engines add`, such as Woof!, Crispy Doom, GZDoom, or PrBoom+. Configure
engine identity and binary lookup with `--id`, `--binary`, `--style`, and `--description`. Customize launch defaults
and TUI badges with `--args`, `--prefix-args`, and `--badge`:

```bash
# Add Woof! using Boom argument conventions (-file and -deh)
doom engines add "Woof!" --id woof --binary woof --style boom --description "Woof! MBF21 port"

# Add GZDoom pointing to an explicit executable path
doom engines add "GZDoom" --id gzdoom --binary /usr/bin/gzdoom --style zdoom --description "GZDoom OpenGL and Vulkan"

# Verify configured engines and binary availability
doom engines list
```

Remove custom engines cleanly with `doom engines remove <name>` (built-in curated engines stay protected).

### Configure engine overrides

Override any built-in or custom engine in `catalog.d/override.engine.<id>.json` with `doom engines set`. Update binary
and argument settings using `--binary`, `--style`, `--prefix-args`, or `--args`. Customize TUI presentation using
`--badge` or `--display-name`, and revert overrides anytime with `doom engines reset`:

```bash
# Override DSDA-Doom binary path and TUI badge
doom engines set dsda-doom --binary /opt/doom/dsda-doom --badge "DSDA+"

# Append default flags or early prefix flags (placed before -iwad)
doom engines set dsda-doom --args "-complevel 21"
doom engines set dsda-doom --prefix-args "-config /opt/doom/dsda-doom.cfg"

# Revert custom overrides to curated defaults
doom engines reset dsda-doom
```

See [Engine flags](reference.md#engine-flags) for the complete flag summary.

## Save personal keybinds and port configurations

Bind keys, adjust mouse sensitivity, or tweak HUD and audio settings inside DSDA-Doom's in-game Options menu (or append
`bind` commands to UZDoom's `autoexec.cfg`). Then capture your personal tweaks into `<config-dir>/portcfg/`:

```bash
# Capture personal binds and tweaks from live dsda-doom.cfg and autoexec.cfg
doom engines cfg save

# Re-deploy configs after switching monitors or upgrading engines (preserving saved binds)
doom engines cfg install

# Compare rendered configs against live files (--exit-code returns 1 on drift), or clear saved personal overrides
doom engines cfg diff --exit-code
doom engines cfg reset
```

`doom engines cfg diff --exit-code` exits with status `1` when live engine configurations drift from rendered
templates. `doom engines cfg save` strips machine-specific display resolutions, refresh rates, and SoundFont paths. The
saved `portcfg/dsda-doom.cfg` and `portcfg/autoexec.cfg` files stay portable across Linux, macOS, and Windows and commit
cleanly alongside `config.json`, `catalog.d/`, and `themes/`.

## Custom WADs, presets, and launch overrides

### Add custom WADs and presets

Register personal mapsets or mods in `catalog.d/preset.<id>.json` using `doom wads add`. Pass `--id`, `-e` or
`--engine`, `--iwad`, and `--files`. Attach optional `--complevel`, `--engine-args`, `--args`, and `--description` flags
to integrate them into `doom wads` search and `doom <wad>` launching:

```bash
# Register a custom mapset with required IWAD and PWAD files
doom wads add "KDiZD" -e uzdoom --iwad DOOM.WAD --files "kdizd_12.pk3" --description "Knee-Deep in ZDoom"

# Inspect resolved files and command preview (or --json for scripts), then launch
doom wads show "KDiZD"
doom wads show "KDiZD" --json
doom "KDiZD"
```

Remove custom presets with `doom wads remove <name>`.

### Configure per-WAD launch options

Override any curated or custom preset in `catalog.d/override.preset.<id>.json` with `doom wads set`. Change launch
basics with `-e`, `--engine`, `--complevel`, `--iwad`, or `--files`. Tune flags with `--engine-args` and `--args`,
toggle optional WADs with `--include-file` and `--exclude-file`, or clear overrides with `doom wads reset`:

```bash
# Launch Sunlust in Woof! on Ultra-Violence (inherits complevel 9 automatically)
doom wads set "Sunlust" -e woof --args "-skill 4"

# Add DSDA-Doom specific flags or override complevel
doom wads set "Sunlust" --engine-args dsda-doom="-solonet" --complevel 9

# Enable a default-off soundtrack WAD or disable a default-on one
doom wads set "TNT: Evilution" --include-file "idkfa 2024.wad"
doom wads set "Doom II" --exclude-file "idkfa 2024.wad"

# Revert custom launch overrides to curated defaults
doom wads reset "Sunlust"
```

See [WAD preset flags](reference.md#wad-preset-flags) for the complete flag summary.

## User entity catalog schemas (`catalog.d/*.json`)

`doom-cli` stores one JSON entity per file inside `<config-dir>/catalog.d/` using the same strict `kebab-case` schema
as curated repository files:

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

## Curated engine profiles

### UZDoom ("Software-Plus" profile)

[`configs/uzdoom/autoexec.cfg`](../configs/uzdoom/autoexec.cfg) reproduces the crisp Nightdive Remaster look while
leaving movement, weapon, and mouse bindings to your personal `uzdoom.ini`:

- **Vulkan renderer and software lighting**: Prefers Vulkan (`vid_preferbackend 1`) with software sector lighting
  (`gl_lightmode 0`) and banded light stepping (`gl_bandedsw 1`).
- **Tonemapping**: Applies 256-color palette tonemapping (`gl_tonemap 3`).
- **Nearest-neighbor filtering**: Preserves crisp pixels (`gl_texture_filter 0`) with 16x anisotropic filtering
  (`gl_texture_filter_aniso 16`).
- **Remaster HUD and crosshair**: Enables the minimalist widescreen alternate HUD and classic Nightdive green
  crosshair (`#00FF00`).
- **Audio and quick saves**: Configures 48 kHz audio sampling, FluidSynth MIDI, and `F5`, `F6`, and `F9` quick-save
  utility binds.

### DSDA-Doom (speedrunning and demo accuracy)

[`configs/dsda-doom/dsda-doom.cfg`](../configs/dsda-doom/dsda-doom.cfg) pairs demo-accurate software aesthetics with
modern frame pacing:

- **Compatibility and controls**: Defaults to `complevel 21` (MBF21) with standard WASD movement, `E` and `Space` use,
  and `1` through `9` weapon slots.
- **Video and lighting**: Runs OpenGL with classic Doom software lightmaps (`render_doom_lightmaps 1`), banded sector
  fading (`gl_fade_mode 1`), VSync pacing, and uncapped high-refresh support.
- **Widescreen status bar and exHUD**: Keeps textured widescreen status bar borders (`sts_solid_bg_color 0`) alongside
  in-game level splits, secret counters, and completion timers.
- **Built-in capture**: Includes ready-to-use `ffmpeg` demo video capture commands.
