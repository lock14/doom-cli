// Package fsutil provides hardened filesystem helpers for atomic writes,
// non-destructive timestamped backups, and traversal-safe relative path joins.
package fsutil

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// MaxBackupsPerFile is the maximum number of timestamped backup files retained
// per target file.
const MaxBackupsPerFile = 3

// MaxDownloadBytes is the maximum payload size (2 GiB) accepted by
// DownloadVerified.
const MaxDownloadBytes int64 = 2 << 30

// MaxExtractFileBytes is the maximum decompressed size (2 GiB) accepted per
// archive entry.
const MaxExtractFileBytes int64 = 2 << 30

// UserAgent is the HTTP User-Agent header sent on all outbound downloads.
const UserAgent = "doom-cli/2.0"

var windowsReservedNames = map[string]bool{
	"CON": true, "PRN": true, "AUX": true, "NUL": true,
	"COM1": true, "COM2": true, "COM3": true, "COM4": true, "COM5": true,
	"COM6": true, "COM7": true, "COM8": true, "COM9": true,
	"LPT1": true, "LPT2": true, "LPT3": true, "LPT4": true, "LPT5": true,
	"LPT6": true, "LPT7": true, "LPT8": true, "LPT9": true,
}

func isWindowsReservedSegment(part string) bool {
	stem := part
	if dot := strings.IndexByte(stem, '.'); dot >= 0 {
		stem = stem[:dot]
	}
	stem = strings.ToUpper(strings.TrimSpace(stem))
	return windowsReservedNames[stem]
}

// BackupFile creates a non-destructive timestamped backup
// (.bak.<YYYYMMDDHHMMSS>) if path already exists, pruning older backup siblings
// so at most MaxBackupsPerFile backups are retained. If a backup with the same
// second-resolution timestamp already exists, a numeric suffix (-1, -2, ...) is
// appended so earlier backups are never clobbered. If path does not exist,
// BackupFile returns ("", nil).
func BackupFile(path string) (string, error) {
	backupPath, err := createBackupUnpruned(path)
	if err != nil || backupPath == "" {
		return backupPath, err
	}
	pruneBackups(path, MaxBackupsPerFile)
	return backupPath, nil
}

func createBackupUnpruned(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}
	if info.IsDir() {
		return "", fmt.Errorf("cannot back up directory %q", path)
	}

	in, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("reading %s for backup: %w", path, err)
	}
	defer func() { _ = in.Close() }()

	ts := time.Now().Format("20060102150405")
	tmpPath, err := writeReaderTemp(path, in, info.Mode().Perm(), nil)
	if err != nil {
		return "", fmt.Errorf("writing backup %s: %w", path, err)
	}
	defer func() {
		if tmpPath != "" {
			_ = os.Remove(tmpPath)
		}
	}()

	backupPath, err := claimUniqueBackup(path, ts, tmpPath, info.Mode().Perm())
	if err != nil {
		return "", fmt.Errorf("writing backup for %s: %w", path, err)
	}
	tmpPath = ""
	return backupPath, nil
}

