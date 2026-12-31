package catalog

import (
	"strings"
	"testing"
	"unicode/utf8"
)

var decodeEntityFuzzSeeds = [][]byte{
	[]byte(`{"schema-version":1,"kind":"engine","id":"woof","args-style":"boom"}`),
	[]byte(`{"schema-version":1,"kind":"preset","id":"foo","name":"Foo","engine":"dsda-doom","iwad":"DOOM2.WAD"}`),
	[]byte(
		`{"schema-version":1,"kind":"override","target":{"kind":"preset","id":"doom"},"set":{"args":["-skill","4"]}}`,
	),
	[]byte("\xef\xbb\xbf" + `{"schema-version":1,"kind":"engine","id":"crispy"}`),
	[]byte(`{"schema-version":1,"kind":"engine","id":"bad"}{}`),
	[]byte(`{"schema-version":1,"kind":"engine","id":"bad","unknown":true}`),
	[]byte(`{}`),
	[]byte(``),
}

var decodeTextFuzzSeeds = [][]byte{
	[]byte("Simple ASCII text\r\nLine 2\rLine 3"),
	[]byte("Valid UTF-8: café ╔═╗"),
	{0xc9, 0xcd, 0xbb},
	{'M', 0x81, 'l', 'l', 'e', 'r'},
	{0x93, 'h', 'i', 0x94},
	[]byte("\xd8\xa7\xd9\x84"),
	{},
}

var normalizeFindFuzzSeeds = []string{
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

func FuzzDecodeEntity(f *testing.F) {
	for _, s := range decodeEntityFuzzSeeds {
		f.Add(s)
	}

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
	for _, s := range decodeTextFuzzSeeds {
		f.Add(s)
	}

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
	for _, s := range normalizeFindFuzzSeeds {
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

func TestFuzzCatalog_SeedReachability(t *testing.T) {
	t.Parallel()

	var sawEngine, sawPreset, sawOverride, sawErr bool
	for _, data := range decodeEntityFuzzSeeds {
		ent, err := DecodeEntity(data)
		if err != nil {
			sawErr = true
			continue
		}
		switch {
		case ent.Engine != nil:
			sawEngine = true
		case ent.Preset != nil:
			sawPreset = true
		case ent.Override != nil:
			sawOverride = true
		}
	}
	if !sawEngine || !sawPreset || !sawOverride || !sawErr {
		t.Fatalf(
			"decodeEntityFuzzSeeds coverage incomplete: engine=%v preset=%v override=%v err=%v",
			sawEngine, sawPreset, sawOverride, sawErr,
		)
	}

	var sawCRLF, sawUTF8, sawNonUTF8 bool
	for _, raw := range decodeTextFuzzSeeds {
		if strings.ContainsRune(string(raw), '\r') {
			sawCRLF = true
		}
		if len(raw) > 0 && utf8.Valid(raw) {
			sawUTF8 = true
		}
		if !utf8.Valid(raw) {
			sawNonUTF8 = true
		}
		out := DecodeText(raw)
		if strings.ContainsRune(out, '\r') || !utf8.ValidString(out) {
			t.Fatalf("DecodeText(%x) returned invalid output %q", raw, out)
		}
	}
	if !sawCRLF || !sawUTF8 || !sawNonUTF8 {
		t.Fatalf(
			"decodeTextFuzzSeeds coverage incomplete: crlf=%v utf8=%v nonUTF8=%v",
			sawCRLF, sawUTF8, sawNonUTF8,
		)
	}

	cat, err := LoadCurated()
	if err != nil {
		t.Fatalf("LoadCurated: %v", err)
	}
	var sawFound, sawMiss bool
	for _, q := range normalizeFindFuzzSeeds {
		if exact, exErr := cat.FindExact(q); exErr == nil && exact != nil {
			sawFound = true
		} else {
			sawMiss = true
		}
	}
	if !sawFound || !sawMiss {
		t.Fatalf("normalizeFindFuzzSeeds coverage incomplete: found=%v miss=%v", sawFound, sawMiss)
	}
}
