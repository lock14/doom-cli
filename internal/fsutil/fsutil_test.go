package fsutil

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
)

func TestCleanRelAndSafeJoin(t *testing.T) {
	t.Parallel()
	root := t.TempDir()

	tests := []struct {
		name    string
		rel     string
		wantErr bool
	}{
		{name: "plain filename", rel: "AV.WAD", wantErr: false},
		{name: "single subdir forward slash", rel: "sub/foo.wad", wantErr: false},
		{name: "single subdir backslash", rel: `sub\foo.wad`, wantErr: false},
		{name: "nested subdir", rel: "packs/btsx/btsx_e1a.wad", wantErr: false},
		{name: "empty path", rel: "", wantErr: true},
		{name: "dot", rel: ".", wantErr: true},
		{name: "dotdot", rel: "..", wantErr: true},
		{name: "parent traversal", rel: "../evil.wad", wantErr: true},
		{name: "parent traversal backslash", rel: `..\evil.wad`, wantErr: true},
		{name: "nested parent traversal", rel: "sub/../../evil.wad", wantErr: true},
		{name: "leading slash", rel: "/etc/passwd", wantErr: true},
		{name: "leading backslash", rel: `\Windows\System32`, wantErr: true},
		{name: "UNC path", rel: `\\server\share\foo.wad`, wantErr: true},
		{name: "drive letter", rel: `C:\doom\foo.wad`, wantErr: true},
		{name: "drive relative", rel: `C:foo.wad`, wantErr: true},
		{name: "double slash", rel: "sub//foo.wad", wantErr: true},
		{name: "NUL byte", rel: "foo\x00.wad", wantErr: true},
		{name: "trailing space traversal", rel: ".. ", wantErr: true},
		{name: "trailing dot segment", rel: "sub./foo.wad", wantErr: true},
		{name: "windows reserved CON", rel: "CON.wad", wantErr: true},
		{name: "windows reserved COM1", rel: "com1/foo.wad", wantErr: true},
		{name: "windows reserved LPT9", rel: "LPT9", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			joined, err := SafeJoin(root, tc.rel)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("SafeJoin(%q) succeeded with %q, want error", tc.rel, joined)
				}
				return
			}
			if err != nil {
				t.Fatalf("SafeJoin(%q) unexpected error: %v", tc.rel, err)
			}
			if !strings.HasPrefix(joined, filepath.Clean(root)+string(filepath.Separator)) {
				t.Fatalf("SafeJoin(%q) = %q, outside root %q", tc.rel, joined, root)
			}
		})
	}
}

func TestWriteFileAtomicAndBackupsNeverClobber(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	target := filepath.Join(dir, "config.json")

	bak1, err := WriteFileAtomic(target, []byte("v1\n"), 0o644)
	if err != nil {
		t.Fatalf("first WriteFileAtomic: %v", err)
	}
	if bak1 != "" {
		t.Fatalf("expected no backup on initial create, got %q", bak1)
	}

	bak2, err := WriteFileAtomic(target, []byte("v2\n"), 0o644)
	if err != nil {
		t.Fatalf("second WriteFileAtomic: %v", err)
	}
	if bak2 == "" {
		t.Fatal("expected backup on second write")
	}

	bak3, err := WriteFileAtomic(target, []byte("v3\n"), 0o644)
	if err != nil {
		t.Fatalf("third WriteFileAtomic: %v", err)
	}
	if bak3 == "" || bak3 == bak2 {
		t.Fatalf("expected distinct backup paths, got %q and %q", bak2, bak3)
	}

	got1, err := os.ReadFile(bak2)
	if err != nil || string(got1) != "v1\n" {
		t.Fatalf("bak2 content = %q (%v), want v1", string(got1), err)
	}
	got2, err := os.ReadFile(bak3)
	if err != nil || string(got2) != "v2\n" {
		t.Fatalf("bak3 content = %q (%v), want v2", string(got2), err)
	}
	gotCur, err := os.ReadFile(target)
	if err != nil || string(gotCur) != "v3\n" {
		t.Fatalf("target content = %q (%v), want v3", string(gotCur), err)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".doom-tmp-") {
			t.Fatalf("leftover temp file %q", entry.Name())
		}
	}
}

