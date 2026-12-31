// Package main is the entrypoint for the unified doom CLI.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"strings"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/lock14/doom-cli/internal/catalog"
	"github.com/lock14/doom-cli/internal/config"
	"github.com/lock14/doom-cli/internal/engine"
	"github.com/lock14/doom-cli/internal/steam"
	"github.com/lock14/doom-cli/internal/tui"
)

var (
	// Build-time metadata injected via -ldflags
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

type cliDeps struct {
	searchRoots func() []string
}

func defaultCLIDeps() cliDeps {
	return cliDeps{
		searchRoots: steam.GetSearchRoots,
	}
}

func (d cliDeps) getSearchRoots() []string {
	if d.searchRoots != nil {
		return d.searchRoots()
	}
	return steam.GetSearchRoots()
}

type exitError struct {
	code int
	err  error
}

func (e *exitError) Error() string {
	if e.err != nil {
		return e.err.Error()
	}
	return ""
}

func (e *exitError) Unwrap() error {
	return e.err
}

func exitCodeForError(ctx context.Context, err error) int {
	if err == nil {
		return 0
	}
	var coded *exitError
	if errors.As(err, &coded) {
		return coded.code
	}
	var execErr *exec.ExitError
	if errors.As(err, &execErr) {
		return execErr.ExitCode()
	}
	if ctx != nil && ctx.Err() != nil {
		return 130
	}
	msg := err.Error()
	if strings.HasPrefix(msg, "unknown flag") ||
		strings.HasPrefix(msg, "unknown shorthand flag") ||
		strings.HasPrefix(msg, "flag needs an argument") ||
		strings.HasPrefix(msg, "invalid argument") ||
		strings.HasPrefix(msg, "unknown command") ||
		strings.Contains(msg, "accepts ") {
		return 2
	}
	return 1
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	if err := executeRoot(ctx, os.Args[1:], defaultCLIDeps(), os.Stdout, os.Stderr); err != nil {
		code := exitCodeForError(ctx, err)
		stop()
		os.Exit(code)
	}
	stop()
}

func executeRoot(
	ctx context.Context,
	args []string,
	deps cliDeps,
	out, errOut io.Writer,
) error {
	rootCmd := newRootCmdWithDeps(deps)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	var err error
	if shouldBypassSubcommandDispatch(args) {
		err = runRootLaunch(ctx, args, rootCmd, out, errOut)
	} else {
		rootCmd.SetArgs(args)
		err = rootCmd.ExecuteContext(ctx)
	}
	if err != nil && err.Error() != "" {
		fmt.Fprintf(errOut, "Error: %v\n", err)
	}
	return err
}

// shouldBypassSubcommandDispatch reports whether args begin with a Doom engine
// flag (after skipping known root flags) so Cobra's stripFlags does not
// misroute arguments like "-record setup" or "-file wads" to subcommands.
func shouldBypassSubcommandDispatch(args []string) bool {
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			return true
		}
		if strings.EqualFold(arg, "-engine") {
			return true
		}
		if arg == "--dry-run" || strings.HasPrefix(arg, "--dry-run=") ||
			arg == "-e" || arg == "--engine" ||
			strings.HasPrefix(arg, "--engine=") || strings.HasPrefix(arg, "-e=") {
			return true
		}
		if arg == "-h" || arg == "--help" || arg == "-v" || arg == "--version" ||
			strings.HasPrefix(arg, "--help=") || strings.HasPrefix(arg, "--version=") {
			continue
		}
		if strings.HasPrefix(arg, "-e") && len(arg) > 2 && !isKnownDoomEFlag(arg) && !strings.Contains(arg, "=") {
			return true
		}
		return strings.HasPrefix(arg, "-") || strings.HasPrefix(arg, "+")
	}
	return false
}

func newRootCmd() *cobra.Command {
	return newRootCmdWithDeps(defaultCLIDeps())
}

