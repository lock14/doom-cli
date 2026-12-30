package fsutil

import (
	"net/url"
	"path/filepath"
	"strings"
	"testing"
)

func FuzzCleanRelAndSafeJoin(f *testing.F) {
	seeds := []string{
		"AV.WAD",
		"sub/foo.wad",
		`sub\foo.wad`,
		"packs/btsx/btsx_e1a.wad",
		"",
		".",
		"..",
		"../evil.wad",
		`..\evil.wad`,
		"sub/../../evil.wad",
		"/etc/passwd",
		`\Windows\System32`,
		`\\server\share\foo.wad`,
		`C:\doom\foo.wad`,
		"C:",
		"foo:bar",
		"\x00foo.wad",
		"foo\x00.wad",
		".. ",
		"sub./foo.wad",
		"CON.wad",
		".CON",
		"LPT9",
	}
	for _, s := range seeds {
		f.Add(s)
	}

	root := f.TempDir()
	cleanRoot := filepath.Clean(root)
	f.Fuzz(func(t *testing.T, rel string) {
		clean, err := CleanRel(rel)
		if err == nil {
			if strings.ContainsRune(clean, '\\') || strings.ContainsRune(clean, 0) ||
				strings.ContainsRune(clean, ':') || strings.HasPrefix(clean, "/") {
				t.Fatalf("CleanRel(%q) returned unsafe path %q", rel, clean)
			}
			for _, seg := range strings.Split(clean, "/") {
				if seg == "" || seg == "." || seg == ".." {
					t.Fatalf("CleanRel(%q) kept invalid segment %q in %q", rel, seg, clean)
				}
			}
			again, err2 := CleanRel(clean)
			if err2 != nil || again != clean {
				t.Fatalf("CleanRel not idempotent: CleanRel(%q)=%q err=%v", clean, again, err2)
			}
		}

		joined, joinErr := SafeJoin(root, rel)
		if joinErr == nil {
			relToRoot, relErr := filepath.Rel(cleanRoot, joined)
			if relErr != nil || relToRoot == "." || relToRoot == ".." ||
				strings.HasPrefix(relToRoot, ".."+string(filepath.Separator)) {
				t.Fatalf("SafeJoin(%q, %q) = %q escapes root %q", root, rel, joined, cleanRoot)
			}
		}
	})
}

func FuzzValidateDownloadURL(f *testing.F) {
	seeds := []string{
		"https://example.com/file.zip",
		"http://example.com/file.zip",
		"http://127.0.0.1:8080/file.zip",
		"http://localhost/file.zip",
		"http://[::1]/file.zip",
		"file:///etc/passwd",
		"ftp://example.com/file.zip",
		"://bad-url",
		"",
		"https://",
	}
	for _, s := range seeds {
		f.Add(s)
	}

	f.Fuzz(func(t *testing.T, rawURL string) {
		err := ValidateDownloadURL(rawURL)
		if err != nil {
			return
		}
		parsed, parseErr := url.Parse(strings.TrimSpace(rawURL))
		if parseErr != nil {
			t.Fatalf("ValidateDownloadURL accepted unparseable URL %q: %v", rawURL, parseErr)
		}
		scheme := strings.ToLower(parsed.Scheme)
		switch scheme {
		case "https":
			if parsed.Host == "" {
				t.Fatalf("ValidateDownloadURL accepted https URL with empty host: %q", rawURL)
			}
		case "http":
			if !isLoopbackHost(parsed.Hostname()) {
				t.Fatalf("ValidateDownloadURL accepted non-loopback http URL: %q", rawURL)
			}
		default:
			t.Fatalf("ValidateDownloadURL accepted disallowed scheme %q in %q", scheme, rawURL)
		}
	})
}