func TestCopyFileAtomic(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	src := filepath.Join(dir, "src.wad")
	dst := filepath.Join(dir, "dst.wad")

	if err := os.WriteFile(src, []byte("DOOM1"), 0o644); err != nil {
		t.Fatal(err)
	}
	bak1, err := CopyFileAtomic(src, dst, 0o644)
	if err != nil || bak1 != "" {
		t.Fatalf("first CopyFileAtomic: bak=%q err=%v", bak1, err)
	}

	if err := os.WriteFile(src, []byte("DOOM2"), 0o644); err != nil {
		t.Fatal(err)
	}
	bak2, err := CopyFileAtomic(src, dst, 0o644)
	if err != nil || bak2 == "" {
		t.Fatalf("second CopyFileAtomic: bak=%q err=%v", bak2, err)
	}
	gotBak, err := os.ReadFile(bak2)
	if err != nil || string(gotBak) != "DOOM1" {
		t.Fatalf("backup content = %q (%v), want DOOM1", string(gotBak), err)
	}
	gotDst, err := os.ReadFile(dst)
	if err != nil || string(gotDst) != "DOOM2" {
		t.Fatalf("dst content = %q (%v), want DOOM2", string(gotDst), err)
	}
}

func TestBackupRetentionAndRemoveBackups(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	target := filepath.Join(dir, "entity.json")

	// 1st write creates target, writes 2..7 create 6 backups; only the 3 newest
	// should remain.
	var bakPaths []string
	for i := 1; i <= 7; i++ {
		bak, err := WriteFileAtomic(target, []byte{byte('0' + i)}, 0o644)
		if err != nil {
			t.Fatalf("WriteFileAtomic #%d: %v", i, err)
		}
		if bak != "" {
			bakPaths = append(bakPaths, bak)
		}
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	var remaining []string
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), "entity.json.bak.") {
			remaining = append(remaining, filepath.Join(dir, entry.Name()))
		}
	}
	if len(remaining) != MaxBackupsPerFile {
		t.Fatalf("retained backups = %d (%v), want %d", len(remaining), remaining, MaxBackupsPerFile)
	}
	// Verify the 3 newest backup paths (representing versions 4, 5, 6) are
	// retained.
	for idx, wantBak := range bakPaths[len(bakPaths)-MaxBackupsPerFile:] {
		data, err := os.ReadFile(wantBak)
		if err != nil {
			t.Fatalf("expected newest backup %q to exist: %v", wantBak, err)
		}
		wantByte := byte('0' + 4 + idx)
		if len(data) != 1 || data[0] != wantByte {
			t.Errorf("backup %s content = %q, want %c", wantBak, string(data), wantByte)
		}
	}

	RemoveBackups(target)
	entriesAfter, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir after RemoveBackups: %v", err)
	}
	for _, entry := range entriesAfter {
		if strings.HasPrefix(entry.Name(), "entity.json.bak.") {
			t.Errorf("leftover backup after RemoveBackups: %s", entry.Name())
		}
	}
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) {
	return 0, errors.New("simulated read error")
}

func TestDownloadVerifiedAndFailedReaderNoSpuriousBackup(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	target := filepath.Join(dir, "payload.bin")

	// 1. Seed initial target file
	if _, err := WriteFileAtomic(target, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}

	// 2. WriteReaderAtomic with failing reader must not overwrite target or
	// create a spurious backup
	if _, bak, err := WriteReaderAtomic(target, failingReader{}, 0o644); err == nil || bak != "" {
		t.Fatalf("expected WriteReaderAtomic error and empty backup on failingReader, got bak=%q err=%v", bak, err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "payload.bin" {
		t.Fatalf("unexpected files after failed WriteReaderAtomic: %v", entries)
	}

	// 3. DownloadVerified verifies User-Agent, SHA-256 mismatch cleanup, and
	// valid overwrite
	payload := []byte("verified-doom-payload")
	sum := sha256.Sum256(payload)
	validHex := hex.EncodeToString(sum[:])

	var gotUA string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		_, _ = w.Write(payload)
	}))
	defer srv.Close()

	// SHA-256 mismatch must leave original file untouched and create no backup
	// or leftover temp file
	if _, err := DownloadVerified(srv.Client(), srv.URL, target, "000000", 0o644); err == nil ||
		!strings.Contains(err.Error(), "sha256 mismatch") {
		t.Fatalf("expected sha256 mismatch error, got %v", err)
	}
	if gotUA != UserAgent {
		t.Errorf("User-Agent = %q, want %q", gotUA, UserAgent)
	}
	entriesAfterMismatch, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entriesAfterMismatch) != 1 || entriesAfterMismatch[0].Name() != "payload.bin" {
		t.Fatalf("expected only payload.bin after sha256 mismatch, got %v", entriesAfterMismatch)
	}

	// Valid SHA-256 overwrites target and creates a backup of "original"
	n, err := DownloadVerified(srv.Client(), srv.URL, target, validHex, 0o644)
	if err != nil || n != int64(len(payload)) {
		t.Fatalf("DownloadVerified valid: n=%d err=%v", n, err)
	}
	gotData, err := os.ReadFile(target)
	if err != nil || string(gotData) != string(payload) {
		t.Fatalf("target content = %q (%v), want %q", string(gotData), err, string(payload))
	}
}