func newRootCmdWithDeps(deps cliDeps) *cobra.Command {
	var (
		engineOverride string
		dryRun         bool
	)

	rootCmd := &cobra.Command{
		Use:     "doom [wad] [flags]",
		Short:   "Direct Doom launcher and WAD, engine, and configuration manager",
		Version: fmt.Sprintf("%s (commit: %s, built: %s)", version, commit, date),
		Long: `Launch classic Doom, commercial expansions, and community megawads directly in
UZDoom or DSDA-Doom, or manage WAD presets, source ports, and CLI settings.

Run 'doom' with no arguments to launch The Ultimate Doom directly, pass a WAD
preset name or ID ('doom doom-ii', 'doom sunlust -skill 4 -warp 1 1'), or run
'doom wads' to open the interactive terminal WAD browser.`,
		Args:               cobra.ArbitraryArgs,
		SilenceUsage:       true,
		SilenceErrors:      true,
		DisableFlagParsing: true,
		FParseErrWhitelist: cobra.FParseErrWhitelist{UnknownFlags: true},
		RunE: func(cmd *cobra.Command, args []string) error {
			return runRootLaunch(cmd.Context(), args, cmd, cmdOut(cmd), cmdErr(cmd))
		},
	}

	rootCmd.Flags().StringVarP(
		&engineOverride, "engine", "e", "", "Override source port engine (uzdoom, dsda-doom, or custom engine ID)",
	)
	rootCmd.Flags().BoolVar(&dryRun, "dry-run", false, "Print launch command without executing")
	rootCmd.InitDefaultHelpFlag()
	rootCmd.InitDefaultVersionFlag()

	rootCmd.AddCommand(
		newWadsCmdWithDeps(deps),
		newEnginesCmd(),
		newConfigCmd(),
		newSetupCmdWithDeps(deps),
		newSkillCmd(),
	)
	registerCompletions(rootCmd)

	return rootCmd
}

func runRootLaunch(
	ctx context.Context,
	args []string,
	cmd *cobra.Command,
	out, errOut io.Writer,
) error {
	rawArgs := append([]string{"doom"}, args...)
	parsed, parseErr := parseRootInvocationDetailed(rawArgs)
	if parseErr != nil {
		return parseErr
	}
	if parsed.help {
		return cmd.Help()
	}
	if parsed.version {
		fmt.Fprintf(out, "%s version %s\n", cmd.DisplayName(), cmd.Version)
		return nil
	}

	paths, _, cat, err := loadAppStateWithErr(errOut)
	if err != nil {
		return err
	}

	p := findPreset(cat, parsed.targetPreset)
	if p == nil {
		return fmt.Errorf(
			"WAD preset %q not found. Run 'doom wads list' to see available WADs",
			parsed.targetPreset,
		)
	}

	opts := engine.LaunchOptions{
		EngineOverride: parsed.engine,
		WadRoots:       paths.WadRoots(),
		BinDir:         paths.BinDir,
		DryRun:         parsed.dryRun,
		ExtraArgs:      parsed.extraArgs,
		Out:            out,
		Catalog:        cat,
	}

	plan, err := engine.PrepareLaunch(*p, opts)
	if err != nil {
		return err
	}

	return engine.ExecuteContext(ctx, plan, out, errOut)
}

func isKnownDoomEFlag(arg string) bool {
	switch strings.ToLower(strings.TrimSpace(arg)) {
	case "-episode", "-extratics", "-endoom", "-exec", "-errorlog",
		"-export_text_file", "-emulate", "-export", "-exe", "-edf",
		"-ef1", "-ef2", "-empty":
		return true
	default:
		return false
	}
}

type rootInvocation struct {
	targetPreset string
	extraArgs    []string
	engine       string
	hasEngine    bool
	dryRun       bool
	help         bool
	version      bool
}

func parseRootInvocation(rawArgs []string) (string, []string, string, bool, bool, error) {
	inv, err := parseRootInvocationDetailed(rawArgs)
	if err != nil {
		return "", nil, "", false, false, err
	}
	return inv.targetPreset, inv.extraArgs, inv.engine, inv.hasEngine, inv.dryRun, nil
}