func claimUniqueBackup(path, ts, tmpPath string, perm os.FileMode) (string, error) {
	dir := filepath.Dir(path)
	baseName := filepath.Base(path) + ".bak." + ts
	start := nextBackupPath(path, ts)
	seq := 0
	if start != filepath.Join(dir, baseName) {
		suffix := strings.TrimPrefix(filepath.Base(start), baseName+"-")
		if parsed, err := strconv.Atoi(suffix); err == nil && parsed > 0 {
			seq = parsed
		}
	}
	for attempt := 0; attempt < 1000; attempt++ {
		candName := baseName
		if seq > 0 {
			candName = fmt.Sprintf("%s-%d", baseName, seq)
		}
		cand := filepath.Join(dir, candName)
		if err := os.Link(tmpPath, cand); err == nil {
			_ = os.Remove(tmpPath)
			return cand, nil
		} else if !errors.Is(err, os.ErrExist) {
			// Fall back to exclusive create + copy when hard links are not
			// supported by the filesystem.
			out, createErr := os.OpenFile(cand, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
			if errors.Is(createErr, os.ErrExist) {
				seq++
				continue
			}
			if createErr != nil {
				return "", createErr
			}
			in, openErr := os.Open(tmpPath)
			if openErr != nil {
				_ = out.Close()
				_ = os.Remove(cand)
				return "", openErr
			}
			_, copyErr := io.Copy(out, in)
			_ = in.Close()
			syncErr := out.Sync()
			closeErr := out.Close()
			if copyErr != nil || syncErr != nil || closeErr != nil {
				_ = os.Remove(cand)
				return "", errors.Join(copyErr, syncErr, closeErr)
			}
			_ = os.Remove(tmpPath)
			return cand, nil
		}
		seq++
	}
	return "", fmt.Errorf("could not allocate unique backup name for %s", path)
}

func nextBackupPath(path, ts string) string {
	dir := filepath.Dir(path)
	baseName := filepath.Base(path) + ".bak." + ts
	entries, err := os.ReadDir(dir)
	if err != nil {
		return filepath.Join(dir, baseName)
	}
	maxSeq := -1
	for _, entry := range entries {
		name := entry.Name()
		if name == baseName {
			if maxSeq < 0 {
				maxSeq = 0
			}
			continue
		}
		if strings.HasPrefix(name, baseName+"-") {
			suffix := strings.TrimPrefix(name, baseName+"-")
			if seq, convErr := strconv.Atoi(suffix); convErr == nil && seq > maxSeq {
				maxSeq = seq
			}
		}
	}
	if maxSeq < 0 {
		return filepath.Join(dir, baseName)
	}
	return filepath.Join(dir, fmt.Sprintf("%s-%d", baseName, maxSeq+1))
}

type backupEntry struct {
	name string
	ts   string
	seq  int
}

func pruneBackups(path string, keep int) {
	if keep <= 0 || strings.TrimSpace(path) == "" {
		return
	}
	dir := filepath.Dir(path)
	prefix := filepath.Base(path) + ".bak."
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	var backups []backupEntry
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasPrefix(entry.Name(), prefix) {
			continue
		}
		suffix := strings.TrimPrefix(entry.Name(), prefix)
		tsPart := suffix
		seq := 0
		if before, after, ok := strings.Cut(suffix, "-"); ok {
			if parsed, convErr := strconv.Atoi(after); convErr == nil {
				tsPart = before
				seq = parsed
			}
		}
		backups = append(backups, backupEntry{
			name: entry.Name(),
			ts:   tsPart,
			seq:  seq,
		})
	}
	if len(backups) <= keep {
		return
	}
	sort.Slice(backups, func(i, j int) bool {
		if backups[i].ts != backups[j].ts {
			return backups[i].ts < backups[j].ts
		}
		if backups[i].seq != backups[j].seq {
			return backups[i].seq < backups[j].seq
		}
		return backups[i].name < backups[j].name
	})
	for _, old := range backups[:len(backups)-keep] {
		_ = os.Remove(filepath.Join(dir, old.name))
	}
}

// RemoveBackups deletes all timestamped backup files (<path>.bak.*) for path.
func RemoveBackups(path string) {
	if strings.TrimSpace(path) == "" {
		return
	}
	dir := filepath.Dir(path)
	prefix := filepath.Base(path) + ".bak."
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasPrefix(entry.Name(), prefix) {
			_ = os.Remove(filepath.Join(dir, entry.Name()))
		}
	}
}

// WriteFileAtomic writes data to path atomically via a temporary file in the
// same directory and os.Rename. If path already exists, a timestamped backup is
// created first via BackupFile and its path is returned.
func WriteFileAtomic(path string, data []byte, perm os.FileMode) (string, error) {
	_, backupPath, err := WriteReaderAtomic(path, bytes.NewReader(data), perm)
	return backupPath, err
}

