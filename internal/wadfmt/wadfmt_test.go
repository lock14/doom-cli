package wadfmt

import (
	"bytes"
	"io"
	"testing"
)

func TestBuildAndExtractLump(t *testing.T) {
	t.Parallel()

	raw, err := BuildBytes("PWAD", []Lump{
		{Name: "MAP01", Data: nil},
		{Name: "DEHACKED", Data: []byte("Patch File for DeHackEd v3.0\n")},
	})
	if err != nil {
		t.Fatalf("BuildBytes failed: %v", err)
	}

	hdr, entries, err := ReadDirectory(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatalf("ReadDirectory failed: %v", err)
	}
	if hdr.Ident != "PWAD" || len(entries) != 2 {
		t.Fatalf("unexpected header/entries: %+v (%d entries)", hdr, len(entries))
	}

	got, ok := ExtractLump(bytes.NewReader(raw), int64(len(raw)), "dehacked", 1024)
	if !ok || string(got) != "Patch File for DeHackEd v3.0\n" {
		t.Fatalf("ExtractLump(dehacked) = %q, %v", string(got), ok)
	}
	if _, ok := ExtractLump(bytes.NewReader(raw), int64(len(raw)), "MAP01", 1024); ok {
		t.Fatal("expected zero-byte marker lump MAP01 to return false")
	}
	if _, ok := ExtractLump(bytes.NewReader(raw), int64(len(raw)), "dehacked", 4); ok {
		t.Fatal("expected maxBytes cap to reject oversized lump")
	}
}

func TestReadDirectory_RejectsCorruptHeaders(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		data []byte
	}{
		{name: "too short", data: []byte("PWAD")},
		{name: "invalid magic", data: []byte("ZWAD\x01\x00\x00\x00\x0c\x00\x00\x00................")},
		{name: "zero lumps", data: []byte("PWAD\x00\x00\x00\x00\x0c\x00\x00\x00")},
		{name: "truncated directory", data: []byte("PWAD\x02\x00\x00\x00\x0c\x00\x00\x00................")},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if _, _, err := ReadDirectory(bytes.NewReader(tc.data), int64(len(tc.data))); err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
		})
	}
}

func TestNewStreamingPWADReader_SharedOffsets(t *testing.T) {
	t.Parallel()

	oggPayload := []byte("OggS-fake-track-bytes")
	r, count, err := NewStreamingPWADReader([]SectionPayload{
		{
			Reader: bytes.NewReader(oggPayload),
			Size:   uint32(len(oggPayload)),
			Names:  []string{"D_RUNNIN", "D_RUNNI2"},
		},
	})
	if err != nil {
		t.Fatalf("NewStreamingPWADReader failed: %v", err)
	}
	if count != 2 {
		t.Fatalf("expected 2 directory entries, got %d", count)
	}

	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("ReadAll failed: %v", err)
	}
	// 12-byte header + 1 copy of payload + 2 * 16-byte directory entries.
	wantLen := 12 + len(oggPayload) + 32
	if len(out) != wantLen {
		t.Fatalf("got PWAD size %d, want %d", len(out), wantLen)
	}

	_, entries, err := ReadDirectory(bytes.NewReader(out), int64(len(out)))
	if err != nil {
		t.Fatalf("ReadDirectory failed: %v", err)
	}
	if entries[0].Offset != entries[1].Offset || entries[0].Name != "D_RUNNIN" || entries[1].Name != "D_RUNNI2" {
		t.Fatalf("expected shared offsets for D_RUNNIN and D_RUNNI2, got %+v", entries)
	}
}

type eofOnExactReaderAt struct {
	data []byte
}

func (e eofOnExactReaderAt) ReadAt(p []byte, off int64) (int, error) {
	if off >= int64(len(e.data)) {
		return 0, io.EOF
	}
	n := copy(p, e.data[off:])
	if off+int64(n) >= int64(len(e.data)) {
		return n, io.EOF
	}
	return n, nil
}

func TestReadAtExactEOFAndStreamingValidation(t *testing.T) {
	t.Parallel()

	raw, err := BuildBytes("PWAD", []Lump{
		{Name: "TEST", Data: []byte("hello")},
	})
	if err != nil {
		t.Fatalf("BuildBytes failed: %v", err)
	}
	r := eofOnExactReaderAt{data: raw}
	if _, _, err := ReadDirectory(r, int64(len(raw))); err != nil {
		t.Fatalf("ReadDirectory with exact-EOF ReaderAt failed: %v", err)
	}
	if got, ok := ExtractLump(r, int64(len(raw)), "TEST", 0); !ok || string(got) != "hello" {
		t.Fatalf("ExtractLump(maxBytes=0) = (%q, %v), want (\"hello\", true)", string(got), ok)
	}

	if _, _, err := NewStreamingPWADReader([]SectionPayload{
		{Reader: nil, Size: 10, Names: []string{"BAD"}},
	}); err == nil {
		t.Fatal("expected error for non-zero section size with nil reader")
	}

	stream, _, err := NewStreamingPWADReader([]SectionPayload{
		{Reader: bytes.NewReader([]byte("short")), Size: 10, Names: []string{"SHORT"}},
	})
	if err != nil {
		t.Fatalf("NewStreamingPWADReader setup failed: %v", err)
	}
	if _, err := io.ReadAll(stream); err == nil {
		t.Fatal("expected error when section reader yields fewer bytes than Size")
	}
}

