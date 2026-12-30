package engine

import (
	"archive/zip"
	"context"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/lock14/doom-cli/internal/fsutil"
)

const maxInfoPlistBytes = 1 << 20

var rePlistBundleExec = regexp.MustCompile(
	`(?s)<key>\s*CFBundleExecutable\s*</key>\s*<string>\s*([^<\r\n]+?)\s*</string>`,
)

func (ins *Installer) appsDir() (string, error) {
	if strings.TrimSpace(ins.AppsDir) != "" {
		return ins.AppsDir, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolving user home directory: %w", err)
	}
	return filepath.Join(home, "Applications"), nil
}

func shellSingleQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func canonicalAppBundleName(targetName string) (string, error) {
	base := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(filepath.Base(targetName))), ".exe")
	if base == "" || base == "." || base == ".." || strings.ContainsAny(base, `/\`) {
		return "", fmt.Errorf("invalid target name %q for .app bundle", targetName)
	}
	return base + ".app", nil
}

func writeMacAppWrapper(dest, appBin string) error {
	if !filepath.IsAbs(appBin) {
		return fmt.Errorf("refusing non-absolute macOS app executable path %q", appBin)
	}
	wrapper := fmt.Sprintf("#!/bin/sh\nexec %s \"$@\"\n", shellSingleQuote(appBin))
	_, err := fsutil.WriteFileAtomic(dest, []byte(wrapper), 0o755)
	return err
}

func swapDirectoryAtomic(stagedDir, appDest string) error {
	parent := filepath.Dir(appDest)
	backupParent, err := os.MkdirTemp(parent, ".doom-app-bak-*")
	if err != nil {
		return fmt.Errorf("creating backup staging directory for %s: %w", appDest, err)
	}
	defer func() { _ = os.RemoveAll(backupParent) }()
	backupDir := filepath.Join(backupParent, filepath.Base(appDest))

	hadExisting := false
	if _, err := os.Lstat(appDest); err == nil {
		if err := os.Rename(appDest, backupDir); err != nil {
			return fmt.Errorf("backing up existing bundle %s: %w", appDest, err)
		}
		hadExisting = true
	}

	if err := os.Rename(stagedDir, appDest); err != nil {
		if hadExisting {
			_ = os.Rename(backupDir, appDest)
		}
		return fmt.Errorf("installing bundle %s: %w", appDest, err)
	}

	return nil
}

func resolveMacBundleExecutable(appDir, targetName string) (string, error) {
	realApp, err := filepath.EvalSymlinks(appDir)
	if err != nil {
		return "", err
	}
	macOSDir := filepath.Join(appDir, "Contents", "MacOS")
	entries, err := os.ReadDir(macOSDir)
	if err != nil || len(entries) == 0 {
		return "", fmt.Errorf("executable not found in %s", macOSDir)
	}

	verifyInside := func(cand string) (string, bool) {
		realCand, evalErr := filepath.EvalSymlinks(cand)
		if evalErr != nil {
			return "", false
		}
		rel, relErr := filepath.Rel(realApp, realCand)
		if relErr != nil || rel == "." || rel == ".." ||
			strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return "", false
		}
		fi, statErr := os.Stat(realCand)
		if statErr != nil || fi.IsDir() {
			return "", false
		}
		return cand, true
	}

	cleanTarget := strings.TrimSuffix(strings.ToLower(targetName), ".exe")
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if strings.ToLower(e.Name()) == cleanTarget {
			if okPath, ok := verifyInside(filepath.Join(macOSDir, e.Name())); ok {
				return okPath, nil
			}
		}
	}

	plistPath := filepath.Join(appDir, "Contents", "Info.plist")
	if pf, openErr := os.Open(plistPath); openErr == nil {
		plistData, readErr := io.ReadAll(io.LimitReader(pf, maxInfoPlistBytes))
		_ = pf.Close()
		if readErr == nil {
			if m := rePlistBundleExec.FindSubmatch(plistData); len(m) >= 2 {
				execName := filepath.Base(strings.TrimSpace(string(m[1])))
				if execName != "" && execName != "." && execName != ".." {
					if okPath, ok := verifyInside(filepath.Join(macOSDir, execName)); ok {
						return okPath, nil
					}
				}
			}
		}
	}

	for _, e := range entries {
		if !e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
			if okPath, ok := verifyInside(filepath.Join(macOSDir, e.Name())); ok {
				return okPath, nil
			}
		}
	}
	return "", fmt.Errorf("no valid executable found in %s", macOSDir)
}

func findAppBundlePrefix(slashPath string) (string, string, bool) {
	if strings.Contains(slashPath, "..") {
		return "", "", false
	}
	parts := strings.Split(slashPath, "/")
	for i, part := range parts {
		if strings.Contains(part, "..") || strings.ContainsAny(part, `/\`) {
			return "", "", false
		}
		if strings.HasSuffix(strings.ToLower(part), ".app") && part != ".app" {
			prefix := strings.Join(parts[:i+1], "/") + "/"
			return prefix, part, true
		}
	}
	return "", "", false
}

func (ins *Installer) extractZipMacAppBundle(
	zr *zip.ReadCloser,
	appPrefix, _, targetName, dest string,
) error {
	appBundleName, err := canonicalAppBundleName(targetName)
	if err != nil {
		return err
	}
	appsDir, err := ins.appsDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(appsDir, 0o755); err != nil {
		return err
	}

	appDest, err := fsutil.SafeJoin(appsDir, appBundleName)
	if err != nil {
		return fmt.Errorf("illegal .app bundle name %q: %w", appBundleName, err)
	}

	stageParent, err := os.MkdirTemp(appsDir, ".doom-app-stage-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(stageParent) }()

	stagedApp, err := fsutil.SafeJoin(stageParent, appBundleName)
	if err != nil {
		return fmt.Errorf("illegal staged .app bundle path %q: %w", appBundleName, err)
	}
	if err := os.MkdirAll(stagedApp, 0o755); err != nil {
		return err
	}

	appRoot, err := os.OpenRoot(stagedApp)
	if err != nil {
		return err
	}
	defer func() { _ = appRoot.Close() }()

	var symlinks []*zip.File
	var symlinkRels []string
	var totalBytes int64
	entryCount := 0

	// Pass 1: extract regular files inside os.Root before creating any
	// symlinks.
	for _, zf := range zr.File {
		if err := ins.ctx().Err(); err != nil {
			return err
		}
		slashName := zipEntrySlashName(zf)
		if !strings.HasPrefix(slashName, appPrefix) {
			continue
		}
		relInApp := strings.TrimPrefix(slashName, appPrefix)
		if relInApp == "" || strings.HasSuffix(relInApp, "/") || zf.FileInfo().IsDir() {
			continue
		}
		entryCount++
		if entryCount > MaxArchiveEntries {
			return fmt.Errorf("archive exceeds maximum entry count (%d)", MaxArchiveEntries)
		}
		cleanRel, relErr := fsutil.CleanRel(relInApp)
		if relErr != nil {
			return fmt.Errorf("unsafe path in .app archive %q: %w", zf.Name, relErr)
		}
		if isZipSymlink(zf) {
			symlinks = append(symlinks, zf)
			symlinkRels = append(symlinkRels, cleanRel)
			continue
		}
		perm := os.FileMode(0o644)
		if zf.Mode()&0o111 != 0 || strings.HasPrefix(relInApp, "Contents/MacOS/") ||
			strings.HasSuffix(strings.ToLower(relInApp), ".dylib") {
			perm = 0o755
		}
		written, err := extractRootZipEntry(appRoot, zf, cleanRel, perm)
		if err != nil {
			return err
		}
		totalBytes += written
		if totalBytes > MaxArchiveExtractBytes {
			return fmt.Errorf("archive exceeds maximum extracted size (%d bytes)", MaxArchiveExtractBytes)
		}
	}

	// Pass 2: create validated bundle symlinks inside os.Root.
	if len(symlinks) > 0 {
		realRoot, evalErr := filepath.EvalSymlinks(stagedApp)
		if evalErr != nil {
			return evalErr
		}
		for i, zf := range symlinks {
			if err := extractSafeBundleSymlink(appRoot, realRoot, stagedApp, zf, symlinkRels[i]); err != nil {
				return err
			}
		}
		// Pass 3: verify every symlink chain resolves strictly inside os.Root.
		for i, cleanRel := range symlinkRels {
			if _, statErr := appRoot.Stat(cleanRel); statErr != nil {
				return fmt.Errorf(
					"symlink %q resolves outside or missing in .app bundle: %w",
					symlinks[i].Name, statErr,
				)
			}
		}
	}

	if err := appRoot.Close(); err != nil {
		return err
	}

	if _, err := resolveMacBundleExecutable(stagedApp, targetName); err != nil {
		return err
	}
	if err := swapDirectoryAtomic(stagedApp, appDest); err != nil {
		return err
	}

	appBin, err := resolveMacBundleExecutable(appDest, targetName)
	if err != nil {
		return err
	}
	if err := writeMacAppWrapper(dest, appBin); err != nil {
		return err
	}

	fmt.Fprintf(ins.Out, "✓ Installed %s (.app bundle wrapper) to %s\n\n", targetName, dest)
	return nil
}

func extractRootZipEntry(appRoot *os.Root, zf *zip.File, cleanRel string, perm os.FileMode) (int64, error) {
	if strings.Contains(cleanRel, "..") {
		return 0, fmt.Errorf("unsafe path in .app archive %q", zf.Name)
	}
	parent := filepath.Dir(cleanRel)
	if parent != "." && parent != "" {
		if err := appRoot.MkdirAll(parent, 0o755); err != nil {
			return 0, err
		}
	}

	rc, err := zf.Open()
	if err != nil {
		return 0, err
	}
	defer func() { _ = rc.Close() }()

	outFile, err := appRoot.OpenFile(cleanRel, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, perm)
	if err != nil {
		return 0, err
	}
	limited := &io.LimitedReader{R: rc, N: fsutil.MaxExtractFileBytes + 1}
	written, copyErr := io.Copy(outFile, limited)
	closeErr := outFile.Close()
	if copyErr != nil {
		_ = appRoot.Remove(cleanRel)
		return written, copyErr
	}
	if written > fsutil.MaxExtractFileBytes {
		_ = appRoot.Remove(cleanRel)
		return written, fmt.Errorf(
			"archive entry %q exceeds maximum size (%d bytes)", zf.Name, fsutil.MaxExtractFileBytes,
		)
	}
	return written, closeErr
}

func isEscapingRel(rel string) bool {
	cleaned := filepath.Clean(rel)
	return cleaned == ".." || strings.HasPrefix(cleaned, ".."+string(filepath.Separator))
}

func createValidatedSymlink(
	appRoot *os.Root,
	realRoot, bundleRoot, entryName, cleanRel, rawTarget string,
) error {
	target := strings.TrimSpace(rawTarget)
	slashTarget := strings.ReplaceAll(target, `\`, `/`)
	if target == "" || strings.ContainsRune(target, 0) || filepath.IsAbs(target) ||
		strings.HasPrefix(slashTarget, "/") || (len(slashTarget) >= 2 && slashTarget[1] == ':') {
		return fmt.Errorf("unsafe symlink target %q in archive entry %q", target, entryName)
	}

	parent := filepath.Dir(cleanRel)
	if parent != "." && parent != "" {
		if err := appRoot.MkdirAll(parent, 0o755); err != nil {
			return err
		}
	}

	realLinkDir, err := filepath.EvalSymlinks(filepath.Join(bundleRoot, parent))
	if err != nil {
		return err
	}
	relDir, err := filepath.Rel(realRoot, realLinkDir)
	if err != nil || isEscapingRel(relDir) {
		return fmt.Errorf("symlink parent %q escapes .app bundle", entryName)
	}

	resolvedTarget := filepath.Clean(filepath.Join(realLinkDir, filepath.FromSlash(slashTarget)))
	relTarget, err := filepath.Rel(realRoot, resolvedTarget)
	if err != nil || isEscapingRel(relTarget) {
		return fmt.Errorf("symlink %q target %q escapes .app bundle", entryName, target)
	}

	_ = appRoot.Remove(cleanRel)
	return appRoot.Symlink(filepath.FromSlash(slashTarget), cleanRel)
}

func extractSafeBundleSymlink(
	appRoot *os.Root,
	realRoot, bundleRoot string,
	zf *zip.File,
	cleanRel string,
) error {
	if strings.Contains(cleanRel, "..") {
		return fmt.Errorf("unsafe symlink path in .app archive %q", zf.Name)
	}
	rc, err := zf.Open()
	if err != nil {
		return err
	}
	defer func() { _ = rc.Close() }()

	linkBytes, err := io.ReadAll(io.LimitReader(rc, 4097))
	if err != nil {
		return err
	}
	if len(linkBytes) > 4096 {
		return fmt.Errorf("symlink target too long in archive entry %q", zf.Name)
	}
	return createValidatedSymlink(appRoot, realRoot, bundleRoot, zf.Name, cleanRel, string(linkBytes))
}

func copyDirConfinedToRoot(ctx context.Context, srcDir, stagedApp string) error {
	if ctx == nil {
		ctx = context.Background()
	}
	appRoot, err := os.OpenRoot(stagedApp)
	if err != nil {
		return err
	}
	defer func() { _ = appRoot.Close() }()

	type pendingLink struct {
		rel    string
		target string
	}
	var links []pendingLink
	var totalBytes int64
	entryCount := 0

	// Pass 1: copy regular files inside os.Root before creating symlinks.
	err = filepath.WalkDir(srcDir, func(srcPath string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		rel, relErr := filepath.Rel(srcDir, srcPath)
		if relErr != nil || rel == "." {
			return relErr
		}
		cleanRel, cleanErr := fsutil.CleanRel(filepath.ToSlash(rel))
		if cleanErr != nil {
			return fmt.Errorf("unsafe path in DMG bundle %q: %w", rel, cleanErr)
		}
		if d.Type()&os.ModeSymlink != 0 {
			entryCount++
			if entryCount > MaxArchiveEntries {
				return fmt.Errorf("DMG bundle exceeds maximum entry count (%d)", MaxArchiveEntries)
			}
			linkTarget, readErr := os.Readlink(srcPath)
			if readErr != nil {
				return readErr
			}
			links = append(links, pendingLink{rel: cleanRel, target: linkTarget})
			return nil
		}
		if d.IsDir() {
			return appRoot.MkdirAll(cleanRel, 0o755)
		}
		entryCount++
		if entryCount > MaxArchiveEntries {
			return fmt.Errorf("DMG bundle exceeds maximum entry count (%d)", MaxArchiveEntries)
		}
		info, infoErr := d.Info()
		if infoErr != nil {
			return infoErr
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("refusing non-regular file %q in DMG bundle", rel)
		}
		perm := os.FileMode(0o644)
		if info.Mode()&0o111 != 0 || strings.HasPrefix(cleanRel, "Contents/MacOS/") ||
			strings.HasSuffix(strings.ToLower(cleanRel), ".dylib") {
			perm = 0o755
		}
		parent := filepath.Dir(cleanRel)
		if parent != "." && parent != "" {
			if mkErr := appRoot.MkdirAll(parent, 0o755); mkErr != nil {
				return mkErr
			}
		}
		//nolint:gosec // Reads from read-only source; writes stay in appRoot.
		in, openErr := os.Open(srcPath)
		if openErr != nil {
			return openErr
		}
		outFile, createErr := appRoot.OpenFile(cleanRel, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, perm)
		if createErr != nil {
			_ = in.Close()
			return createErr
		}
		limited := &io.LimitedReader{R: in, N: fsutil.MaxExtractFileBytes + 1}
		written, copyErr := io.Copy(outFile, limited)
		_ = in.Close()
		closeErr := outFile.Close()
		if copyErr != nil {
			_ = appRoot.Remove(cleanRel)
			return copyErr
		}
		if written > fsutil.MaxExtractFileBytes {
			_ = appRoot.Remove(cleanRel)
			return fmt.Errorf("DMG entry %q exceeds maximum size (%d bytes)", rel, fsutil.MaxExtractFileBytes)
		}
		totalBytes += written
		if totalBytes > MaxArchiveExtractBytes {
			return fmt.Errorf("DMG bundle exceeds maximum extracted size (%d bytes)", MaxArchiveExtractBytes)
		}
		return closeErr
	})
	if err != nil {
		return err
	}

	// Pass 2 & 3: create validated relative symlinks and verify chains stay
	// inside os.Root.
	if len(links) > 0 {
		realRoot, evalErr := filepath.EvalSymlinks(stagedApp)
		if evalErr != nil {
			return evalErr
		}
		for _, ln := range links {
			if err := createValidatedSymlink(appRoot, realRoot, stagedApp, ln.rel, ln.rel, ln.target); err != nil {
				return err
			}
		}
		for _, ln := range links {
			if _, statErr := appRoot.Stat(ln.rel); statErr != nil {
				return fmt.Errorf("symlink %q resolves outside or missing in .app bundle: %w", ln.rel, statErr)
			}
		}
	}
	return appRoot.Close()
}

func (ins *Installer) extractDMGBinary(dmgPath, targetName, dest string) error {
	appBundleName, err := canonicalAppBundleName(targetName)
	if err != nil {
		return err
	}

	mountPoint, err := os.MkdirTemp("", "doom_mount_*")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(mountPoint) }()

	detach := func() {
		dCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := exec.CommandContext(dCtx, "hdiutil", "detach", mountPoint, "-quiet").Run(); err != nil {
			fCtx, fCancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer fCancel()
			_ = exec.CommandContext(fCtx, "hdiutil", "detach", mountPoint, "-force", "-quiet").Run()
		}
	}

	attachCmd := exec.CommandContext(
		ins.ctx(),
		"hdiutil", "attach", dmgPath,
		"-mountpoint", mountPoint,
		"-nobrowse", "-readonly", "-noautoopen", "-quiet",
	)
	if err := attachCmd.Run(); err != nil {
		detach()
		return fmt.Errorf("failed to attach DMG: %w", err)
	}
	defer detach()

	entries, err := os.ReadDir(mountPoint)
	if err != nil {
		return err
	}

	var appEntry string
	for _, e := range entries {
		if !e.IsDir() || e.Type()&os.ModeSymlink != 0 {
			continue
		}
		if strings.HasSuffix(strings.ToLower(e.Name()), ".app") && e.Name() != ".app" {
			appEntry = filepath.Join(mountPoint, e.Name())
			break
		}
	}

	if appEntry == "" {
		return fmt.Errorf("no .app bundle found in DMG")
	}

	appsDir, err := ins.appsDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(appsDir, 0o755); err != nil {
		return err
	}
	appDest, err := fsutil.SafeJoin(appsDir, appBundleName)
	if err != nil {
		return fmt.Errorf("illegal .app bundle name %q: %w", appBundleName, err)
	}

	stageParent, err := os.MkdirTemp(appsDir, ".doom-dmg-stage-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(stageParent) }()

	stagedApp, err := fsutil.SafeJoin(stageParent, appBundleName)
	if err != nil {
		return fmt.Errorf("illegal staged .app bundle path %q: %w", appBundleName, err)
	}
	if err := os.MkdirAll(stagedApp, 0o755); err != nil {
		return err
	}
	if err := copyDirConfinedToRoot(ins.ctx(), appEntry, stagedApp); err != nil {
		return fmt.Errorf("failed to copy .app to %s: %w", appsDir, err)
	}

	if _, err := resolveMacBundleExecutable(stagedApp, targetName); err != nil {
		return err
	}
	if err := swapDirectoryAtomic(stagedApp, appDest); err != nil {
		return err
	}

	appBin, err := resolveMacBundleExecutable(appDest, targetName)
	if err != nil {
		return err
	}
	if err := writeMacAppWrapper(dest, appBin); err != nil {
		return err
	}

	fmt.Fprintf(ins.Out, "✓ Installed %s (.app wrapper) to %s\n\n", targetName, dest)
	return nil
}
