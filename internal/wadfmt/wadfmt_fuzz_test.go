package wadfmt

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

func FuzzReadDirectoryAndExtractLump(f *testing.F) {
	if validPWAD, err := BuildBytes("PWAD", []Lump{
		{Name: "MAP01", Data: nil},
		{Name: "DEHACKED", Data: []byte("Patch File for DeHackEd v3.0\n")},
	}); err == nil {
		f.Add(validPWAD, "DEHACKED", int64(1024))
	}
	if validIWAD, err := BuildBytes("IWAD", []Lump{
		{Name: "TEST", Data: []byte("hello")},
	}); err == nil {
		f.Add(validIWAD, "test", int64(0))
	}
	f.Add([]byte("PWAD"), "TEST", int64(16))
	f.Add([]byte("ZWAD\x01\x00\x00\x00\x0c\x00\x00\x00................"), "TEST", int64(16))
	f.Add([]byte("PWAD\x00\x00\x00\x00\x0c\x00\x00\x00"), "TEST", int64(16))
	f.Add([]byte("PWAD\x02\x00\x00\x00\x0c\x00\x00\x00................"), "TEST", int64(16))
	f.Add([]byte("PWAD\x01\x00\x00\x00\x0c\x00\x00\x00\x0c\x00\x00\x00\x00\x00\x00\x00AB\x00CDEFG"), "AB", int64(16))

	f.Fuzz(func(t *testing.T, data []byte, lumpName string, maxBytes int64) {
		hdr, entries, err := ReadDirectory(bytes.NewReader(data), int64(len(data)))
		if err == nil {
			if hdr.Ident != "PWAD" && hdr.Ident != "IWAD" {
				t.Fatalf("unexpected header ident %q", hdr.Ident)
			}
			if hdr.NumLumps < 1 || hdr.NumLumps > MaxLumps {
				t.Fatalf("NumLumps %d out of bounds [1, %d]", hdr.NumLumps, MaxLumps)
			}
			if int64(len(entries)) != hdr.NumLumps {
				t.Fatalf("len(entries)=%d != NumLumps=%d", len(entries), hdr.NumLumps)
			}
			if hdr.DirOffset < 12 || hdr.DirOffset+hdr.NumLumps*16 > int64(len(data)) {
				t.Fatalf("DirOffset=%d NumLumps=%d exceeds dataLen=%d", hdr.DirOffset, hdr.NumLumps, len(data))
			}
		}

		if maxBytes < 0 {
			maxBytes = 0
		}
		effectiveCap := maxBytes
		if effectiveCap == 0 {
			effectiveCap = DefaultMaxLumpBytes
		}
		if out, ok := ExtractLump(bytes.NewReader(data), int64(len(data)), lumpName, maxBytes); ok {
			if len(out) == 0 || int64(len(out)) > effectiveCap {
				t.Fatalf("ExtractLump returned len=%d with cap=%d", len(out), effectiveCap)
			}
		}
	})
}

