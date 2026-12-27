package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/lock14/doom-cli/internal/catalog"
	"github.com/lock14/doom-cli/internal/engine"
	"github.com/lock14/doom-cli/internal/portcfg"
	"github.com/lock14/doom-cli/internal/tui"
	"github.com/lock14/doom-cli/internal/wad"
)

func newEnginesCmd() *cobra.Command {
	enginesCmd := &cobra.Command{
		Use:          "engines",
		Short:        "Manage Doom source port binaries, engine overrides, configs, and SoundFonts",
		Args:         cobra.NoArgs,
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd())) {
				paths, cfg, cat, err := loadAppStateWithErr(cmdErr(cmd))
				if err != nil {
					return err
				}
				theme, nerdFonts, launcherOpts := buildLauncherOptions(
					cmd.Context(), paths, cfg, nil, tui.InitialModeEngines,
				)
				_, err = tui.RunInteractiveLauncherWithOptions(
					cat, paths.WadRoots(), theme, nerdFonts, launcherOpts,
				)
				return err
			}
			return runEnginesList(cmd, args)
		},
	}

	var listJSON bool
	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List all available source port engines and installation status",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runEnginesListWithOptions(cmd, listJSON)
		},
	}
	listCmd.Flags().BoolVar(&listJSON, "json", false, "Output engine list as JSON")

	var (
		installForce  bool
		installLatest bool
	)
	installCmd := &cobra.Command{
		Use:   "install [engine|all]",
		Short: "Download and install portable Doom engines, engine configs, and SoundFont",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			paths, _, cat, err := loadAppStateWithErr(cmdErr(cmd))
			if err != nil {
				return err
			}
			out := cmdOut(cmd)
			ctx := cmd.Context()

			target := "all"
			if len(args) > 0 {
				target = strings.TrimSpace(args[0])
			}

			ins := engine.NewInstaller(paths.BinDir, out)
			ins.Ctx = ctx
			ins.Force = installForce
			ins.Latest = installLatest
			if strings.EqualFold(target, "all") {
				if err := ins.InstallCatalog(cat); err != nil {
					return err
				}
				if err := portcfg.DeployConfigsWithOptions(paths, installForce, out); err != nil {
					return err
				}
				_, err := wad.InstallSoundFontContext(ctx, paths.SoundFontsDir, installForce, out)
				return err
			}

			eng, ok := cat.FindEngine(target)
			if !ok {
				var installable []string
				for id, e := range cat.Engines {
					if e.Install != nil {
						installable = append(installable, id)
					}
				}
				sort.Strings(installable)
				installable = append(installable, "all")
				return fmt.Errorf("unknown engine target: %s (choose %s)", target, strings.Join(installable, ", "))
			}
			return ins.InstallEngine(eng)
		},
	}
	installCmd.Flags().BoolVar(
		&installForce, "force", false, "Re-download and reinstall even if already installed",
	)
	installCmd.Flags().BoolVar(
		&installLatest,
		"latest",
		false,
		"Download latest GitHub Release instead of pinned release (fails closed if digest missing)",
	)

	var addFlags engineOptionFlags
	addCmd := &cobra.Command{
		Use:   "add <name>",
		Short: "Register a custom Doom source port in catalog.d",
		Args: exactArgsWithHint(
			1,
			"specify a name for the custom engine (such as 'doom engines add \"Woof!\" --binary woof --style boom')",
		),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := strings.TrimSpace(args[0])
			if name == "" {
				return fmt.Errorf("engine name cannot be empty")
			}

			paths, _, _, err := loadAppStateWithErr(cmdErr(cmd))
			if err != nil {
				return err
			}
			curated, err := catalog.LoadCurated()
			if err != nil {
				return err
			}

			var defaultArgs []string
			if strings.TrimSpace(addFlags.args) != "" {
				defaultArgs, err = engine.SplitCommandArgs(addFlags.args)
				if err != nil {
					return err
				}
			}
			var prefixArgs []string
			if strings.TrimSpace(addFlags.prefixArgs) != "" {
				prefixArgs, err = engine.SplitCommandArgs(addFlags.prefixArgs)
				if err != nil {
					return err
				}
			}

			id := addFlags.id
			if id == "" {
				id = catalog.Slug(name)
			}

			eng := catalog.EngineConfig{
				ID:          id,
				DisplayName: name,
				Description: addFlags.description,
				ArgsStyle:   strings.ToLower(strings.TrimSpace(addFlags.style)),
				Binary:      addFlags.binary,
				DefaultArgs: defaultArgs,
				PrefixArgs:  prefixArgs,
				Badge:       addFlags.badge,
			}

			outPath, err := catalog.AddEngine(paths.CatalogDir, curated, eng)
			if err != nil {
				return err
			}

			fmt.Fprintf(
				cmdOut(cmd),
				"✓ Registered engine %q (%s) in %s\n",
				eng.ID,
				eng.EffectiveArgsStyle(),
				outPath,
			)
			return nil
		},
	}
	bindEngineCommonFlags(addCmd, &addFlags)
	addCmd.Flags().StringVar(
		&addFlags.id, "id", "", "Explicit slug ID for the engine (defaults to slugified name)",
	)
	addCmd.Flags().StringVar(&addFlags.description, "description", "", "Description of the engine")

	var setFlags engineOptionFlags
	setCmd := &cobra.Command{
		Use:   "set <name>",
		Short: "Configure binary path, arguments, or metadata overrides for an engine",
		Args: exactArgsWithHint(
			1,
			"specify an engine to configure (such as 'doom engines set dsda-doom --args \"-complevel 21\"')",
		),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := strings.TrimSpace(args[0])
			paths, _, cat, err := loadAppStateWithErr(cmdErr(cmd))
			if err != nil {
				return err
			}
			out := cmdOut(cmd)

			var opts catalog.EngineOverrideOptions
			changed := false
			if cmd.Flags().Changed("binary") || setFlags.binary != "" {
				v := setFlags.binary
				opts.Binary = &v
				changed = true
			}
			if cmd.Flags().Changed("style") || setFlags.style != "" {
				v := setFlags.style
				opts.ArgsStyle = &v
				changed = true
			}
			if cmd.Flags().Changed("args") || setFlags.args != "" {
				v, splitErr := engine.SplitCommandArgs(setFlags.args)
				if splitErr != nil {
					return splitErr
				}
				opts.DefaultArgs = &v
				empty := []string{}
				opts.AppendArgs = &empty
				changed = true
			}
			if cmd.Flags().Changed("prefix-args") || setFlags.prefixArgs != "" {
				v, splitErr := engine.SplitCommandArgs(setFlags.prefixArgs)
				if splitErr != nil {
					return splitErr
				}
				opts.PrefixArgs = &v
				changed = true
			}
			if cmd.Flags().Changed("badge") || setFlags.badge != "" {
				v := setFlags.badge
				opts.Badge = &v
				changed = true
			}
			if cmd.Flags().Changed("display-name") || setFlags.displayName != "" {
				v := setFlags.displayName
				opts.DisplayName = &v
				changed = true
			}
			if !changed {
				return fmt.Errorf(
					"no override flags specified; pass --binary, --style, --args, --prefix-args, "+
						"--badge, or --display-name, or run 'doom engines reset %s'",
					name,
				)
			}

			outPath, err := catalog.ConfigEngine(paths.CatalogDir, cat, name, opts)
			if err != nil {
				return err
			}
			canonical := name
			if eng, ok := cat.FindEngine(name); ok {
				canonical = eng.ID
			}
			fmt.Fprintf(out, "✓ Updated engine overrides for %q in %s\n", canonical, outPath)
			return nil
		},
	}
	bindEngineCommonFlags(setCmd, &setFlags)
	setCmd.Flags().StringVar(
		&setFlags.displayName, "display-name", "", "Override display name for the engine",
	)

	resetCmd := &cobra.Command{
		Use:   "reset <name>",
		Short: "Clear custom engine overrides for a source port",
		Args:  exactArgsWithHint(1, "specify an engine to reset (such as 'doom engines reset dsda-doom')"),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := strings.TrimSpace(args[0])
			paths, _, cat, err := loadAppStateWithErr(cmdErr(cmd))
			if err != nil {
				return err
			}
			existed := false
			canonical := name
			if eng, ok := cat.FindEngine(name); ok {
				canonical = eng.ID
				overridePath := filepath.Join(paths.CatalogDir, fmt.Sprintf("override.engine.%s.json", eng.ID))
				if _, statErr := os.Stat(overridePath); statErr == nil {
					existed = true
				}
			}
			if err := catalog.ResetEngineOverride(paths.CatalogDir, cat, name); err != nil {
				return err
			}
			if existed {
				fmt.Fprintf(cmdOut(cmd), "✓ Reset custom engine overrides for %q\n", canonical)
			} else {
				fmt.Fprintf(cmdOut(cmd), "ℹ No custom engine overrides configured for %q\n", canonical)
			}
			return nil
		},
	}

	removeCmd := &cobra.Command{
		Use:   "remove <name>",
		Short: "Remove a custom engine from user catalog",
		Args:  exactArgsWithHint(1, "specify a custom engine to remove (such as 'doom engines remove woof')"),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := strings.TrimSpace(args[0])
			paths, _, cat, err := loadAppStateWithErr(cmdErr(cmd))
			if err != nil {
				return err
			}
			curated, err := catalog.LoadCurated()
			if err != nil {
				return err
			}

			removedPath, referencedBy, err := catalog.RemoveEngine(paths.CatalogDir, curated, cat, name)
			if err != nil {
				return err
			}
			if len(referencedBy) > 0 {
				fmt.Fprintf(
					cmdErr(cmd),
					"warning: removed engine %q is still referenced by presets: %s\n",
					name,
					strings.Join(referencedBy, ", "),
				)
			}
			fmt.Fprintf(cmdOut(cmd), "✓ Removed engine %q from %s\n", name, removedPath)
			return nil
		},
	}

	cfgCmd := newEnginesCfgCmd()

	enginesCmd.AddCommand(listCmd, installCmd, addCmd, setCmd, resetCmd, removeCmd, cfgCmd)
	return enginesCmd
}

