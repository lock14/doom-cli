package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/lock14/doom-cli/internal/config"
	"github.com/lock14/doom-cli/internal/tui"
)

func newConfigCmd() *cobra.Command {
	configCmd := &cobra.Command{
		Use:          "config",
		Short:        "Manage doom-cli user settings and TUI color themes",
		Args:         cobra.NoArgs,
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd())) {
				paths, cfg, cat, err := loadAppStateWithErr(cmdErr(cmd))
				if err != nil {
					return err
				}
				theme, nerdFonts, launcherOpts := buildLauncherOptions(
					cmd.Context(), paths, cfg, nil, tui.InitialModeConfig,
				)
				_, err = tui.RunInteractiveLauncherWithOptions(
					cat, paths.WadRoots(), theme, nerdFonts, launcherOpts,
				)
				return err
			}
			return runConfigShow(cmd, args)
		},
	}

	var showJSON bool
	showCmd := &cobra.Command{
		Use:   "show",
		Short: "Display effective doom-cli configuration and setting sources",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runConfigShowWithOptions(cmd, showJSON)
		},
	}
	showCmd.Flags().BoolVar(&showJSON, "json", false, "Output configuration as JSON")

	getCmd := &cobra.Command{
		Use:   "get [key]",
		Short: "Print the effective value of one or all doom-cli settings",
		Args:  cobra.MaximumNArgs(1),
		RunE:  runConfigGet,
	}

	setCmd := &cobra.Command{
		Use:   "set <key> <value>",
		Short: "Set a persistent doom-cli setting (theme, nerd-fonts, wads-dir, wads-dirs, bin-dir, soundfonts-dir)",
		Args:  exactArgsWithHint(2, "specify a setting key and value (such as 'doom config set theme blood')"),
		RunE:  runConfigSet,
	}

	themesCmd := &cobra.Command{
		Use:   "themes",
		Short: "List all available built-in and custom TUI color themes",
		Args:  cobra.NoArgs,
		RunE:  runConfigThemes,
	}

	configCmd.AddCommand(showCmd, getCmd, setCmd, themesCmd)
	return configCmd
}

type configShowJSON struct {
	ConfigFile       string   `json:"config-file"`
	CatalogDir       string   `json:"catalog-dir"`
	ThemesDir        string   `json:"themes-dir"`
	PortCfgDir       string   `json:"portcfg-dir"`
	Theme            string   `json:"theme"`
	ThemeSource      string   `json:"theme-source"`
	NerdFonts        bool     `json:"nerd-fonts"`
	NerdFontsSource  string   `json:"nerd-fonts-source"`
	WadsDir          string   `json:"wads-dir"`
	WadsDirSource    string   `json:"wads-dir-source"`
	WadsDirs         []string `json:"wads-dirs"`
	WadsDirsSource   string   `json:"wads-dirs-source"`
	BinDir           string   `json:"bin-dir"`
	BinDirSource     string   `json:"bin-dir-source"`
	SoundFontsDir    string   `json:"soundfonts-dir"`
	SoundFontsSource string   `json:"soundfonts-dir-source"`
}

func runConfigShow(cmd *cobra.Command, _ []string) error {
	return runConfigShowWithOptions(cmd, false)
}

func runConfigShowWithOptions(cmd *cobra.Command, asJSON bool) error {
	paths, cfg, _, err := loadAppStateWithErr(cmdErr(cmd))
	if err != nil {
		return err
	}

	effectiveTheme, themeSource := resolveThemeWithSource(cfg)
	effectiveNerdFonts, nfSource := config.ResolveNerdFontsWithSource(cfg)
	wadsDirSrc := config.DirSource(cfg.WadsDir)
	wadsDirsSrc := config.WadsDirsSource(cfg)
	binDirSrc := config.DirSource(cfg.BinDir)
	sfDirSrc := config.DirSource(cfg.SoundFontsDir)

	out := cmdOut(cmd)
	if asJSON {
		wadsDirs := paths.WadsDirs
		if wadsDirs == nil {
			wadsDirs = []string{}
		}
		payload := configShowJSON{
			ConfigFile:       paths.ConfigFile,
			CatalogDir:       paths.CatalogDir,
			ThemesDir:        paths.ThemesDir,
			PortCfgDir:       paths.PortCfgDir,
			Theme:            effectiveTheme,
			ThemeSource:      themeSource,
			NerdFonts:        effectiveNerdFonts,
			NerdFontsSource:  nfSource,
			WadsDir:          paths.WadsDir,
			WadsDirSource:    wadsDirSrc,
			WadsDirs:         wadsDirs,
			WadsDirsSource:   wadsDirsSrc,
			BinDir:           paths.BinDir,
			BinDirSource:     binDirSrc,
			SoundFontsDir:    paths.SoundFontsDir,
			SoundFontsSource: sfDirSrc,
		}
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		return enc.Encode(payload)
	}

	nfState := "disabled (universal rectangular badges)"
	if effectiveNerdFonts {
		nfState = "enabled (Powerlevel10k rounded capsules)"
	}

	extraWadsDisplay := "(none)"
	if len(paths.WadsDirs) > 0 {
		extraWadsDisplay = strings.Join(paths.WadsDirs, ", ")
	}
	fmt.Fprintln(out, "=== Doom CLI Configuration ===")
	fmt.Fprintf(out, "Config File:    %s\n", paths.ConfigFile)
	fmt.Fprintf(out, "Catalog Dir:    %s\n", paths.CatalogDir)
	fmt.Fprintf(out, "Themes Dir:     %s\n", paths.ThemesDir)
	fmt.Fprintf(out, "Port Cfg Dir:   %s\n\n", paths.PortCfgDir)
	fmt.Fprintln(out, "Effective Settings:")
	fmt.Fprintf(out, "  Theme:          %s (%s)\n", effectiveTheme, themeSource)
	fmt.Fprintf(out, "  Nerd Fonts:     %s (%s)\n", nfState, nfSource)
	fmt.Fprintf(out, "  WADs Dir:       %s (%s)\n", paths.WadsDir, wadsDirSrc)
	fmt.Fprintf(out, "  WADs Dirs:      %s (%s)\n", extraWadsDisplay, wadsDirsSrc)
	fmt.Fprintf(out, "  Binaries Dir:   %s (%s)\n", paths.BinDir, binDirSrc)
	fmt.Fprintf(out, "  SoundFonts Dir: %s (%s)\n", paths.SoundFontsDir, sfDirSrc)
	return nil
}