func isASCIIString(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

func expectedLumpName(raw string) string {
	var buf [8]byte
	copy(buf[:], strings.ToUpper(strings.TrimSpace(raw)))
	if nul := bytes.IndexByte(buf[:], 0); nul >= 0 {
		return string(buf[:nul])
	}
	return string(buf[:])
}

func FuzzBuildAndReadRoundTrip(f *testing.F) {
	f.Add(false, "MAP01", "DEHACKED", []byte(""), []byte("patch-data"))
	f.Add(true, "d_e1m1", "d_runnin", []byte("ogg1"), []byte("ogg2"))
	f.Add(false, "  lowercase_long_name  ", "AB\x00CD", []byte("payload"), []byte("other"))

	f.Fuzz(func(t *testing.T, isIWAD bool, name1, name2 string, data1, data2 []byte) {
		if len(data1) > 64<<10 || len(data2) > 64<<10 {
			return
		}
		ident := "PWAD"
		if isIWAD {
			ident = "IWAD"
		}
		lumps := []Lump{
			{Name: name1, Data: data1},
			{Name: name2, Data: data2},
		}
		raw, err := BuildBytes(ident, lumps)
		if err != nil {
			t.Fatalf("BuildBytes failed: %v", err)
		}
		hdr, entries, err := ReadDirectory(bytes.NewReader(raw), int64(len(raw)))
		if err != nil {
			t.Fatalf("ReadDirectory failed on BuildBytes output: %v", err)
		}
		if hdr.Ident != ident || len(entries) != 2 {
			t.Fatalf("header/entries mismatch: got %+v len=%d, want %s/2", hdr, len(entries), ident)
		}

		wantName1 := expectedLumpName(name1)
		wantName2 := expectedLumpName(name2)
		if entries[0].Name != wantName1 || entries[1].Name != wantName2 {
			t.Fatalf("lump names = (%q, %q), want (%q, %q)", entries[0].Name, entries[1].Name, wantName1, wantName2)
		}

		// Verify ExtractLump returns exact bytes for unique non-empty ASCII
		// names without NUL bytes or whitespace trimming differences.
		if wantName1 != "" && !strings.ContainsRune(strings.TrimSpace(name1), 0) &&
			strings.TrimSpace(name1) == name1 && len(name1) <= 8 &&
			strings.TrimSpace(wantName1) == wantName1 && isASCIIString(wantName1) &&
			!strings.EqualFold(wantName1, wantName2) && len(data1) > 0 {
			got, ok := ExtractLump(bytes.NewReader(raw), int64(len(raw)), wantName1, int64(len(data1)))
			if !ok || !bytes.Equal(got, data1) {
				t.Fatalf("ExtractLump(%q) mismatch: ok=%v gotLen=%d wantLen=%d", wantName1, ok, len(got), len(data1))
			}
		}

		// Verify streaming PWAD reader round-trips cleanly.
		if len(data1) > 0 {
			stream, count, err := NewStreamingPWADReader([]SectionPayload{
				{Reader: bytes.NewReader(data1), Size: uint32(len(data1)), Names: []string{name1}},
			})
			if err != nil {
				t.Fatalf("NewStreamingPWADReader failed: %v", err)
			}
			if count != 1 {
				t.Fatalf("streaming count=%d, want 1", count)
			}
			streamBytes, err := io.ReadAll(stream)
			if err != nil {
				t.Fatalf("ReadAll streaming PWAD failed: %v", err)
			}
			sHdr, sEntries, err := ReadDirectory(bytes.NewReader(streamBytes), int64(len(streamBytes)))
			if err != nil {
				t.Fatalf("ReadDirectory on streaming PWAD failed: %v", err)
			}
			if sHdr.Ident != "PWAD" || len(sEntries) != 1 || sEntries[0].Name != wantName1 {
				t.Fatalf("streaming round-trip mismatch: hdr=%+v entries=%+v", sHdr, sEntries)
			}
		}
	})
}

func TestFuzzWadfmt_SeedReachability(t *testing.T) {
	t.Parallel()

	pwad, err := BuildBytes("PWAD", []Lump{
		{Name: "MAP01", Data: nil},
		{Name: "DEHACKED", Data: []byte("Patch File for DeHackEd v3.0\n")},
	})
	if err != nil {
		t.Fatalf("BuildBytes PWAD: %v", err)
	}
	iwad, err := BuildBytes("IWAD", []Lump{
		{Name: "TEST", Data: []byte("hello")},
	})
	if err != nil {
		t.Fatalf("BuildBytes IWAD: %v", err)
	}

	var sawPWAD, sawIWAD, sawExtracted, sawRejected bool
	for _, sample := range []struct {
		data []byte
		lump string
	}{
		{pwad, "DEHACKED"},
		{iwad, "test"},
		{[]byte("PWAD"), "TEST"},
		{[]byte("ZWAD\x01\x00\x00\x00\x0c\x00\x00\x00................"), "TEST"},
	} {
		hdr, _, readErr := ReadDirectory(bytes.NewReader(sample.data), int64(len(sample.data)))
		if readErr != nil {
			sawRejected = true
			continue
		}
		switch hdr.Ident {
		case "PWAD":
			sawPWAD = true
		case "IWAD":
			sawIWAD = true
		}
		out, ok := ExtractLump(bytes.NewReader(sample.data), int64(len(sample.data)), sample.lump, 1024)
		if ok && len(out) > 0 {
			sawExtracted = true
		}
	}
	if !sawPWAD || !sawIWAD || !sawExtracted || !sawRejected {
		t.Fatalf(
			"wadfmt seed coverage incomplete: pwad=%v iwad=%v extracted=%v rejected=%v",
			sawPWAD, sawIWAD, sawExtracted, sawRejected,
		)
	}
}