type engineOptionFlags struct {
	id          string
	binary      string
	style       string
	args        string
	prefixArgs  string
	badge       string
	description string
	displayName string
}

func bindEngineCommonFlags(cmd *cobra.Command, f *engineOptionFlags) {
	cmd.Flags().StringVar(&f.binary, "binary", "", "Executable binary name or path")
	cmd.Flags().StringVar(
		&f.style, "style", "", "Argument format: boom (-file and -deh) or zdoom (-file)",
	)
	cmd.Flags().StringVar(&f.args, "args", "", "Default flags always passed to this engine")
	cmd.Flags().StringVar(
		&f.prefixArgs, "prefix-args", "",
		"Arguments passed after the engine binary and before -iwad (such as -config /path/to/port.cfg)",
	)
	cmd.Flags().StringVar(&f.badge, "badge", "", "Short badge label for the launcher")
}

func newEnginesCfgCmd() *cobra.Command {
	cfgCmd := &cobra.Command{
		Use:   "cfg",
		Short: "Inspect, deploy, save, or reset source port configuration files",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			_, err := portcfg.DiffConfigs(resolveAppPathsWithErr(cmdErr(cmd)), cmdOut(cmd))
			return err
		},
	}

	installCmd := &cobra.Command{
		Use:   "install",
		Short: "Deploy curated and personal overlay autoexec.cfg and dsda-doom.cfg to system directories",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return portcfg.DeployConfigsTo(resolveAppPathsWithErr(cmdErr(cmd)), cmdOut(cmd))
		},
	}

	var diffExitCode bool
	diffCmd := &cobra.Command{
		Use:   "diff",
		Short: "Compare rendered engine templates and personal overlays against live system configurations",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			hasDiff, err := portcfg.DiffConfigs(resolveAppPathsWithErr(cmdErr(cmd)), cmdOut(cmd))
			if err != nil {
				return err
			}
			if diffExitCode && hasDiff {
				return &exitError{code: 1}
			}
			return nil
		},
	}
	diffCmd.Flags().BoolVar(
		&diffExitCode,
		"exit-code",
		false,
		"Exit with status 1 when live configurations differ from rendered templates",
	)

	saveCmd := &cobra.Command{
		Use:   "save [engine|all]",
		Short: "Save personal keybinds and tweaks from live engine configs to your portcfg directory",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			target := "all"
			if len(args) > 0 {
				target = args[0]
			}
			return portcfg.SaveUserConfigs(resolveAppPathsWithErr(cmdErr(cmd)), target, cmdOut(cmd))
		},
	}

	resetCmd := &cobra.Command{
		Use:   "reset [engine|all]",
		Short: "Clear saved personal port configuration overrides from your portcfg directory",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			target := "all"
			if len(args) > 0 {
				target = args[0]
			}
			_, err := portcfg.ResetUserConfigs(resolveAppPathsWithErr(cmdErr(cmd)), target, cmdOut(cmd))
			return err
		},
	}

	cfgCmd.AddCommand(installCmd, diffCmd, saveCmd, resetCmd)
	return cfgCmd
}