func parseRootInvocationDetailed(rawArgs []string) (rootInvocation, error) {
	knownFlagsWithValue := map[string]bool{
		"--engine": true,
		"-e":       true,
	}
	knownBoolFlags := map[string]bool{
		"--dry-run": true,
		"-h":        true,
		"--help":    true,
		"-v":        true,
		"--version": true,
	}

	var inv rootInvocation
	var presetTokens []string
	seenEngineArg := false

	for i := 1; i < len(rawArgs); i++ {
		arg := rawArgs[i]

		if arg == "--" {
			if i+1 < len(rawArgs) {
				inv.extraArgs = append(inv.extraArgs, rawArgs[i+1:]...)
			}
			break
		}

		if knownBoolFlags[arg] {
			switch arg {
			case "--dry-run":
				inv.dryRun = true
			case "-h", "--help":
				if !seenEngineArg {
					inv.help = true
					continue
				}
				inv.extraArgs = append(inv.extraArgs, arg)
			case "-v":
				if !seenEngineArg && len(presetTokens) == 0 {
					inv.version = true
					continue
				}
				seenEngineArg = true
				inv.extraArgs = append(inv.extraArgs, arg)
			case "--version":
				if !seenEngineArg {
					inv.version = true
					continue
				}
				inv.extraArgs = append(inv.extraArgs, arg)
			}
			continue
		}
		if knownFlagsWithValue[arg] {
			if i+1 >= len(rawArgs) {
				return rootInvocation{}, fmt.Errorf("flag needs an argument: %s", arg)
			}
			//nolint:gosec // i+1 < len(rawArgs) is verified above.
			engineVal := strings.TrimSpace(rawArgs[i+1])
			if engineVal == "" {
				return rootInvocation{}, fmt.Errorf("engine name cannot be empty")
			}
			inv.engine = engineVal
			inv.hasEngine = true
			i++ // skip flag value
			continue
		}
		if flagName, val, hasEq := strings.Cut(arg, "="); hasEq {
			if knownFlagsWithValue[flagName] {
				engineVal := strings.TrimSpace(val)
				if engineVal == "" {
					return rootInvocation{}, fmt.Errorf("engine name cannot be empty")
				}
				inv.engine = engineVal
				inv.hasEngine = true
				continue
			}
			if knownBoolFlags[flagName] {
				b, err := strconv.ParseBool(val)
				if err != nil {
					return rootInvocation{}, fmt.Errorf(
						"invalid argument %q for %q flag: %w", val, flagName, err,
					)
				}
				switch flagName {
				case "--dry-run":
					inv.dryRun = b
				case "-h", "--help":
					if !seenEngineArg {
						inv.help = b
					}
				case "-v":
					if !seenEngineArg && len(presetTokens) == 0 {
						inv.version = b
					} else {
						seenEngineArg = true
						inv.extraArgs = append(inv.extraArgs, arg)
					}
				case "--version":
					if !seenEngineArg {
						inv.version = b
					}
				}
				continue
			}
			if strings.HasPrefix(flagName, "--") {
				return rootInvocation{}, fmt.Errorf("unknown flag: %s", flagName)
			}
		}
		if strings.HasPrefix(arg, "--") {
			return rootInvocation{}, fmt.Errorf("unknown flag: %s", arg)
		}
		if !seenEngineArg && strings.EqualFold(arg, "-engine") {
			return rootInvocation{}, fmt.Errorf("unknown flag: %s (did you mean --engine or -e?)", arg)
		}
		if !seenEngineArg && strings.HasPrefix(arg, "-e") && len(arg) > 2 &&
			!isKnownDoomEFlag(arg) && !strings.Contains(arg, "=") {
			engineVal := strings.TrimSpace(arg[2:])
			if engineVal == "" {
				return rootInvocation{}, fmt.Errorf("engine name cannot be empty")
			}
			inv.engine = engineVal
			inv.hasEngine = true
			continue
		}

		if !seenEngineArg {
			if !strings.HasPrefix(arg, "-") && !strings.HasPrefix(arg, "+") {
				presetTokens = append(presetTokens, arg)
				continue
			}
			seenEngineArg = true
			inv.extraArgs = append(inv.extraArgs, arg)
			continue
		}

		seenEngineArg = true
		inv.extraArgs = append(inv.extraArgs, arg)
	}

	inv.targetPreset = strings.Join(presetTokens, " ")
	if inv.targetPreset == "" {
		inv.targetPreset = "doom"
	}
	return inv, nil
}

