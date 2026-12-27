package catalog

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/lock14/doom-cli/internal/fsutil"
)

// HasErrors reports whether any diagnostic in diags has severity "error".
func HasErrors(diags []Diagnostic) bool {
	for _, d := range diags {
		if d.Severity == "error" {
			return true
		}
	}
	return false
}

// LintUserDir validates user-layer entities and overrides in userDir against
// curated (or the embedded curated catalog when nil). Unlike repository lint,
// LintUserDir allows personal absolute paths inside user-owned catalog.d files.
func LintUserDir(curated *Catalog, userDir string) ([]Diagnostic, error) {
	if strings.TrimSpace(userDir) == "" {
		return nil, nil
	}
	info, err := os.Stat(userDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%s is not a directory", userDir)
	}
	if curated == nil {
		curated, err = LoadCurated()
		if err != nil {
			return nil, err
		}
	}

	userEnts, diags, _ := ScanFS(os.DirFS(userDir), ScanOptions{
		DisplayPrefix:      filepath.ToSlash(userDir),
		Strict:             false,
		CheckPersonalPaths: false,
		Severity:           "error",
	})

	addErr := func(where, format string, a ...any) {
		diags = append(diags, Diagnostic{
			Path:     where,
			Severity: "error",
			Message:  fmt.Sprintf(format, a...),
		})
	}

	engineIDs := make(map[string]string)
	presetIDs := make(map[string]string)
	presetIWADs := make(map[string]string)
	canonicalFiles := make(map[string]string)
	fileAliasTargets := make(map[string]string)

	for id, eng := range curated.Engines {
		engineIDs[id] = "curated:" + id
		for _, al := range eng.Aliases {
			engineIDs[strings.ToLower(strings.TrimSpace(al))] = "curated:" + id
		}
	}
	for _, p := range curated.Presets {
		presetIDs[p.ID] = "curated:" + p.ID
		presetIWADs[p.ID] = p.IWAD
		for _, f := range p.Files {
			base := SlashBase(f.Name)
			if norm := NormalizeFilename(base); norm != "" {
				if _, exists := canonicalFiles[norm]; !exists {
					canonicalFiles[norm] = base
				}
			}
		}
	}

	for _, ent := range userEnts {
		if ent.Preset == nil {
			continue
		}
		for _, f := range ent.Preset.Files {
			base := SlashBase(f.Name)
			if norm := NormalizeFilename(base); norm != "" {
				if _, exists := canonicalFiles[norm]; !exists {
					canonicalFiles[norm] = base
				}
			}
		}
	}

	validateFiles := func(where, ownerID, iwad string, files []FileSpec) {
		iwadNorm := NormalizeFilename(SlashBase(iwad))
		for _, f := range files {
			if strings.TrimSpace(f.Name) == "" {
				addErr(where, "preset %s has an empty file name", ownerID)
				continue
			}
			if f.Disabled && !f.Optional {
				addErr(where, "preset %s file %q cannot set disabled without optional", ownerID, f.Name)
			}
			if _, err := fsutil.CleanRel(strings.TrimSpace(f.Name)); err != nil {
				addErr(where, "preset %s file %q has invalid relative path: %v", ownerID, f.Name, err)
			}
			fileNorm := NormalizeFilename(SlashBase(f.Name))
			if iwadNorm != "" && fileNorm == iwadNorm {
				addErr(where, "iwad %q must not be repeated in files", iwad)
			}
			seenAliases := make(map[string]bool)
			for _, al := range f.Aliases {
				trimmedAl := strings.TrimSpace(al)
				if trimmedAl == "" {
					addErr(where, "file %s has an empty alias", f.Name)
					continue
				}
				if strings.ContainsAny(trimmedAl, `/\`) {
					addErr(where, "file %s alias %q must not contain path separators", f.Name, al)
					continue
				}
				alNorm := NormalizeFilename(trimmedAl)
				if (iwadNorm != "" && alNorm == iwadNorm) || IsIWADName(trimmedAl) {
					matchedIWAD := iwad
					if matchedIWAD == "" || alNorm != iwadNorm {
						matchedIWAD = trimmedAl
					}
					addErr(where, "file %s alias %q must not match iwad %q", f.Name, al, matchedIWAD)
				}
				if alNorm == fileNorm {
					addErr(where, "file %s alias %q is redundant with normalized filename", f.Name, al)
				}
				if seenAliases[alNorm] {
					addErr(where, "file %s has duplicate normalized alias %q", f.Name, al)
				}
				seenAliases[alNorm] = true
				if canonName, exists := canonicalFiles[alNorm]; exists && alNorm != fileNorm {
					addErr(where, "file %s alias %q conflicts with canonical target %q", f.Name, al, canonName)
				} else if prevTarget, exists := fileAliasTargets[alNorm]; exists && prevTarget != fileNorm {
					addErr(where, "file %s alias %q conflicts with canonical target %q", f.Name, al, prevTarget)
				} else {
					fileAliasTargets[alNorm] = fileNorm
				}
			}
		}
	}

	for _, ent := range userEnts {
		if ent.Engine == nil {
			continue
		}
		eng := ent.Engine
		where := ent.Path
		if prev, exists := engineIDs[eng.ID]; exists {
			addErr(where, "duplicate or conflicting engine id %q (already in %s)", eng.ID, prev)
		}
		engineIDs[eng.ID] = where
		if disp := strings.TrimSpace(eng.DisplayName); disp != "" {
			if existing, ok := curated.FindEngine(disp); ok && existing.Layer == LayerCurated {
				addErr(where, "engine display-name %q conflicts with curated engine %q", disp, existing.ID)
			}
		}
		for _, al := range eng.Aliases {
			cleanAl := strings.ToLower(strings.TrimSpace(al))
			if prev, exists := engineIDs[cleanAl]; exists && prev != where {
				addErr(where, "engine alias %q conflicts with %s", al, prev)
			}
			engineIDs[cleanAl] = where
		}
		if eng.Install != nil {
			for plat, pr := range eng.Install.Platforms {
				if !strings.Contains(plat, "/") {
					addErr(where, "invalid platform key %q (want goos/goarch)", plat)
				}
				for _, pat := range pr.Assets {
					if _, err := regexp.Compile(pat); err != nil {
						addErr(where, "invalid asset regex %q for %s: %v", pat, plat, err)
					}
				}
				if pr.Pinned != nil {
					if !strings.HasPrefix(pr.Pinned.URL, "https://") {
						addErr(where, "pinned URL for %s must start with https://", plat)
					}
					if err := ValidateSHA256(pr.Pinned.SHA256); err != nil {
						addErr(where, "pinned sha256 for %s: %v", plat, err)
					}
				}
			}
		}
	}

	for _, ent := range userEnts {
		if ent.Preset == nil {
			continue
		}
		p := ent.Preset
		where := ent.Path
		if prev, exists := presetIDs[p.ID]; exists {
			addErr(where, "duplicate or conflicting preset id %q (already in %s)", p.ID, prev)
		}
		presetIDs[p.ID] = where
		presetIWADs[p.ID] = p.IWAD

		if _, ok := engineIDs[strings.ToLower(strings.TrimSpace(p.Engine))]; !ok {
			addErr(where, "preset %s references unknown engine %q", p.ID, p.Engine)
		}
		for eaKey := range p.EngineArgs {
			if _, ok := engineIDs[strings.ToLower(strings.TrimSpace(eaKey))]; !ok {
				addErr(where, "preset %s engine-args references unknown engine %q", p.ID, eaKey)
			}
		}
		validateFiles(where, p.ID, p.IWAD, p.Files)
		for _, s := range p.Sources {
			if !strings.HasPrefix(s.URL, "https://") {
				addErr(where, "source URL %q must use https://", s.URL)
			}
			if !IsSupportedSourceURL(s.URL) {
				addErr(where, "source URL %q must end with .zip, .wad, or .pk3", s.URL)
			}
			if err := ValidateSHA256(s.SHA256); err != nil {
				addErr(where, "source %s: %v", s.URL, err)
			}
		}
	}

	for _, ent := range userEnts {
		if ent.Override == nil {
			continue
		}
		ov := ent.Override
		where := ent.Path
		switch ov.Target.Kind {
		case KindPreset:
			if _, ok := presetIDs[ov.Target.ID]; !ok {
				addErr(where, "override target preset/%s does not exist", ov.Target.ID)
			}
			ovIWAD := presetIWADs[ov.Target.ID]
			if ov.Set != nil {
				if ov.Set.IWAD != nil && *ov.Set.IWAD != "" {
					ovIWAD = *ov.Set.IWAD
				}
				if ov.Set.Files != nil {
					validateFiles(where, ov.Target.ID, ovIWAD, *ov.Set.Files)
				}
			}
			if len(ov.AppendFiles) > 0 {
				validateFiles(where, ov.Target.ID, ovIWAD, ov.AppendFiles)
			}
			for _, inc := range ov.IncludeFiles {
				if strings.TrimSpace(inc) == "" {
					addErr(where, "preset %s has an empty include-files entry", ov.Target.ID)
				}
			}
			for _, ex := range ov.ExcludeFiles {
				if strings.TrimSpace(ex) == "" {
					addErr(where, "preset %s has an empty exclude-files entry", ov.Target.ID)
				}
			}
			for eaKey := range ov.AppendEngineArgs {
				if _, ok := engineIDs[strings.ToLower(strings.TrimSpace(eaKey))]; !ok {
					addErr(
						where,
						"override preset %s append-engine-args references unknown engine %q",
						ov.Target.ID, eaKey,
					)
				}
			}
		case KindEngine:
			if _, ok := engineIDs[ov.Target.ID]; !ok {
				addErr(where, "override target engine/%s does not exist", ov.Target.ID)
			}
		}
		if ov.Set != nil && ov.Set.Engine != nil && *ov.Set.Engine != "" {
			if _, ok := engineIDs[strings.ToLower(strings.TrimSpace(*ov.Set.Engine))]; !ok {
				addErr(where, "override engine %q does not exist", *ov.Set.Engine)
			}
		}
		if ov.Set != nil && ov.Set.EngineArgs != nil {
			for eaKey := range *ov.Set.EngineArgs {
				if _, ok := engineIDs[strings.ToLower(strings.TrimSpace(eaKey))]; !ok {
					addErr(where, "override engine-args references unknown engine %q", eaKey)
				}
			}
		}
	}

	sort.SliceStable(diags, func(i, j int) bool {
		if diags[i].Path != diags[j].Path {
			return diags[i].Path < diags[j].Path
		}
		return diags[i].Message < diags[j].Message
	})
	return diags, nil
}