// WriteReaderAtomic streams r to path atomically via a temporary file in the
// same directory and os.Rename. If path already exists, a timestamped backup is
// created first via BackupFile and its path is returned alongside the byte
// count.
func WriteReaderAtomic(path string, r io.Reader, perm os.FileMode) (int64, string, error) {
	if path == "" {
		return 0, "", errors.New("empty file path")
	}
	return writeReaderTempAndRename(path, r, perm, true, nil)
}

// WriteLimitedReaderAtomic streams r to path atomically while rejecting
// payloads exceeding maxBytes before any existing target file is backed up or
// overwritten.
func WriteLimitedReaderAtomic(
	path string,
	r io.Reader,
	maxBytes int64,
	perm os.FileMode,
) (int64, string, error) {
	if path == "" {
		return 0, "", errors.New("empty file path")
	}
	if maxBytes <= 0 {
		maxBytes = MaxExtractFileBytes
	}
	if maxBytes == math.MaxInt64 {
		maxBytes = math.MaxInt64 - 1
	}
	lr := &io.LimitedReader{R: r, N: maxBytes + 1}
	return writeReaderTempAndRename(path, lr, perm, true, func() error {
		if lr.N <= 0 {
			return fmt.Errorf("payload for %s exceeds maximum size (%d bytes)", path, maxBytes)
		}
		return nil
	})
}

type contextReader struct {
	ctx context.Context
	r   io.Reader
}

func (cr contextReader) Read(p []byte) (int, error) {
	if err := cr.ctx.Err(); err != nil {
		return 0, err
	}
	return cr.r.Read(p)
}

// CopyFileLimitedContext copies regular file src to dst atomically under ctx,
// rejecting non-regular files (such as FIFOs or device nodes) and payloads
// exceeding maxBytes.
func CopyFileLimitedContext(
	ctx context.Context,
	src, dst string,
	maxBytes int64,
	perm os.FileMode,
) (int64, string, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return 0, "", err
	}
	fi, err := os.Stat(src)
	if err != nil {
		return 0, "", err
	}
	if !fi.Mode().IsRegular() {
		return 0, "", fmt.Errorf("refusing to copy non-regular file %q", src)
	}
	in, err := os.Open(src)
	if err != nil {
		return 0, "", err
	}
	defer func() { _ = in.Close() }()

	return WriteLimitedReaderAtomic(dst, contextReader{ctx: ctx, r: in}, maxBytes, perm)
}

// CopyFileAtomic copies src to dst atomically via WriteReaderAtomic, creating
// a non-clobbering timestamped backup if dst already exists.
func CopyFileAtomic(src, dst string, perm os.FileMode) (string, error) {
	in, err := os.Open(src)
	if err != nil {
		return "", err
	}
	defer func() { _ = in.Close() }()

	_, backupPath, err := WriteReaderAtomic(dst, in, perm)
	return backupPath, err
}

func writeReaderTemp(
	path string,
	r io.Reader,
	perm os.FileMode,
	validate func() error,
) (string, error) {
	_, tmpPath, err := writeReaderToTemp(path, r, perm, validate)
	return tmpPath, err
}

func writeReaderToTemp(
	path string,
	r io.Reader,
	perm os.FileMode,
	validate func() error,
) (int64, string, error) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return 0, "", fmt.Errorf("creating directory %s: %w", dir, err)
	}

	effectivePerm := perm
	if info, statErr := os.Stat(path); statErr == nil && !info.IsDir() {
		effectivePerm = info.Mode().Perm() | (perm & 0o111)
	}

	tmp, err := os.CreateTemp(dir, ".doom-tmp-*")
	if err != nil {
		return 0, "", err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	written, err := io.Copy(tmp, r)
	if err != nil {
		_ = tmp.Close()
		return written, "", err
	}
	if validate != nil {
		if err := validate(); err != nil {
			_ = tmp.Close()
			return written, "", err
		}
	}
	if err := tmp.Chmod(effectivePerm); err != nil {
		_ = tmp.Close()
		return written, "", err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return written, "", err
	}
	if err := tmp.Close(); err != nil {
		return written, "", err
	}

	cleanup = false
	return written, tmpPath, nil
}

