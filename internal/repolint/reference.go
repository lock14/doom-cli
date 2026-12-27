package repolint

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/lock14/doom-cli/internal/catalog"
	"github.com/lock14/doom-cli/internal/fsutil"
)

var presetTableRegex = regexp.MustCompile(
	`(?i)(## Preconfigured presets\r?\n\r?\n[\s\S]+?\r?\n\r?\n)` +
		`(\|(?:[^\n]*\n)*\|[^\n]*)(\r?\n\r?\n(?:---|## )|\r?\n*$)`,
)

func escapeTableCell(s string) string {
	clean := strings.ReplaceAll(s, "\r\n", " ")
	clean = strings.ReplaceAll(clean, "\n", " ")
	return strings.ReplaceAll(clean, "|", `\|`)
}

// GeneratePresetTable constructs the curated preset markdown table for
// docs/reference.md using each preset's resolved engine display name, genre,
// difficulty, quality, and primary link.
func GeneratePresetTable(cat *catalog.Catalog) string {
	lines := []string{
		"| Megawad or expansion | Engine | Genre | Difficulty | Quality | Compatibility and details |",
		"| :--- | :--- | :--- | :--- | :--- | :--- |",
	}
	if cat == nil {
		return strings.Join(lines, "\n")
	}
	for _, p := range cat.Presets {
		if p.IsCustom() {
			continue
		}
		nameCell := escapeTableCell(p.Name)
		if primaryURL := p.PrimaryURL(); primaryURL != "" {
			nameCell = fmt.Sprintf("[%s](%s)", escapeTableCell(p.Name), primaryURL)
		}
		engDisplay := escapeTableCell(cat.EngineDisplayName(p.Engine))
		lines = append(
			lines,
			fmt.Sprintf(
				"| %s | %s | %s | %s | %s | %s |",
				nameCell,
				engDisplay,
				escapeTableCell(p.Genre),
				escapeTableCell(p.Difficulty),
				escapeTableCell(p.Quality),
				escapeTableCell(p.Description),
			),
		)
	}
	return strings.Join(lines, "\n")
}

// SyncReferenceDoc compiles on-disk catalog/*.json in rootDir into the
// docs/reference.md preset table.
func SyncReferenceDoc(rootDir string) error {
	if strings.TrimSpace(rootDir) == "" {
		rootDir = "."
	}
	catalogDir := filepath.Join(rootDir, "catalog")
	cat, err := catalog.LoadFromDir(catalogDir)
	if err != nil {
		return fmt.Errorf("loading curated catalog from %s: %w", catalogDir, err)
	}

	refFile := filepath.Join(rootDir, "docs", "reference.md")
	content, err := os.ReadFile(refFile)
	if err != nil {
		return err
	}

	text := string(content)
	loc := presetTableRegex.FindStringSubmatchIndex(text)
	if loc == nil {
		return fmt.Errorf("could not locate '## Preconfigured presets' table in %s", refFile)
	}

	table := GeneratePresetTable(cat)
	updated := text[:loc[4]] + table + text[loc[5]:]
	_, err = fsutil.WriteFileAtomic(refFile, []byte(updated), 0o644)
	if err == nil {
		fsutil.RemoveBackups(refFile)
	}
	return err
}
