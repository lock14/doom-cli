package wad

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/lock14/doom-cli/internal/catalog"
	"github.com/lock14/doom-cli/internal/fsutil"
	"github.com/lock14/doom-cli/internal/wadfmt"
)

const (
	maxEmbeddedLumpBytes   = 64 << 20
	maxArchiveExtractBytes = 2 << 30
	maxArchiveEntries      = 4096
)

// ExtractWADLump extracts the raw payload of the first non-empty lump matching
// lumpName (case-insensitive, up to 8 ASCII characters) from an IWAD or PWAD
// byte slice.
func ExtractWADLump(wadData []byte, lumpName string) ([]byte, bool) {
	return ExtractWADLumpFromReader(bytes.NewReader(wadData), int64(len(wadData)), lumpName)
}

// ExtractWADLumpFromReader extracts the raw payload of the first non-empty lump
// matching lumpName from an io.ReaderAt without reading the entire WAD file
// into memory.
func ExtractWADLumpFromReader(r io.ReaderAt, dataLen int64, lumpName string) ([]byte, bool) {
	return wadfmt.ExtractLump(r, dataLen, lumpName, maxEmbeddedLumpBytes)
}

func isZip(filePath string) bool {
	f, err := os.Open(filePath)
	if err != nil {
		return false
	}
	defer func() { _ = f.Close() }()

	var buf [4]byte
	if _, err := io.ReadFull(f, buf[:]); err != nil {
		return false
	}
	return bytes.Equal(buf[:], []byte{'P', 'K', 0x03, 0x04})
}

