package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/lock14/doom-cli/internal/catalog"
	"github.com/lock14/doom-cli/internal/wadfmt"
)

func TestWadsCommands(t *testing.T) {
	tempDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tempDir)
	t.Setenv("DOOM_CONFIG_DIR", filepath.Join(tempDir, "doom-cli"))
	for _, kv := range [][2]string{
		{"bin-dir", tempDir},
		{"wads-dir", tempDir},
	} {
		if err := runConfigSet(nil, []string{kv[0], kv[1]}); err != nil {
			t.Fatal(err)
		}
	}

	if err := os.WriteFile(filepath.Join(tempDir, "DOOM2.WAD"), []byte("IWAD"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Verify expected wads subcommands exist and legacy extract/config do not
	wadsCmd := newWadsCmd()
	subCommands := make(map[string]*bool)
	for _, want := range []string{
		"list", "show", "fetch", "uninstall", "scan", "add", "set", "reset", "remove", "lint",
	} {
		b := false
		subCommands[want] = &b
	}
	for _, sub := range wadsCmd.Commands() {
		if ptr, ok := subCommands[sub.Name()]; ok {
			*ptr = true
		}
		if sub.Name() == "extract" || sub.Name() == "config" || sub.Name() == "build" {
			t.Errorf("unexpected legacy/maintainer subcommand %q on wadsCmd", sub.Name())
		}
	}
	for name, found := range subCommands {
		if !*found {
			t.Errorf("expected subcommand %q on wadsCmd", name)
		}
	}

	// 1. default wads list shows only installed presets ([✓ Ready] Doom II) and
	// hidden count; wads list --all shows all presets including [✗ Missing]
	// community megawads
	var listOut bytes.Buffer
	wadsCmd = newWadsCmd()
	wadsCmd.SetOut(&listOut)
	wadsCmd.SetArgs([]string{"list"})
	if err := wadsCmd.Execute(); err != nil {
		t.Fatalf("wads list failed: %v", err)
	}
	for _, want := range []string{
		"=== Installed Doom Presets ===", "Doom II", "[✓ Ready]", "uninstalled presets hidden",
	} {
		if !strings.Contains(listOut.String(), want) {
			t.Errorf("expected default wads list to contain %q, got:\n%s", want, listOut.String())
		}
	}
	if strings.Contains(listOut.String(), "Alien Vendetta") || strings.Contains(listOut.String(), "Heretic") {
		t.Errorf("expected default wads list to hide uninstalled presets, got:\n%s", listOut.String())
	}

	listOut.Reset()
	wadsCmd = newWadsCmd()
	wadsCmd.SetOut(&listOut)
	wadsCmd.SetArgs([]string{"list", "--all"})
	if err := wadsCmd.Execute(); err != nil {
		t.Fatalf("wads list --all failed: %v", err)
	}
	for _, want := range []string{"[✓ Ready]", "[✗ Missing]", "[Official IWAD", "[Community Megawad"} {
		if !strings.Contains(listOut.String(), want) {
			t.Errorf("expected wads list --all to contain %q, got:\n%s", want, listOut.String())
		}
	}

	// 2. wads show built-in includes Launch Cmd preview
	var avOut bytes.Buffer
	wadsCmd = newWadsCmd()
	wadsCmd.SetOut(&avOut)
	wadsCmd.SetArgs([]string{"show", "Alien Vendetta"})
	if err := wadsCmd.Execute(); err != nil {
		t.Fatalf("wads show Alien Vendetta failed: %v", err)
	}
	if !strings.Contains(avOut.String(), "Launch Cmd:") || !strings.Contains(avOut.String(), "AV.WAD") {
		t.Errorf("expected wads show to include Launch Cmd preview, got:\n%s", avOut.String())
	}

	// 3. wads add custom with a custom engine that has DisplayName and
	// Description
	enginesCmd := newEnginesCmd()
	enginesCmd.SetArgs([]string{
		"add", "Woof!", "--id", "woof", "--binary", "woof", "--style", "boom", "--description", "MBF21 port",
	})
	if err := enginesCmd.Execute(); err != nil {
		t.Fatalf("engines add woof failed: %v", err)
	}

	wadsCmd = newWadsCmd()
	wadsCmd.SetArgs([]string{
		"add", "CustomMap",
		"-e", "woof",
		"--iwad", "DOOM2.WAD",
		"--files", "custom.wad",
		"--complevel", "21",
		"--engine-args", "woof=-solonet",
		"--description", "My Custom Map",
	})
	if err := wadsCmd.Execute(); err != nil {
		t.Fatalf("wads add failed: %v", err)
	}

	// 4. wads show custom displays DisplayName, Description, Complevel, and
	// Engine Args
	var showOut bytes.Buffer
	wadsCmd = newWadsCmd()
	wadsCmd.SetOut(&showOut)
	wadsCmd.SetArgs([]string{"show", "CustomMap"})
	if err := wadsCmd.Execute(); err != nil {
		t.Fatalf("wads show CustomMap failed: %v", err)
	}
	for _, wantLine := range []string{
		"Engine:        Woof! (MBF21 port)",
		"Complevel:     21: MBF21",
		"- woof:        -solonet",
		"-complevel 21 -solonet",
	} {
		if !strings.Contains(showOut.String(), wantLine) {
			t.Errorf("expected wads show CustomMap to contain %q, got:\n%s", wantLine, showOut.String())
		}
	}

	// 5. wads set across multiple calls preserves prior fields (including
	// --complevel and --engine-args)
	wadsCmd = newWadsCmd()
	wadsCmd.SetArgs([]string{"set", "Sunlust", "-e", "uzdoom", "--engine-args", "uzdoom=+gl_tonemap 3"})
	if err := wadsCmd.Execute(); err != nil {
		t.Fatalf("wads set -e/--engine-args failed: %v", err)
	}
	wadsCmd = newWadsCmd()
	wadsCmd.SetArgs([]string{"set", "Sunlust", "--args", "-skill 4", "--complevel", "11"})
	if err := wadsCmd.Execute(); err != nil {
		t.Fatalf("wads set --args/--complevel failed: %v", err)
	}
	wadsCmd = newWadsCmd()
	wadsCmd.SetArgs([]string{"set", "doom2", "-e", "uzdoom"})
	if err := wadsCmd.Execute(); err != nil {
		t.Fatalf("wads set doom2 failed: %v", err)
	}
	wadsCmd = newWadsCmd()
	wadsCmd.SetArgs([]string{"reset", "doom2"})
	if err := wadsCmd.Execute(); err != nil {
		t.Fatalf("wads reset doom2 failed: %v", err)
	}

	wadsCmd = newWadsCmd()
	wadsCmd.SetArgs([]string{"set", "evilution", "-e", "uzdoom"})
	if err := wadsCmd.Execute(); err != nil {
		t.Fatalf("wads set evilution failed: %v", err)
	}
	wadsCmd = newWadsCmd()
	wadsCmd.SetArgs([]string{"reset", "evilution"})
	if err := wadsCmd.Execute(); err != nil {
		t.Fatalf("wads reset evilution failed: %v", err)
	}

	// Verify wads list --all displays (custom) and (overridden), and default
	// wads list keeps custom presets visible
	listOut.Reset()
	wadsCmd = newWadsCmd()
	wadsCmd.SetOut(&listOut)
	wadsCmd.SetArgs([]string{"list", "--all"})
	if err := wadsCmd.Execute(); err != nil {
		t.Fatalf("wads list --all after add/set failed: %v", err)
	}
	if !strings.Contains(listOut.String(), "(custom)") || !strings.Contains(listOut.String(), "(overridden)") {
		t.Errorf("expected wads list --all to show (custom) and (overridden), got:\n%s", listOut.String())
	}

	_, _, cat, err := loadAppState()
	if err != nil {
		t.Fatalf("loadAppState failed: %v", err)
	}
	sunlust := cat.Find("sunlust")
	if sunlust == nil ||
		sunlust.Engine != "uzdoom" ||
		sunlust.Complevel == nil || *sunlust.Complevel != 11 ||
		!reflect.DeepEqual(sunlust.ArgsForEngine("uzdoom"), []string{"+gl_tonemap", "3"}) ||
		!reflect.DeepEqual(sunlust.Args, []string{"-skill", "4"}) {
		t.Fatalf("expected Sunlust override in catalog, got %+v", sunlust)
	}

	// 6. wads reset
	wadsCmd = newWadsCmd()
	wadsCmd.SetArgs([]string{"reset", "Sunlust"})
	if err := wadsCmd.Execute(); err != nil {
		t.Fatalf("wads reset failed: %v", err)
	}
	_, _, cat, _ = loadAppState()
	sunlust = cat.Find("sunlust")
	if sunlust == nil ||
		sunlust.Engine != "dsda-doom" ||
		sunlust.Complevel == nil || *sunlust.Complevel != 9 ||
		len(sunlust.EngineArgs) != 0 ||
		len(sunlust.Args) != 0 {
		t.Fatalf("expected Sunlust launch options reverted to curated defaults, got %+v", sunlust)
	}

	// 7. wads remove rejects built-in curated presets (including via substring
	// lookup) and removes custom presets
	for _, curatedQuery := range []string{"doom2", "plutonia"} {
		wadsCmd = newWadsCmd()
		wadsCmd.SetArgs([]string{"remove", curatedQuery})
		if err := wadsCmd.Execute(); err == nil ||
			!strings.Contains(err.Error(), "cannot remove built-in curated preset") {
			t.Errorf("expected wads remove %s to reject built-in curated preset, got %v", curatedQuery, err)
		}
	}

	wadsCmd = newWadsCmd()
	wadsCmd.SetArgs([]string{"remove", "CustomMap"})
	if err := wadsCmd.Execute(); err != nil {
		t.Fatalf("wads remove failed: %v", err)
	}
	_, _, cat, _ = loadAppState()
	if cat.Find("custommap") != nil {
		t.Fatalf("expected CustomMap removed")
	}

	// 8. wads lint validates user catalog.d directory
	paths := resolveAppPaths()
	if err := os.MkdirAll(paths.CatalogDir, 0o755); err != nil {
		t.Fatal(err)
	}
	wadsCmd = newWadsCmd()
	wadsCmd.SetOut(&bytes.Buffer{})
	wadsCmd.SetErr(&bytes.Buffer{})
	wadsCmd.SetArgs([]string{"lint"})
	if err := wadsCmd.Execute(); err != nil {
		t.Fatalf("wads lint on valid catalog.d failed: %v", err)
	}

	// Nonexistent directory fails
	wadsCmd = newWadsCmd()
	wadsCmd.SetOut(&bytes.Buffer{})
	wadsCmd.SetErr(&bytes.Buffer{})
	wadsCmd.SetArgs([]string{"lint", filepath.Join(tempDir, "does-not-exist")})
	if err := wadsCmd.Execute(); err == nil {
		t.Errorf("expected wads lint on nonexistent dir to fail")
	}

	// Personal paths are allowed in user catalog.d
	personalDir := filepath.Join(tempDir, "personal-cat")
	if err := os.MkdirAll(personalDir, 0o755); err != nil {
		t.Fatal(err)
	}
	personalPreset := `{
  "schema-version": 1,
  "kind": "preset",
  "id": "my-personal-wad",
  "name": "My Personal WAD",
  "engine": "dsda-doom",
  "iwad": "DOOM2.WAD",
  "description": "Local path in ` + "/home/" + `player/wads is allowed in catalog.d"
}`
	personalPath := filepath.Join(personalDir, "preset.my-personal-wad.json")
	if err := os.WriteFile(personalPath, []byte(personalPreset), 0o600); err != nil {
		t.Fatal(err)
	}
	wadsCmd = newWadsCmd()
	var lintErrBuf bytes.Buffer
	wadsCmd.SetOut(&bytes.Buffer{})
	wadsCmd.SetErr(&lintErrBuf)
	wadsCmd.SetArgs([]string{"lint", personalDir})
	if err := wadsCmd.Execute(); err != nil {
		t.Fatalf("wads lint should allow personal paths in user catalog.d, got: %v\n%s", err, lintErrBuf.String())
	}

	// Invalid user entity fails both LintUserDir and `doom wads lint`
	badFile := filepath.Join(paths.CatalogDir, "preset.bad.json")
	if err := os.WriteFile(badFile, []byte(`{"kind":"preset","id":"bad"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	diags, lintErr := catalog.LintUserDir(nil, paths.CatalogDir)
	if lintErr != nil {
		t.Fatalf("LintUserDir error: %v", lintErr)
	}
	if !catalog.HasErrors(diags) {
		t.Errorf("expected LintUserDir to report errors for invalid user entity")
	}
	wadsCmd = newWadsCmd()
	wadsCmd.SetOut(&bytes.Buffer{})
	wadsCmd.SetErr(&bytes.Buffer{})
	wadsCmd.SetArgs([]string{"lint"})
	if err := wadsCmd.Execute(); err == nil {
		t.Errorf("expected wads lint to fail on invalid user entity")
	}
}

func TestWadsNonTTYFallbackAndJSON(t *testing.T) {
	tempDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tempDir)
	t.Setenv("DOOM_CONFIG_DIR", filepath.Join(tempDir, "doom-cli"))
	for _, kv := range [][2]string{
		{"bin-dir", tempDir},
		{"wads-dir", tempDir},
	} {
		if err := runConfigSet(nil, []string{kv[0], kv[1]}); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(tempDir, "DOOM2.WAD"), []byte("IWAD"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Non-TTY `doom wads` falls back to `wads list` (respecting --all).
	var out bytes.Buffer
	wadsCmd := newWadsCmd()
	wadsCmd.SetOut(&out)
	if err := wadsCmd.Execute(); err != nil {
		t.Fatalf("non-TTY wads failed: %v", err)
	}
	if !strings.Contains(out.String(), "=== Installed Doom Presets ===") ||
		!strings.Contains(out.String(), "(doom-ii)") {
		t.Errorf("expected non-TTY wads to list installed presets with IDs, got:\n%s", out.String())
	}

	out.Reset()
	wadsCmd = newWadsCmd()
	wadsCmd.SetOut(&out)
	wadsCmd.SetArgs([]string{"--all"})
	if err := wadsCmd.Execute(); err != nil {
		t.Fatalf("non-TTY wads --all failed: %v", err)
	}
	if !strings.Contains(out.String(), "=== Available Doom Presets (All) ===") {
		t.Errorf("expected non-TTY wads --all to list all presets, got:\n%s", out.String())
	}

	// `wads list --json` returns valid JSON array with canonical IDs.
	out.Reset()
	wadsCmd = newWadsCmd()
	wadsCmd.SetOut(&out)
	wadsCmd.SetArgs([]string{"list", "--json"})
	if err := wadsCmd.Execute(); err != nil {
		t.Fatalf("wads list --json failed: %v", err)
	}
	var items []presetListItemJSON
	if err := json.Unmarshal(out.Bytes(), &items); err != nil {
		t.Fatalf("wads list --json invalid JSON: %v\n%s", err, out.String())
	}
	if len(items) == 0 || items[0].ID == "" {
		t.Errorf("expected non-empty JSON preset list with IDs, got %+v", items)
	}

	// `wads show doom-ii --json` returns structured JSON with launch-cmd.
	out.Reset()
	wadsCmd = newWadsCmd()
	wadsCmd.SetOut(&out)
	wadsCmd.SetArgs([]string{"show", "doom-ii", "--json"})
	if err := wadsCmd.Execute(); err != nil {
		t.Fatalf("wads show doom-ii --json failed: %v", err)
	}
	var shown presetShowJSON
	if err := json.Unmarshal(out.Bytes(), &shown); err != nil {
		t.Fatalf("wads show --json invalid JSON: %v\n%s", err, out.String())
	}
	if shown.ID != "doom-ii" || shown.LaunchCmd == "" {
		t.Errorf("unexpected wads show --json payload: %+v", shown)
	}
}

func TestWadsListAndShowTaxonomyMetadata(t *testing.T) {
	tempDir := t.TempDir()
	wadsDir := filepath.Join(tempDir, "wads")
	if err := os.MkdirAll(wadsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DOOM_CONFIG_DIR", filepath.Join(tempDir, "doom-cli"))
	if err := runConfigSet(nil, []string{"wads-dir", wadsDir}); err != nil {
		t.Fatal(err)
	}

	// 1. 0 installed presets shows empty-library guidance
	var emptyBuf bytes.Buffer
	emptyCmd := newRootCmd()
	emptyCmd.SetOut(&emptyBuf)
	emptyCmd.SetErr(&emptyBuf)
	emptyCmd.SetArgs([]string{"wads", "list"})
	if err := emptyCmd.Execute(); err != nil {
		t.Fatalf("empty wads list failed: %v", err)
	}
	if !strings.Contains(emptyBuf.String(), "No installed presets found") ||
		!strings.Contains(emptyBuf.String(), "doom wads list --all") {
		t.Errorf("expected empty-library guidance, got:\n%s", emptyBuf.String())
	}

	// 2. Placing HERETIC.WAD in wads-dir auto-reveals Heretic in default wads
	// list
	if err := os.WriteFile(filepath.Join(wadsDir, "HERETIC.WAD"), []byte("IWAD"), 0o644); err != nil {
		t.Fatal(err)
	}
	var hereticBuf bytes.Buffer
	hereticListCmd := newRootCmd()
	hereticListCmd.SetOut(&hereticBuf)
	hereticListCmd.SetErr(&hereticBuf)
	hereticListCmd.SetArgs([]string{"wads", "list"})
	if err := hereticListCmd.Execute(); err != nil {
		t.Fatalf("wads list with HERETIC.WAD failed: %v", err)
	}
	if !strings.Contains(hereticBuf.String(), "Heretic") || strings.Contains(hereticBuf.String(), "Hexen") {
		t.Errorf("expected Heretic visible and Hexen hidden, got:\n%s", hereticBuf.String())
	}

	// 3. wads list --all displays full catalog taxonomy metadata
	var listBuf bytes.Buffer
	listCmd := newRootCmd()
	listCmd.SetOut(&listBuf)
	listCmd.SetErr(&listBuf)
	listCmd.SetArgs([]string{"wads", "list", "--all"})
	if err := listCmd.Execute(); err != nil {
		t.Fatalf("wads list --all failed: %v", err)
	}
	listOut := listBuf.String()
	for _, want := range []string{
		"AUGER;ZENITH",
		"Cyberpunk Adventure | Moderate | S-Tier (9.5/10)",
		"MyHouse.pk3",
		"Strife: Quest for the Sigil",
	} {
		if !strings.Contains(listOut, want) {
			t.Errorf("expected wads list --all output to contain %q, got:\n%s", want, listOut)
		}
	}

	var showBuf bytes.Buffer
	showCmd := newRootCmd()
	showCmd.SetOut(&showBuf)
	showCmd.SetErr(&showBuf)
	showCmd.SetArgs([]string{"wads", "show", "auger-zenith"})
	if err := showCmd.Execute(); err != nil {
		t.Fatalf("wads show auger-zenith failed: %v", err)
	}
	showOut := showBuf.String()
	for _, want := range []string{
		"ID:            auger-zenith",
		"Game:          Doom",
		"Genre:         Cyberpunk Adventure",
		"Difficulty:    Moderate",
		"Quality:       S-Tier (9.5/10)",
		"https://www.doomworld.com/idgames/levels/doom2/Ports/megawads/dbp37_augzen",
	} {
		if !strings.Contains(showOut, want) {
			t.Errorf("expected wads show output to contain %q, got:\n%s", want, showOut)
		}
	}

	showBuf.Reset()
	showCmd = newRootCmd()
	showCmd.SetOut(&showBuf)
	showCmd.SetErr(&showBuf)
	showCmd.SetArgs([]string{"wads", "show", "heretic"})
	if err := showCmd.Execute(); err != nil {
		t.Fatalf("wads show heretic failed: %v", err)
	}
	if !strings.Contains(showBuf.String(), "Game:          Heretic (optional)") {
		t.Errorf("expected wads show heretic to display 'Game:          Heretic (optional)', got:\n%s",
			showBuf.String())
	}
}

func TestRootExecFlag_BuildLauncherNilCfg_ThemeDirReject_And_FetchBehavior(t *testing.T) {
	tempDir := t.TempDir()
	deps := mockCLIDeps(tempDir)
	wadsDir := filepath.Join(tempDir, "wads")
	binDir := filepath.Join(tempDir, "bin")
	for _, d := range []string{wadsDir, binDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	t.Setenv("HOME", tempDir)
	t.Setenv("USERPROFILE", tempDir)
	t.Setenv("XDG_CONFIG_HOME", tempDir)
	t.Setenv("XDG_DATA_HOME", tempDir)
	t.Setenv("DOOM_CONFIG_DIR", filepath.Join(tempDir, "doom-cli"))
	for _, kv := range [][2]string{
		{"bin-dir", binDir},
		{"wads-dir", wadsDir},
	} {
		if err := runConfigSet(nil, []string{kv[0], kv[1]}); err != nil {
			t.Fatal(err)
		}
	}

	// 1. buildLauncherOptions does not panic when cfg or paths is nil.
	paths := resolveAppPaths()
	theme, _, opts := buildLauncherOptions(context.Background(), paths, nil, nil, 0)
	if theme.Name == "" || opts.ThemeSource != "default" {
		t.Errorf("unexpected buildLauncherOptions(paths, nil) result: theme=%q src=%q", theme.Name, opts.ThemeSource)
	}
	theme2, _, _ := buildLauncherOptions(context.Background(), nil, nil, nil, 0)
	if theme2.Name == "" {
		t.Errorf("unexpected empty theme for buildLauncherOptions(nil, nil)")
	}

	// 2. doom config set theme <directory> rejects directory paths.
	someDir := filepath.Join(tempDir, "not-a-theme-file")
	if err := os.MkdirAll(someDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := runConfigSet(nil, []string{"theme", someDir}); err == nil {
		t.Errorf("expected runConfigSet(theme, directory) to fail, got nil")
	}

	// 3. doom wads fetch <commercial> returns non-zero error when missing from
	// local and Steam libraries.
	var fetchOut, fetchErr bytes.Buffer
	wadsCmd := newWadsCmdWithDeps(deps)
	wadsCmd.SetOut(&fetchOut)
	wadsCmd.SetErr(&fetchErr)
	wadsCmd.SetArgs([]string{"fetch", "doom-ii"})
	if err := wadsCmd.Execute(); err == nil {
		t.Fatal("expected wads fetch doom-ii to return error when DOOM2.WAD is missing")
	}
	if !strings.Contains(fetchErr.String(), "is a commercial game") {
		t.Errorf("expected commercial game message on stderr for missing doom-ii, got:\n%s", fetchErr.String())
	}

	// 4. doom wads fetch <custom> returns non-zero error with non-commercial
	// message when required file is missing.
	addCmd := newWadsCmdWithDeps(deps)
	addCmd.SetArgs([]string{"add", "LocalMap", "--files", "missing-local.wad"})
	if err := addCmd.Execute(); err != nil {
		t.Fatalf("wads add LocalMap failed: %v", err)
	}
	fetchOut.Reset()
	fetchErr.Reset()
	wadsCmd = newWadsCmdWithDeps(deps)
	wadsCmd.SetOut(&fetchOut)
	wadsCmd.SetErr(&fetchErr)
	wadsCmd.SetArgs([]string{"fetch", "LocalMap"})
	if err := wadsCmd.Execute(); err == nil {
		t.Fatal("expected wads fetch LocalMap to return error when required files are missing")
	}
	if strings.Contains(fetchErr.String(), "is a commercial game") ||
		!strings.Contains(fetchErr.String(), "has no download sources configured") {
		t.Errorf("expected custom no-sources message on stderr for LocalMap, got:\n%s", fetchErr.String())
	}

	// 5. doom -exec autoexec.cfg -errorlog err.txt --dry-run forwards -exec and
	// -errorlog cleanly.
	if err := os.WriteFile(filepath.Join(wadsDir, "DOOM.WAD"), []byte("IWAD"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(wadsDir, "DOOM2.WAD"), []byte("IWAD"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, binName := range []string{"dsda-doom", "dsda-doom.exe"} {
		if err := os.WriteFile(filepath.Join(binDir, binName), []byte("bin"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	var rootOut bytes.Buffer
	rootCmd := newRootCmd()
	rootCmd.SetOut(&rootOut)
	rootCmd.SetErr(&rootOut)
	rootCmd.SetArgs([]string{"-exec", "autoexec.cfg", "-errorlog", "err.txt", "--dry-run"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("doom -exec autoexec.cfg -errorlog err.txt --dry-run failed: %v", err)
	}
	if !strings.Contains(rootOut.String(), "-exec autoexec.cfg -errorlog err.txt") {
		t.Errorf("expected -exec and -errorlog forwarded to engine, got:\n%s", rootOut.String())
	}

	// 6. doom wads fetch doom-ii runs Steam discovery to synthesize optional
	// idkfa 2024.wad even when DOOM2.WAD is already present in wads-dir.
	oggPayload := []byte("OggS\x00\x02\x00\x00\x00\x00\x00\x00\x00\x00")
	extrasBuf, err := wadfmt.BuildBytes("PWAD", []wadfmt.Lump{{Name: "H_RUNNIN", Data: oggPayload}})
	if err != nil {
		t.Fatalf("wadfmt.BuildBytes: %v", err)
	}
	for _, steamSub := range []string{
		filepath.Join(tempDir, "GOG Games", "rerelease"),
		filepath.Join(tempDir, "Saved Games", "Nightdive Studios", "DOOM", "rerelease"),
	} {
		if err := os.MkdirAll(steamSub, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(steamSub, "extras.wad"), extrasBuf, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	fetchOut.Reset()
	wadsCmd = newWadsCmdWithDeps(deps)
	wadsCmd.SetOut(&fetchOut)
	wadsCmd.SetErr(&fetchOut)
	wadsCmd.SetArgs([]string{"fetch", "doom-ii"})
	if err := wadsCmd.Execute(); err != nil {
		t.Fatalf("wads fetch doom-ii with existing DOOM2.WAD failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(wadsDir, "idkfa 2024.wad")); err != nil {
		t.Errorf("expected wads fetch doom-ii to synthesize optional idkfa 2024.wad, stat err: %v", err)
	}

	// 7. Malformed config warning routes through cmd.ErrOrStderr() via
	// loadAppStateWithErr.
	if err := os.WriteFile(paths.ConfigFile, []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	var listOut, listErr bytes.Buffer
	listCmd := newWadsCmd()
	listCmd.SetOut(&listOut)
	listCmd.SetErr(&listErr)
	listCmd.SetArgs([]string{"list"})
	if err := listCmd.Execute(); err != nil {
		t.Fatalf("wads list with malformed config failed: %v", err)
	}
	if !strings.Contains(listErr.String(), "Warning: could not parse") {
		t.Errorf("expected malformed config warning on cmd stderr, got:\n%s", listErr.String())
	}
}

func TestWadsFetchScopingUninstallScanAndArgHints(t *testing.T) {
	tempDir := t.TempDir()
	deps := mockCLIDeps(tempDir)
	wadsDir := filepath.Join(tempDir, "wads")
	if err := os.MkdirAll(wadsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", tempDir)
	t.Setenv("USERPROFILE", tempDir)
	t.Setenv("XDG_CONFIG_HOME", tempDir)
	t.Setenv("XDG_DATA_HOME", tempDir)
	t.Setenv("DOOM_CONFIG_DIR", filepath.Join(tempDir, "doom-cli"))
	if err := runConfigSet(nil, []string{"wads-dir", wadsDir}); err != nil {
		t.Fatal(err)
	}

	// 1. Actionable 0-arg hints across mutating/lookup subcommands
	hintCases := []struct {
		args []string
		want string
	}{
		{args: []string{"wads", "fetch"}, want: "doom wads fetch all"},
		{args: []string{"wads", "uninstall"}, want: "doom wads uninstall"},
		{args: []string{"wads", "show"}, want: "doom wads show"},
		{args: []string{"wads", "add"}, want: "doom wads add"},
		{args: []string{"wads", "set"}, want: "doom wads set"},
		{args: []string{"wads", "reset"}, want: "doom wads reset"},
		{args: []string{"wads", "remove"}, want: "doom wads uninstall"},
		{args: []string{"engines", "add"}, want: "doom engines add"},
		{args: []string{"engines", "set"}, want: "doom engines set"},
		{args: []string{"engines", "reset"}, want: "doom engines reset"},
		{args: []string{"engines", "remove"}, want: "doom engines remove"},
		{args: []string{"config", "set"}, want: "doom config set"},
	}
	for _, tc := range hintCases {
		root := newRootCmd()
		root.SetOut(&bytes.Buffer{})
		root.SetErr(&bytes.Buffer{})
		root.SetArgs(tc.args)
		err := root.Execute()
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("command %v error = %v, want hint containing %q", tc.args, err, tc.want)
		}
	}

	// 2. Single-preset fetch isolates Steam discovery (fetching doom-ii does
	// not extract HERETIC.WAD)
	for _, steamSub := range []string{
		filepath.Join(tempDir, "GOG Games", "bundle"),
		filepath.Join(tempDir, "Saved Games", "Nightdive Studios", "DOOM", "bundle"),
	} {
		if err := os.MkdirAll(steamSub, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(steamSub, "DOOM2.WAD"), []byte("IWAD"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(steamSub, "HERETIC.WAD"), []byte("IWAD"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	root := newRootCmdWithDeps(deps)
	root.SetOut(&bytes.Buffer{})
	root.SetErr(&bytes.Buffer{})
	root.SetArgs([]string{"wads", "fetch", "doom-ii"})
	if err := root.Execute(); err != nil {
		t.Fatalf("wads fetch doom-ii failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(wadsDir, "HERETIC.WAD")); !os.IsNotExist(err) {
		t.Errorf("expected wads fetch doom-ii not to extract HERETIC.WAD")
	}

	// Reject --games on named wads fetch
	root = newRootCmdWithDeps(deps)
	root.SetOut(&bytes.Buffer{})
	root.SetErr(&bytes.Buffer{})
	root.SetArgs([]string{"wads", "fetch", "doom-ii", "--games", "all"})
	if err := root.Execute(); err == nil {
		t.Errorf("expected wads fetch doom-ii --games all to fail")
	}

	// Explicit wads fetch heretic extracts HERETIC.WAD
	root = newRootCmdWithDeps(deps)
	root.SetOut(&bytes.Buffer{})
	root.SetErr(&bytes.Buffer{})
	root.SetArgs([]string{"wads", "fetch", "heretic"})
	if err := root.Execute(); err != nil {
		t.Fatalf("wads fetch heretic failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(wadsDir, "HERETIC.WAD")); err != nil {
		t.Errorf("expected wads fetch heretic to extract HERETIC.WAD: %v", err)
	}

	// 3. wads uninstall removes Sunder PWAD while protecting DOOM2.WAD, and
	// rejects fuzzy/ambiguous names.
	sunderWad := filepath.Join(wadsDir, "Sunder 2512.wad")
	if err := os.WriteFile(sunderWad, []byte("PWAD"), 0o644); err != nil {
		t.Fatal(err)
	}
	root = newRootCmdWithDeps(deps)
	root.SetOut(&bytes.Buffer{})
	root.SetErr(&bytes.Buffer{})
	root.SetArgs([]string{"wads", "uninstall", "sun"})
	if err := root.Execute(); err == nil {
		t.Errorf("expected wads uninstall sun to reject non-exact/ambiguous match")
	}
	root = newRootCmdWithDeps(deps)
	root.SetOut(&bytes.Buffer{})
	root.SetErr(&bytes.Buffer{})
	root.SetArgs([]string{"wads", "uninstall", "sunder"})
	if err := root.Execute(); err != nil {
		t.Fatalf("wads uninstall sunder failed: %v", err)
	}
	if _, err := os.Stat(sunderWad); !os.IsNotExist(err) {
		t.Errorf("expected Sunder 2512.wad removed after uninstall")
	}
	if _, err := os.Stat(filepath.Join(wadsDir, "DOOM2.WAD")); err != nil {
		t.Errorf("expected DOOM2.WAD preserved after uninstall: %v", err)
	}

	// Base IWAD uninstall is rejected
	root = newRootCmd()
	root.SetOut(&bytes.Buffer{})
	root.SetErr(&bytes.Buffer{})
	root.SetArgs([]string{"wads", "uninstall", "doom-ii"})
	if err := root.Execute(); err == nil {
		t.Errorf("expected wads uninstall doom-ii to reject base IWAD deletion")
	}

	// 4. wads scan and wads fetch --from validation and custom directory
	// extraction
	filePath := filepath.Join(tempDir, "not-a-dir.txt")
	if err := os.WriteFile(filePath, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, badArgs := range [][]string{
		{"wads", "scan", "--from", ""},
		{"wads", "scan", "--from", filepath.Join(tempDir, "does-not-exist")},
		{"wads", "scan", "--from", filePath},
		{"wads", "fetch", "doom", "--from", filepath.Join(tempDir, "does-not-exist")},
	} {
		badCmd := newRootCmd()
		badCmd.SetOut(&bytes.Buffer{})
		badCmd.SetErr(&bytes.Buffer{})
		badCmd.SetArgs(badArgs)
		if err := badCmd.Execute(); err == nil {
			t.Errorf("expected %v to fail --from validation, got nil", badArgs)
		}
	}

	customScanA := filepath.Join(tempDir, "custom_a")
	customScanB := filepath.Join(tempDir, "custom_b", "steamapps", "common", "Hexen")
	for _, d := range []string{customScanA, customScanB} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(customScanA, "PLUTONIA.WAD"), []byte("IWAD"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(customScanB, "HEXEN.WAD"), []byte("IWAD"), 0o644); err != nil {
		t.Fatal(err)
	}

	scanCmd := newRootCmd()
	scanCmd.SetOut(&bytes.Buffer{})
	scanCmd.SetErr(&bytes.Buffer{})
	scanCmd.SetArgs([]string{
		"wads", "scan",
		"--from", customScanA + "," + filepath.Join(tempDir, "custom_b"),
		"--games", "hexen",
	})
	if err := scanCmd.Execute(); err != nil {
		t.Fatalf("wads scan --from failed: %v", err)
	}
	for _, want := range []string{"PLUTONIA.WAD", "HEXEN.WAD"} {
		if _, err := os.Stat(filepath.Join(wadsDir, want)); err != nil {
			t.Errorf("expected %s extracted via wads scan --from: %v", want, err)
		}
	}

	customFetchDir := filepath.Join(tempDir, "custom_fetch")
	if err := os.MkdirAll(customFetchDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(customFetchDir, "STRIFE1.WAD"), []byte("IWAD"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(customFetchDir, "VOICES.WAD"), []byte("PWAD"), 0o644); err != nil {
		t.Fatal(err)
	}
	fetchFromCmd := newRootCmd()
	fetchFromCmd.SetOut(&bytes.Buffer{})
	fetchFromCmd.SetErr(&bytes.Buffer{})
	fetchFromCmd.SetArgs([]string{"wads", "fetch", "strife", "--from", customFetchDir})
	if err := fetchFromCmd.Execute(); err != nil {
		t.Fatalf("wads fetch strife --from failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(wadsDir, "STRIFE1.WAD")); err != nil {
		t.Errorf("expected STRIFE1.WAD extracted via wads fetch --from: %v", err)
	}
}
