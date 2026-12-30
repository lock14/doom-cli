package catalog

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func FuzzDecodeEntity(f *testing.F) {
	f.Add([]byte(`{"schema-version":1,"kind":"engine","id":"woof","args-style":"boom"}`))
	f.Add([]byte(
		`{"schema-version":1,"kind":"preset","id":"foo","name":"Foo","engine":"dsda-doom","iwad":"DOOM2.WAD"}`,
	))
	f.Add([]byte(
		`{"schema-version":1,"kind":"override","target":{"kind":"preset","id":"doom"},"set":{"args":["-skill","4"]}}`,
	))
	f.Add([]byte("\xef\xbb\xbf" + `{"schema-version":1,"kind":"engine","id":"crispy"}`))
	f.Add([]byte(`{"schema-version":1,"kind":"engine","id":"bad"}{}`))
	f.Add([]byte(`{"schema-version":1,"kind":"engine","id":"bad","unknown":true}`))
	f.Add([]byte(`{}`))
	f.Add([]byte(``))

	f.Fuzz(func(t *testing.T, data []byte) {
		ent, err := DecodeEntity(data)
		if err != nil {
			return
		}
		nonNil := 0
		if ent.Engine != nil {
			nonNil++
		}
		if ent.Preset != nil {
			nonNil++
		}
		if ent.Override != nil {
			nonNil++
		}
		if nonNil != 1 {
			t.Fatalf("DecodeEntity returned %d non-nil entity variants", nonNil)
		}
		if ExpectedFilename(ent) == "" {
			t.Fatalf("ExpectedFilename returned empty for decoded entity %+v", ent)
		}
		var payload any
		switch {
		case ent.Engine != nil:
			payload = ent.Engine
		case ent.Preset != nil:
			payload = ent.Preset
		case ent.Override != nil:
			payload = ent.Override
		}
		encoded, err := MarshalEntity(payload)
		if err != nil {
			t.Fatalf("MarshalEntity failed on decoded entity: %v", err)
		}
		if _, err := DecodeEntity(encoded); err != nil {
			t.Fatalf("DecodeEntity failed on re-encoded entity: %v\n%s", err, string(encoded))
		}
	})
}

func FuzzDecodeText(f *testing.F) {
	f.Add([]byte("Simple ASCII text\r\nLine 2\rLine 3"))
	f.Add([]byte("Valid UTF-8: café ╔═╗"))
	f.Add([]byte{0xc9, 0xcd, 0xbb})
	f.Add([]byte{'M', 0x81, 'l', 'l', 'e', 'r'})
	f.Add([]byte{0x93, 'h', 'i', 0x94})
	f.Add([]byte("\xd8\xa7\xd9\x84"))
	f.Add([]byte{})

	f.Fuzz(func(t *testing.T, raw []byte) {
		out := DecodeText(raw)
		if strings.ContainsRune(out, '\r') {
			t.Fatalf("DecodeText output contained carriage return: %q", out)
		}
		if !utf8.ValidString(out) {
			t.Fatalf("DecodeText output is not valid UTF-8 for input %x: %q", raw, out)
		}
	})
}

func FuzzNormalizeAndFind(f *testing.F) {
	cat, err := LoadCurated()
	if err != nil {
		f.Fatalf("LoadCurated: %v", err)
	}
	seeds := []string{
		"doom",
		"doom-ii",
		"Doom II",
		"2",
		"btsx1",
		"av.wad",
		"d2twid",
		"eviternity-ii",
		"Sigil II",
		"",
		"---",
		"!!!",
	}
	for _, s := range seeds {
		f.Add(s)
	}

	f.Fuzz(func(t *testing.T, q string) {
		_ = NormalizePresetQuery(q)
		_ = Slug(q)
		_ = cat.Find(q)
		if exact, err := cat.FindExact(q); err == nil {
			if exact == nil {
				t.Fatalf("FindExact(%q) returned (nil, nil)", q)
			}
			got := cat.Find(exact.ID)
			if got == nil || got.ID != exact.ID {
				t.Fatalf("Find(%q) mismatch after FindExact(%q): got %+v", exact.ID, q, got)
			}
		}
	})
}
