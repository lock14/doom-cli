package main

import (
	"bytes"
	"path/filepath"
	"testing"
)

func TestDoomDevCommandTreeAndLint(t *testing.T) {
	t.Parallel()

	rootCmd := newRootCmd()
	var foundLint, foundBuild, foundCfg, foundSync bool
	for _, sub := range rootCmd.Commands() {
		switch sub.Name() {
		case "lint":
			foundLint = true
		case "build":
			foundBuild = true
		case "cfg":
			foundCfg = true
			for _, cfgSub := range sub.Commands() {
				if cfgSub.Name() == "sync" {
					foundSync = true
				}
			}
		}
	}
	if !foundLint || !foundBuild || !foundCfg || !foundSync {
		t.Fatalf(
			"expected lint, build, cfg sync commands; got lint=%v build=%v cfg=%v sync=%v",
			foundLint, foundBuild, foundCfg, foundSync,
		)
	}

	var out, errOut bytes.Buffer
	lintCmd := newRootCmd()
	lintCmd.SetOut(&out)
	lintCmd.SetErr(&errOut)
	lintCmd.SetArgs([]string{"lint", filepath.Join("..", "..")})
	if err := lintCmd.Execute(); err != nil {
		t.Fatalf("doom-dev lint failed: %v\n%s", err, errOut.String())
	}
}
