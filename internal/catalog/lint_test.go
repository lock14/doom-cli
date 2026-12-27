package catalog

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLintUserDir_AllowsPersonalPathsAndCatchesErrors(t *testing.T) {
	t.Parallel()
	userDir := t.TempDir()
	personalBin := "/home/" + "alice/bin/woof"

	validEng := `{
  "schema-version": 1,
  "kind": "engine",
  "id": "woof",
  "display-name": "Woof!",
  "args-style": "boom",
  "binary": "` + personalBin + `"
}`
	if err := os.WriteFile(filepath.Join(userDir, "engine.woof.json"), []byte(validEng), 0o644); err != nil {
		t.Fatal(err)
	}

	diags, err := LintUserDir(nil, userDir)
	if err != nil {
		t.Fatalf("LintUserDir: %v", err)
	}
	if HasErrors(diags) {
		t.Fatalf("expected user personal path to be allowed in catalog.d, got %v", diags)
	}

	badCrossKind := `{
  "schema-version": 1,
  "kind": "override",
  "target": {"kind": "engine", "id": "dsda-doom"},
  "set": {"iwad": "DOOM2.WAD"}
}`
	if err := os.WriteFile(
		filepath.Join(userDir, "override.engine.dsda-doom.json"),
		[]byte(badCrossKind),
		0o644,
	); err != nil {
		t.Fatal(err)
	}

	diags, err = LintUserDir(nil, userDir)
	if err != nil {
		t.Fatalf("LintUserDir(bad): %v", err)
	}
	if !HasErrors(diags) {
		t.Fatal("expected error for cross-kind override field")
	}
	var joined strings.Builder
	for _, d := range diags {
		joined.WriteString(d.String() + "\n")
	}
	if !strings.Contains(joined.String(), "cannot set preset-only fields") {
		t.Errorf("expected cross-kind error message, got:\n%s", joined.String())
	}
}
