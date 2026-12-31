package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/lock14/doom-cli/internal/catalog"
	"github.com/lock14/doom-cli/internal/engine"
	"github.com/lock14/doom-cli/internal/tui"
)

func newWadsCmd() *cobra.Command {
	return newWadsCmdWithDeps(defaultCLIDeps())
}

func newWadsCmdWithDeps(deps cliDeps) *cobra.Command {
	var wadsAll bool
	wadsCmd := &cobra.Command{
		Use:          "wads",
		Short:        "Browse, launch, fetch, and configure WAD presets",
		Args:         cobra.NoArgs,
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stdout.Fd())) {
				return runWadsListWithOptions(cmd, wadsAll, false)
			}
			return runWadsTUIWithOptions(cmd, args, wadsAll)
		},
	}
	wadsCmd.Flags().BoolVar(
		&wadsAll,
		"all",
		false,
		"Show all catalog presets including uninstalled WADs and optional non-Doom games",
	)

	var (
		listAll  bool
		listJSON bool
	)
	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List installed WAD presets (or pass --all for the full catalog)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runWadsListWithOptions(cmd, listAll, listJSON)
		},
	}
	listCmd.Flags().BoolVar(
		&listAll,
		"all",
		false,
		"List all catalog presets including uninstalled WADs and optional non-Doom games",
	)
	listCmd.Flags().BoolVar(&listJSON, "json", false, "Output preset list as JSON")

	var showJSON bool
	showCmd := &cobra.Command{
		Use:   "show <name>",
		Short: "Display detailed metadata, file resolution, and launch preview for a WAD preset",
		Args: exactArgsWithHint(
			1,
			"specify a WAD preset to inspect (such as 'doom wads show eviternity'); "+
				"run 'doom wads list --all' to see all presets",
		),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runWadsShow(cmd, args, showJSON)
		},
	}
	showCmd.Flags().BoolVar(&showJSON, "json", false, "Output preset details as JSON")

	wadsCmd.AddCommand(
		listCmd,
		showCmd,
		newWadsFetchCmd(deps),
		newWadsUninstallCmd(),
		newWadsScanCmd(deps),
		newWadsAddCmd(),
		newWadsSetCmd(),
		newWadsResetCmd(),
		newWadsRemoveCmd(),
		newWadsLintCmd(),
	)
	return wadsCmd
}

func runWadsTUIWithOptions(cmd *cobra.Command, _ []string, showAll bool) error {
	errOut := cmdErr(cmd)
	paths, cfg, cat, err := loadAppStateWithErr(errOut)
	if err != nil {
		return err
	}

	theme, nerdFonts, launcherOpts := buildLauncherOptions(
		cmd.Context(), paths, cfg, nil, tui.InitialModeWads,
	)
	launcherOpts.ShowAllPresets = showAll

	selected, err := tui.RunInteractiveLauncherWithOptions(
		cat,
		paths.WadRoots(),
		theme,
		nerdFonts,
		launcherOpts,
	)
	if err != nil {
		return err
	}
	if selected == nil {
		return nil
	}

	if refreshedPaths, _, refreshedCat, reloadErr := loadAppStateWithErr(errOut); reloadErr == nil {
		paths = refreshedPaths
		cat = refreshedCat
	}

	var engOverride string
	if selected.EngineOverridden {
		engOverride = selected.Engine
	}
	out := cmdOut(cmd)
	opts := engine.LaunchOptions{
		EngineOverride: engOverride,
		WadRoots:       paths.WadRoots(),
		BinDir:         paths.BinDir,
		Out:            out,
		Catalog:        cat,
	}

	plan, err := engine.PrepareLaunch(*selected, opts)
	if err != nil {
		return err
	}

	return engine.ExecuteContext(cmd.Context(), plan, out, errOut)
}