func runConfigGet(cmd *cobra.Command, args []string) error {
	paths, cfg, _, err := loadAppStateWithErr(cmdErr(cmd))
	if err != nil {
		return err
	}

	effectiveTheme, _ := resolveThemeWithSource(cfg)
	effectiveNerdFonts, _ := config.ResolveNerdFontsWithSource(cfg)
	out := cmdOut(cmd)

	if len(args) == 0 {
		fmt.Fprintf(out, "theme=%s\n", effectiveTheme)
		fmt.Fprintf(out, "nerd-fonts=%t\n", effectiveNerdFonts)
		fmt.Fprintf(out, "wads-dir=%s\n", paths.WadsDir)
		fmt.Fprintf(out, "wads-dirs=%s\n", strings.Join(paths.WadsDirs, ","))
		fmt.Fprintf(out, "bin-dir=%s\n", paths.BinDir)
		fmt.Fprintf(out, "soundfonts-dir=%s\n", paths.SoundFontsDir)
		return nil
	}

	key, err := canonicalConfigKey(args[0])
	if err != nil {
		return err
	}

	switch key {
	case "theme":
		fmt.Fprintln(out, effectiveTheme)
	case "nerd-fonts":
		fmt.Fprintln(out, effectiveNerdFonts)
	case "wads-dir":
		fmt.Fprintln(out, paths.WadsDir)
	case "wads-dirs":
		fmt.Fprintln(out, strings.Join(paths.WadsDirs, ","))
	case "bin-dir":
		fmt.Fprintln(out, paths.BinDir)
	case "soundfonts-dir":
		fmt.Fprintln(out, paths.SoundFontsDir)
	}
	return nil
}