func cmdOut(cmd *cobra.Command) io.Writer {
	if cmd != nil {
		return cmd.OutOrStdout()
	}
	return os.Stdout
}

func cmdErr(cmd *cobra.Command) io.Writer {
	if cmd != nil {
		return cmd.ErrOrStderr()
	}
	return os.Stderr
}

func resolveAppPaths() *config.Paths {
	return resolveAppPathsWithErr(os.Stderr)
}

func resolveAppPathsWithErr(errOut io.Writer) *config.Paths {
	if errOut == nil {
		errOut = os.Stderr
	}
	p := config.GetPaths()
	cfg, cfgErr := config.LoadConfig(p)
	if cfgErr != nil {
		fmt.Fprintf(errOut, "Warning: could not parse %s (%v); using defaults\n", p.ConfigFile, cfgErr)
		cfg = &config.AppConfig{}
	}
	config.ApplyConfigPaths(p, cfg)
	return p
}

func loadAppState() (*config.Paths, *config.AppConfig, *catalog.Catalog, error) {
	return loadAppStateWithErr(os.Stderr)
}

func loadAppStateWithErr(errOut io.Writer) (*config.Paths, *config.AppConfig, *catalog.Catalog, error) {
	if errOut == nil {
		errOut = os.Stderr
	}
	p := config.GetPaths()
	cfg, cfgErr := config.LoadConfig(p)
	if cfgErr != nil {
		fmt.Fprintf(errOut, "Warning: could not parse %s (%v); using defaults\n", p.ConfigFile, cfgErr)
		cfg = &config.AppConfig{}
	}

	config.ApplyConfigPaths(p, cfg)

	cat, err := catalog.LoadLayered(p.CatalogDir, false)
	if err != nil {
		return p, cfg, nil, err
	}
	for _, d := range cat.Diagnostics {
		fmt.Fprintf(errOut, "warning: %s\n", d.String())
	}

	return p, cfg, cat, nil
}

func buildLauncherOptions(
	ctx context.Context,
	paths *config.Paths,
	cfg *config.AppConfig,
	extraArgs []string,
	initialMode int,
) (tui.Theme, bool, tui.LauncherOptions) {
	var cfgTheme, cfgWads, cfgBin, cfgSF string
	if cfg != nil {
		cfgTheme = cfg.Theme
		cfgWads = cfg.WadsDir
		cfgBin = cfg.BinDir
		cfgSF = cfg.SoundFontsDir
	}
	var themesDir, catalogDir string
	if paths != nil {
		themesDir = paths.ThemesDir
		catalogDir = paths.CatalogDir
	}

	theme := tui.ResolveTheme(cfgTheme, themesDir)
	_, themeSrc := resolveThemeWithSource(cfg)
	nerdFonts, nfSrc := config.ResolveNerdFontsWithSource(cfg)

	opts := tui.LauncherOptions{
		Ctx:              ctx,
		Paths:            paths,
		AppConfig:        cfg,
		CatalogDir:       catalogDir,
		ExtraArgs:        extraArgs,
		ThemeSource:      themeSrc,
		NerdFontsSource:  nfSrc,
		WadsDirSource:    config.DirSource(cfgWads),
		WadsDirsSource:   config.WadsDirsSource(cfg),
		BinDirSource:     config.DirSource(cfgBin),
		SoundFontsSource: config.DirSource(cfgSF),
		InitialMode:      initialMode,
	}
	return theme, nerdFonts, opts
}
