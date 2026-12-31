package portcfg

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lock14/doom-cli/internal/config"
)

func TestDeployConfigs_And_Diff(t *testing.T) {
	t.Parallel()
	tmpDir := t.TempDir()

	paths := &config.Paths{
		BinDir:        filepath.Join(tmpDir, "bin"),
		WadsDir:       filepath.Join(tmpDir, "wads"),
		SoundFontsDir: filepath.Join(tmpDir, "soundfonts"),
		SoundFontFile: filepath.Join(tmpDir, "soundfonts", "GeneralUser-GS.sf2"),
		UZDoomDir:     filepath.Join(tmpDir, "uzdoom"),
		DSDADir:       filepath.Join(tmpDir, "dsda-doom"),
	}

	if err := DeployConfigsTo(paths, io.Discard); err != nil {
		t.Fatalf("DeployConfigsTo failed: %v", err)
	}

	autoexecPath := filepath.Join(paths.UZDoomDir, "autoexec.cfg")
	dataAuto, err := os.ReadFile(autoexecPath)
	if err != nil {
		t.Fatalf("autoexec.cfg missing: %v", err)
	}
	if strings.Contains(string(dataAuto), "__REFRESH_RATE__") {
		t.Errorf("autoexec.cfg still contains __REFRESH_RATE__ placeholder")
	}
	if strings.Contains(string(dataAuto), "__SOUNDFONT__") {
		t.Errorf("autoexec.cfg still contains __SOUNDFONT__ placeholder")
	}

	dsdaPath := filepath.Join(paths.DSDADir, "dsda-doom.cfg")
	dataDSDA, err := os.ReadFile(dsdaPath)
	if err != nil {
		t.Fatalf("dsda-doom.cfg missing: %v", err)
	}
	if strings.Contains(string(dataDSDA), "__RESOLUTION__") {
		t.Errorf("dsda-doom.cfg still contains __RESOLUTION__ placeholder")
	}
	if strings.Contains(string(dataDSDA), "__SOUNDFONT__") {
		t.Errorf("dsda-doom.cfg still contains __SOUNDFONT__ placeholder")
	}

	var diffOut bytes.Buffer
	if hasDiff, err := DiffConfigs(paths, &diffOut); err != nil || hasDiff {
		t.Fatalf("DiffConfigs = (%v, %v), want (false, nil)", hasDiff, err)
	}
	if !strings.Contains(diffOut.String(), "is in sync with system") {
		t.Errorf("expected 'is in sync', got:\n%s", diffOut.String())
	}
}

func TestSyncConfigs(t *testing.T) {
	t.Parallel()
	tmpDir := t.TempDir()

	paths := &config.Paths{
		UZDoomDir: filepath.Join(tmpDir, "sys_uzdoom"),
		DSDADir:   filepath.Join(tmpDir, "sys_dsda"),
	}
	_ = os.MkdirAll(paths.UZDoomDir, 0o755)
	_ = os.MkdirAll(paths.DSDADir, 0o755)

	liveAuto := "fluid_patchset \"/custom/soundfont.sf2\"\nvid_maxfps 144\n"
	_ = os.WriteFile(filepath.Join(paths.UZDoomDir, "autoexec.cfg"), []byte(liveAuto), 0o644)

	liveDSDA := "screen_resolution \"2560x1440\"\nsnd_soundfont \"/custom/soundfont.sf2\"\n"
	_ = os.WriteFile(filepath.Join(paths.DSDADir, "dsda-doom.cfg"), []byte(liveDSDA), 0o644)

	repoDir := filepath.Join(tmpDir, "repo")
	_ = os.MkdirAll(filepath.Join(repoDir, "configs", "uzdoom"), 0o755)
	_ = os.MkdirAll(filepath.Join(repoDir, "configs", "dsda-doom"), 0o755)

	var out bytes.Buffer
	if err := SyncConfigs(paths, repoDir, &out); err != nil {
		t.Fatalf("SyncConfigs failed: %v", err)
	}

	syncedAuto, err := os.ReadFile(filepath.Join(repoDir, "configs", "uzdoom", "autoexec.cfg"))
	if err != nil {
		t.Fatalf("failed reading synced uzdoom autoexec: %v", err)
	}
	if !strings.Contains(string(syncedAuto), `fluid_patchset "__SOUNDFONT__"`) {
		t.Errorf("expected __SOUNDFONT__ token in synced autoexec, got: %s", string(syncedAuto))
	}
	if !strings.Contains(string(syncedAuto), `vid_maxfps __REFRESH_RATE__`) {
		t.Errorf("expected __REFRESH_RATE__ token in synced autoexec, got: %s", string(syncedAuto))
	}

	syncedDSDA, err := os.ReadFile(filepath.Join(repoDir, "configs", "dsda-doom", "dsda-doom.cfg"))
	if err != nil {
		t.Fatalf("failed reading synced dsda-doom cfg: %v", err)
	}
	if !strings.Contains(string(syncedDSDA), `screen_resolution               "__RESOLUTION__"`) {
		t.Errorf("expected __RESOLUTION__ token in synced dsda-doom, got: %s", string(syncedDSDA))
	}
	if !strings.Contains(string(syncedDSDA), `snd_soundfont                   "__SOUNDFONT__"`) {
		t.Errorf("expected __SOUNDFONT__ token in synced dsda-doom, got: %s", string(syncedDSDA))
	}
}