func runConfigSet(cmd *cobra.Command, args []string) error {
	key, err := canonicalConfigKey(args[0])
	if err != nil {
		return err
	}
	rawVal := args[1]

	paths := config.GetPaths()
	cfg, err := config.LoadConfig(paths)
	if err != nil {
		return err
	}

	out := cmdOut(cmd)
	switch key {
	case "nerd-fonts":
		b, err := parseBool(rawVal)
		if err != nil {
			return fmt.Errorf("invalid boolean value %q for nerd-fonts (expected on/off or true/false)", rawVal)
		}
		cfg.SetNerdFonts(b)
		if err := config.SaveConfig(paths, cfg); err != nil {
			return err
		}
		state := "disabled (universal rectangular badges)"
		if b {
			state = "enabled (Powerlevel10k rounded capsules)"
		}
		fmt.Fprintf(out, "✓ Set nerd-fonts = %t (%s) in %s\n", b, state, paths.ConfigFile)
		return nil

	case "theme":
		trimmed := strings.TrimSpace(rawVal)
		lower := strings.ToLower(trimmed)
		if lower == "" || lower == "default" {
			cfg.Theme = ""
			if err := config.SaveConfig(paths, cfg); err != nil {
				return err
			}
			fmt.Fprintf(out, "✓ Reset theme to default (%q) in %s\n", tui.ClassicTheme.Name, paths.ConfigFile)
			return nil
		}
		val := lower
		if _, ok := tui.GetBuiltinTheme(lower); !ok {
			var candidatePath string
			switch {
			case isRegularFile(filepath.Join(paths.ThemesDir, lower+".json")):
				val = lower
				candidatePath = filepath.Join(paths.ThemesDir, lower+".json")
			case isRegularFile(filepath.Join(paths.ThemesDir, trimmed+".json")):
				val = trimmed
				candidatePath = filepath.Join(paths.ThemesDir, trimmed+".json")
			case isRegularFile(trimmed):
				val = trimmed
				candidatePath = trimmed
			default:
				return fmt.Errorf("unknown theme %q. Run 'doom config themes' to see available themes", trimmed)
			}
			if err := tui.ValidateThemeFile(candidatePath); err != nil {
				return fmt.Errorf("invalid theme file %q: %w", trimmed, err)
			}
		}
		cfg.Theme = val
		if err := config.SaveConfig(paths, cfg); err != nil {
			return err
		}
		fmt.Fprintf(out, "✓ Set theme = %q in %s\n", val, paths.ConfigFile)
		return nil

	case "wads-dir":
		val := strings.TrimSpace(rawVal)
		cfg.WadsDir = val
		if err := config.SaveConfig(paths, cfg); err != nil {
			return err
		}
		fmt.Fprintf(out, "✓ Set wads-dir = %q in %s\n", val, paths.ConfigFile)
		return nil

	case "wads-dirs":
		dirs := config.ParsePathList(rawVal)
		cfg.WadsDirs = dirs
		if err := config.SaveConfig(paths, cfg); err != nil {
			return err
		}
		fmt.Fprintf(out, "✓ Set wads-dirs = %q in %s\n", strings.Join(dirs, ", "), paths.ConfigFile)
		return nil

	case "bin-dir":
		val := strings.TrimSpace(rawVal)
		cfg.BinDir = val
		if err := config.SaveConfig(paths, cfg); err != nil {
			return err
		}
		fmt.Fprintf(out, "✓ Set bin-dir = %q in %s\n", val, paths.ConfigFile)
		return nil

	case "soundfonts-dir":
		val := strings.TrimSpace(rawVal)
		cfg.SoundFontsDir = val
		if err := config.SaveConfig(paths, cfg); err != nil {
			return err
		}
		fmt.Fprintf(out, "✓ Set soundfonts-dir = %q in %s\n", val, paths.ConfigFile)
		return nil
	}

	return nil
}

func runConfigThemes(cmd *cobra.Command, _ []string) error {
	paths, cfg, _, err := loadAppStateWithErr(cmdErr(cmd))
	if err != nil {
		return err
	}
	out := cmdOut(cmd)

	activeTheme := tui.ResolveTheme(cfg.Theme, paths.ThemesDir)
	nerdFonts, _ := config.ResolveNerdFontsWithSource(cfg)

	fmt.Fprintln(out, "=== Available Doom Themes ===")
	fmt.Fprintln(out)

	themes := append(tui.ListBuiltinThemes(), tui.ListCustomThemes(paths.ThemesDir)...)
	for _, t := range themes {
		marker := "  "
		if strings.EqualFold(t.Name, activeTheme.Name) {
			marker = "* "
		}

		styles := tui.CompileStyles(t)
		sample := styles.RenderBrandPill(nerdFonts) + " " +
			styles.TagDSDA.Render("[DSDA]") + " " +
			styles.TagUZDoom.Render("[UZDoom]") + " " +
			styles.CursorBar.Render("▎ ") +
			styles.CursorText.Render("Select")

		fmt.Fprintf(out, "%s%-11s [%-9s] %-42s %s\n", marker, t.Name, t.Type, t.Description, sample)
	}

	fmt.Fprintln(out)
	fmt.Fprintf(out, "Active theme: %s\n", activeTheme.Name)
	fmt.Fprintf(out, "Run 'doom config set theme <name>' to save a default theme to %s\n", paths.ConfigFile)
	return nil
}

func canonicalConfigKey(raw string) (string, error) {
	k := strings.ToLower(strings.TrimSpace(raw))
	switch k {
	case "nerd-fonts":
		return "nerd-fonts", nil
	case "theme":
		return "theme", nil
	case "wads-dir":
		return "wads-dir", nil
	case "wads-dirs":
		return "wads-dirs", nil
	case "bin-dir":
		return "bin-dir", nil
	case "soundfonts-dir":
		return "soundfonts-dir", nil
	default:
		return "", fmt.Errorf(
			"unknown setting %q (valid keys: theme, nerd-fonts, wads-dir, wads-dirs, bin-dir, soundfonts-dir)",
			raw,
		)
	}
}

func parseBool(raw string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "true", "t", "1", "on", "yes", "y", "enable", "enabled":
		return true, nil
	case "false", "f", "0", "off", "no", "n", "disable", "disabled":
		return false, nil
	default:
		return false, fmt.Errorf("invalid boolean %q", raw)
	}
}

func resolveThemeWithSource(cfg *config.AppConfig) (string, string) {
	if cfg != nil && strings.TrimSpace(cfg.Theme) != "" {
		return strings.TrimSpace(cfg.Theme), "config"
	}
	return tui.ClassicTheme.Name, "default"
}

func isRegularFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