type engineListItemJSON struct {
	ID           string `json:"id"`
	DisplayName  string `json:"display-name"`
	ArgsStyle    string `json:"args-style"`
	Binary       string `json:"binary"`
	ResolvedPath string `json:"resolved-path,omitempty"`
	Installed    bool   `json:"installed"`
	Custom       bool   `json:"custom"`
	Overridden   bool   `json:"overridden"`
}

func runEnginesList(cmd *cobra.Command, _ []string) error {
	return runEnginesListWithOptions(cmd, false)
}

func runEnginesListWithOptions(cmd *cobra.Command, asJSON bool) error {
	paths, _, cat, err := loadAppStateWithErr(cmdErr(cmd))
	if err != nil {
		return err
	}
	out := cmdOut(cmd)

	keys := make([]string, 0, len(cat.Engines))
	for k := range cat.Engines {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	if asJSON {
		items := make([]engineListItemJSON, 0, len(keys))
		for _, k := range keys {
			eng := cat.Engines[k]
			binTarget := eng.EffectiveBinary()
			resolvedPath, resolveErr := engine.ResolveBinary(binTarget, paths.BinDir)
			installed := resolveErr == nil
			if !installed {
				resolvedPath = ""
			}
			items = append(items, engineListItemJSON{
				ID:           eng.ID,
				DisplayName:  eng.EffectiveDisplayName(),
				ArgsStyle:    eng.EffectiveArgsStyle(),
				Binary:       binTarget,
				ResolvedPath: resolvedPath,
				Installed:    installed,
				Custom:       eng.Layer == catalog.LayerUser,
				Overridden:   eng.Overridden,
			})
		}
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		return enc.Encode(items)
	}

	fmt.Fprintln(out, "=== Available Doom Source Port Engines ===")

	for _, k := range keys {
		eng := cat.Engines[k]
		binTarget := eng.EffectiveBinary()
		status := "[✗ Missing]"
		if resolvedPath, resolveErr := engine.ResolveBinary(binTarget, paths.BinDir); resolveErr == nil {
			status = fmt.Sprintf("[✓ Installed: %s]", resolvedPath)
		}
		style := eng.EffectiveArgsStyle()
		displayName := eng.EffectiveDisplayName()
		statusFlag := ""
		if eng.Layer == catalog.LayerUser {
			statusFlag = " (custom)"
		} else if eng.Overridden {
			statusFlag = " (overridden)"
		}
		fmt.Fprintf(
			out,
			"  • %-12s [%-5s] %-20s %s%s\n",
			eng.ID, style, displayName, status, statusFlag,
		)
	}
	return nil
}