type shortEOFReaderAt struct {
	data []byte
}

func (s shortEOFReaderAt) ReadAt(p []byte, off int64) (int, error) {
	if off >= int64(len(s.data)) {
		return 0, io.EOF
	}
	n := copy(p, s.data[off:])
	return n, io.EOF
}

func TestReadDirectoryAndExtractLump_Boundaries(t *testing.T) {
	t.Parallel()

	// nil ReaderAt with sufficient dataLen fails.
	if _, _, err := ReadDirectory(nil, 128); err == nil {
		t.Fatal("expected error for nil ReaderAt")
	}
	// Exact 12-byte header with no directory space fails.
	if _, _, err := ReadDirectory(bytes.NewReader(make([]byte, 12)), 12); err == nil {
		t.Fatal("expected error for 12-byte buffer")
	}
	// Short read returning io.EOF fails.
	if _, _, err := ReadDirectory(shortEOFReaderAt{data: []byte("PWAD")}, 64); err == nil {
		t.Fatal("expected error for short EOF read")
	}

	// Build a 1-lump PWAD (12 header + 16 dir = 28 bytes).
	pwad, err := BuildBytes("PWAD", []Lump{{Name: "EMPTY", Data: nil}})
	if err != nil {
		t.Fatalf("BuildBytes failed: %v", err)
	}
	if len(pwad) != 28 {
		t.Fatalf("expected 28-byte PWAD, got %d", len(pwad))
	}
	// Exact directory boundary succeeds; one byte short fails.
	if _, _, err := ReadDirectory(bytes.NewReader(pwad), 28); err != nil {
		t.Fatalf("expected exact boundary 28 to succeed: %v", err)
	}
	if _, _, err := ReadDirectory(bytes.NewReader(pwad), 27); err == nil {
		t.Fatal("expected boundary 27 to fail")
	}
	// dirOffset == 11 fails.
	badOffset := append([]byte(nil), pwad...)
	badOffset[8] = 11
	if _, _, err := ReadDirectory(bytes.NewReader(badOffset), int64(len(badOffset))); err == nil {
		t.Fatal("expected dirOffset 11 to fail")
	}
	// numLumps == MaxLumps + 1 fails.
	tooManyHdr := []byte("PWAD\x01\x00\x01\x00\x0c\x00\x00\x00")
	if _, _, err := ReadDirectory(bytes.NewReader(tooManyHdr), int64(12+(MaxLumps+1)*16)); err == nil {
		t.Fatal("expected MaxLumps+1 to fail")
	}

	// ExtractLump exact maxBytes boundary and empty/whitespace name.
	payloadWad, err := BuildBytes("PWAD", []Lump{{Name: "DATA", Data: []byte("12345")}})
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := ExtractLump(bytes.NewReader(payloadWad), int64(len(payloadWad)), "DATA", 5); !ok ||
		string(got) != "12345" {
		t.Fatalf("ExtractLump exact maxBytes=5 = (%q, %v), want (\"12345\", true)", string(got), ok)
	}
	if _, ok := ExtractLump(bytes.NewReader(payloadWad), int64(len(payloadWad)), "DATA", 4); ok {
		t.Fatal("expected ExtractLump maxBytes=4 to fail")
	}
	if _, ok := ExtractLump(bytes.NewReader(payloadWad), int64(len(payloadWad)), "   ", 10); ok {
		t.Fatal("expected ExtractLump with blank name to fail")
	}

	// Leading-NUL lump name truncates to empty string.
	nulNameWad := []byte("PWAD\x01\x00\x00\x00\x0c\x00\x00\x00\x0c\x00\x00\x00\x00\x00\x00\x00\x00ABCDEFG")
	_, nulEntries, err := ReadDirectory(bytes.NewReader(nulNameWad), int64(len(nulNameWad)))
	if err != nil {
		t.Fatalf("ReadDirectory leading-NUL lump failed: %v", err)
	}
	if len(nulEntries) != 1 || nulEntries[0].Name != "" {
		t.Fatalf("expected leading-NUL lump name to truncate to empty, got %+v", nulEntries)
	}

	// Corrupt lump bounds: Offset+Size > dataLen and Offset < 12 are skipped.
	badSizeWad := []byte("PWAD\x01\x00\x00\x00\x0c\x00\x00\x00\x0c\x00\x00\x00\x64\x00\x00\x00BAD\x00\x00\x00\x00\x00")
	if _, ok := ExtractLump(bytes.NewReader(badSizeWad), int64(len(badSizeWad)), "BAD", 1024); ok {
		t.Fatal("expected ExtractLump to skip lump with Offset+Size > dataLen")
	}
	badOffWad := []byte("PWAD\x01\x00\x00\x00\x0c\x00\x00\x00\x04\x00\x00\x00\x04\x00\x00\x00BAD\x00\x00\x00\x00\x00")
	if _, ok := ExtractLump(bytes.NewReader(badOffWad), int64(len(badOffWad)), "BAD", 1024); ok {
		t.Fatal("expected ExtractLump to skip lump with Offset < 12")
	}
}