type presetListItemJSON struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Game       string `json:"game"`
	Engine     string `json:"engine"`
	Category   string `json:"category"`
	Genre      string `json:"genre,omitempty"`
	Difficulty string `json:"difficulty,omitempty"`
	Quality    string `json:"quality,omitempty"`
	Ready      bool   `json:"ready"`
	Custom     bool   `json:"custom"`
	Overridden bool   `json:"overridden"`
}

func runWadsListWithOptions(cmd *cobra.Command, showAll, asJSON bool) error {
	paths, _, cat, err := loadAppStateWithErr(cmdErr(cmd))
	if err != nil {
		return err
	}
	dirIdx := catalog.NewDirIndex(paths.WadRoots()...).WithCatalog(cat)
	out := cmdOut(cmd)

	var presets []catalog.Preset
	hiddenCount := 0
	if showAll {
		presets = cat.Presets
	} else {
		presets, hiddenCount = cat.LibraryPresets(dirIdx)
	}

	if asJSON {
		items := make([]presetListItemJSON, 0, len(presets))
		for _, p := range presets {
			catLabel := p.Category
			if catLabel == "" && p.IsCustom() {
				catLabel = "Custom"
			}
			items = append(items, presetListItemJSON{
				ID:         p.ID,
				Name:       p.Name,
				Game:       p.EffectiveGame(),
				Engine:     p.Engine,
				Category:   catLabel,
				Genre:      p.Genre,
				Difficulty: p.Difficulty,
				Quality:    p.Quality,
				Ready:      dirIdx.IsPresetInstalled(p),
				Custom:     p.IsCustom(),
				Overridden: p.Overridden,
			})
		}
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		return enc.Encode(items)
	}

	if showAll {
		fmt.Fprintln(out, "=== Available Doom Presets (All) ===")
	} else {
		fmt.Fprintln(out, "=== Installed Doom Presets ===")
		if len(presets) == 0 {
			fmt.Fprintf(out, "No installed presets found (%d presets available in catalog).\n", len(cat.Presets))
			fmt.Fprintln(
				out,
				"Run 'doom setup' to install core assets, or 'doom wads list --all' to browse all presets.",
			)
			return nil
		}
	}

	for i, p := range presets {
		tag := fmt.Sprintf("[%-8s]", cat.EngineBadge(p.Engine))
		catLabel := p.Category
		if catLabel == "" && p.IsCustom() {
			catLabel = "Custom"
		}
		catTag := fmt.Sprintf("[%-18s]", catLabel)
		installStatus := "[✗ Missing]"
		if dirIdx.IsPresetInstalled(p) {
			installStatus = "[✓ Ready]  "
		}
		statusFlag := ""
		if p.IsCustom() {
			statusFlag = " (custom)"
		} else if p.Overridden {
			statusFlag = " (overridden)"
		}
		var metaParts []string
		if p.Genre != "" {
			metaParts = append(metaParts, p.Genre)
		}
		if p.Difficulty != "" {
			metaParts = append(metaParts, p.Difficulty)
		}
		if p.Quality != "" {
			metaParts = append(metaParts, p.Quality)
		}
		metaSuffix := p.Description
		if len(metaParts) > 0 && metaSuffix != "" {
			metaSuffix = fmt.Sprintf("%s (%s)", metaSuffix, strings.Join(metaParts, " | "))
		} else if len(metaParts) > 0 {
			metaSuffix = strings.Join(metaParts, " | ")
		}
		fmt.Fprintf(
			out, "%2d. %-30s (%s) %s %s %s%s - %s\n",
			i+1, p.Name, p.ID, tag, catTag, installStatus, statusFlag, metaSuffix,
		)
	}

	if !showAll && hiddenCount > 0 {
		noun := "presets"
		if hiddenCount == 1 {
			noun = "preset"
		}
		fmt.Fprintf(
			out,
			"\n%d uninstalled %s hidden. Run 'doom wads list --all' to show all.\n",
			hiddenCount,
			noun,
		)
	}
	return nil
}