func TestTemplateInvariants(t *testing.T) {
	t.Parallel()
	rootDir := filepath.Join("..", "..")

	pairs := []struct {
		name           string
		rootFile       string
		embeddedData   []byte
		requiredTokens []string
	}{
		{
			name:         "dsda-doom.cfg",
			rootFile:     filepath.Join(rootDir, "configs", "dsda-doom", "dsda-doom.cfg"),
			embeddedData: embeddedDSDADoom,
			requiredTokens: []string{
				"__RESOLUTION__",
				"__SOUNDFONT__",
				"sts_solid_bg_color              0",
				"render_doom_lightmaps           1",
				"gl_fade_mode                    1",
			},
		},
		{
			name:           "autoexec.cfg",
			rootFile:       filepath.Join(rootDir, "configs", "uzdoom", "autoexec.cfg"),
			embeddedData:   embeddedAutoexec,
			requiredTokens: []string{"__REFRESH_RATE__", "__SOUNDFONT__"},
		},
	}

	for _, p := range pairs {
		t.Run(p.name, func(t *testing.T) {
			t.Parallel()
			rootData, err := os.ReadFile(p.rootFile)
			if err != nil {
				t.Fatalf("reading %s: %v", p.rootFile, err)
			}

			if !bytes.Equal(rootData, p.embeddedData) {
				t.Errorf("%s and embedded %s do not match", p.rootFile, p.name)
			}
			for _, tok := range p.requiredTokens {
				if !strings.Contains(string(p.embeddedData), tok) {
					t.Errorf("%s missing required token %s", p.name, tok)
				}
			}
		})
	}
}

func TestDeployConfigsTo(t *testing.T) {
	t.Parallel()
	tmpDir := t.TempDir()

	paths := &config.Paths{
		BinDir:        filepath.Join(tmpDir, "bin"),
		WadsDir:       filepath.Join(tmpDir, "wads"),
		SoundFontsDir: filepath.Join(tmpDir, "soundfonts"),
		SoundFontFile: filepath.Join(tmpDir, "soundfonts", "GeneralUser-GS.sf2"),
		UZDoomDir:     filepath.Join(tmpDir, "uzdoom"),
		DSDADir:       filepath.Join(tmpDir, "dsda-doom"),
	}

	var buf bytes.Buffer
	if err := DeployConfigsTo(paths, &buf); err != nil {
		t.Fatalf("DeployConfigsTo failed: %v", err)
	}

	outStr := buf.String()
	if !strings.Contains(outStr, "Installed") {
		t.Errorf("expected output to contain 'Installed', got: %s", outStr)
	}

	autoexecPath := filepath.Join(paths.UZDoomDir, "autoexec.cfg")
	if _, err := os.Stat(autoexecPath); err != nil {
		t.Errorf("expected autoexec.cfg to exist: %v", err)
	}
}

