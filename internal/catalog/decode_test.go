package catalog

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestDecodeTextCP437(t *testing.T) {
	t.Parallel()
	ascii := []byte("Simple ASCII text\r\nLine 2")
	if got := DecodeText(ascii); got != "Simple ASCII text\nLine 2" {
		t.Fatalf("unexpected ASCII decode: %q", got)
	}
	cp437 := []byte{0xc9, 0xcd, 0xbb} // ╔═╗ in CP437
	if got := DecodeText(cp437); got != "╔═╗" {
		t.Fatalf("unexpected CP437 decode: %q", got)
	}
	// Verify DecodeText maps CP437 0x81 ('ü') cleanly without U+FFFD
	// replacement
	if got := DecodeText([]byte{'M', 0x81, 'l', 'l', 'e', 'r'}); got != "Müller" {
		t.Errorf("DecodeText(CP437 0x81) = %q, want \"Müller\"", got)
	}
}

func TestReadReadme_EnforcesMaxSize(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "huge.txt")
	if err := os.WriteFile(path, bytes.Repeat([]byte("A"), int(MaxReadmeBytes)+1), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadReadme(path); err == nil {
		t.Fatal("expected ReadReadme to reject file exceeding MaxReadmeBytes")
	}
	exactPath := filepath.Join(t.TempDir(), "exact.txt")
	if err := os.WriteFile(exactPath, bytes.Repeat([]byte("A"), int(MaxReadmeBytes)), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, err := ReadReadme(exactPath); err != nil || int64(len(got)) != MaxReadmeBytes {
		t.Fatalf("ReadReadme at exact MaxReadmeBytes failed: len=%d err=%v", len(got), err)
	}
}

func TestDecodeText_Windows1252AndArabicFallback(t *testing.T) {
	t.Parallel()
	win1252 := []byte{0x93, 'h', 'i', 0x94}
	if got := DecodeText(win1252); got != "\u201chi\u201d" {
		t.Errorf("DecodeText(win1252 quotes) = %q, want smart quotes", got)
	}
	// Accidental Arabic UTF-8 bytes trigger legacy re-decoding path cleanly.
	arabic := []byte("\xd8\xa7\xd9\x84")
	if got := DecodeText(arabic); got == "" {
		t.Error("expected non-empty decoded output for Arabic UTF-8 bytes")
	}
}

func TestValidateComplevelSlugAndCrossKindOverrides(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		cl      int
		wantErr bool
	}{
		{-1, true},
		{0, false},
		{17, false},
		{18, true},
		{20, true},
		{21, false},
		{22, true},
	} {
		err := ValidateComplevel(tc.cl)
		if (err != nil) != tc.wantErr {
			t.Errorf("ValidateComplevel(%d) err=%v, wantErr=%v", tc.cl, err, tc.wantErr)
		}
	}

	for _, tc := range []struct {
		in   string
		want string
	}{
		{"a", "a"},
		{"z", "z"},
		{"0", "0"},
		{"9", "9"},
		{"--Hello   World!!--", "hello-world"},
		{"", ""},
	} {
		if got := Slug(tc.in); got != tc.want {
			t.Errorf("Slug(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}

	// Preset overrides cannot set engine-only fields; engine overrides cannot
	// set preset-only fields.
	badJSONs := []struct {
		name string
		raw  string
	}{
		{"preset binary", `{"kind":"override","target":{"kind":"preset","id":"doom"},"set":{"binary":"woof"}}`},
		{
			"preset args-style",
			`{"kind":"override","target":{"kind":"preset","id":"doom"},"set":{"args-style":"boom"}}`,
		},
		{
			"preset default-args",
			`{"kind":"override","target":{"kind":"preset","id":"doom"},"set":{"default-args":["-a"]}}`,
		},
		{
			"preset prefix-args",
			`{"kind":"override","target":{"kind":"preset","id":"doom"},"set":{"prefix-args":["-p"]}}`,
		},
		{"preset badge", `{"kind":"override","target":{"kind":"preset","id":"doom"},"set":{"badge":"W"}}`},
		{
			"preset display-name",
			`{"kind":"override","target":{"kind":"preset","id":"doom"},"set":{"display-name":"W"}}`,
		},
		{
			"engine append-files",
			`{"kind":"override","target":{"kind":"engine","id":"dsda-doom"},"append-files":[{"name":"a.wad"}]}`,
		},
		{
			"engine include-files",
			`{"kind":"override","target":{"kind":"engine","id":"dsda-doom"},"include-files":["a.wad"]}`,
		},
		{
			"engine exclude-files",
			`{"kind":"override","target":{"kind":"engine","id":"dsda-doom"},"exclude-files":["a.wad"]}`,
		},
		{
			"engine set.iwad",
			`{"kind":"override","target":{"kind":"engine","id":"dsda-doom"},"set":{"iwad":"DOOM.WAD"}}`,
		},
		{
			"engine set.complevel",
			`{"kind":"override","target":{"kind":"engine","id":"dsda-doom"},"set":{"complevel":2}}`,
		},
		{"engine set.files", `{"kind":"override","target":{"kind":"engine","id":"dsda-doom"},"set":{"files":[]}}`},
	}
	for _, tc := range badJSONs {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if _, err := DecodeEntity([]byte(tc.raw)); err == nil {
				t.Errorf("expected cross-kind override %s to fail DecodeEntity", tc.name)
			}
		})
	}
}
