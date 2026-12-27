package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/lock14/doom-cli/internal/catalog"
	"github.com/lock14/doom-cli/internal/engine"
)

type wadOptionFlags struct {
	id           string
	engine       string
	iwad         string
	complevel    string
	args         string
	description  string
	files        []string
	engineArgs   []string
	includeFiles []string
	excludeFiles []string
}

func bindWadCommonFlags(cmd *cobra.Command, f *wadOptionFlags, defaultEngine, defaultIWAD string) {
	cmd.Flags().StringVarP(&f.engine, "engine", "e", defaultEngine, "Engine for this preset")
	cmd.Flags().StringVar(&f.iwad, "iwad", defaultIWAD, "Base IWAD required by this preset")
	cmd.Flags().StringSliceVar(
		&f.files, "files", nil, "Comma-separated list of PWAD and DeHackEd files",
	)
	cmd.Flags().StringVar(
		&f.complevel, "complevel", "", "Boom or MBF compatibility level (such as 2, 3, 4, 9, 11, or 21)",
	)
	cmd.Flags().StringArrayVar(
		&f.engineArgs,
		"engine-args",
		nil,
		"Per-engine launch arguments as <engine>=<flags> (repeatable)",
	)
	cmd.Flags().StringVar(&f.args, "args", "", "Universal launch arguments shared across engines")
}

func newWadsAddCmd() *cobra.Command {
	var addFlags wadOptionFlags
	addCmd := &cobra.Command{
		Use:   "add <name>",
		Short: "Add a custom WAD or preset to your personal catalog",
		Args: exactArgsWithHint(
			1,
			"specify a name for the custom WAD preset (such as 'doom wads add \"My Map\" --files mymap.wad')",
		),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := strings.TrimSpace(args[0])
			if name == "" {
				return fmt.Errorf("preset name cannot be empty")
			}

			paths, _, cat, err := loadAppStateWithErr(cmdErr(cmd))
			if err != nil {
				return err
			}
			curated, err := catalog.LoadCurated()
			if err != nil {
				return err
			}

			var extraArgs []string
			if strings.TrimSpace(addFlags.args) != "" {
				extraArgs, err = engine.SplitCommandArgs(addFlags.args)
				if err != nil {
					return err
				}
			}
			var complevel *int
			if strings.TrimSpace(addFlags.complevel) != "" {
				v, clErr := strconv.Atoi(strings.TrimSpace(addFlags.complevel))
				if clErr != nil {
					return fmt.Errorf("invalid --complevel %q: %w", addFlags.complevel, clErr)
				}
				if clErr := catalog.ValidateComplevel(v); clErr != nil {
					return clErr
				}
				complevel = &v
			}
			var engineArgs map[string][]string
			if len(addFlags.engineArgs) > 0 {
				engineArgs, err = parseEngineArgsFlags(addFlags.engineArgs)
				if err != nil {
					return err
				}
			}

			p := catalog.Preset{
				ID:          addFlags.id,
				Name:        name,
				Engine:      addFlags.engine,
				IWAD:        addFlags.iwad,
				Files:       parseFileSpecs(addFlags.files),
				Complevel:   complevel,
				EngineArgs:  engineArgs,
				Args:        extraArgs,
				Description: addFlags.description,
			}

			outPath, err := catalog.AddPreset(paths.CatalogDir, curated, cat, p)
			if err != nil {
				return err
			}

			fmt.Fprintf(cmdOut(cmd), "✓ Successfully added custom preset %q to %s\n", p.Name, outPath)
			return nil
		},
	}
	bindWadCommonFlags(addCmd, &addFlags, "dsda-doom", "DOOM2.WAD")
	addCmd.Flags().StringVar(
		&addFlags.id, "id", "", "Explicit slug ID for this preset (defaults to slugified name)",
	)
	addCmd.Flags().StringVar(&addFlags.description, "description", "", "Short description of the mapset")
	return addCmd
}

