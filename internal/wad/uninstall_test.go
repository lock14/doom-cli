package wad

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lock14/doom-cli/internal/catalog"
)

func TestUninstallPreset_Hardening(t *testing.T) {
	t.Parallel()
	wadsDir := t.TempDir()

	p := catalog.Preset{
		ID:     "solo-map",
		Name:   "Solo Map",
		Engine: "dsda-doom",
		IWAD:   "DOOM2.WAD",
		Files:  []catalog.FileSpec{{Name: "solo.wad"}},
	}
	other := catalog.Preset{
		ID:     "other-map",
		Name:   "Other Map",
		Engine: "dsda-doom",
		IWAD:   "DOOM2.WAD",
		Files:  []catalog.FileSpec{{Name: "other.wad"}},
	}
	cat := &catalog.Catalog{Presets: []catalog.Preset{p, other}}

	// Empty primaryWadsDir fails explicitly.
	if _, err := UninstallPreset(p, cat, "   ", nil, nil); err == nil {
		t.Fatal("expected error for blank primaryWadsDir")
	}

	// Symlinked PWAD inside primaryWadsDir is protected.
	realDir := t.TempDir()
	realWad := filepath.Join(realDir, "solo.wad")
	if err := os.WriteFile(realWad, []byte("target"), 0o644); err != nil {
		t.Fatal(err)
	}
	linkPath := filepath.Join(wadsDir, "solo.wad")
	if err := os.Symlink(realWad, linkPath); err != nil {
		t.Skipf("os.Symlink unavailable: %v", err)
	}
	var out bytes.Buffer
	if _, err := UninstallPreset(p, cat, wadsDir, nil, &out); err == nil {
		t.Fatal("expected UninstallPreset to refuse deleting symlinked PWAD")
	}
	if _, err := os.Stat(realWad); err != nil {
		t.Fatalf("symlink target %s was unexpectedly deleted: %v", realWad, err)
	}
	if err := os.Remove(linkPath); err != nil {
		t.Fatal(err)
	}

	// Shared README is preserved when uninstalling exactly 1 exclusive file.
	soloPath := filepath.Join(wadsDir, "solo.wad")
	otherPath := filepath.Join(wadsDir, "other.wad")
	sharedReadme := filepath.Join(wadsDir, "solo.txt")
	for _, f := range []string{soloPath, otherPath, sharedReadme} {
		if err := os.WriteFile(f, []byte("data"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	catShared := &catalog.Catalog{
		Presets: []catalog.Preset{
			p,
			{
				ID:     "other-map",
				Name:   "Solo",
				Engine: "dsda-doom",
				IWAD:   "DOOM2.WAD",
				Files:  []catalog.FileSpec{{Name: "other.wad"}},
			},
		},
	}
	out.Reset()
	removed, err := UninstallPreset(p, catShared, wadsDir, nil, &out)
	if err != nil || removed != 1 {
		t.Fatalf("UninstallPreset = (%d, %v), want (1, nil); out:\n%s", removed, err, out.String())
	}
	if !strings.Contains(out.String(), "1 file removed") {
		t.Errorf("expected singular '1 file removed', got:\n%s", out.String())
	}
	if _, err := os.Stat(sharedReadme); err != nil {
		t.Errorf("expected shared readme %s to be preserved: %v", sharedReadme, err)
	}
}

func TestIsSkippableZipEntry(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, name := range []string{"dir/", "../evil.wad", "sub/../../evil.wad", "good.wad"} {
		if _, err := zw.Create(name); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatal(err)
	}
	wantSkip := map[string]bool{
		"dir/":               true,
		"../evil.wad":        true,
		"sub/../../evil.wad": true,
		"good.wad":           false,
	}
	for _, zf := range zr.File {
		if got := isSkippableZipEntry(zf); got != wantSkip[zf.Name] {
			t.Errorf("isSkippableZipEntry(%q) = %v, want %v", zf.Name, got, wantSkip[zf.Name])
		}
	}
}
