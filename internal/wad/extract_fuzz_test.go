package wad

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/lock14/doom-cli/internal/catalog"
)

var extractZipFuzzSeeds = []struct {
	entryName    string
	expectedName string
	content      string
}{
	{"map.wad", "map.wad", "PWAD-DATA"},
	{"../evil.wad", "evil.wad", "BAD"},
	{"sub/../../escape.wad", "escape.wad", "BAD"},
	{"sub/cool_map.wad", "cool_map.wad", "OK"},
	{`C:\evil.wad`, "evil.wad", "BAD"},
	{"CON.wad", "CON.wad", "BAD"},
}

func FuzzExtractFromZip(f *testing.F) {
	for _, s := range extractZipFuzzSeeds {
		f.Add(s.entryName, s.expectedName, s.content)
	}

	f.Fuzz(func(t *testing.T, entryName, expectedName, content string) {
		if len(entryName) > 256 || len(expectedName) > 256 || len(content) > 4096 {
			return
		}
		_ = zipBase(entryName)
		_ = readmeDestName(entryName, []string{expectedName}, nil, nil)

		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		if w, err := zw.Create(entryName); err == nil {
			_, _ = w.Write([]byte(content))
		}
		if rw, err := zw.Create("readme.txt"); err == nil {
			_, _ = rw.Write([]byte("sample readme"))
		}
		if err := zw.Close(); err != nil {
			return
		}

		parent := t.TempDir()
		zipPath := filepath.Join(parent, "test.zip")
		if err := os.WriteFile(zipPath, buf.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		wadsDir := filepath.Join(parent, "wads")
		dl := NewDownloader([]string{wadsDir}, false, nil)
		_ = dl.extractFromZip(zipPath, []string{expectedName}, catalog.Preset{Name: "Fuzz"})

		entries, err := os.ReadDir(parent)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			if e.Name() != "test.zip" && e.Name() != "wads" {
				t.Fatalf("extractFromZip escaped wadsDir and created %q in parent", e.Name())
			}
		}
	})
}

func TestFuzzExtractFromZip_SeedReachability(t *testing.T) {
	t.Parallel()

	var sawExtracted, sawRejected bool
	for _, s := range extractZipFuzzSeeds {
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		w, err := zw.Create(s.entryName)
		if err != nil {
			t.Fatalf("create zip entry %q: %v", s.entryName, err)
		}
		if _, err := w.Write([]byte(s.content)); err != nil {
			t.Fatalf("write zip entry %q: %v", s.entryName, err)
		}
		if err := zw.Close(); err != nil {
			t.Fatalf("close zip: %v", err)
		}

		parent := t.TempDir()
		zipPath := filepath.Join(parent, "test.zip")
		if err := os.WriteFile(zipPath, buf.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		wadsDir := filepath.Join(parent, "wads")
		dl := NewDownloader([]string{wadsDir}, false, nil)
		if err := dl.extractFromZip(zipPath, []string{s.expectedName}, catalog.Preset{Name: "Seed"}); err != nil {
			sawRejected = true
		} else {
			if _, statErr := os.Stat(filepath.Join(wadsDir, s.expectedName)); statErr == nil {
				sawExtracted = true
			} else {
				sawRejected = true
			}
		}
		entries, err := os.ReadDir(parent)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			if e.Name() != "test.zip" && e.Name() != "wads" {
				t.Fatalf("extractFromZip escaped wadsDir and created %q in parent", e.Name())
			}
		}
	}
	if !sawExtracted || !sawRejected {
		t.Fatalf("extractZipFuzzSeeds coverage incomplete: extracted=%v rejected=%v", sawExtracted, sawRejected)
	}
}