func TestDeployConfigsWithOptions_PreservesExistingWhenNotForced(t *testing.T) {
	t.Parallel()
	tmpDir := t.TempDir()

	paths := &config.Paths{
		BinDir:        filepath.Join(tmpDir, "bin"),
		WadsDir:       filepath.Join(tmpDir, "wads"),
		SoundFontsDir: filepath.Join(tmpDir, "soundfonts"),
		SoundFontFile: filepath.Join(tmpDir, "soundfonts", "GeneralUser-GS.sf2"),
		UZDoomDir:     filepath.Join(tmpDir, "uzdoom"),
		DSDADir:       filepath.Join(tmpDir, "dsda-doom"),
	}

	if err := os.MkdirAll(paths.UZDoomDir, 0o755); err != nil {
		t.Fatal(err)
	}
	autoexecPath := filepath.Join(paths.UZDoomDir, "autoexec.cfg")
	if err := os.WriteFile(autoexecPath, []byte("custom-user-autoexec"), 0o644); err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	if err := DeployConfigsWithOptions(paths, false, &buf); err != nil {
		t.Fatalf("DeployConfigsWithOptions(force=false) failed: %v", err)
	}
	if !strings.Contains(buf.String(), "UZDoom config already installed") {
		t.Errorf("expected UZDoom config already installed message, got:\n%s", buf.String())
	}
	if !strings.Contains(buf.String(), "Installed DSDA-Doom config") {
		t.Errorf("expected DSDA-Doom config to be installed when missing, got:\n%s", buf.String())
	}
	gotAuto, err := os.ReadFile(autoexecPath)
	if err != nil || string(gotAuto) != "custom-user-autoexec" {
		t.Errorf("expected existing autoexec.cfg preserved when force=false, got %q (err=%v)", string(gotAuto), err)
	}

	buf.Reset()
	if err := DeployConfigsWithOptions(paths, true, &buf); err != nil {
		t.Fatalf("DeployConfigsWithOptions(force=true) failed: %v", err)
	}
	if !strings.Contains(buf.String(), "Backing up existing autoexec.cfg") {
		t.Errorf("expected backup message when force=true, got:\n%s", buf.String())
	}
	gotAutoForced, err := os.ReadFile(autoexecPath)
	if err != nil || string(gotAutoForced) == "custom-user-autoexec" {
		t.Errorf("expected autoexec.cfg overwritten when force=true")
	}
}

func TestRenderWindowsBackslashAndCRLFNormalization(t *testing.T) {
	t.Parallel()
	if got := RenderAutoexecWithRate(nil, 144); len(got) == 0 {
		t.Fatal("expected non-empty default render when paths == nil")
	}

	winPaths := &config.Paths{
		SoundFontFile: `D:\Games\Doom\soundfonts\GeneralUser-GS.sf2`,
	}
	renderedAuto := RenderAutoexecWithRate(winPaths, 165)
	if !strings.Contains(renderedAuto, `fluid_patchset "D:/Games/Doom/soundfonts/GeneralUser-GS.sf2"`) {
		t.Fatalf("expected forward-slash fluid_patchset on Windows, got:\n%s", renderedAuto)
	}
	if !strings.Contains(renderedAuto, "vid_preferbackend 1") {
		t.Errorf("expected vid_preferbackend 1 (Vulkan) in autoexec.cfg")
	}

	tmpDir := t.TempDir()
	paths := &config.Paths{
		SoundFontFile: filepath.Join(tmpDir, "sf", "GeneralUser-GS.sf2"),
		UZDoomDir:     filepath.Join(tmpDir, "uzdoom"),
		DSDADir:       filepath.Join(tmpDir, "dsda"),
	}
	if err := DeployConfigsWithDisplay(paths, "2560x1440", 144, true, io.Discard); err != nil {
		t.Fatalf("DeployConfigsWithDisplay: %v", err)
	}
	dsdaFile := filepath.Join(paths.DSDADir, "dsda-doom.cfg")
	rawLF, err := os.ReadFile(dsdaFile)
	if err != nil {
		t.Fatal(err)
	}
	rawCRLF := bytes.ReplaceAll(rawLF, []byte("\n"), []byte("\r\n"))
	if err := os.WriteFile(dsdaFile, rawCRLF, 0o644); err != nil {
		t.Fatal(err)
	}

	var diffBuf bytes.Buffer
	if hasDiff, err := DiffConfigsWithDisplay(paths, "2560x1440", 144, &diffBuf); err != nil || hasDiff {
		t.Fatalf("DiffConfigsWithDisplay = (%v, %v), want (false, nil)", hasDiff, err)
	}
	if !strings.Contains(diffBuf.String(), "dsda-doom.cfg is in sync with system") {
		t.Errorf("expected CRLF dsda-doom.cfg to report in sync, got:\n%s", diffBuf.String())
	}

	repoDir := filepath.Join(tmpDir, "repo")
	_ = os.MkdirAll(filepath.Join(repoDir, "configs", "uzdoom"), 0o755)
	_ = os.MkdirAll(filepath.Join(repoDir, "configs", "dsda-doom"), 0o755)
	if err := SyncConfigs(paths, repoDir, io.Discard); err != nil {
		t.Fatalf("SyncConfigs: %v", err)
	}
	syncedDSDA, err := os.ReadFile(filepath.Join(repoDir, "configs", "dsda-doom", "dsda-doom.cfg"))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(syncedDSDA, []byte("\r\n")) {
		t.Errorf("expected SyncConfigs to write LF-only template without CRLF")
	}
}