type presetShowFileJSON struct {
	Name     string `json:"name"`
	Path     string `json:"path,omitempty"`
	Found    bool   `json:"found"`
	Optional bool   `json:"optional,omitempty"`
	Disabled bool   `json:"disabled,omitempty"`
}

type presetShowJSON struct {
	ID            string               `json:"id"`
	Name          string               `json:"name"`
	Game          string               `json:"game"`
	Author        string               `json:"author,omitempty"`
	ReleaseDate   string               `json:"release-date,omitempty"`
	Category      string               `json:"category,omitempty"`
	Genre         string               `json:"genre,omitempty"`
	Difficulty    string               `json:"difficulty,omitempty"`
	Quality       string               `json:"quality,omitempty"`
	Compatibility string               `json:"compatibility,omitempty"`
	Description   string               `json:"description,omitempty"`
	Engine        string               `json:"engine"`
	IWAD          string               `json:"iwad"`
	IWADPath      string               `json:"iwad-path,omitempty"`
	IWADFound     bool                 `json:"iwad-found"`
	Files         []presetShowFileJSON `json:"files,omitempty"`
	Complevel     *int                 `json:"complevel,omitempty"`
	EngineArgs    map[string][]string  `json:"engine-args,omitempty"`
	Args          []string             `json:"args,omitempty"`
	LaunchCmd     string               `json:"launch-cmd"`
	Ready         bool                 `json:"ready"`
	Custom        bool                 `json:"custom"`
	Overridden    bool                 `json:"overridden"`
}

