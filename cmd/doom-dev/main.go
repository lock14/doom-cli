// Command doom-dev runs repository maintainer linting, docs/reference.md preset
// table synchronization, and source-port config template syncing.
package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/lock14/doom-cli/internal/config"
	"github.com/lock14/doom-cli/internal/portcfg"
	"github.com/lock14/doom-cli/internal/repolint"
)

func main() {
	if err := newRootCmd().Execute(); err != nil {
		os.Exit(1)
	}
}

func newRootCmd() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:          "doom-dev",
		Short:        "Maintainer tooling for doom-cli catalog, docs, and config templates",
		SilenceUsage: true,
	}

	lintCmd := &cobra.Command{
		Use:   "lint [root]",
		Short: "Validate curated catalog entities, documentation invariants, and import boundaries",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			root := "."
			if len(args) > 0 {
				root = args[0]
			}
			diags, err := repolint.LintCatalog(root, "")
			if err != nil {
				return err
			}
			for _, d := range diags {
				fmt.Fprintf(cmd.ErrOrStderr(), "[%s] %s\n", strings.ToUpper(d.Severity), d.String())
			}
			if repolint.HasErrors(diags) {
				return fmt.Errorf("repository lint failed with errors")
			}
			fmt.Fprintln(cmd.OutOrStdout(), "✓ Repo lint passed")
			return nil
		},
	}

	buildCmd := &cobra.Command{
		Use:   "build [root]",
		Short: "Synchronize catalog/*.json into docs/reference.md",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			root := "."
			if len(args) > 0 {
				root = args[0]
			}
			if err := repolint.SyncReferenceDoc(root); err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), "✓ Successfully synchronized docs/reference.md with catalog/*.json")
			return nil
		},
	}

	cfgCmd := &cobra.Command{
		Use:   "cfg",
		Short: "Maintainer source-port config template commands",
	}

	syncCmd := &cobra.Command{
		Use:   "sync [repo-root]",
		Short: "Synchronize live system engine configurations back to repository templates",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			rootDir := "."
			if len(args) > 0 {
				rootDir = args[0]
			}
			paths := config.GetPaths()
			if cfg, err := config.LoadConfig(paths); err == nil {
				config.ApplyConfigPaths(paths, cfg)
			} else {
				fmt.Fprintf(
					cmd.ErrOrStderr(),
					"Warning: could not parse %s (%v); using defaults\n",
					paths.ConfigFile,
					err,
				)
			}
			return portcfg.SyncConfigs(paths, rootDir, cmd.OutOrStdout())
		},
	}

	cfgCmd.AddCommand(syncCmd)
	rootCmd.AddCommand(lintCmd, buildCmd, cfgCmd)
	return rootCmd
}
