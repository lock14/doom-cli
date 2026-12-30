package wad

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/lock14/doom-cli/internal/catalog"
)

func FuzzExtractFromZip(f *testing.F) {
	f.Add("map.wad", "map.wad", "PWAD-DATA")
	f.Add("../evil.wad", "evil.wad", "BAD")
	f.Add("sub/../../escape.wad", "escape.wad", "BAD")
	f.Add("sub/cool_map.wad", "cool_map.wad", "OK")
	f.Add(`C:\evil.wad`, "evil.wad", "BAD")
	f.Add("CON.wad", "CON.wad", "BAD")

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
