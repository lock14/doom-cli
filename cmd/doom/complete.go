package main

import (
	"sort"
	"strings"

	"github.com/spf13/cobra"

	"github.com/lock14/doom-cli/internal/catalog"
	"github.com/lock14/doom-cli/internal/config"
	"github.com/lock14/doom-cli/internal/tui"
)

var validConfigKeys = []string{
	"theme",
	"nerd-fonts",
	"wads-dir",
	"wads-dirs",
	"bin-dir",
	"soundfonts-dir",
}

func registerCompletions(rootCmd *cobra.Command) {
	if rootCmd == nil {
		return
	}

	rootCmd.ValidArgsFunction = func(_ *cobra.Command, args []string, toComplete string) (
		[]string, cobra.ShellCompDirective,
	) {
		if len(args) > 0 {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		return completePresets(toComplete, false, false), cobra.ShellCompDirectiveNoFileComp
	}
	_ = rootCmd.RegisterFlagCompletionFunc("engine", func(
		_ *cobra.Command, _ []string, toComplete string,
	) ([]string, cobra.ShellCompDirective) {
		return completeEngines(toComplete, false, false), cobra.ShellCompDirectiveNoFileComp
	})

	for _, sub := range rootCmd.Commands() {
		switch sub.Name() {
		case "wads":
			registerWadsCompletions(sub)
		case "engines":
			registerEnginesCompletions(sub)
		case "config":
			registerConfigCompletions(sub)
		}
	}
}

func registerWadsCompletions(wadsCmd *cobra.Command) {
	for _, sub := range wadsCmd.Commands() {
		switch sub.Name() {
		case "show", "set", "reset":
			sub.ValidArgsFunction = singleArgPresets(false, false)
		case "fetch":
			sub.ValidArgsFunction = singleArgPresets(true, false)
		case "uninstall":
			sub.ValidArgsFunction = singleArgInstalledPresets()
		case "remove":
			sub.ValidArgsFunction = singleArgPresets(false, true)
		}
		if sub.Name() == "add" || sub.Name() == "set" {
			_ = sub.RegisterFlagCompletionFunc("engine", func(
				_ *cobra.Command, _ []string, toComplete string,
			) ([]string, cobra.ShellCompDirective) {
				return completeEngines(toComplete, false, false), cobra.ShellCompDirectiveNoFileComp
			})
		}
	}
}

func registerEnginesCompletions(enginesCmd *cobra.Command) {
	for _, sub := range enginesCmd.Commands() {
		switch sub.Name() {
		case "install":
			sub.ValidArgsFunction = singleArgEngines(true, false)
		case "set", "reset":
			sub.ValidArgsFunction = singleArgEngines(false, false)
		case "remove":
			sub.ValidArgsFunction = singleArgEngines(false, true)
		case "cfg":
			for _, cfgSub := range sub.Commands() {
				if cfgSub.Name() == "save" || cfgSub.Name() == "reset" {
					cfgSub.ValidArgsFunction = func(
						_ *cobra.Command, args []string, toComplete string,
					) ([]string, cobra.ShellCompDirective) {
						if len(args) > 0 {
							return nil, cobra.ShellCompDirectiveNoFileComp
						}
						return filterPrefix([]string{"dsda-doom", "uzdoom", "all"}, toComplete),
							cobra.ShellCompDirectiveNoFileComp
					}
				}
			}
		}
	}
}

func registerConfigCompletions(configCmd *cobra.Command) {
	for _, sub := range configCmd.Commands() {
		switch sub.Name() {
		case "get":
			sub.ValidArgsFunction = func(
				_ *cobra.Command, args []string, toComplete string,
			) ([]string, cobra.ShellCompDirective) {
				if len(args) > 0 {
					return nil, cobra.ShellCompDirectiveNoFileComp
				}
				return filterPrefix(validConfigKeys, toComplete), cobra.ShellCompDirectiveNoFileComp
			}
		case "set":
			sub.ValidArgsFunction = func(
				_ *cobra.Command, args []string, toComplete string,
			) ([]string, cobra.ShellCompDirective) {
				if len(args) == 0 {
					return filterPrefix(validConfigKeys, toComplete), cobra.ShellCompDirectiveNoFileComp
				}
				if len(args) == 1 {
					key := strings.ToLower(strings.TrimSpace(args[0]))
					switch key {
					case "theme":
						return completeThemes(toComplete), cobra.ShellCompDirectiveNoFileComp
					case "nerd-fonts":
						return filterPrefix([]string{"true", "false"}, toComplete),
							cobra.ShellCompDirectiveNoFileComp
					case "wads-dir", "wads-dirs", "bin-dir", "soundfonts-dir":
						return nil, cobra.ShellCompDirectiveFilterDirs
					}
				}
				return nil, cobra.ShellCompDirectiveNoFileComp
			}
		}
	}
}

func singleArgPresets(includeAll, customOnly bool) func(
	*cobra.Command, []string, string,
) ([]string, cobra.ShellCompDirective) {
	return func(_ *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		if len(args) > 0 {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		return completePresets(toComplete, includeAll, customOnly), cobra.ShellCompDirectiveNoFileComp
	}
}

func singleArgInstalledPresets() func(
	*cobra.Command, []string, string,
) ([]string, cobra.ShellCompDirective) {
	return func(_ *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		if len(args) > 0 {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		paths, _, cat, err := loadCompletionState()
		if err != nil {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		idx := catalog.NewDirIndex(paths.WadRoots()...).WithCatalog(cat)
		var out []string
		for _, p := range cat.Presets {
			if idx.IsPresetInstalled(p) {
				out = append(out, p.ID)
			}
		}
		sort.Strings(out)
		return filterPrefix(out, toComplete), cobra.ShellCompDirectiveNoFileComp
	}
}

func singleArgEngines(includeAll, customOnly bool) func(
	*cobra.Command, []string, string,
) ([]string, cobra.ShellCompDirective) {
	return func(_ *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		if len(args) > 0 {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		return completeEngines(toComplete, includeAll, customOnly), cobra.ShellCompDirectiveNoFileComp
	}
}

func completePresets(prefix string, includeAll, customOnly bool) []string {
	_, _, cat, err := loadCompletionState()
	if err != nil {
		return nil
	}
	var ids []string
	if includeAll {
		ids = append(ids, "all")
	}
	for _, p := range cat.Presets {
		if customOnly && !p.IsCustom() {
			continue
		}
		ids = append(ids, p.ID)
	}
	sort.Strings(ids)
	return filterPrefix(ids, prefix)
}

func completeEngines(prefix string, includeAll, customOnly bool) []string {
	_, _, cat, err := loadCompletionState()
	if err != nil {
		return nil
	}
	var ids []string
	if includeAll {
		ids = append(ids, "all")
	}
	for _, eng := range cat.Engines {
		if customOnly && eng.Layer != catalog.LayerUser {
			continue
		}
		ids = append(ids, eng.ID)
	}
	sort.Strings(ids)
	return filterPrefix(ids, prefix)
}

func completeThemes(prefix string) []string {
	paths := config.GetPaths()
	themes := append(tui.ListBuiltinThemes(), tui.ListCustomThemes(paths.ThemesDir)...)
	seen := make(map[string]bool, len(themes))
	var names []string
	for _, t := range themes {
		lower := strings.ToLower(t.Name)
		if !seen[lower] {
			seen[lower] = true
			names = append(names, t.Name)
		}
	}
	sort.Strings(names)
	return filterPrefix(names, prefix)
}

func loadCompletionState() (*config.Paths, *config.AppConfig, *catalog.Catalog, error) {
	paths := config.GetPaths()
	cfg, err := config.LoadConfig(paths)
	if err != nil {
		cfg = &config.AppConfig{}
	}
	config.ApplyConfigPaths(paths, cfg)
	cat, err := catalog.LoadLayered(paths.CatalogDir, false)
	if err != nil {
		return paths, cfg, nil, err
	}
	return paths, cfg, cat, nil
}

func filterPrefix(candidates []string, prefix string) []string {
	if prefix == "" {
		return candidates
	}
	lowerPrefix := strings.ToLower(prefix)
	var matched []string
	for _, c := range candidates {
		if strings.HasPrefix(strings.ToLower(c), lowerPrefix) {
			matched = append(matched, c)
		}
	}
	return matched
}
