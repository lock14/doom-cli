package main

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/lock14/doom-cli/internal/catalog"
	"github.com/lock14/doom-cli/internal/steam"
	"github.com/lock14/doom-cli/internal/wad"
)

func newWadsFetchCmd(deps cliDeps) *cobra.Command {
	var (
		fetchForce bool
		fetchFrom  []string
		fetchGames []string
	)
	fetchCmd := &cobra.Command{
		Use:   "fetch <name[,name...]|all>",
		Short: "Extract commercial IWADs from Steam and GOG and download community megawads",
		Args: exactArgsWithHint(
			1,
			"specify a WAD preset to fetch (such as 'doom wads fetch eviternity'), "+
				"or run 'doom wads fetch all' to download all curated megawads",
		),
		RunE: func(cmd *cobra.Command, args []string) error {
			errOut := cmdErr(cmd)
			paths, _, cat, err := loadAppStateWithErr(errOut)
			if err != nil {
				return err
			}
			out := cmdOut(cmd)
			ctx := cmd.Context()

			isAll, targets, err := parsePresetTargetList(cat, args[0], true, false)
			if err != nil {
				return err
			}
			fromChanged := cmd.Flags().Changed("from")

			if isAll {
				scanRoots, err := resolveScanRoots(deps, fetchFrom, fromChanged)
				if err != nil {
					return err
				}
				dirIdx := catalog.NewDirIndex(paths.WadRoots()...).WithCatalog(cat)
				scope, scopeErr := resolveGameScope(cat, dirIdx, fetchGames, cmd.Flags().Changed("games"))
				if scopeErr != nil {
					return scopeErr
				}
				scopedCat := cat.FilterByGames(scope.allowed)
				if len(scanRoots) > 0 {
					if _, err := steam.DiscoverAndExtractContext(
						ctx, scopedCat, scanRoots, paths.WadsDir, fetchForce, out, paths.WadsDirs...,
					); err != nil {
						return err
					}
				}
				dl := wad.NewDownloader(paths.WadRoots(), fetchForce, out)
				dl.Ctx = ctx
				return dl.DownloadAll(scopedCat)
			}

			if cmd.Flags().Changed("games") {
				return errors.New("flag --games only applies to 'doom wads fetch all'")
			}

			idx := catalog.NewDirIndex(paths.WadRoots()...).WithCatalog(cat)
			alreadyInstalled := make(map[string]bool, len(targets))
			anyNeedsSteam := fetchForce
			for _, t := range targets {
				alreadyInstalled[t.ID] = strings.TrimSpace(t.IWAD) != "" && idx.IsPresetInstalled(t)
				if idx.NeedsSteamDiscovery(t) {
					anyNeedsSteam = true
				}
			}

			if anyNeedsSteam || fromChanged {
				scanRoots, err := resolveScanRoots(deps, fetchFrom, fromChanged)
				if err != nil {
					return err
				}
				if _, discErr := steam.DiscoverAndExtractContext(
					ctx, cat.ForPresets(targets...), scanRoots, paths.WadsDir, fetchForce, out, paths.WadsDirs...,
				); discErr != nil {
					return discErr
				}
			}

			for _, p := range targets {
				if len(p.Sources) == 0 {
					idx = catalog.NewDirIndex(paths.WadRoots()...).WithCatalog(cat)
					if !idx.IsPresetInstalled(p) {
						if !p.IsCustom() {
							fmt.Fprintf(
								errOut,
								"%s is a commercial game and could not be found in local Steam or GOG libraries.\n",
								p.Name,
							)
						} else {
							fmt.Fprintf(
								errOut,
								"%s has no download sources configured and required WAD files are missing.\n",
								p.Name,
							)
						}
						return fmt.Errorf("missing required files for %s", p.Name)
					}
					if alreadyInstalled[p.ID] && !fetchForce {
						fmt.Fprintf(out, "✓ %s already installed\n", p.Name)
					}
					continue
				}

				dl := wad.NewDownloader(paths.WadRoots(), fetchForce, out)
				dl.Ctx = ctx
				if err := dl.DownloadPreset(p); err != nil {
					return err
				}
				idx = catalog.NewDirIndex(paths.WadRoots()...).WithCatalog(cat)
				if !idx.IsPresetInstalled(p) {
					return fmt.Errorf(
						"missing required files for %s (ensure base IWAD %s is installed)",
						p.Name,
						p.IWAD,
					)
				}
			}
			return nil
		},
	}
	fetchCmd.Flags().BoolVar(
		&fetchForce, "force", false, "Re-download and re-extract WADs even if already installed",
	)
	fetchCmd.Flags().StringSliceVar(
		&fetchFrom,
		"from",
		nil,
		"Custom game, Steam, or GOG directories to scan for commercial IWADs",
	)
	fetchCmd.Flags().StringSliceVar(
		&fetchGames,
		"games",
		nil,
		"Include optional non-Doom games when fetching all (heretic, hexen, strife, all, or doom)",
	)
	return fetchCmd
}

func newWadsUninstallCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "uninstall <name[,name...]>",
		Short: "Remove downloaded PWAD, PK3, DeHackEd, and README files for a WAD preset",
		Args: exactArgsWithHint(
			1,
			"specify one or more WAD presets to uninstall (such as 'doom wads uninstall sunder'); "+
				"run 'doom wads list' to see installed presets",
		),
		RunE: func(cmd *cobra.Command, args []string) error {
			paths, _, cat, err := loadAppStateWithErr(cmdErr(cmd))
			if err != nil {
				return err
			}
			out := cmdOut(cmd)
			// Destructive command: exact-match lookup only (never fuzzy fallback).
			_, targets, err := parsePresetTargetList(cat, args[0], false, true)
			if err != nil {
				return err
			}
			for _, p := range targets {
				if _, err := wad.UninstallPreset(p, cat, paths.WadsDir, paths.WadsDirs, out); err != nil {
					return err
				}
			}
			return nil
		},
	}
}

func newWadsScanCmd(deps cliDeps) *cobra.Command {
	var (
		scanForce bool
		scanFrom  []string
		scanGames []string
	)
	scanCmd := &cobra.Command{
		Use:   "scan",
		Short: "Scan local Steam and GOG libraries to extract commercial IWADs and expansions",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			paths, _, cat, err := loadAppStateWithErr(cmdErr(cmd))
			if err != nil {
				return err
			}
			out := cmdOut(cmd)
			dirIdx := catalog.NewDirIndex(paths.WadRoots()...).WithCatalog(cat)
			scope, err := resolveGameScope(cat, dirIdx, scanGames, cmd.Flags().Changed("games"))
			if err != nil {
				return err
			}
			scanRoots, err := resolveScanRoots(deps, scanFrom, cmd.Flags().Changed("from"))
			if err != nil {
				return err
			}
			scopedCat := cat.FilterByGames(scope.allowed)
			_, err = steam.DiscoverAndExtractContext(
				cmd.Context(), scopedCat, scanRoots, paths.WadsDir, scanForce, out, paths.WadsDirs...,
			)
			if err != nil {
				return err
			}
			if len(scope.skippedOptional) > 0 {
				fmt.Fprintf(
					out,
					"Optional non-Doom games skipped: %s (pass --games <list|all> to include).\n",
					strings.Join(scope.skippedOptional, ", "),
				)
			}
			return nil
		},
	}
	scanCmd.Flags().BoolVar(
		&scanForce, "force", false, "Overwrite existing WAD files in destination directory",
	)
	scanCmd.Flags().StringSliceVar(
		&scanFrom,
		"from",
		nil,
		"Custom game, Steam, or GOG directories to scan instead of default locations",
	)
	scanCmd.Flags().StringSliceVar(
		&scanGames,
		"games",
		nil,
		"Include optional non-Doom games (heretic, hexen, strife, all, or doom)",
	)
	return scanCmd
}
