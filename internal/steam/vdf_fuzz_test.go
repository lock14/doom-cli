package steam

import (
	"strings"
	"testing"
)

var vdfFuzzSeeds = []string{
	"\"libraryfolders\"\n{\n\t\"0\"\n\t{\n\t\t\"path\"\t\t\"/games/steam\"\n\t}\n}\n",
	"\t\"path\"\t\"D:\\\\SteamLibrary\"\n",
	"\"path\" \"   /trim/me   \"\n",
	"\"path\" \"unterminated\n",
	"",
}

var winRegFuzzSeeds = []string{
	"    SteamPath    REG_SZ    d:/games/steam\n",
	"    path    REG_EXPAND_SZ    \"E:\\GOG Galaxy\\Games\\DOOM\"\n",
	"    exe    REG_DWORD    0x1\n",
	"    path    REG_SZ    \"\"\n",
	"",
}

func FuzzParseVDFPaths(f *testing.F) {
	for _, s := range vdfFuzzSeeds {
		f.Add(s)
	}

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
	for _, s := range winRegFuzzSeeds {
		f.Add(s)
	}

	f.Fuzz(func(t *testing.T, raw string) {
		paths := parseWindowsRegPaths(raw)
		for _, p := range paths {
			if p == "" {
				t.Fatalf("parseWindowsRegPaths returned empty path for %q", raw)
			}
		}
	})
}

func TestFuzzSteam_SeedReachability(t *testing.T) {
	t.Parallel()

	var sawVDFParsed, sawVDFEmpty bool
	for _, raw := range vdfFuzzSeeds {
		if len(ParseVDFPaths(strings.NewReader(raw))) > 0 {
			sawVDFParsed = true
		} else {
			sawVDFEmpty = true
		}
	}
	if !sawVDFParsed || !sawVDFEmpty {
		t.Fatalf("vdfFuzzSeeds coverage incomplete: parsed=%v empty=%v", sawVDFParsed, sawVDFEmpty)
	}

	var sawRegParsed, sawRegEmpty bool
	for _, raw := range winRegFuzzSeeds {
		if len(parseWindowsRegPaths(raw)) > 0 {
			sawRegParsed = true
		} else {
			sawRegEmpty = true
		}
	}
	if !sawRegParsed || !sawRegEmpty {
		t.Fatalf("winRegFuzzSeeds coverage incomplete: parsed=%v empty=%v", sawRegParsed, sawRegEmpty)
	}
}