func runWadsShow(cmd *cobra.Command, args []string, asJSON bool) error {
	name := args[0]
	paths, _, cat, err := loadAppStateWithErr(cmdErr(cmd))
	if err != nil {
		return err
	}
	p := findPreset(cat, name)
	if p == nil {
		return fmt.Errorf("preset %q not found", name)
	}
	out := cmdOut(cmd)
	idx := catalog.NewDirIndex(paths.WadRoots()...).WithCatalog(cat)
	iwadPath, iwadFound := idx.ResolveFile(p.IWAD)
	launchCmd := engine.FormatLaunchPreview(*p, cat, idx, nil)

	if asJSON {
		filesJSON := make([]presetShowFileJSON, 0, len(p.Files))
		for _, f := range p.Files {
			fpath, fFound := idx.ResolveFileSpec(f)
			filesJSON = append(filesJSON, presetShowFileJSON{
				Name:     f.Name,
				Path:     fpath,
				Found:    fFound,
				Optional: f.Optional,
				Disabled: f.Disabled,
			})
		}
		payload := presetShowJSON{
			ID:            p.ID,
			Name:          p.Name,
			Game:          p.EffectiveGame(),
			Author:        p.Author,
			ReleaseDate:   p.ReleaseDate,
			Category:      p.Category,
			Genre:         p.Genre,
			Difficulty:    p.Difficulty,
			Quality:       p.Quality,
			Compatibility: p.Compatibility,
			Description:   p.Description,
			Engine:        p.Engine,
			IWAD:          p.IWAD,
			IWADPath:      iwadPath,
			IWADFound:     iwadFound,
			Files:         filesJSON,
			Complevel:     p.Complevel,
			EngineArgs:    p.EngineArgs,
			Args:          p.Args,
			LaunchCmd:     launchCmd,
			Ready:         idx.IsPresetInstalled(*p),
			Custom:        p.IsCustom(),
			Overridden:    p.Overridden,
		}
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		return enc.Encode(payload)
	}

	fmt.Fprintf(out, "=== Preset: %s ===\n", p.Name)
	fmt.Fprintf(out, "  ID:            %s\n", p.ID)
	if p.IsCustom() {
		fmt.Fprintf(out, "  Type:          Custom WAD\n")
	}
	gameLabel := catalog.GameDisplayName(p.EffectiveGame())
	if !p.IsCoreGame() {
		gameLabel += " (optional)"
	}
	fmt.Fprintf(out, "  Game:          %s\n", gameLabel)
	if p.Author != "" {
		fmt.Fprintf(out, "  Author:        %s\n", p.Author)
	}
	if p.ReleaseDate != "" {
		fmt.Fprintf(out, "  Released:      %s\n", p.ReleaseDate)
	}
	if p.Category != "" {
		fmt.Fprintf(out, "  Category:      %s\n", p.Category)
	}
	if p.Genre != "" {
		fmt.Fprintf(out, "  Genre:         %s\n", p.Genre)
	}
	if p.Difficulty != "" {
		fmt.Fprintf(out, "  Difficulty:    %s\n", p.Difficulty)
	}
	if p.Quality != "" {
		fmt.Fprintf(out, "  Quality:       %s\n", p.Quality)
	}
	if p.Compatibility != "" {
		fmt.Fprintf(out, "  Compatibility: %s\n", p.Compatibility)
	}
	if p.Description != "" {
		fmt.Fprintf(out, "  Description:   %s\n", p.Description)
	}

	engStr := p.Engine
	if engCfg, ok := cat.FindEngine(p.Engine); ok {
		engStr = engCfg.FormatLabel()
	}
	engineOverridden := ""
	if p.EngineOverridden {
		engineOverridden = " [Overridden in user config]"
	}
	fmt.Fprintf(out, "  Engine:        %s%s\n", engStr, engineOverridden)

	iwadStatus := "[✗ Missing]"
	if iwadFound {
		iwadStatus = fmt.Sprintf("[✓ Found: %s]", iwadPath)
	}
	fmt.Fprintf(out, "  Base IWAD:     %s %s\n", p.IWAD, iwadStatus)

	if len(p.Files) > 0 {
		fmt.Fprintln(out, "  Files:")
		for _, f := range p.Files {
			fpath, fFound := idx.ResolveFileSpec(f)
			fStatus := "[✗ Missing]"
			switch {
			case f.Disabled:
				fStatus = "[Disabled]"
			case fFound:
				fStatus = fmt.Sprintf("[✓ Found: %s]", fpath)
			case f.Optional:
				fStatus = "[Optional]"
			}
			fmt.Fprintf(out, "    - %-20s %s\n", f.Name, fStatus)
		}
	}

	if p.Complevel != nil {
		fmt.Fprintf(out, "  Complevel:     %s\n", catalog.ComplevelLabel(*p.Complevel))
	}
	if len(p.EngineArgs) > 0 {
		engKeys := make([]string, 0, len(p.EngineArgs))
		for k := range p.EngineArgs {
			engKeys = append(engKeys, k)
		}
		sort.Strings(engKeys)
		fmt.Fprintln(out, "  Engine Args:")
		for _, k := range engKeys {
			if len(p.EngineArgs[k]) > 0 {
				fmt.Fprintf(out, "    - %-12s %s\n", k+":", strings.Join(p.EngineArgs[k], " "))
			}
		}
	}
	if len(p.Args) > 0 {
		fmt.Fprintf(out, "  Launch Args:   %s\n", strings.Join(p.Args, " "))
	}

	fmt.Fprintf(out, "  Launch Cmd:    %s\n", launchCmd)

	if len(p.Sources) > 0 {
		fmt.Fprintln(out, "  Sources:")
		for _, s := range p.Sources {
			if s.SHA256 != "" {
				fmt.Fprintf(out, "    - %s (sha256: %s)\n", s.URL, s.SHA256)
			} else {
				fmt.Fprintf(out, "    - %s\n", s.URL)
			}
		}
	}

	if len(p.Links) > 0 {
		fmt.Fprintln(out, "  Links:")
		for _, l := range p.Links {
			if l.Rel != "" {
				fmt.Fprintf(out, "    - [%s] %s\n", l.Rel, l.URL)
			} else {
				fmt.Fprintf(out, "    - %s\n", l.URL)
			}
		}
	}

	return nil
}

func findPreset(cat *catalog.Catalog, query string) *catalog.Preset {
	return cat.Find(query)
}
