package wad

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/lock14/doom-cli/internal/catalog"
	"github.com/lock14/doom-cli/internal/fsutil"
)

// UninstallPreset removes preset-exclusive PWAD, PK3, DeHackEd, and companion
// README files (along with any .bak.* backups) from primaryWadsDir while
// protecting base IWADs, assets shared by other presets in cat, and files
// residing in secondary read-only extraWadRoots.
func UninstallPreset(
	p catalog.Preset,
	cat *catalog.Catalog,
	primaryWadsDir string,
	extraWadRoots []string,
	out io.Writer,
) (int, error) {
	if out == nil {
		out = io.Discard
	}
	if !p.HasRequiredFiles() {
		return 0, fmt.Errorf(
			"preset %q is a base IWAD game (%s); base IWADs are protected from 'doom wads uninstall'",
			p.Name,
			p.IWAD,
		)
	}
	if strings.TrimSpace(primaryWadsDir) == "" {
		return 0, errors.New("primary WADs directory is not configured")
	}

	sharedNorms := collectSharedFileNorms(p, cat)
	roots := append([]string{primaryWadsDir}, extraWadRoots...)
	idx := catalog.NewDirIndex(roots...).WithCatalog(cat).WithPresets(p)

	var candidates []string
	seen := make(map[string]bool)
	addCandidate := func(cand string) {
		clean := filepath.Clean(cand)
		if clean == "" || seen[clean] {
			return
		}
		seen[clean] = true
		candidates = append(candidates, clean)
	}

	var exclusiveReadme string
	if readmePath, ok := idx.ResolveReadme(p); ok {
		if !isSharedReadme(p, readmePath, cat, idx) {
			exclusiveReadme = readmePath
		}
	}

	for _, f := range p.Files {
		if catalog.IsIWADName(f.Name) {
			continue
		}
		baseNorm := catalog.NormalizeFilename(catalog.SlashBase(f.Name))
		if baseNorm == "" || sharedNorms[baseNorm] {
			continue
		}
		resolvedPath, ok := idx.ResolveFileSpec(f)
		if !ok {
			continue
		}
		resBase := filepath.Base(resolvedPath)
		resNorm := catalog.NormalizeFilename(resBase)
		if catalog.IsIWADName(resBase) || sharedNorms[resNorm] {
			continue
		}
		addCandidate(resolvedPath)
	}

	if exclusiveReadme != "" {
		addCandidate(exclusiveReadme)
	}

	cleanPrimary := filepath.Clean(primaryWadsDir)
	realPrimary := cleanPrimary
	if resolved, evalErr := filepath.EvalSymlinks(cleanPrimary); evalErr == nil {
		realPrimary = filepath.Clean(resolved)
	}
	primaryRoot, openRootErr := os.OpenRoot(realPrimary)
	if openRootErr != nil && !os.IsNotExist(openRootErr) {
		return 0, openRootErr
	}
	if primaryRoot != nil {
		defer func() { _ = primaryRoot.Close() }()
	}

	removed := 0
	readOnlySkipped := 0
	for _, cand := range candidates {
		rel, contained, isSymlink := containedRelPath(cand, realPrimary)
		if isSymlink {
			fmt.Fprintf(out, "ℹ Skipping %s (symlink protected from uninstall)\n", cand)
			readOnlySkipped++
			continue
		}
		if !contained || primaryRoot == nil {
			fmt.Fprintf(out, "ℹ Skipping %s (located in secondary read-only WAD directory)\n", cand)
			readOnlySkipped++
			continue
		}
		fi, statErr := primaryRoot.Lstat(rel)
		if statErr != nil {
			if os.IsNotExist(statErr) {
				continue
			}
			return removed, statErr
		}
		if fi.IsDir() || fi.Mode()&os.ModeSymlink != 0 {
			fmt.Fprintf(out, "ℹ Skipping %s (symlink protected from uninstall)\n", cand)
			readOnlySkipped++
			continue
		}
		if err := primaryRoot.Remove(rel); err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return removed, err
		}
		fsutil.RemoveBackups(filepath.Join(realPrimary, rel))
		parentRel := filepath.Dir(rel)
		if parentRel != "." && parentRel != "" {
			_ = primaryRoot.Remove(parentRel)
		}
		fmt.Fprintf(out, "✓ Removed %s\n", cand)
		removed++
	}

	if removed == 0 {
		if readOnlySkipped > 0 {
			return 0, fmt.Errorf("cannot uninstall %s: files reside in read-only wads-dirs", p.Name)
		}
		fmt.Fprintf(out, "ℹ %s is not installed in %s\n", p.Name, primaryWadsDir)
		return 0, nil
	}

	noun := "files"
	if removed == 1 {
		noun = "file"
	}
	fmt.Fprintf(out, "✓ Uninstalled %s (%d %s removed)\n", p.Name, removed, noun)
	return removed, nil
}

