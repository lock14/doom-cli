package engine

import (
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"
)

var commandArgsFuzzSeeds = [][3]string{
	{"-skill", "4", "path with spaces/EVITERNITY II.wad"},
	{"", "it's", `quote "and" \backslash\`},
	{"-warp", "1", "1"},
	{"a\tb\nc", "plain_token-1.0", `trail\`},
}

func FuzzCommandArgsRoundTrip(f *testing.F) {
	for _, s := range commandArgsFuzzSeeds {
		f.Add(s[0], s[1], s[2])
	}

	f.Fuzz(func(t *testing.T, a, b, c string) {
		_, _ = SplitCommandArgs(a)
		if !utf8.ValidString(a) || !utf8.ValidString(b) || !utf8.ValidString(c) {
			return
		}
		want := []string{a, b, c}
		joined := JoinCommandArgs(want)
		got, err := SplitCommandArgs(joined)
		if err != nil {
			t.Fatalf("SplitCommandArgs(JoinCommandArgs(%q)) error: %v (joined=%q)", want, err, joined)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("round-trip mismatch:\n  want: %q\n  join: %q\n  got:  %q", want, joined, got)
		}
	})
}

func TestFuzzCommandArgsRoundTrip_SeedReachability(t *testing.T) {
	t.Parallel()

	var sawEmpty, sawSpace, sawQuote, sawBackslash bool
	for _, s := range commandArgsFuzzSeeds {
		want := []string{s[0], s[1], s[2]}
		for _, tok := range want {
			if tok == "" {
				sawEmpty = true
			}
			if strings.Contains(tok, " ") {
				sawSpace = true
			}
			if strings.ContainsAny(tok, `"'`) {
				sawQuote = true
			}
			if strings.Contains(tok, `\`) {
				sawBackslash = true
			}
		}
		got, err := SplitCommandArgs(JoinCommandArgs(want))
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("seed round-trip failed for %q: got=%q err=%v", want, got, err)
		}
	}
	if !sawEmpty || !sawSpace || !sawQuote || !sawBackslash {
		t.Fatalf(
			"commandArgsFuzzSeeds coverage incomplete: empty=%v space=%v quote=%v backslash=%v",
			sawEmpty, sawSpace, sawQuote, sawBackslash,
		)
	}
}