type singleCallEOFReader struct {
	data []byte
	done bool
}

func (s *singleCallEOFReader) Read(p []byte) (int, error) {
	if s.done {
		return 0, io.EOF
	}
	n := copy(p, s.data)
	s.done = true
	return n, io.EOF
}

func TestBuildBytesAndStreamingPWAD_Boundaries(t *testing.T) {
	t.Parallel()

	// Empty slice and empty Names-only payloads fail.
	if _, _, err := NewStreamingPWADReader(nil); err == nil {
		t.Fatal("expected error for nil payloads")
	}
	if _, _, err := NewStreamingPWADReader([]SectionPayload{{Names: nil, Size: 0}}); err == nil {
		t.Fatal("expected error for payload with no names")
	}

	// Zero-byte marker lump with nil reader succeeds; extra bytes from reader
	// are truncated cleanly at Size.
	stream, count, err := NewStreamingPWADReader([]SectionPayload{
		{Reader: nil, Size: 0, Names: []string{"MARKER"}},
		{Reader: bytes.NewReader([]byte("abcdef")), Size: 3, Names: []string{"TRIM"}},
	})
	if err != nil || count != 2 {
		t.Fatalf("NewStreamingPWADReader = (%d, %v), want (2, nil)", count, err)
	}
	// Read in 1-byte chunks to exercise exactSizeReader partial buffer path.
	var out bytes.Buffer
	one := make([]byte, 1)
	for {
		n, rErr := stream.Read(one)
		if n > 0 {
			out.Write(one[:n])
		}
		if rErr == io.EOF {
			break
		}
		if rErr != nil {
			t.Fatalf("1-byte stream read error: %v", rErr)
		}
	}
	got, ok := ExtractLump(bytes.NewReader(out.Bytes()), int64(out.Len()), "TRIM", 16)
	if !ok || string(got) != "abc" {
		t.Fatalf("ExtractLump(TRIM) = (%q, %v), want (\"abc\", true)", string(got), ok)
	}

	// BuildBytes validates ident and MaxLumps.
	if _, err := BuildBytes("ZWAD", nil); err == nil {
		t.Fatal("expected error for invalid ident ZWAD")
	}
	if _, err := BuildBytes("PWAD", make([]Lump, MaxLumps+1)); err == nil {
		t.Fatal("expected error for MaxLumps+1 in BuildBytes")
	}
	iwad, err := BuildBytes("IWAD", []Lump{{Name: "PLAYPAL", Data: []byte{1, 2, 3}}})
	if err != nil {
		t.Fatalf("BuildBytes IWAD failed: %v", err)
	}
	hdr, _, err := ReadDirectory(bytes.NewReader(iwad), int64(len(iwad)))
	if err != nil || hdr.Ident != "IWAD" {
		t.Fatalf("expected IWAD header, got %+v err=%v", hdr, err)
	}

	// Reader returning (n, io.EOF) on the exact final byte succeeds.
	eofPayload := []byte("exact-eof")
	eofStream, eofCount, err := NewStreamingPWADReader([]SectionPayload{
		{Reader: &singleCallEOFReader{data: eofPayload}, Size: uint32(len(eofPayload)), Names: []string{"EXACT"}},
	})
	if err != nil || eofCount != 1 {
		t.Fatalf("NewStreamingPWADReader exact-EOF = (%d, %v), want (1, nil)", eofCount, err)
	}
	eofOut, err := io.ReadAll(eofStream)
	if err != nil {
		t.Fatalf("ReadAll on single-call EOF reader failed: %v", err)
	}
	gotEOF, ok := ExtractLump(bytes.NewReader(eofOut), int64(len(eofOut)), "EXACT", 64)
	if !ok || !bytes.Equal(gotEOF, eofPayload) {
		t.Fatalf("ExtractLump(EXACT) = (%q, %v), want (%q, true)", string(gotEOF), ok, string(eofPayload))
	}
}