func TestUserPortOverlays_SaveDeployDiffResetAndSyncIsolation(t *testing.T) {
	t.Parallel()
	tmpDir := t.TempDir()

	paths := &config.Paths{
		BinDir:        filepath.Join(tmpDir, "bin"),
		WadsDir:       filepath.Join(tmpDir, "wads"),
		SoundFontsDir: filepath.Join(tmpDir, "soundfonts"),
		SoundFontFile: filepath.Join(tmpDir, "soundfonts", "GeneralUser-GS.sf2"),
		UZDoomDir:     filepath.Join(tmpDir, "uzdoom"),
		DSDADir:       filepath.Join(tmpDir, "dsda-doom"),
		PortCfgDir:    filepath.Join(tmpDir, "doom-cli", "portcfg"),
	}

	// 1. Deploy stock configs at 1920x1080 @ 60Hz
	if err := DeployConfigsWithDisplay(paths, "1920x1080", 60, true, io.Discard); err != nil {
		t.Fatalf("initial DeployConfigsWithDisplay: %v", err)
	}

	// 2. Simulate user customizing binds in-game (DSDA-Doom) and appending
	// binds in UZDoom autoexec.cfg
	dsdaFile := filepath.Join(paths.DSDADir, "dsda-doom.cfg")
	rawDSDA, err := os.ReadFile(dsdaFile)
	if err != nil {
		t.Fatal(err)
	}
	modDSDA := strings.Replace(
		string(rawDSDA),
		"input_turnleft                  172 -1 -1 | 101 -1 -1 | 101 -1 -1",
		"input_turnleft                  108 -1 -1 | 101 -1 -1 | 101 -1 -1",
		1,
	)
	modDSDA = strings.Replace(
		modDSDA,
		"input_fire                      157 0 22 | 157 0 22 | 157 0 22",
		"input_fire                      111,112 0 -1 | 157 0 22 | 157 0 22",
		1,
	)
	if err := os.WriteFile(dsdaFile, []byte(modDSDA), 0o644); err != nil {
		t.Fatal(err)
	}

	autoFile := filepath.Join(paths.UZDoomDir, "autoexec.cfg")
	rawAuto, err := os.ReadFile(autoFile)
	if err != nil {
		t.Fatal(err)
	}
	modAuto := string(rawAuto) + "\n// --- CAMERA CONTROLS ---\nbind \"l\" \"+left\"\nm_sensitivity_x 0.6\n"
	if err := os.WriteFile(autoFile, []byte(modAuto), 0o644); err != nil {
		t.Fatal(err)
	}

	// Verify LCS diff shows only the modified lines (not 400+ shifted lines on
	// an inserted line)
	var diffOut bytes.Buffer
	if hasDiff, err := DiffConfigsWithDisplay(paths, "1920x1080", 60, &diffOut); err != nil || !hasDiff {
		t.Fatalf("DiffConfigsWithDisplay before save = (%v, %v), want (true, nil)", hasDiff, err)
	}
	if strings.Contains(diffOut.String(), "more line differences") {
		t.Errorf("expected concise LCS diff without cascading shifts, got:\n%s", diffOut.String())
	}

	// 3. Save personal overrides via SaveUserConfigs
	var saveOut bytes.Buffer
	if err := SaveUserConfigs(paths, "all", &saveOut); err != nil {
		t.Fatalf("SaveUserConfigs: %v", err)
	}
	uzLines, dsdaKeys := UserOverlayCounts(paths)
	if uzLines != 2 || dsdaKeys != 2 {
		t.Fatalf("UserOverlayCounts = (%d, %d), want (2, 2)", uzLines, dsdaKeys)
	}

	// Verify saved overlay files exclude machine-specific resolution, refresh
	// rate, and SoundFont paths
	savedDSDAOv, err := os.ReadFile(filepath.Join(paths.PortCfgDir, "dsda-doom.cfg"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(savedDSDAOv), "screen_resolution") ||
		strings.Contains(string(savedDSDAOv), "snd_soundfont") ||
		strings.Contains(string(savedDSDAOv), "GeneralUser-GS.sf2") {
		t.Errorf("saved dsda-doom overlay leaked machine settings:\n%s", string(savedDSDAOv))
	}
	savedAutoOv, err := os.ReadFile(filepath.Join(paths.PortCfgDir, "autoexec.cfg"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(savedAutoOv), "vid_maxfps") ||
		strings.Contains(string(savedAutoOv), "fluid_patchset") {
		t.Errorf("saved autoexec overlay leaked machine settings:\n%s", string(savedAutoOv))
	}

	// 4. Redeploy on a new 4K 240Hz monitor with force=true: resolution updates
	// while personal binds survive!
	if err := DeployConfigsWithDisplay(paths, "3840x2160", 240, true, io.Discard); err != nil {
		t.Fatalf("redeploy on new monitor: %v", err)
	}
	redeployedDSDA, _ := os.ReadFile(dsdaFile)
	if !strings.Contains(string(redeployedDSDA), `screen_resolution               "3840x2160"`) ||
		!strings.Contains(string(redeployedDSDA), "input_turnleft                  108 -1 -1") {
		t.Errorf("expected 3840x2160 and preserved input_turnleft 108 after redeploy, got:\n%s", string(redeployedDSDA))
	}
	redeployedAuto, _ := os.ReadFile(autoFile)
	if !strings.Contains(string(redeployedAuto), "vid_maxfps 240") ||
		!strings.Contains(string(redeployedAuto), `bind "l" "+left"`) {
		t.Errorf("expected vid_maxfps 240 and preserved bind \"l\" after redeploy, got:\n%s", string(redeployedAuto))
	}

	diffOut.Reset()
	if hasDiff, err := DiffConfigsWithDisplay(paths, "3840x2160", 240, &diffOut); err != nil || hasDiff {
		t.Fatalf("DiffConfigsWithDisplay after redeploy = (%v, %v), want (false, nil)", hasDiff, err)
	}
	if strings.Count(diffOut.String(), "is in sync with system") != 2 {
		t.Errorf("expected both configs in sync with overlay active, got:\n%s", diffOut.String())
	}

	// 5. Maintainer SyncConfigs strips personal PortCfgDir overrides so repo
	// templates stay clean
	repoDir := filepath.Join(tmpDir, "repo")
	_ = os.MkdirAll(filepath.Join(repoDir, "configs", "uzdoom"), 0o755)
	_ = os.MkdirAll(filepath.Join(repoDir, "configs", "dsda-doom"), 0o755)
	if err := SyncConfigs(paths, repoDir, io.Discard); err != nil {
		t.Fatalf("SyncConfigs with active overlays: %v", err)
	}
	repoDSDA, _ := os.ReadFile(filepath.Join(repoDir, "configs", "dsda-doom", "dsda-doom.cfg"))
	if strings.Contains(string(repoDSDA), "input_turnleft                  108") {
		t.Errorf("SyncConfigs leaked personal DSDA-Doom bind into repo template")
	}
	repoAuto, _ := os.ReadFile(filepath.Join(repoDir, "configs", "uzdoom", "autoexec.cfg"))
	if strings.Contains(string(repoAuto), `bind "l" "+left"`) {
		t.Errorf("SyncConfigs leaked personal UZDoom bind into repo template")
	}

	// 6. ResetUserConfigs removes overlays and backups cleanly
	removed, err := ResetUserConfigs(paths, "all", io.Discard)
	if err != nil || !removed {
		t.Fatalf("ResetUserConfigs = (%v, %v), want (true, nil)", removed, err)
	}
	if uz, ds := UserOverlayCounts(paths); uz != 0 || ds != 0 {
		t.Errorf("expected (0, 0) overlay counts after reset, got (%d, %d)", uz, ds)
	}
}

func TestExtractDSDAUserDiffLastWinsAndSyncWhitespace(t *testing.T) {
	t.Parallel()
	base := "sfx_volume 8\nmusic_volume 12\n"
	live := "sfx_volume 4\nsfx_volume 8\nmusic_volume 5\nmusic_volume 9\n"
	diffs := extractDSDAUserDiff(base, live)
	if len(diffs) != 1 || !strings.Contains(diffs[0], "music_volume") || !strings.Contains(diffs[0], "9") {
		t.Fatalf("expected only last-wins music_volume 9, got %v", diffs)
	}

	tmpDir := t.TempDir()
	ovDir := filepath.Join(tmpDir, "portcfg")
	if err := os.MkdirAll(ovDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ovDir, "autoexec.cfg"), []byte("bind \"l\" \"+left\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	paths := &config.Paths{PortCfgDir: ovDir}
	liveAuto := "vid_maxfps 144\n\nbind \"l\" \"+left\"   \n"
	stripped := stripAutoexecOverlayForSync(liveAuto, paths)
	if strings.Contains(stripped, "bind") {
		t.Errorf("expected stripAutoexecOverlayForSync to remove overlay with trailing spaces, got %q", stripped)
	}

	// Unreadable overlay directory-as-file returns error instead of silently
	// deploying stock defaults.
	badOvDir := filepath.Join(tmpDir, "bad-portcfg")
	if err := os.MkdirAll(filepath.Join(badOvDir, "autoexec.cfg"), 0o755); err != nil {
		t.Fatal(err)
	}
	badPaths := &config.Paths{
		PortCfgDir:    badOvDir,
		UZDoomDir:     filepath.Join(tmpDir, "uzdoom"),
		DSDADir:       filepath.Join(tmpDir, "dsda"),
		SoundFontFile: filepath.Join(tmpDir, "sf.sf2"),
	}
	if _, err := RenderAutoexecWithRateE(badPaths, 60); err == nil {
		t.Fatal("expected RenderAutoexecWithRateE to fail on unreadable overlay path")
	}
}

func TestHardening_SanitizeDefaultsTargetsAndMissingDiff(t *testing.T) {
	t.Parallel()

	// SoundFont sanitization strips quotes, CR, LF, and NUL; defaults apply.
	dirtyPaths := &config.Paths{
		SoundFontFile: "C:\\sf\\\"bad\r\n\x00.sf2",
	}
	auto := RenderAutoexecWithRate(dirtyPaths, 0)
	if !strings.Contains(auto, "vid_maxfps 60") {
		t.Errorf("expected rate<=0 to default to 60 in autoexec.cfg")
	}
	if !strings.Contains(auto, `fluid_patchset "C:/sf/bad.sf2"`) {
		t.Errorf("expected sanitized fluid_patchset, got:\n%s", auto)
	}
	dsda := RenderDSDADoomWithRes(dirtyPaths, "")
	if !strings.Contains(dsda, `screen_resolution               "1920x1080"`) {
		t.Errorf("expected empty res to default to 1920x1080 in dsda-doom.cfg")
	}
	if !strings.Contains(dsda, `snd_soundfont                   "C:\sf\bad.sf2"`) {
		t.Errorf("expected sanitized snd_soundfont, got:\n%s", dsda)
	}

	// applyDSDAOverlay appends unknown keys; filterAutoexecOverlayLines trims blanks.
	appended := applyDSDAOverlay("sfx_volume 8\n", "custom_extra_key 42\n")
	if !strings.Contains(appended, "custom_extra_key") || !strings.Contains(appended, "42") {
		t.Errorf("expected applyDSDAOverlay to append new key, got:\n%s", appended)
	}
	kept := filterAutoexecOverlayLines("\n\n  bind \"k\" \"+left\"  \n\n")
	if len(kept) != 1 || kept[0] != "  bind \"k\" \"+left\"" {
		t.Errorf("unexpected filterAutoexecOverlayLines result: %q", kept)
	}

	// Single-target SaveUserConfigs / ResetUserConfigs and missing diff files.
	tmpDir := t.TempDir()
	paths := &config.Paths{
		SoundFontFile: filepath.Join(tmpDir, "GeneralUser-GS.sf2"),
		UZDoomDir:     filepath.Join(tmpDir, "uzdoom"),
		DSDADir:       filepath.Join(tmpDir, "dsda"),
		PortCfgDir:    filepath.Join(tmpDir, "portcfg"),
	}
	var diffBuf bytes.Buffer
	if hasDiff, err := DiffConfigsWithDisplay(paths, "1920x1080", 60, &diffBuf); err != nil || !hasDiff {
		t.Fatalf("DiffConfigsWithDisplay on missing files = (%v, %v), want (true, nil)", hasDiff, err)
	}
	if err := SaveUserConfigs(paths, "bogus", io.Discard); err == nil {
		t.Fatal("expected unknown target error from SaveUserConfigs")
	}
	if _, err := ResetUserConfigs(paths, "bogus", io.Discard); err == nil {
		t.Fatal("expected unknown target error from ResetUserConfigs")
	}
	if removed, err := ResetUserConfigs(paths, "all", io.Discard); err != nil || removed {
		t.Fatalf("ResetUserConfigs on empty dir = (%v, %v), want (false, nil)", removed, err)
	}

	if err := DeployConfigsWithDisplay(paths, "1920x1080", 60, true, io.Discard); err != nil {
		t.Fatal(err)
	}
	autoPath := filepath.Join(paths.UZDoomDir, "autoexec.cfg")
	rawAuto, _ := os.ReadFile(autoPath)
	_ = os.WriteFile(autoPath, append(rawAuto, []byte("\nbind \"k\" \"+left\"\n")...), 0o644)

	var out bytes.Buffer
	if err := SaveUserConfigs(paths, "uzdoom", &out); err != nil {
		t.Fatalf("SaveUserConfigs(uzdoom) failed: %v", err)
	}
	if !strings.Contains(out.String(), "1 UZDoom override line") {
		t.Errorf("expected singular '1 UZDoom override line', got %q", out.String())
	}

	// Revert live autoexec.cfg to stock defaults; SaveUserConfigs clears overlay.
	_ = os.WriteFile(autoPath, rawAuto, 0o644)
	out.Reset()
	if err := SaveUserConfigs(paths, "uzdoom", &out); err != nil {
		t.Fatalf("SaveUserConfigs(uzdoom reset) failed: %v", err)
	}
	if !strings.Contains(out.String(), "Cleared") {
		t.Errorf("expected overlay cleared message, got %q", out.String())
	}

	// DSDA single-key singular message.
	dsdaPath := filepath.Join(paths.DSDADir, "dsda-doom.cfg")
	rawDSDA, _ := os.ReadFile(dsdaPath)
	_ = os.WriteFile(dsdaPath, append(rawDSDA, []byte("\nmy_single_key 7\n")...), 0o644)
	out.Reset()
	if err := SaveUserConfigs(paths, "dsda-doom", &out); err != nil {
		t.Fatalf("SaveUserConfigs(dsda-doom) failed: %v", err)
	}
	if !strings.Contains(out.String(), "1 DSDA-Doom override key") {
		t.Errorf("expected singular '1 DSDA-Doom override key', got %q", out.String())
	}
}

func TestComputeLineDiff(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		exp  []string
		act  []string
		want []diffEdit
	}{
		{
			name: "identical",
			exp:  []string{"a", "b", "c"},
			act:  []string{"a", "b", "c"},
			want: nil,
		},
		{
			name: "single replacement emits delete before insert",
			exp:  []string{"a", "old", "c"},
			act:  []string{"a", "new", "c"},
			want: []diffEdit{{op: '-', line: "old"}, {op: '+', line: "new"}},
		},
		{
			name: "insert at front and middle",
			exp:  []string{"a", "c"},
			act:  []string{"0", "a", "b", "c"},
			want: []diffEdit{{op: '+', line: "0"}, {op: '+', line: "b"}},
		},
		{
			name: "delete from front and end",
			exp:  []string{"x", "a", "b", "y"},
			act:  []string{"a", "b"},
			want: []diffEdit{{op: '-', line: "x"}, {op: '-', line: "y"}},
		},
		{
			name: "lcs picks longer common subsequence",
			exp:  []string{"a", "b", "c", "d"},
			act:  []string{"b", "c", "e", "d"},
			want: []diffEdit{{op: '-', line: "a"}, {op: '+', line: "e"}},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := computeLineDiff(tc.exp, tc.act)
			if len(got) != len(tc.want) {
				t.Fatalf("computeLineDiff = %+v, want %+v", got, tc.want)
			}
			for i := range tc.want {
				if got[i] != tc.want[i] {
					t.Fatalf("edit[%d] = %+v, want %+v (full=%+v)", i, got[i], tc.want[i], got)
				}
			}
		})
	}
}