func collectSharedFileNorms(target catalog.Preset, cat *catalog.Catalog) map[string]bool {
	shared := make(map[string]bool)
	add := func(raw string) {
		norm := catalog.NormalizeFilename(catalog.SlashBase(raw))
		if norm != "" {
			shared[norm] = true
		}
	}
	add(target.IWAD)
	if cat == nil {
		add("idkfa 2024.wad")
		add("VOICES.WAD")
		return shared
	}
	for _, other := range cat.Presets {
		if isSamePresetIdentity(target, other) {
			continue
		}
		add(other.IWAD)
		for _, f := range other.Files {
			add(f.Name)
			for _, al := range f.Aliases {
				add(al)
			}
		}
	}
	return shared
}

func isSamePresetIdentity(a, b catalog.Preset) bool {
	if a.ID != "" && b.ID != "" {
		return strings.EqualFold(a.ID, b.ID)
	}
	return strings.EqualFold(a.Name, b.Name)
}

func isSharedReadme(
	target catalog.Preset,
	readmePath string,
	cat *catalog.Catalog,
	idx *catalog.DirIndex,
) bool {
	base := filepath.Base(readmePath)
	normBase := catalog.NormalizeFilename(base)
	iwadStem := strings.TrimSuffix(
		catalog.SlashBase(target.IWAD),
		filepath.Ext(catalog.SlashBase(target.IWAD)),
	)
	if iwadStem != "" && normBase == catalog.NormalizeFilename(iwadStem+".txt") {
		return true
	}
	if cat == nil || idx == nil {
		return false
	}
	cleanReadme := filepath.Clean(readmePath)
	readmeInfo, readmeInfoErr := os.Stat(cleanReadme)
	for _, other := range cat.Presets {
		if isSamePresetIdentity(target, other) {
			continue
		}
		otherReadme, ok := idx.ResolveReadme(other)
		if !ok {
			continue
		}
		cleanOther := filepath.Clean(otherReadme)
		if cleanOther == cleanReadme {
			return true
		}
		if readmeInfoErr == nil {
			if otherInfo, err := os.Stat(cleanOther); err == nil && os.SameFile(readmeInfo, otherInfo) {
				return true
			}
		}
	}
	return false
}

func containedRelPath(filePath, realPrimary string) (rel string, contained, isSymlink bool) {
	fi, err := os.Lstat(filePath)
	if err != nil {
		return "", false, false
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		return "", false, true
	}
	if fi.IsDir() {
		return "", false, false
	}
	realParent, evalErr := filepath.EvalSymlinks(filepath.Dir(filePath))
	if evalErr != nil {
		return "", false, false
	}
	resolved := filepath.Join(filepath.Clean(realParent), filepath.Base(filePath))
	rel, err = filepath.Rel(realPrimary, resolved)
	if err != nil || rel == "." || rel == ".." ||
		strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false, false
	}
	return rel, true, false
}