func zipBase(entryName string) string {
	slash := strings.ReplaceAll(entryName, `\`, `/`)
	return path.Base(path.Clean(slash))
}

func isSkippableZipEntry(zf *zip.File) bool {
	if zf.FileInfo().IsDir() || zf.Mode()&os.ModeSymlink != 0 {
		return true
	}
	slash := strings.ReplaceAll(zf.Name, `\`, `/`)
	clean := path.Clean(slash)
	return clean == "." || clean == ".." || strings.HasPrefix(clean, "../") || strings.Contains(slash, "/../")
}

func (d *Downloader) extractFromZip(
	zipPath string,
	expectedFiles []string,
	presets ...catalog.Preset,
) error {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return fmt.Errorf("failed opening zip: %w", err)
	}
	defer func() { _ = zr.Close() }()

	cleanWadsDir := filepath.Clean(d.WadsDir)
	aliasCat := &catalog.Catalog{Presets: presets}

	var wadFiles []*zip.File
	var pk3Files []*zip.File
	var dehFiles []*zip.File
	var txtFiles []*zip.File
	for _, zf := range zr.File {
		if isSkippableZipEntry(zf) {
			continue
		}
		baseLower := strings.ToLower(zipBase(zf.Name))
		if strings.HasSuffix(baseLower, ".wad") {
			wadFiles = append(wadFiles, zf)
		} else if strings.HasSuffix(baseLower, ".pk3") {
			pk3Files = append(pk3Files, zf)
		} else if strings.HasSuffix(baseLower, ".deh") || strings.HasSuffix(baseLower, ".bex") {
			dehFiles = append(dehFiles, zf)
		} else if strings.HasSuffix(baseLower, ".txt") {
			txtFiles = append(txtFiles, zf)
		}
	}

	var wadExpCount, pk3ExpCount, dehExpCount int
	for _, exp := range expectedFiles {
		el := strings.ToLower(exp)
		switch {
		case strings.HasSuffix(el, ".wad"):
			wadExpCount++
		case strings.HasSuffix(el, ".pk3"):
			pk3ExpCount++
		case strings.HasSuffix(el, ".deh") || strings.HasSuffix(el, ".bex"):
			dehExpCount++
		}
	}

	var totalBytes int64
	entryCount := 0
	for _, exp := range expectedFiles {
		if err := d.ctx().Err(); err != nil {
			return err
		}
		destPath, joinErr := fsutil.SafeJoin(cleanWadsDir, exp)
		if joinErr != nil {
			return fmt.Errorf("illegal file destination for %q: %w", exp, joinErr)
		}

		expBase := filepath.Base(destPath)
		expLower := strings.ToLower(expBase)
		expNorm := catalog.NormalizeFilename(expBase)

		var match *zip.File

		// 1. Exact case-insensitive match on base filename
		for _, zf := range zr.File {
			if isSkippableZipEntry(zf) {
				continue
			}
			if strings.ToLower(zipBase(zf.Name)) == expLower {
				match = zf
				break
			}
		}

		// 2. Normalized match (ignoring spaces, underscores, dashes)
		if match == nil {
			for _, zf := range zr.File {
				if isSkippableZipEntry(zf) {
					continue
				}
				if catalog.NormalizeFilename(zipBase(zf.Name)) == expNorm {
					match = zf
					break
				}
			}
		}

		// 3. Known aliases (curated and preset-defined)
		if match == nil {
			for _, alias := range aliasCat.FileAliases(expBase) {
				aliasNorm := catalog.NormalizeFilename(alias)
				for _, zf := range zr.File {
					if isSkippableZipEntry(zf) {
						continue
					}
					zfBase := zipBase(zf.Name)
					if strings.EqualFold(zfBase, alias) || catalog.NormalizeFilename(zfBase) == aliasNorm {
						match = zf
						break
					}
				}
				if match != nil {
					break
				}
			}
		}

		// 4. Single-file fallback when the preset expects exactly one file of
		// that type
		if match == nil {
			if strings.HasSuffix(expLower, ".wad") && wadExpCount == 1 && len(wadFiles) == 1 {
				match = wadFiles[0]
			} else if strings.HasSuffix(expLower, ".pk3") && pk3ExpCount == 1 && len(pk3Files) == 1 {
				match = pk3Files[0]
			} else if (strings.HasSuffix(expLower, ".deh") || strings.HasSuffix(expLower, ".bex")) &&
				dehExpCount == 1 && len(dehFiles) == 1 {
				match = dehFiles[0]
			}
		}

		if match == nil {
			return fmt.Errorf("could not find matching file in archive for %s", exp)
		}

		entryCount++
		if entryCount > maxArchiveEntries {
			return fmt.Errorf("archive exceeds maximum entry count (%d)", maxArchiveEntries)
		}
		written, err := extractZipFile(match, cleanWadsDir, destPath, fsutil.MaxExtractFileBytes)
		if err != nil {
			return fmt.Errorf("error extracting %s: %w", exp, err)
		}
		totalBytes += written
		if totalBytes > maxArchiveExtractBytes {
			return fmt.Errorf("archive exceeds maximum extracted size (%d bytes)", maxArchiveExtractBytes)
		}
		fmt.Fprintf(d.Out, "    Installed: %s -> %s\n", zipBase(match.Name), destPath)
	}

	// Extract accompanying readme (.txt) if present in the archive, preferring
	// entries whose normalized stem matches an expected file stem, alias, or
	// preset name. Generic fallback files (such as readme.txt) are saved as
	// <primaryStem>.txt so DirIndex.ResolveReadme resolves them and archives
	// never overwrite each other.
	for _, tf := range orderReadmeCandidates(txtFiles, expectedFiles, aliasCat, presets) {
		if err := d.ctx().Err(); err != nil {
			return err
		}
		cleanName := zipBase(tf.Name)
		if strings.EqualFold(cleanName, "license.txt") {
			continue
		}
		if cleanName == "." || cleanName == ".." || strings.Contains(cleanName, "..") {
			continue
		}
		destName := readmeDestName(cleanName, expectedFiles, aliasCat, presets)
		destPath, joinErr := fsutil.SafeJoin(cleanWadsDir, destName)
		if joinErr != nil {
			continue
		}

		if _, err := extractZipFile(tf, cleanWadsDir, destPath, catalog.MaxReadmeBytes); err == nil {
			fmt.Fprintf(d.Out, "    Readme:    %s -> %s\n", cleanName, destPath)
			break
		}
	}

	return nil
}

func collectReadmeStems(
	expectedFiles []string,
	aliasCat *catalog.Catalog,
	presets []catalog.Preset,
) []string {
	var stems []string
	seen := make(map[string]bool)
	addStem := func(raw string) {
		norm := catalog.NormalizeFilename(raw)
		if norm == "" || seen[norm] {
			return
		}
		seen[norm] = true
		stems = append(stems, norm)
	}

	for _, exp := range expectedFiles {
		expBase := path.Base(strings.ReplaceAll(exp, `\`, `/`))
		addStem(strings.TrimSuffix(expBase, path.Ext(expBase)))
		for _, al := range aliasCat.FileAliases(expBase) {
			alBase := path.Base(strings.ReplaceAll(al, `\`, `/`))
			addStem(strings.TrimSuffix(alBase, path.Ext(alBase)))
		}
	}
	for _, p := range presets {
		addStem(p.Name)
	}
	return stems
}

func readmeDestName(
	cleanName string,
	expectedFiles []string,
	aliasCat *catalog.Catalog,
	presets []catalog.Preset,
) string {
	stems := collectReadmeStems(expectedFiles, aliasCat, presets)
	txtStem := catalog.NormalizeFilename(strings.TrimSuffix(cleanName, path.Ext(cleanName)))
	for _, stem := range stems {
		if txtStem == stem {
			return cleanName
		}
		if strings.HasPrefix(txtStem, stem) && catalog.IsReadmeSuffix(strings.TrimPrefix(txtStem, stem)) {
			return cleanName
		}
	}

	for _, exp := range expectedFiles {
		expBase := path.Base(strings.ReplaceAll(strings.TrimSpace(exp), `\`, `/`))
		ext := path.Ext(expBase)
		if strings.EqualFold(ext, ".wad") || strings.EqualFold(ext, ".pk3") {
			if stem := strings.TrimSuffix(expBase, ext); stem != "" {
				return stem + ".txt"
			}
		}
	}

	for _, exp := range expectedFiles {
		expBase := path.Base(strings.ReplaceAll(strings.TrimSpace(exp), `\`, `/`))
		if stem := strings.TrimSuffix(expBase, path.Ext(expBase)); stem != "" {
			return stem + ".txt"
		}
	}
	return cleanName
}

func orderReadmeCandidates(
	txtFiles []*zip.File,
	expectedFiles []string,
	aliasCat *catalog.Catalog,
	presets []catalog.Preset,
) []*zip.File {
	stems := collectReadmeStems(expectedFiles, aliasCat, presets)

	var exact, readmePrefix, otherPrefix, rest []*zip.File
	for _, tf := range txtFiles {
		base := zipBase(tf.Name)
		txtStem := catalog.NormalizeFilename(strings.TrimSuffix(base, path.Ext(base)))
		if txtStem == "" || txtStem == "license" {
			continue
		}
		matchedExact := false
		matchedReadmePrefix := false
		matchedOtherPrefix := false
		for _, stem := range stems {
			if txtStem == stem {
				matchedExact = true
				break
			}
			if strings.HasPrefix(txtStem, stem) {
				if catalog.IsReadmeSuffix(strings.TrimPrefix(txtStem, stem)) {
					matchedReadmePrefix = true
				} else {
					matchedOtherPrefix = true
				}
			}
		}
		switch {
		case matchedExact:
			exact = append(exact, tf)
		case matchedReadmePrefix:
			readmePrefix = append(readmePrefix, tf)
		case matchedOtherPrefix:
			otherPrefix = append(otherPrefix, tf)
		default:
			rest = append(rest, tf)
		}
	}

	out := make([]*zip.File, 0, len(exact)+len(readmePrefix)+len(otherPrefix)+len(rest))
	out = append(out, exact...)
	out = append(out, readmePrefix...)
	out = append(out, otherPrefix...)
	out = append(out, rest...)
	return out
}

func extractZipFile(zf *zip.File, targetDir, destPath string, maxBytes int64) (int64, error) {
	rel, err := filepath.Rel(filepath.Clean(targetDir), filepath.Clean(destPath))
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return 0, fmt.Errorf("illegal file path in archive: %s", zf.Name)
	}
	cleanDest, err := fsutil.SafeJoin(targetDir, filepath.ToSlash(rel))
	if err != nil {
		return 0, fmt.Errorf("illegal file path in archive: %s", zf.Name)
	}

	if err := os.MkdirAll(filepath.Dir(cleanDest), 0o755); err != nil {
		return 0, err
	}

	rc, err := zf.Open()
	if err != nil {
		return 0, err
	}
	defer func() { _ = rc.Close() }()

	written, _, err := fsutil.WriteLimitedReaderAtomic(cleanDest, rc, maxBytes, 0o644)
	return written, err
}