func writeReaderTempAndRename(
	path string,
	r io.Reader,
	perm os.FileMode,
	createBackup bool,
	validate func() error,
) (int64, string, error) {
	written, tmpPath, err := writeReaderToTemp(path, r, perm, validate)
	if err != nil {
		return written, "", err
	}
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	var backupPath string
	if createBackup {
		backupPath, err = createBackupUnpruned(path)
		if err != nil {
			return written, "", err
		}
	}
	if err := os.Rename(tmpPath, path); err != nil {
		if backupPath != "" {
			_ = os.Remove(backupPath)
		}
		return written, "", err
	}
	cleanup = false
	if backupPath != "" {
		pruneBackups(path, MaxBackupsPerFile)
	}
	return written, backupPath, nil
}

// CleanRel validates and normalizes a relative path (converting backslashes to
// forward slashes), rejecting empty strings, NUL bytes, leading slashes,
// Windows drive-letter prefixes, UNC prefixes, trailing spaces or dots on
// segments, Windows reserved DOS device names, and any "." or ".." path
// segments.
func CleanRel(rel string) (string, error) {
	if rel == "" {
		return "", errors.New("empty relative path")
	}
	if strings.IndexByte(rel, 0) >= 0 {
		return "", fmt.Errorf("invalid NUL byte in path %q", rel)
	}
	norm := strings.ReplaceAll(rel, "\\", "/")
	if strings.HasPrefix(norm, "/") {
		return "", fmt.Errorf("absolute path %q is not allowed", rel)
	}
	if len(norm) >= 2 && norm[1] == ':' {
		return "", fmt.Errorf("drive-letter path %q is not allowed", rel)
	}
	parts := strings.Split(norm, "/")
	cleaned := make([]string, 0, len(parts))
	for _, part := range parts {
		if part == "" || part == "." || part == ".." {
			return "", fmt.Errorf("invalid relative path segment in %q", rel)
		}
		if strings.TrimRight(part, " .") != part {
			return "", fmt.Errorf("trailing space or dot in path segment %q", rel)
		}
		if strings.ContainsRune(part, ':') {
			return "", fmt.Errorf("invalid colon in path segment %q", rel)
		}
		if isWindowsReservedSegment(part) {
			return "", fmt.Errorf("reserved device name in path segment %q", rel)
		}
		cleaned = append(cleaned, part)
	}
	return strings.Join(cleaned, "/"), nil
}

// SafeJoin joins a relative path under root after validating it with CleanRel
// and verifying that the resulting path remains strictly inside root.
func SafeJoin(root, rel string) (string, error) {
	if strings.TrimSpace(root) == "" {
		return "", errors.New("empty root directory")
	}
	cleanRel, err := CleanRel(rel)
	if err != nil {
		return "", err
	}
	cleanRoot := filepath.Clean(root)
	target := filepath.Clean(filepath.Join(cleanRoot, filepath.FromSlash(cleanRel)))
	relToRoot, err := filepath.Rel(cleanRoot, target)
	if err != nil || relToRoot == "." || relToRoot == ".." ||
		strings.HasPrefix(relToRoot, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("path %q escapes root %q", rel, root)
	}
	return target, nil
}

// ValidateDownloadURL ensures rawURL uses https://, permitting http:// only
// for loopback hosts so local tests can use httptest.NewServer.
func ValidateDownloadURL(rawURL string) error {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return fmt.Errorf("invalid download URL %q: %w", rawURL, err)
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme == "https" && parsed.Host != "" {
		return nil
	}
	if scheme == "http" && isLoopbackHost(parsed.Hostname()) {
		return nil
	}
	return fmt.Errorf("refusing non-https download URL %q", rawURL)
}

