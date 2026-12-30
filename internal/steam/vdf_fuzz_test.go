package steam

import (
	"strings"
	"testing"
)

func FuzzParseVDFPaths(f *testing.F) {
	f.Add("\"libraryfolders\"\n{\n\t\"0\"\n\t{\n\t\t\"path\"\t\t\"/games/steam\"\n\t}\n}\n")
	f.Add("\t\"path\"\t\"D:\\\\SteamLibrary\"\n")
	f.Add("\"path\" \"   /trim/me   \"\n")
	f.Add("\"path\" \"unterminated\n")
	f.Add("")

	f.Fuzz(func(t *testing.T, raw string) {
		paths := ParseVDFPaths(strings.NewReader(raw))
		for _, p := range paths {
			if strings.TrimSpace(p) != p {
				t.Fatalf("ParseVDFPaths returned untrimmed path %q", p)
			}
		}
	})
}

func FuzzParseWindowsRegPaths(f *testing.F) {
	f.Add("    SteamPath    REG_SZ    d:/games/steam\n")
	f.Add("    path    REG_EXPAND_SZ    \"E:\\GOG Galaxy\\Games\\DOOM\"\n")
	f.Add("    exe    REG_DWORD    0x1\n")
	f.Add("    path    REG_SZ    \"\"\n")
	f.Add("")

	f.Fuzz(func(t *testing.T, raw string) {
		paths := parseWindowsRegPaths(raw)
		for _, p := range paths {
			if p == "" {
				t.Fatalf("parseWindowsRegPaths returned empty path for %q", raw)
			}
		}
	})
}