func TestSafeJoin_FilesystemRootAndBoundsAndRedirectDowngrade(t *testing.T) {
	t.Parallel()
	if runtime.GOOS != "windows" {
		joined, err := SafeJoin("/", "DOOM2.WAD")
		if err != nil || joined != "/DOOM2.WAD" {
			t.Fatalf("SafeJoin(\"/\", \"DOOM2.WAD\") = (%q, %v), want (\"/DOOM2.WAD\", nil)", joined, err)
		}
	}

	// WriteLimitedReaderAtomic enforces maxBytes without creating destination
	// or backup.
	dir := t.TempDir()
	target := filepath.Join(dir, "secret.json")
	if err := os.WriteFile(target, []byte("initial"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := WriteLimitedReaderAtomic(
		target,
		bytes.NewReader([]byte("too-long-payload")),
		4,
		0o644,
	); err == nil {
		t.Fatal("expected WriteLimitedReaderAtomic to reject payload exceeding maxBytes")
	}
	// Overwriting an existing 0600 file preserves its restrictive permissions.
	if _, err := WriteFileAtomic(target, []byte("updated"), 0o644); err != nil {
		t.Fatalf("WriteFileAtomic: %v", err)
	}
	if runtime.GOOS != "windows" {
		fi, err := os.Stat(target)
		if err != nil {
			t.Fatal(err)
		}
		if fi.Mode().Perm() != 0o600 {
			t.Errorf("expected existing 0600 mode preserved, got %04o", fi.Mode().Perm())
		}
	}

	// HTTPS to HTTP redirect downgrade is rejected.
	httpTarget := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("insecure-downgrade"))
	}))
	defer httpTarget.Close()

	httpsRedirect := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, httpTarget.URL, http.StatusFound)
	}))
	defer httpsRedirect.Close()

	dlDest := filepath.Join(dir, "downgraded.bin")
	if _, err := DownloadVerified(httpsRedirect.Client(), httpsRedirect.URL, dlDest, "", 0o644); err == nil ||
		!strings.Contains(err.Error(), "downgrade") {
		t.Fatalf("expected HTTPS-to-HTTP redirect downgrade error, got %v", err)
	}
}