func isLoopbackHost(host string) bool {
	clean := strings.TrimSpace(strings.ToLower(host))
	if clean == "localhost" {
		return true
	}
	ip := net.ParseIP(clean)
	return ip != nil && ip.IsLoopback()
}

// WrapSafeRedirect returns a shallow copy of client (or a bounded default
// client when nil) configured with a 10-redirect cap and HTTPS-to-HTTP
// redirect downgrade rejection.
func WrapSafeRedirect(client *http.Client) *http.Client {
	var safeClient http.Client
	if client == nil {
		transport := http.DefaultTransport.(*http.Transport).Clone()
		transport.ResponseHeaderTimeout = 30 * time.Second
		safeClient = http.Client{
			Timeout:   10 * time.Minute,
			Transport: transport,
		}
	} else {
		safeClient = *client
	}
	origRedirect := safeClient.CheckRedirect
	safeClient.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) >= 10 {
			return errors.New("stopped after 10 redirects")
		}
		if len(via) > 0 && strings.EqualFold(via[len(via)-1].URL.Scheme, "https") &&
			!strings.EqualFold(req.URL.Scheme, "https") {
			return fmt.Errorf("refusing redirect downgrade from https to %s", req.URL.Scheme)
		}
		if origRedirect != nil {
			return origRedirect(req, via)
		}
		return nil
	}
	return &safeClient
}

// DownloadVerified fetches url using client (or a bounded default client if
// nil) with UserAgent, verifies an HTTP 200 OK status and optional
// expectedSHA256 hex digest, and atomically writes the verified payload to
// targetPath with perm.
func DownloadVerified(
	client *http.Client,
	url, targetPath, expectedSHA256 string,
	perm os.FileMode,
) (int64, error) {
	return DownloadVerifiedContext(context.Background(), client, url, targetPath, expectedSHA256, perm)
}

// DownloadVerifiedContext fetches url under ctx using client (or a bounded
// default client if nil), rejects non-HTTPS initial URLs (except loopback),
// HTTPS-to-HTTP redirect downgrades, and payloads exceeding MaxDownloadBytes,
// verifies an HTTP 200 OK status and optional expectedSHA256 hex digest, and
// atomically writes the verified payload to targetPath with perm.
func DownloadVerifiedContext(
	ctx context.Context,
	client *http.Client,
	url, targetPath, expectedSHA256 string,
	perm os.FileMode,
) (int64, error) {
	if targetPath == "" {
		return 0, errors.New("empty target path")
	}
	if err := ValidateDownloadURL(url); err != nil {
		return 0, err
	}
	if ctx == nil {
		ctx = context.Background()
	}
	safeClient := WrapSafeRedirect(client)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("User-Agent", UserAgent)

	resp, err := safeClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return 0, fmt.Errorf("HTTP status %d", resp.StatusCode)
	}

	hasher := sha256.New()
	cleanSum := strings.TrimSpace(expectedSHA256)
	lr := &io.LimitedReader{R: resp.Body, N: MaxDownloadBytes + 1}
	written, _, err := writeReaderTempAndRename(
		targetPath,
		io.TeeReader(lr, hasher),
		perm,
		true,
		func() error {
			if lr.N <= 0 {
				return fmt.Errorf("download from %s exceeds maximum size (%d bytes)", url, MaxDownloadBytes)
			}
			if cleanSum != "" {
				actualSum := hex.EncodeToString(hasher.Sum(nil))
				if !strings.EqualFold(actualSum, cleanSum) {
					return fmt.Errorf("sha256 mismatch for %s: got %s, want %s", url, actualSum, cleanSum)
				}
			}
			return nil
		},
	)
	return written, err
}
