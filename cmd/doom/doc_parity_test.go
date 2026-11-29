package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/lock14/doom-cli/internal/config"
	"github.com/lock14/doom-cli/internal/tui"
)

func walkCobraCommands(root *cobra.Command, fn func(cmd *cobra.Command)) {
	fn(root)
	for _, sub := range root.Commands() {
		if sub.Name() == "help" {
			continue
		}
		walkCobraCommands(sub, fn)
	}
}

func splitMarkdownProseAndTables(text string) (prose, tables string) {
	var proseBuf, tableBuf strings.Builder
	inFence := false
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		if strings.HasPrefix(trimmed, "|") {
			tableBuf.WriteString(line)
			tableBuf.WriteByte('\n')
		} else {
			proseBuf.WriteString(line)
			proseBuf.WriteByte('\n')
		}
	}
	return proseBuf.String(), tableBuf.String()
}

func isFlagIdentChar(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '-'
}

// containsFlagToken checks that tok (such as "--engine" or "-e") appears as a complete flag token.
func containsFlagToken(text, tok string) bool {
	start := 0
	for {
		idx := strings.Index(text[start:], tok)
		if idx < 0 {
			return false
		}
		abs := start + idx
		beforeOK := abs == 0 || !isFlagIdentChar(text[abs-1])
		afterPos := abs + len(tok)
		afterOK := afterPos == len(text) || !isFlagIdentChar(text[afterPos])
		if beforeOK && afterOK {
			return true
		}
		start = abs + 1
	}
}

// containsCommandRef matches exact command paths as well as bracketed optional/alternation table syntax
// such as "doom engines cfg [diff]" or "doom engines cfg [diff|install|sync]".
func containsCommandRef(text, cmdPath string) bool {
	if strings.Contains(text, cmdPath) {
		return true
	}
	parts := strings.Fields(cmdPath)
	if len(parts) < 2 {
		return false
	}
	parent := strings.Join(parts[:len(parts)-1], " ")
	leaf := parts[len(parts)-1]
	for _, line := range strings.Split(text, "\n") {
		if !strings.Contains(line, parent) {
			continue
		}
		if strings.Contains(line, "["+leaf+"]") ||
			strings.Contains(line, "["+leaf+"|") ||
			strings.Contains(line, "|"+leaf+"|") ||
			strings.Contains(line, "|"+leaf+"]") {
			return true
		}
	}
	return false
}

func repoRootDir(t *testing.T) string {
	t.Helper()
	return filepath.Join("..", "..")
}

func TestReadmeAndLLMsCLIParity(t *testing.T) {
	t.Parallel()

	rootDir := repoRootDir(t)
	readmeRaw, err := os.ReadFile(filepath.Join(rootDir, "README.md"))
	if err != nil {
		t.Fatalf("reading README.md: %v", err)
	}
	llmsRaw, err := os.ReadFile(filepath.Join(rootDir, "llms.txt"))
	if err != nil {
		t.Fatalf("reading llms.txt: %v", err)
	}

	readmeText := string(readmeRaw)
	llmsText := string(llmsRaw)
	readmeProse, readmeTables := splitMarkdownProseAndTables(readmeText)

	rootCmd := newRootCmd()
	rootCmd.InitDefaultCompletionCmd()

	checkedCmds := 0
	checkedFlags := 0
	walkCobraCommands(rootCmd, func(cmd *cobra.Command) {
		if cmd.Hidden {
			return
		}
		// Skip Cobra's generated shell sub-subcommands (bash, zsh, fish, powershell);
		// their shell names are checked under "doom completion".
		if cmd.Parent() != nil && cmd.Parent().Name() == "completion" {
			return
		}

		cmdPath := cmd.CommandPath()
		checkedCmds++
		if !containsCommandRef(readmeTables, cmdPath) {
			t.Errorf("public command %q is missing from README.md reference tables", cmdPath)
		}
		if !containsCommandRef(llmsText, cmdPath) {
			t.Errorf("public command %q is missing from llms.txt", cmdPath)
		}

		cmd.Flags().VisitAll(func(f *pflag.Flag) {
			if f.Hidden || f.Name == "help" {
				return
			}
			checkedFlags++
			longFlag := "--" + f.Name
			if !containsFlagToken(readmeProse, longFlag) {
				t.Errorf("public flag %s (on %q) is missing from README.md prose", longFlag, cmdPath)
			}
			if !containsFlagToken(readmeTables, longFlag) {
				t.Errorf("public flag %s (on %q) is missing from README.md reference tables", longFlag, cmdPath)
			}
			if !containsFlagToken(llmsText, longFlag) {
				t.Errorf("public flag %s (on %q) is missing from llms.txt", longFlag, cmdPath)
			}
			if f.Shorthand != "" {
				shortFlag := "-" + f.Shorthand
				if !containsFlagToken(readmeProse, shortFlag) {
					t.Errorf("public shorthand flag %s (on %q) is missing from README.md prose", shortFlag, cmdPath)
				}
				if !containsFlagToken(readmeTables, shortFlag) {
					t.Errorf(
						"public shorthand flag %s (on %q) is missing from README.md reference tables",
						shortFlag,
						cmdPath,
					)
				}
				if !containsFlagToken(llmsText, shortFlag) {
					t.Errorf("public shorthand flag %s (on %q) is missing from llms.txt", shortFlag, cmdPath)
				}
			}
		})
	})

	if checkedCmds < 15 {
		t.Fatalf("expected at least 15 public commands, checked %d", checkedCmds)
	}
	if checkedFlags < 20 {
		t.Fatalf("expected at least 20 public flag bindings, checked %d", checkedFlags)
	}
}