func TestSafeJoinDotRootAndValidateURLAndCopyLimitedAndConcurrentBackups(t *testing.T) {
	t.Parallel()

	joined, err := SafeJoin(".", "AV.WAD")
	if err != nil || joined != "AV.WAD" {
		t.Fatalf("SafeJoin(\".\", \"AV.WAD\") = (%q, %v), want (\"AV.WAD\", nil)", joined, err)
	}
	if _, err := SafeJoin(".", "../escape.wad"); err == nil {
		t.Fatal("expected SafeJoin(\".\", \"../escape.wad\") to fail")
	}

	if err := ValidateDownloadURL("http://example.com/file.zip"); err == nil {
		t.Fatal("expected remote http:// URL to be rejected")
	}
	if err := ValidateDownloadURL("file:///etc/passwd"); err == nil {
		t.Fatal("expected file:// URL to be rejected")
	}
	if err := ValidateDownloadURL("https://example.com/file.zip"); err != nil {
		t.Fatalf("expected https:// URL to be accepted, got %v", err)
	}
	if err := ValidateDownloadURL("http://127.0.0.1:8080/file.zip"); err != nil {
		t.Fatalf("expected loopback http:// URL to be accepted, got %v", err)
	}

	dir := t.TempDir()
	dst := filepath.Join(dir, "out.bin")
	if _, _, err := CopyFileLimitedContext(context.Background(), dir, dst, 1024, 0o644); err == nil {
		t.Fatal("expected CopyFileLimitedContext to reject directory")
	}
	src := filepath.Join(dir, "src.bin")
	if err := os.WriteFile(src, []byte("0123456789abcdef"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := CopyFileLimitedContext(context.Background(), src, dst, 8, 0o644); err == nil {
		t.Fatal("expected CopyFileLimitedContext to enforce maxBytes")
	}
	if _, _, err := CopyFileLimitedContext(context.Background(), src, dst, 64, 0o644); err != nil {
		t.Fatalf("CopyFileLimitedContext valid copy failed: %v", err)
	}

	target := filepath.Join(dir, "race.txt")
	if err := os.WriteFile(target, []byte("base"), 0o644); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	errs := make(chan error, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := createBackupUnpruned(target); err != nil {
				errs <- err
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent createBackupUnpruned error: %v", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	backups := 0
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "race.txt.bak.") {
			backups++
		}
	}
	if backups != 8 {
		t.Fatalf("expected 8 unique backups from concurrent backup calls, got %d", backups)
	}
}

func TestHardening_PathsLimitsRedirectsAndBackupOrdering(t *testing.T) {
	t.Parallel()

	// CleanRel & SafeJoin edge cases.
	if _, err := CleanRel(".CON"); err != nil {
		t.Fatalf("expected leading-dot .CON to be accepted, got %v", err)
	}
	for _, bad := range []string{"\x00foo.wad", "CON.txt", "C:", "foo:bar"} {
		if _, err := CleanRel(bad); err == nil {
			t.Errorf("expected CleanRel(%q) to fail", bad)
		}
	}
	if _, err := SafeJoin("   ", "AV.WAD"); err == nil {
		t.Fatal("expected SafeJoin with blank root to fail")
	}

	dir := t.TempDir()
	// WriteLimitedReaderAtomic exact boundary, zero maxBytes, empty path.
	if _, _, err := WriteLimitedReaderAtomic("", bytes.NewReader([]byte("x")), 4, 0o644); err == nil {
		t.Fatal("expected empty path error")
	}
	exactPath := filepath.Join(dir, "exact.bin")
	if _, _, err := WriteLimitedReaderAtomic(exactPath, bytes.NewReader([]byte("1234")), 4, 0o644); err != nil {
		t.Fatalf("expected exact maxBytes=4 to succeed: %v", err)
	}
	if _, _, err := WriteLimitedReaderAtomic(exactPath, bytes.NewReader([]byte("12345")), 4, 0o644); err == nil {
		t.Fatal("expected maxBytes+1 to fail")
	}
	if _, _, err := WriteLimitedReaderAtomic(exactPath, bytes.NewReader([]byte("ok")), 0, 0o644); err != nil {
		t.Fatalf("expected maxBytes=0 default to succeed: %v", err)
	}

	// CopyFileLimitedContext nil ctx and pre-cancelled ctx.
	src := filepath.Join(dir, "copy_src.bin")
	dst := filepath.Join(dir, "copy_dst.bin")
	if err := os.WriteFile(src, []byte("abc"), 0o644); err != nil {
		t.Fatal(err)
	}
	//nolint:staticcheck // Deliberately verifying nil-ctx fallback.
	if _, _, err := CopyFileLimitedContext(nil, src, dst, 16, 0o644); err != nil {
		t.Fatalf("CopyFileLimitedContext(nil ctx) failed: %v", err)
	}
	cancelledCtx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, err := CopyFileLimitedContext(cancelledCtx, src, dst, 16, 0o644); err == nil {
		t.Fatal("expected cancelled context to fail CopyFileLimitedContext")
	}

	// WrapSafeRedirect nil client, valid https->https redirect, 9 vs 10 cap.
	safeNil := WrapSafeRedirect(nil)
	if safeNil == nil || safeNil.CheckRedirect == nil {
		t.Fatal("WrapSafeRedirect(nil) returned nil client or CheckRedirect")
	}
	httpsReq := &http.Request{URL: mustParseURL(t, "https://example.com/final")}
	via9 := make([]*http.Request, 9)
	for i := range via9 {
		via9[i] = &http.Request{URL: mustParseURL(t, "https://example.com/hop")}
	}
	if err := safeNil.CheckRedirect(httpsReq, via9); err != nil {
		t.Fatalf("expected 9 https redirects to succeed, got %v", err)
	}
	via10 := make([]*http.Request, 10)
	copy(via10, via9)
	via10[9] = &http.Request{URL: mustParseURL(t, "https://example.com/hop")}
	if err := safeNil.CheckRedirect(httpsReq, via10); err == nil ||
		!strings.Contains(err.Error(), "stopped after 10 redirects") {
		t.Fatalf("expected 10-redirect error, got %v", err)
	}
	// Valid http -> http loopback redirect is allowed.
	httpReq := &http.Request{URL: mustParseURL(t, "http://127.0.0.1/next")}
	viaHTTP := []*http.Request{{URL: mustParseURL(t, "http://127.0.0.1/start")}}
	if err := safeNil.CheckRedirect(httpReq, viaHTTP); err != nil {
		t.Fatalf("expected http->http loopback redirect to succeed, got %v", err)
	}

	// ValidateDownloadURL loopback localhost vs remote IP.
	if err := ValidateDownloadURL("http://localhost:9000/a.zip"); err != nil {
		t.Fatalf("expected localhost http URL accepted, got %v", err)
	}
	if err := ValidateDownloadURL("http://8.8.8.8/a.zip"); err == nil {
		t.Fatal("expected non-loopback IP http URL rejected")
	}

	// DownloadVerifiedContext empty target path, HTTP 404, and nil ctx.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/missing" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()
	if _, err := DownloadVerifiedContext(context.Background(), srv.Client(), srv.URL, "", "", 0o644); err == nil {
		t.Fatal("expected empty targetPath error")
	}
	if _, err := DownloadVerifiedContext(
		context.Background(), srv.Client(), srv.URL+"/missing", filepath.Join(dir, "404.bin"), "", 0o644,
	); err == nil {
		t.Fatal("expected HTTP 404 error")
	}
	//nolint:staticcheck // Deliberately verifying nil-ctx fallback.
	if _, err := DownloadVerifiedContext(
		nil, srv.Client(), srv.URL, filepath.Join(dir, "nilctx.bin"), "", 0o644,
	); err != nil {
		t.Fatalf("DownloadVerifiedContext(nil ctx) failed: %v", err)
	}

	// pruneBackups and RemoveBackups preserve directories and sort numeric seq.
	tracked := filepath.Join(dir, "tracked.json")
	bakDir := tracked + ".bak.20260101000000"
	if err := os.MkdirAll(bakDir, 0o755); err != nil {
		t.Fatal(err)
	}
	bakNames := []string{
		"tracked.json.bak.20260101000001",
		"tracked.json.bak.20260102000000-2",
		"tracked.json.bak.20260102000000-3",
		"tracked.json.bak.20260102000000-9",
		"tracked.json.bak.20260102000000-10",
	}
	for _, name := range bakNames {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(name), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	pruneBackups(tracked, MaxBackupsPerFile)
	for _, gone := range bakNames[:2] {
		if _, err := os.Stat(filepath.Join(dir, gone)); !os.IsNotExist(err) {
			t.Errorf("expected older backup %s to be pruned", gone)
		}
	}
	for _, keep := range bakNames[2:] {
		if _, err := os.Stat(filepath.Join(dir, keep)); err != nil {
			t.Errorf("expected newer backup %s to be retained: %v", keep, err)
		}
	}
	RemoveBackups(tracked)
	if _, err := os.Stat(bakDir); err != nil {
		t.Fatalf("expected backup-named directory %s to remain untouched: %v", bakDir, err)
	}
}

func mustParseURL(t *testing.T, raw string) *url.URL {
	t.Helper()
	parsed, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("url.Parse(%q): %v", raw, err)
	}
	return parsed
}