func newWadsSetCmd() *cobra.Command {
	var setFlags wadOptionFlags
	setCmd := &cobra.Command{
		Use:   "set <name>",
		Short: "Configure per-preset overrides (engine, iwad, extra args, extra files, excluded files)",
		Args: exactArgsWithHint(
			1,
			"specify a WAD preset to configure (such as 'doom wads set sunlust -e uzdoom --args \"-skill 4\"')",
		),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := strings.TrimSpace(args[0])
			paths, _, cat, err := loadAppStateWithErr(cmdErr(cmd))
			if err != nil {
				return err
			}

			var req catalog.OverridePatchRequest
			changed := false
			if cmd.Flags().Changed("engine") || setFlags.engine != "" {
				v := setFlags.engine
				req.Engine = &v
				changed = true
			}
			if cmd.Flags().Changed("iwad") || setFlags.iwad != "" {
				v := setFlags.iwad
				req.IWAD = &v
				changed = true
			}
			if cmd.Flags().Changed("complevel") || setFlags.complevel != "" {
				rawCL := strings.ToLower(strings.TrimSpace(setFlags.complevel))
				switch rawCL {
				case "", "default":
					req.ClearComplevel = true
				case "none", "-1":
					unset := catalog.ComplevelUnset
					req.Complevel = &unset
				default:
					v, clErr := strconv.Atoi(rawCL)
					if clErr != nil {
						return fmt.Errorf(
							"invalid --complevel %q (expected 0..17, 21, default, or none)",
							setFlags.complevel,
						)
					}
					if clErr := catalog.ValidateComplevel(v); clErr != nil {
						return clErr
					}
					req.Complevel = &v
				}
				changed = true
			}
			if cmd.Flags().Changed("engine-args") || len(setFlags.engineArgs) > 0 {
				parsedEngArgs, parseErr := parseEngineArgsFlags(setFlags.engineArgs)
				if parseErr != nil {
					return parseErr
				}
				req.SetEngineArgs = &parsedEngArgs
				changed = true
			}
			if cmd.Flags().Changed("args") || setFlags.args != "" {
				v, splitErr := engine.SplitCommandArgs(setFlags.args)
				if splitErr != nil {
					return splitErr
				}
				req.AppendArgs = &v
				changed = true
			}
			if cmd.Flags().Changed("files") || len(setFlags.files) > 0 {
				specs := parseFileSpecs(setFlags.files)
				req.AppendFiles = &specs
				changed = true
			}
			if cmd.Flags().Changed("include-file") || len(setFlags.includeFiles) > 0 {
				var included []string
				for _, f := range setFlags.includeFiles {
					if trimmed := strings.TrimSpace(f); trimmed != "" {
						included = append(included, trimmed)
					}
				}
				req.IncludeFiles = &included
				changed = true
			}
			if cmd.Flags().Changed("exclude-file") || len(setFlags.excludeFiles) > 0 {
				var excluded []string
				for _, f := range setFlags.excludeFiles {
					if trimmed := strings.TrimSpace(f); trimmed != "" {
						excluded = append(excluded, trimmed)
					}
				}
				req.ExcludeFiles = &excluded
				changed = true
			}
			if !changed {
				return fmt.Errorf(
					"no option flags provided (use --engine, --complevel, --engine-args, --args, "+
						"--iwad, --files, --include-file, or --exclude-file, or run 'doom wads reset %s')",
					name,
				)
			}

			outPath, target, err := catalog.ConfigPreset(paths.CatalogDir, cat, name, req)
			if err != nil {
				return err
			}

			fmt.Fprintf(cmdOut(cmd), "✓ Configured launch options for %q in %s\n", target.Name, outPath)
			return nil
		},
	}
	bindWadCommonFlags(setCmd, &setFlags, "", "")
	setCmd.Flags().StringSliceVar(
		&setFlags.includeFiles,
		"include-file",
		nil,
		"Disabled or excluded optional PWAD files to enable for this preset",
	)
	setCmd.Flags().StringSliceVar(
		&setFlags.excludeFiles, "exclude-file", nil, "Optional or default PWAD files to exclude from this preset",
	)
	return setCmd
}

func newWadsResetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "reset <name>",
		Short: "Clear custom launch overrides for a WAD preset",
		Args:  exactArgsWithHint(1, "specify a WAD preset to reset (such as 'doom wads reset sunlust')"),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := strings.TrimSpace(args[0])
			paths, _, cat, err := loadAppStateWithErr(cmdErr(cmd))
			if err != nil {
				return err
			}
			out := cmdOut(cmd)
			target, removed, err := catalog.ResetPresetOverride(paths.CatalogDir, cat, name)
			if err != nil {
				return err
			}
			if removed {
				fmt.Fprintf(out, "✓ Reset custom launch options for %q\n", target.Name)
				return nil
			}
			fmt.Fprintf(out, "ℹ No custom launch options configured for %q\n", target.Name)
			return nil
		},
	}
}

func newWadsRemoveCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "remove <name>",
		Short: "Remove a custom WAD preset from your personal catalog",
		Args: exactArgsWithHint(
			1,
			"specify a custom WAD preset to remove (such as 'doom wads remove my-map'), "+
				"or use 'doom wads uninstall <name>' to delete downloaded WAD files",
		),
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

			removed, err := catalog.RemovePreset(paths.CatalogDir, curated, cat, name)
			if err != nil {
				return err
			}
			fmt.Fprintf(cmdOut(cmd), "✓ Removed custom preset %q (%s)\n", removed.Name, removed.ID)
			return nil
		},
	}
}

func newWadsLintCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "lint [catalog-dir]",
		Short: "Validate user catalog entities and schema invariants in catalog.d",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			errOut := cmdErr(cmd)
			paths := resolveAppPathsWithErr(errOut)
			targetDir := paths.CatalogDir
			if len(args) > 0 {
				targetDir = strings.TrimSpace(args[0])
				fi, err := os.Stat(targetDir)
				if err != nil {
					return fmt.Errorf("catalog directory %q: %w", targetDir, err)
				}
				if !fi.IsDir() {
					return fmt.Errorf("catalog path %q is not a directory", targetDir)
				}
			}
			diags, err := catalog.LintUserDir(nil, targetDir)
			if err != nil {
				return err
			}
			for _, d := range diags {
				fmt.Fprintf(errOut, "[%s] %s\n", strings.ToUpper(d.Severity), d.String())
			}
			if catalog.HasErrors(diags) {
				return fmt.Errorf("catalog lint failed with errors")
			}
			fmt.Fprintln(cmdOut(cmd), "✓ Catalog lint passed")
			return nil
		},
	}
}