func TestReadmeExcludesHiddenMaintainerCommands(t *testing.T) {
	t.Parallel()

	readmeRaw, err := os.ReadFile(filepath.Join(repoRootDir(t), "README.md"))
	if err != nil {
		t.Fatalf("reading README.md: %v", err)
	}
	readmeText := string(readmeRaw)

	rootCmd := newRootCmd()
	hiddenCount := 0
	walkCobraCommands(rootCmd, func(cmd *cobra.Command) {
		if !cmd.Hidden {
			return
		}
		hiddenCount++
		cmdPath := cmd.CommandPath()
		if strings.Contains(readmeText, cmdPath) {
			t.Errorf("hidden maintainer command %q must not appear in player-only README.md", cmdPath)
		}
	})

	if hiddenCount < 2 {
		t.Fatalf("expected at least 2 hidden maintainer commands (wads build, engines cfg sync), found %d", hiddenCount)
	}
}

func TestReadmeConfigKeysAndThemesParity(t *testing.T) {
	t.Parallel()

	rootDir := repoRootDir(t)
	readmeRaw, err := os.ReadFile(filepath.Join(rootDir, "README.md"))
	if err != nil {
		t.Fatalf("reading README.md: %v", err)
	}
	llmsRaw, err := os.ReadFile(filepath.Join(rootDir, "llms.txt"))
	if err != nil {
		t.Fatalf("reading llms.txt: %v", err)
	}
	tuiRulesRaw, err := os.ReadFile(filepath.Join(rootDir, ".agents", "rules", "monospace-tui.md"))
	if err != nil {
		t.Fatalf("reading .agents/rules/monospace-tui.md: %v", err)
	}

	readmeProse, readmeTables := splitMarkdownProseAndTables(string(readmeRaw))
	llmsText := string(llmsRaw)
	tuiRulesText := string(tuiRulesRaw)

	cfgType := reflect.TypeOf(config.AppConfig{})
	keyCount := 0
	for i := 0; i < cfgType.NumField(); i++ {
		tag := cfgType.Field(i).Tag.Get("json")
		if tag == "" || tag == "-" {
			continue
		}
		key, _, _ := strings.Cut(tag, ",")
		if key == "" {
			continue
		}
		keyCount++
		backticked := "`" + key + "`"
		if !strings.Contains(readmeProse, backticked) {
			t.Errorf("config.json key %s is missing from README.md prose", backticked)
		}
		if !strings.Contains(readmeTables, backticked) {
			t.Errorf("config.json key %s is missing from README.md reference tables", backticked)
		}
		if !strings.Contains(llmsText, backticked) {
			t.Errorf("config.json key %s is missing from llms.txt", backticked)
		}
	}
	if keyCount == 0 {
		t.Fatal("expected non-zero JSON keys on config.AppConfig")
	}

	themes := tui.ListBuiltinThemes()
	if len(themes) == 0 {
		t.Fatal("expected non-zero built-in themes from tui.ListBuiltinThemes()")
	}
	for _, th := range themes {
		backticked := "`" + th.Name + "`"
		if !strings.Contains(readmeTables, backticked) {
			t.Errorf("built-in theme %s is missing from README.md built-in themes table", backticked)
		}
		if !strings.Contains(tuiRulesText, backticked) {
			t.Errorf("built-in theme %s is missing from .agents/rules/monospace-tui.md", backticked)
		}
	}
}
